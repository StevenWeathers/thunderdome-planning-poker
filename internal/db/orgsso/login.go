package orgsso

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// errUserDisabled matches the error other sign in paths return for a disabled account
var errUserDisabled = errors.New("USER_DISABLED")

// RouteEmail returns the SSO the email address signs in with, nil when none. Only a verified domain that is passing
// its checks routes, to an organization whose SSO is on.
func (d *Service) RouteEmail(ctx context.Context, email string) (*thunderdome.OrgSSORoute, error) {
	domain := thunderdome.EmailDomain(email)
	if domain == "" {
		return nil, nil
	}

	var route thunderdome.OrgSSORoute
	err := d.DB.QueryRowContext(ctx,
		`SELECT c.organization_id, c.enforced FROM thunderdome.org_sso_domain dm
			JOIN thunderdome.org_sso_config c ON c.organization_id = dm.organization_id
			WHERE dm.domain = $1 AND dm.verified_date IS NOT NULL AND dm.failing_since IS NULL AND c.enabled`,
		domain,
	).Scan(&route.OrganizationID, &route.Required)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("route org sso email query error: %w", err)
	}

	return &route, nil
}

// EmailHasIdentity reports whether an organization's SSO provisioned or linked an account with the email, which
// signing up another account with it would be confused with
func (d *Service) EmailHasIdentity(ctx context.Context, email string) (bool, error) {
	var exists bool
	if err := d.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.auth_identity WHERE provider LIKE 'org:%' AND lower(email) = $1)`,
		strings.ToLower(strings.TrimSpace(email)),
	).Scan(&exists); err != nil {
		return false, fmt.Errorf("org sso email identity query error: %w", err)
	}

	return exists, nil
}

// LinkOptions returns the organizations whose SSO the user may link their account to, those with SSO on that
// verified the domain of the user's email, and those the account is already linked to
func (d *Service) LinkOptions(ctx context.Context, userID string) ([]*thunderdome.OrgSSOLinkOption, error) {
	rows, err := d.DB.QueryContext(ctx,
		`SELECT o.id, o.name, EXISTS (SELECT 1 FROM thunderdome.auth_identity ai
				WHERE ai.user_id = u.id AND ai.provider = 'org:' || o.id::text)
			FROM thunderdome.users u
			JOIN thunderdome.org_sso_config c ON c.enabled
			JOIN thunderdome.organization o ON o.id = c.organization_id
			WHERE u.id = $1 AND (
				EXISTS (SELECT 1 FROM thunderdome.org_sso_domain dm
					WHERE dm.organization_id = o.id AND dm.verified_date IS NOT NULL AND dm.failing_since IS NULL
						AND dm.domain = lower(split_part(u.email, '@', 2)))
				OR EXISTS (SELECT 1 FROM thunderdome.auth_identity ai
					WHERE ai.user_id = u.id AND ai.provider = 'org:' || o.id::text))
			ORDER BY o.name`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("org sso link options query error: %w", err)
	}
	defer rows.Close()

	options := make([]*thunderdome.OrgSSOLinkOption, 0)
	for rows.Next() {
		var o thunderdome.OrgSSOLinkOption
		if err := rows.Scan(&o.OrganizationID, &o.OrganizationName, &o.Linked); err != nil {
			return nil, fmt.Errorf("scan org sso link option error: %w", err)
		}
		options = append(options, &o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("org sso link option rows error: %w", err)
	}

	return options, nil
}

// CreateFlow keeps a sign in started at the identity provider until it comes back with state, only a hash of which is
// kept
func (d *Service) CreateFlow(ctx context.Context, state string, flow thunderdome.OrgSSOFlow) error {
	if _, err := d.DB.ExecContext(ctx, `DELETE FROM thunderdome.org_sso_flow WHERE expire_date < NOW()`); err != nil {
		return fmt.Errorf("prune org sso flows query error: %w", err)
	}
	if _, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.org_sso_flow
			(state_hash, organization_id, purpose, user_id, config_version, nonce, code_verifier, expire_date)
			VALUES ($1, $2, $3, NULLIF($4, '')::uuid, $5, $6, $7, NOW() + make_interval(secs => $8))`,
		db.HashString(state), flow.OrganizationID, flow.Purpose, flow.UserID, flow.ConfigVersion, flow.Nonce,
		flow.CodeVerifier, thunderdome.OrgSSOFlowTTL.Seconds(),
	); err != nil {
		return fmt.Errorf("create org sso flow query error: %w", err)
	}

	return nil
}

// ConsumeFlow returns the sign in started with state and forgets it, so it is used once
func (d *Service) ConsumeFlow(ctx context.Context, state string) (*thunderdome.OrgSSOFlow, error) {
	var flow thunderdome.OrgSSOFlow
	var userID sql.NullString
	err := d.DB.QueryRowContext(ctx,
		`DELETE FROM thunderdome.org_sso_flow WHERE state_hash = $1 AND expire_date > NOW()
			RETURNING organization_id, purpose, user_id, config_version, nonce, code_verifier`,
		db.HashString(state),
	).Scan(&flow.OrganizationID, &flow.Purpose, &userID, &flow.ConfigVersion, &flow.Nonce, &flow.CodeVerifier)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrOrgSSOFlowInvalid
	} else if err != nil {
		return nil, fmt.Errorf("consume org sso flow query error: %w", err)
	}
	flow.UserID = userID.String

	return &flow, nil
}

// lockEnabledConfig holds the organization's SSO configuration for the transaction, and checks that it is on, is the
// one the sign in started with, and is of the issuer that vouched for the identity
func lockEnabledConfig(ctx context.Context, tx *sql.Tx, orgID string, version int, assertedIssuer string) error {
	var enabled bool
	var current int
	var issuer string
	err := tx.QueryRowContext(ctx,
		`SELECT enabled, version, issuer_url FROM thunderdome.org_sso_config WHERE organization_id = $1 FOR SHARE`,
		orgID,
	).Scan(&enabled, &current, &issuer)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrOrgSSOUnavailable
	} else if err != nil {
		return fmt.Errorf("lock org sso config query error: %w", err)
	}
	if !enabled || current != version {
		return thunderdome.ErrOrgSSOUnavailable
	}
	if assertedIssuer != issuer {
		return thunderdome.ErrOrgSSOFlowInvalid
	}

	return nil
}

const loginUserColumns = `u.id, u.name, u.email, u.type, u.verified, u.notifications_enabled, COALESCE(u.locale, ''),
	u.disabled, u.theme, COALESCE(u.picture, '')`

func loginUserDest(u *thunderdome.User) []any {
	return []any{&u.ID, &u.Name, &u.Email, &u.Type, &u.Verified, &u.NotificationsEnabled, &u.Locale, &u.Disabled,
		&u.Theme, &u.Picture}
}

// moveIdentity gives an account's identity of an organization's previous identity provider the subject the
// organization's current one asserted, once its email is the account's, in a verified domain of the organization,
// and proved by its owner opening the link emailed to it. The identity provider saying the email is verified isn't
// enough, as the account was vouched for by another one.
func moveIdentity(ctx context.Context, tx *sql.Tx, orgID string, provider string, userID string, a thunderdome.OrgSSOAssertion, mailboxConfirmed bool) error {
	email := strings.ToLower(strings.TrimSpace(a.Email))
	var accountEmail string
	var stale bool
	err := tx.QueryRowContext(ctx,
		`SELECT lower(COALESCE(u.email, '')), EXISTS (SELECT 1 FROM thunderdome.auth_identity
				WHERE user_id = u.id AND provider = $2 AND issuer IS DISTINCT FROM $3)
			FROM thunderdome.users u WHERE u.id = $1 FOR UPDATE`,
		userID, provider, a.Issuer,
	).Scan(&accountEmail, &stale)
	if err != nil {
		return fmt.Errorf("org sso move identity query error: %w", err)
	}
	if !stale || email == "" || email != accountEmail {
		return thunderdome.ErrOrgSSOIdentityTaken
	}
	allowed, err := domainAllowed(ctx, tx, orgID, email)
	if err != nil {
		return err
	}
	if !allowed {
		return thunderdome.ErrOrgSSODomainNotAllowed
	}
	if !mailboxConfirmed {
		return thunderdome.ErrOrgSSOEmailUnconfirmed
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.auth_identity SET sub = $3, issuer = $4, email = $5, verified = true, updated_date = NOW()
			WHERE user_id = $1 AND provider = $2`,
		userID, provider, a.Subject, a.Issuer, email,
	); err != nil {
		return fmt.Errorf("org sso move identity update error: %w", err)
	}

	return audit(ctx, tx, orgID, userID, thunderdome.OrgSSOEventIdentityMoved, nil)
}

// domainAllowed reports whether the email is in a verified domain of the organization that is passing its checks
func domainAllowed(ctx context.Context, tx *sql.Tx, orgID string, email string) (bool, error) {
	var allowed bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.org_sso_domain
			WHERE organization_id = $1 AND domain = $2 AND verified_date IS NOT NULL AND failing_since IS NULL)`,
		orgID, thunderdome.EmailDomain(email),
	).Scan(&allowed); err != nil {
		return false, fmt.Errorf("org sso domain allowed query error: %w", err)
	}

	return allowed, nil
}

// Login signs in the identity the organization's identity provider asserted, making its account when it has none.
// An identity is only ever its issuer and subject: it is never matched to an account by email. An account is only
// made for an email in one of the organization's verified domains, and never for one another account has, which
// its owner links from their own session instead. emailConfirmed says the provider verified the email, or its owner
// opened the link emailed to it, as no account is made for an email nobody proved they receive. mailboxConfirmed
// says the owner opened that link, which alone moves an account's identity of the organization's previous identity
// provider to its current one. Signing in doesn't make a removed member a member again. The organization's SSO must
// still be on, and the configuration the one the sign in started with. It returns who signed in, their new session,
// and whether their account was made for it.
func (d *Service) Login(ctx context.Context, orgID string, version int, a thunderdome.OrgSSOAssertion, emailConfirmed bool, mailboxConfirmed bool) (*thunderdome.User, string, bool, error) {
	result, err := d.loginTx(ctx, orgID, version, a, emailConfirmed, mailboxConfirmed)
	if err != nil {
		return nil, "", false, err
	}

	return result.User, result.SessionID, result.Provisioned, nil
}

type loginResult struct {
	User        *thunderdome.User
	SessionID   string
	Provisioned bool
}

func (d *Service) loginTx(ctx context.Context, orgID string, version int, a thunderdome.OrgSSOAssertion, emailConfirmed bool, mailboxConfirmed bool) (*loginResult, error) {
	if a.Subject == "" || a.Issuer == "" {
		return nil, thunderdome.ErrOrgSSOFlowInvalid
	}
	provider := thunderdome.OrgSSOIdentityProvider(orgID)

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("org sso login begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockEnabledConfig(ctx, tx, orgID, version, a.Issuer); err != nil {
		return nil, err
	}

	result := &loginResult{User: &thunderdome.User{}}
	u := result.User
	var issuer sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT `+loginUserColumns+`, ai.issuer FROM thunderdome.auth_identity ai
			JOIN thunderdome.users u ON u.id = ai.user_id
			WHERE ai.provider = $1 AND ai.sub = $2`,
		provider, a.Subject,
	).Scan(append(loginUserDest(u), &issuer)...)
	switch {
	case err == nil:
		// a subject is only unique at its issuer: one vouched for by another is this identity only once moved
		if !issuer.Valid || issuer.String != a.Issuer {
			if err := moveIdentity(ctx, tx, orgID, provider, u.ID, a, mailboxConfirmed); err != nil {
				return nil, err
			}
		}
	case errors.Is(err, sql.ErrNoRows):
		// an account of the previous identity provider whose email is the asserted one moves to this one
		err = tx.QueryRowContext(ctx,
			`SELECT `+loginUserColumns+` FROM thunderdome.auth_identity ai
				JOIN thunderdome.users u ON u.id = ai.user_id
				WHERE ai.provider = $1 AND ai.issuer IS DISTINCT FROM $2 AND lower(u.email) = $3`,
			provider, a.Issuer, strings.ToLower(strings.TrimSpace(a.Email)),
		).Scan(loginUserDest(u)...)
		switch {
		case err == nil:
			if err := moveIdentity(ctx, tx, orgID, provider, u.ID, a, mailboxConfirmed); err != nil {
				return nil, err
			}
		case errors.Is(err, sql.ErrNoRows):
			provisioned, err := d.provision(ctx, tx, orgID, provider, a, emailConfirmed, u)
			if err != nil {
				return nil, err
			}
			result.Provisioned = provisioned
		default:
			return nil, fmt.Errorf("org sso login previous identity query error: %w", err)
		}
	default:
		return nil, fmt.Errorf("org sso login identity query error: %w", err)
	}

	if u.Disabled {
		return nil, errUserDisabled
	}

	// another organization may require its own SSO of the account, which this session would be refused by
	var blocked bool
	if err := tx.QueryRowContext(ctx,
		`SELECT `+db.SSOBlockedSQL(true, "u.id", "u.email", "$2::uuid")+` FROM thunderdome.users u WHERE u.id = $1`,
		u.ID, orgID,
	).Scan(&blocked); err != nil {
		return nil, fmt.Errorf("org sso login required query error: %w", err)
	}
	if blocked {
		return nil, thunderdome.ErrSSORequired
	}

	sessionID, err := db.RandomBase64String(32)
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.user_session (session_id, user_id, disabled, expire_date, sso_organization_id)
			VALUES ($1, $2, false, NOW() + INTERVAL '7 days', $3)`,
		sessionID, u.ID, orgID,
	); err != nil {
		return nil, fmt.Errorf("org sso login session query error: %w", err)
	}
	result.SessionID = sessionID

	if result.Provisioned {
		if err := audit(ctx, tx, orgID, u.ID, thunderdome.OrgSSOEventUserProvisioned, nil); err != nil {
			return nil, err
		}
	}
	if err := audit(ctx, tx, orgID, u.ID, thunderdome.OrgSSOEventLogin, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("org sso login commit error: %w", err)
	}

	return result, nil
}

// provision makes the account of an identity the organization's SSO asserted for the first time, with the lowest
// organization role, or gives it the account SCIM made for it. It reports whether it made one.
func (d *Service) provision(ctx context.Context, tx *sql.Tx, orgID string, provider string, a thunderdome.OrgSSOAssertion, emailConfirmed bool, u *thunderdome.User) (bool, error) {
	email := strings.ToLower(strings.TrimSpace(a.Email))
	if email == "" {
		return false, thunderdome.ErrOrgSSODomainNotAllowed
	}
	allowed, err := domainAllowed(ctx, tx, orgID, email)
	if err != nil {
		return false, err
	}
	if !allowed {
		return false, thunderdome.ErrOrgSSODomainNotAllowed
	}
	// checked before whether the address has an account, so that is only told to whoever receives its email
	if !emailConfirmed {
		return false, thunderdome.ErrOrgSSOEmailUnconfirmed
	}

	// one sign up per address at a time, so two can't both find it unused
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('account_email:' || $1, 0))`,
		email); err != nil {
		return false, fmt.Errorf("org sso provision lock error: %w", err)
	}
	var taken bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.users WHERE lower(email) = $1)
			OR EXISTS (SELECT 1 FROM thunderdome.auth_credential WHERE lower(email) = $1)
			OR EXISTS (SELECT 1 FROM thunderdome.auth_identity WHERE lower(email) = $1)`,
		email,
	).Scan(&taken); err != nil {
		return false, fmt.Errorf("org sso provision email query error: %w", err)
	}
	if taken {
		return false, adoptSCIMAccount(ctx, tx, orgID, provider, a, email, u)
	}

	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.users (name, email, type, verified) VALUES ($1, $2, $3, true)
			RETURNING id, name, email, type, verified, notifications_enabled, COALESCE(locale, ''), disabled, theme,
				COALESCE(picture, '')`,
		a.Name, email, thunderdome.RegisteredUserType,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Type, &u.Verified, &u.NotificationsEnabled, &u.Locale, &u.Disabled, &u.Theme,
		&u.Picture); err != nil {
		return false, fmt.Errorf("org sso provision user query error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.auth_identity (user_id, provider, sub, email, verified, issuer)
			VALUES ($1, $2, $3, $4, true, $5)`,
		u.ID, provider, a.Subject, email, a.Issuer,
	); err != nil {
		return false, fmt.Errorf("org sso provision identity query error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)`,
		orgID, u.ID, thunderdome.EntityViewerUserType,
	); err != nil {
		return false, fmt.Errorf("org sso provision membership query error: %w", err)
	}

	return true, nil
}

// adoptSCIMAccount gives the asserted identity to the account SCIM made for this organization with the email. Only an
// account with no other way to sign in is taken: once it has one, its owner links it from their own session.
func adoptSCIMAccount(ctx context.Context, tx *sql.Tx, orgID string, provider string, a thunderdome.OrgSSOAssertion, email string, u *thunderdome.User) error {
	err := tx.QueryRowContext(ctx,
		`SELECT `+loginUserColumns+` FROM thunderdome.org_scim_user s
			JOIN thunderdome.users u ON u.id = s.created_user_id
			WHERE s.organization_id = $1 AND lower(u.email) = $2
				AND NOT EXISTS (SELECT 1 FROM thunderdome.auth_identity WHERE user_id = u.id)
				AND NOT EXISTS (SELECT 1 FROM thunderdome.auth_credential WHERE user_id = u.id)
				AND NOT EXISTS (SELECT 1 FROM thunderdome.auth_passkey WHERE user_id = u.id)
			LIMIT 1 FOR UPDATE OF u`,
		orgID, email,
	).Scan(loginUserDest(u)...)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrOrgSSOAccountExists
	} else if err != nil {
		return fmt.Errorf("org sso scim account query error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.auth_identity (user_id, provider, sub, email, verified, issuer)
			VALUES ($1, $2, $3, $4, true, $5)`,
		u.ID, provider, a.Subject, email, a.Issuer,
	); err != nil {
		return fmt.Errorf("org sso scim identity query error: %w", err)
	}

	return audit(ctx, tx, orgID, u.ID, thunderdome.OrgSSOEventIdentityLinked, nil)
}

// renamedEmail reports whether an identity asserting email may link to an account whose email is another, as when the
// organization renamed its domain: both must be in its verified domains, the domains must differ, and no other
// account may have the asserted one. Only linking allows it, and only once the account's own mailbox is proved
// (see Link); an identity is never moved to an account of another email.
func renamedEmail(ctx context.Context, tx *sql.Tx, orgID string, userID string, accountEmail string, email string) (bool, error) {
	if thunderdome.EmailDomain(accountEmail) == thunderdome.EmailDomain(email) {
		return false, nil
	}
	for _, e := range []string{accountEmail, email} {
		allowed, err := domainAllowed(ctx, tx, orgID, e)
		if err != nil || !allowed {
			return false, err
		}
	}

	// the same lock as signing up with the address, so it can't be given to a new account meanwhile
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('account_email:' || $1, 0))`,
		email); err != nil {
		return false, fmt.Errorf("org sso renamed email lock error: %w", err)
	}
	var taken bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.users WHERE lower(email) = $1 AND id <> $2)
			OR EXISTS (SELECT 1 FROM thunderdome.auth_credential WHERE lower(email) = $1 AND user_id <> $2)
			OR EXISTS (SELECT 1 FROM thunderdome.auth_identity WHERE lower(email) = $1 AND user_id <> $2)`,
		email, userID,
	).Scan(&taken); err != nil {
		return false, fmt.Errorf("org sso renamed email query error: %w", err)
	}

	return !taken, nil
}

// Link adds the identity the organization's SSO asserted to the account of the user who started linking from their
// own session, or with a link pass. emailConfirmed says the provider verified the asserted email, and mailbox is the
// address whose emailed link was opened, empty when none was. The asserted email must be the account's, proved
// either way. Or, as after a domain was renamed, it may be another in the organization's verified domains (see
// renamedEmail), and then only once the link emailed to the account's own address was opened: a password, or a
// session got with one, isn't proof enough that the identity is the account owner's, as whoever holds it could link
// their own identity of the organization. An identity the account has of the organization's previous identity
// provider is replaced. The account joins the organization with the lowest role if it isn't a member.
func (d *Service) Link(ctx context.Context, orgID string, version int, userID string, a thunderdome.OrgSSOAssertion, emailConfirmed bool, mailbox string) error {
	if a.Subject == "" || a.Issuer == "" || userID == "" {
		return thunderdome.ErrOrgSSOFlowInvalid
	}
	provider := thunderdome.OrgSSOIdentityProvider(orgID)
	email := strings.ToLower(strings.TrimSpace(a.Email))
	mailbox = strings.ToLower(strings.TrimSpace(mailbox))

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("org sso link begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockEnabledConfig(ctx, tx, orgID, version, a.Issuer); err != nil {
		return err
	}

	var owner string
	var ownerIssuer sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT user_id, issuer FROM thunderdome.auth_identity WHERE provider = $1 AND sub = $2`, provider, a.Subject,
	).Scan(&owner, &ownerIssuer)
	if err == nil {
		if owner != userID {
			return thunderdome.ErrOrgSSOIdentityTaken
		}
		if ownerIssuer.Valid && ownerIssuer.String == a.Issuer {
			return nil
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("org sso link identity query error: %w", err)
	}

	var accountEmail string
	var disabled bool
	var hasIdentity bool
	var currentIssuer sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT lower(COALESCE(u.email, '')), u.disabled, ai.user_id IS NOT NULL, ai.issuer
			FROM thunderdome.users u
			LEFT JOIN thunderdome.auth_identity ai ON ai.user_id = u.id AND ai.provider = $2
			WHERE u.id = $1 AND u.type <> $3 FOR UPDATE OF u`,
		userID, provider, thunderdome.GuestUserType,
	).Scan(&accountEmail, &disabled, &hasIdentity, &currentIssuer)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrUserNotFound
	} else if err != nil {
		return fmt.Errorf("org sso link user query error: %w", err)
	}
	if disabled {
		return errUserDisabled
	}
	// one identity per account at an issuer; one of the previous issuer is replaced below
	replace := hasIdentity && (!currentIssuer.Valid || currentIssuer.String != a.Issuer)
	if hasIdentity && !replace {
		return thunderdome.ErrOrgSSOIdentityTaken
	}
	if email == "" {
		return thunderdome.ErrOrgSSOEmailMismatch
	}
	renamed := email != accountEmail
	if renamed {
		ok, err := renamedEmail(ctx, tx, orgID, userID, accountEmail, email)
		if err != nil {
			return err
		}
		if !ok {
			return thunderdome.ErrOrgSSOEmailMismatch
		}
	}
	allowed, err := domainAllowed(ctx, tx, orgID, email)
	if err != nil {
		return err
	}
	if !allowed {
		return thunderdome.ErrOrgSSODomainNotAllowed
	}
	switch {
	case renamed && mailbox != accountEmail:
		return thunderdome.ErrOrgSSOAccountEmailUnconfirmed
	case !renamed && !emailConfirmed && mailbox != email:
		return thunderdome.ErrOrgSSOEmailUnconfirmed
	}

	event := thunderdome.OrgSSOEventIdentityLinked
	if replace {
		event = thunderdome.OrgSSOEventIdentityMoved
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.auth_identity SET sub = $3, issuer = $4, email = $5, verified = true,
				updated_date = NOW() WHERE user_id = $1 AND provider = $2`,
			userID, provider, a.Subject, a.Issuer, email,
		); err != nil {
			return fmt.Errorf("org sso link replace query error: %w", err)
		}
	} else if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.auth_identity (user_id, provider, sub, email, verified, issuer)
			VALUES ($1, $2, $3, $4, true, $5)`,
		userID, provider, a.Subject, email, a.Issuer,
	); err != nil {
		return fmt.Errorf("org sso link insert query error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)
			ON CONFLICT (organization_id, user_id) DO NOTHING`,
		orgID, userID, thunderdome.EntityViewerUserType,
	); err != nil {
		return fmt.Errorf("org sso link membership query error: %w", err)
	}
	if err := audit(ctx, tx, orgID, userID, event, nil); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("org sso link commit error: %w", err)
	}

	return nil
}

// CreatePending keeps an SSO sign in until the link with token, emailed to its mailbox (the asserted address when
// none is given), is opened in the browser holding browserSecret. Only hashes of both are kept. A link is sent at
// most once in 3 minutes per mailbox, it returns false when one was.
func (d *Service) CreatePending(ctx context.Context, token string, browserSecret string, p thunderdome.OrgSSOPending) (bool, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("create org sso pending begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	email := strings.ToLower(strings.TrimSpace(p.Assertion.Email))
	mailbox := strings.ToLower(strings.TrimSpace(p.Mailbox))
	if mailbox == "" {
		mailbox = email
	}
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('org_sso_pending:' || $1, 0))`,
		mailbox); err != nil {
		return false, fmt.Errorf("create org sso pending lock error: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.org_sso_pending WHERE expire_date < NOW()`); err != nil {
		return false, fmt.Errorf("prune org sso pending query error: %w", err)
	}
	var throttled bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.org_sso_pending
			WHERE mailbox = $1 AND created_date > NOW() - INTERVAL '3 minutes')`, mailbox,
	).Scan(&throttled); err != nil {
		return false, fmt.Errorf("create org sso pending throttle query error: %w", err)
	}
	if throttled {
		return false, nil
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.org_sso_pending (token_hash, browser_hash, organization_id, purpose, user_id, issuer,
				sub, email, name, config_version, expire_date, mailbox)
			VALUES ($1, $2, $3, $4, NULLIF($5, '')::uuid, $6, $7, $8, $9, $10, NOW() + make_interval(secs => $11), $12)`,
		db.HashString(token), db.HashString(browserSecret), p.OrganizationID, p.Purpose, p.UserID, p.Assertion.Issuer,
		p.Assertion.Subject, email, p.Assertion.Name, p.ConfigVersion, thunderdome.OrgSSOConfirmationTTL.Seconds(),
		mailbox,
	); err != nil {
		return false, fmt.Errorf("create org sso pending query error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("create org sso pending commit error: %w", err)
	}

	return true, nil
}

// ConsumePending returns the SSO sign in waiting on token and forgets it. Opened in any browser but the one that
// signed in it is spent without being returned, so the owner of a mailbox can't be made to finish someone else's.
func (d *Service) ConsumePending(ctx context.Context, token string, browserSecret string) (*thunderdome.OrgSSOPending, error) {
	var p thunderdome.OrgSSOPending
	var browserHash string
	var userID sql.NullString
	err := d.DB.QueryRowContext(ctx,
		`DELETE FROM thunderdome.org_sso_pending WHERE token_hash = $1 AND expire_date > NOW()
			RETURNING browser_hash, organization_id, purpose, user_id, issuer, sub, email, name, config_version, mailbox`,
		db.HashString(token),
	).Scan(&browserHash, &p.OrganizationID, &p.Purpose, &userID, &p.Assertion.Issuer, &p.Assertion.Subject,
		&p.Assertion.Email, &p.Assertion.Name, &p.ConfigVersion, &p.Mailbox)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrOrgSSOConfirmationInvalid
	} else if err != nil {
		return nil, fmt.Errorf("consume org sso pending query error: %w", err)
	}
	if browserSecret == "" || subtle.ConstantTimeCompare([]byte(db.HashString(browserSecret)), []byte(browserHash)) != 1 {
		return nil, thunderdome.ErrOrgSSOConfirmationInvalid
	}
	p.UserID = userID.String

	return &p, nil
}

// CreateLinkPass keeps a link pass for an account whose password was right but that the organization's SSO is
// required for, until its owner uses it to start linking. Only a hash of token is kept, and an account holds one pass
// at a time. It returns false, issuing none, when the account already has an identity of the organization, which it
// signs in with instead.
func (d *Service) CreateLinkPass(ctx context.Context, token string, userID string, orgID string, mfaPending bool) (bool, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("create org sso link pass begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.org_sso_link_pass WHERE expire_date < NOW() OR user_id = $1`, userID,
	); err != nil {
		return false, fmt.Errorf("prune org sso link pass query error: %w", err)
	}
	// an identity of the previous identity provider relinks, as its email may have changed with the provider
	var linked bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.auth_identity ai
			JOIN thunderdome.org_sso_config c ON c.organization_id = $3 AND c.issuer_url = ai.issuer
			WHERE ai.user_id = $1 AND ai.provider = $2)`,
		userID, thunderdome.OrgSSOIdentityProvider(orgID), orgID,
	).Scan(&linked); err != nil {
		return false, fmt.Errorf("create org sso link pass identity query error: %w", err)
	}
	if linked {
		return false, nil
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.org_sso_link_pass (token_hash, user_id, organization_id, mfa_pending, expire_date)
			VALUES ($1, $2, $3, $4, NOW() + make_interval(secs => $5))`,
		db.HashString(token), userID, orgID, mfaPending, thunderdome.OrgSSOFlowTTL.Seconds(),
	); err != nil {
		return false, fmt.Errorf("create org sso link pass query error: %w", err)
	}
	if err := audit(ctx, tx, orgID, userID, thunderdome.OrgSSOEventLinkPassIssued, nil); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("create org sso link pass commit error: %w", err)
	}

	return true, nil
}

// GetLinkPass returns the unexpired link pass of token
func (d *Service) GetLinkPass(ctx context.Context, token string) (*thunderdome.OrgSSOLinkPass, error) {
	var p thunderdome.OrgSSOLinkPass
	err := d.DB.QueryRowContext(ctx,
		`SELECT user_id, organization_id, mfa_pending FROM thunderdome.org_sso_link_pass
			WHERE token_hash = $1 AND expire_date > NOW()`,
		db.HashString(token),
	).Scan(&p.UserID, &p.OrganizationID, &p.MFAPending)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrOrgSSOLinkPassInvalid
	} else if err != nil {
		return nil, fmt.Errorf("get org sso link pass query error: %w", err)
	}

	return &p, nil
}

// ClearLinkPassMFA records that the owner of the link pass of token gave their two-factor passcode
func (d *Service) ClearLinkPassMFA(ctx context.Context, token string) error {
	res, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.org_sso_link_pass SET mfa_pending = false WHERE token_hash = $1 AND expire_date > NOW()`,
		db.HashString(token),
	)
	if err != nil {
		return fmt.Errorf("clear org sso link pass mfa query error: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("clear org sso link pass mfa rows error: %w", err)
	} else if n == 0 {
		return thunderdome.ErrOrgSSOLinkPassInvalid
	}

	return nil
}

// ConsumeLinkPass returns the link pass of token and forgets it, so it starts one link. A pass still awaiting its
// owner's two-factor passcode isn't returned.
func (d *Service) ConsumeLinkPass(ctx context.Context, token string) (*thunderdome.OrgSSOLinkPass, error) {
	var p thunderdome.OrgSSOLinkPass
	err := d.DB.QueryRowContext(ctx,
		`DELETE FROM thunderdome.org_sso_link_pass WHERE token_hash = $1 AND NOT mfa_pending AND expire_date > NOW()
			RETURNING user_id, organization_id`,
		db.HashString(token),
	).Scan(&p.UserID, &p.OrganizationID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrOrgSSOLinkPassInvalid
	} else if err != nil {
		return nil, fmt.Errorf("consume org sso link pass query error: %w", err)
	}

	return &p, nil
}

// CountUnlinked returns how many registered accounts with an email in the organization's verified domains have no
// identity of its SSO yet, which requiring it would leave to link through a link pass
func (d *Service) CountUnlinked(ctx context.Context, orgID string) (int, error) {
	var count int
	if err := d.DB.QueryRowContext(ctx,
		`SELECT count(*) FROM thunderdome.users u
			WHERE u.type <> $2 AND NOT u.disabled
				AND lower(split_part(u.email, '@', 2)) IN (SELECT domain FROM thunderdome.org_sso_domain
					WHERE organization_id = $1 AND verified_date IS NOT NULL)
				AND NOT EXISTS (SELECT 1 FROM thunderdome.auth_identity ai
					WHERE ai.user_id = u.id AND ai.provider = 'org:' || $1::text)`,
		orgID, thunderdome.GuestUserType,
	).Scan(&count); err != nil {
		return 0, fmt.Errorf("count org sso unlinked query error: %w", err)
	}

	return count, nil
}
