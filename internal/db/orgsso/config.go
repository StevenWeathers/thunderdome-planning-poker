// Package orgsso is the database service for organizations signing their members in through their own identity
// provider
package orgsso

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

// secretVersion is how client secrets are sealed, kept with each so that it can change later
const secretVersion = 1

// keeps the key for client secrets apart from other uses of the same passphrase
const secretKeyInfo = "thunderdome org sso client secret v1"

// Service is the organization SSO database service
type Service struct {
	DB         *sql.DB
	Logger     *otelzap.Logger
	AESHashKey string
}

const configColumns = `organization_id, issuer_url, client_id, enabled, enforced, break_glass_user_id, version,
	tested_version IS NOT DISTINCT FROM version, tested_date, created_date, updated_date`

func scanConfig(row interface{ Scan(...any) error }) (*thunderdome.OrgSSOConfig, error) {
	var c thunderdome.OrgSSOConfig
	var breakGlass sql.NullString
	var testedAt sql.NullTime
	if err := row.Scan(&c.OrganizationID, &c.IssuerURL, &c.ClientID, &c.Enabled, &c.Enforced, &breakGlass,
		&c.Version, &c.Tested, &testedAt, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, err
	}
	c.ClientSecretSet = true
	if breakGlass.Valid {
		c.BreakGlassID = &breakGlass.String
	}
	if testedAt.Valid && c.Tested {
		c.TestedAt = &testedAt.Time
	}

	return &c, nil
}

// GetConfig returns the organization's SSO configuration, without its secret
func (d *Service) GetConfig(ctx context.Context, orgID string) (*thunderdome.OrgSSOConfig, error) {
	c, err := scanConfig(d.DB.QueryRowContext(ctx,
		`SELECT `+configColumns+` FROM thunderdome.org_sso_config WHERE organization_id = $1`, orgID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrOrgSSONotFound
	} else if err != nil {
		return nil, fmt.Errorf("get org sso config query error: %w", err)
	}

	return c, nil
}

// GetProviderConfig returns what signing in through the organization's identity provider needs, its secret opened
func (d *Service) GetProviderConfig(ctx context.Context, orgID string) (*thunderdome.OrgSSOProviderConfig, error) {
	var c thunderdome.OrgSSOProviderConfig
	var sealed string
	var version int
	err := d.DB.QueryRowContext(ctx,
		`SELECT organization_id, issuer_url, client_id, client_secret, secret_version, enabled, version
			FROM thunderdome.org_sso_config WHERE organization_id = $1`,
		orgID,
	).Scan(&c.OrganizationID, &c.IssuerURL, &c.ClientID, &sealed, &version, &c.Enabled, &c.Version)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrOrgSSONotFound
	} else if err != nil {
		return nil, fmt.Errorf("get org sso provider config query error: %w", err)
	}

	secret, err := openSecret(sealed, version, d.AESHashKey)
	if err != nil {
		return nil, fmt.Errorf("open org sso client secret: %w", err)
	}
	c.ClientSecret = secret

	return &c, nil
}

// SaveConfig creates the organization's SSO configuration, or changes it. An empty secret keeps the stored one. The
// issuer and client can only change while SSO is off, and a new issuer needs a new secret, so one meant for the
// previous identity provider is never sent to another. Identities of the previous issuer move to the new one when
// their owners next sign in and confirm their email. Any change needs a new test login before SSO can be turned on,
// except replacing the secret of the client that was tested.
func (d *Service) SaveConfig(ctx context.Context, orgID string, actorID string, issuerURL string, clientID string, clientSecret string) (*thunderdome.OrgSSOConfig, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("save org sso config begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var issuer, currentClientID string
	var enabled bool
	var version int
	var tested bool
	err = tx.QueryRowContext(ctx,
		`SELECT issuer_url, client_id, enabled, version, tested_version IS NOT DISTINCT FROM version
			FROM thunderdome.org_sso_config WHERE organization_id = $1 FOR UPDATE`,
		orgID,
	).Scan(&issuer, &currentClientID, &enabled, &version, &tested)
	exists := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("save org sso config lock query error: %w", err)
	}

	var sealed string
	if clientSecret != "" {
		if sealed, err = sealSecret(clientSecret, d.AESHashKey); err != nil {
			return nil, err
		}
	}

	event := thunderdome.OrgSSOEventConfigCreated
	if !exists {
		if sealed == "" {
			return nil, thunderdome.ErrOrgSSOSecretRequired
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.org_sso_config (organization_id, issuer_url, client_id, client_secret, secret_version)
				VALUES ($1, $2, $3, $4, $5)`,
			orgID, issuerURL, clientID, sealed, secretVersion,
		); err != nil {
			return nil, fmt.Errorf("create org sso config query error: %w", err)
		}
	} else {
		issuerChanged := issuerURL != issuer
		clientChanged := clientID != currentClientID
		if (issuerChanged || clientChanged) && enabled {
			return nil, thunderdome.ErrOrgSSODisableFirst
		}
		if issuerChanged && sealed == "" {
			return nil, thunderdome.ErrOrgSSOSecretRequired
		}
		if !clientChanged && sealed == "" {
			return d.getConfigTx(ctx, tx, orgID)
		}

		event = thunderdome.OrgSSOEventConfigUpdated
		// a new secret for the client that was tested keeps the test, so it can be replaced while SSO is on
		keepTest := !clientChanged && !issuerChanged && tested
		switch {
		case issuerChanged:
			event = thunderdome.OrgSSOEventIssuerChanged
		case !clientChanged:
			event = thunderdome.OrgSSOEventSecretRotated
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.org_sso_config SET client_id = $2, issuer_url = $6,
				client_secret = COALESCE(NULLIF($3, ''), client_secret),
				secret_version = CASE WHEN $3 = '' THEN secret_version ELSE $4 END,
				version = version + 1,
				tested_version = CASE WHEN $5 THEN version + 1 ELSE NULL END,
				tested_date = CASE WHEN $5 THEN tested_date ELSE NULL END,
				updated_date = NOW()
				WHERE organization_id = $1`,
			orgID, clientID, sealed, secretVersion, keepTest, issuerURL,
		); err != nil {
			return nil, fmt.Errorf("update org sso config query error: %w", err)
		}
	}

	if err := audit(ctx, tx, orgID, actorID, event, map[string]string{"issuer": issuerURL}); err != nil {
		return nil, err
	}

	c, err := d.getConfigTx(ctx, tx, orgID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("save org sso config commit error: %w", err)
	}

	return c, nil
}

func (d *Service) getConfigTx(ctx context.Context, tx *sql.Tx, orgID string) (*thunderdome.OrgSSOConfig, error) {
	c, err := scanConfig(tx.QueryRowContext(ctx,
		`SELECT `+configColumns+` FROM thunderdome.org_sso_config WHERE organization_id = $1`, orgID))
	if err != nil {
		return nil, fmt.Errorf("get org sso config query error: %w", err)
	}

	return c, nil
}

// DeleteConfig removes the organization's SSO. Its domains are released for others to claim, and the sessions and API
// keys that came through it are ended. It returns the users whose sessions were ended, so their connections can be
// closed. Identities are kept with their issuer, so the same identity provider set up again signs them in again.
func (d *Service) DeleteConfig(ctx context.Context, orgID string, actorID string) ([]string, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("delete org sso config begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.org_sso_config WHERE organization_id = $1`, orgID)
	if err != nil {
		return nil, fmt.Errorf("delete org sso config query error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, thunderdome.ErrOrgSSONotFound
	}
	for _, q := range []string{
		`DELETE FROM thunderdome.org_sso_domain WHERE organization_id = $1`,
		`DELETE FROM thunderdome.org_sso_flow WHERE organization_id = $1`,
		`DELETE FROM thunderdome.org_sso_pending WHERE organization_id = $1`,
		`DELETE FROM thunderdome.org_sso_link_pass WHERE organization_id = $1`,
	} {
		if _, err := tx.ExecContext(ctx, q, orgID); err != nil {
			return nil, fmt.Errorf("delete org sso config cleanup error: %w", err)
		}
	}

	revoked, err := revokeOrgAccess(ctx, tx, orgID, "")
	if err != nil {
		return nil, err
	}
	if err := audit(ctx, tx, orgID, actorID, thunderdome.OrgSSOEventConfigDeleted, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("delete org sso config commit error: %w", err)
	}

	return revoked, nil
}

// SetStatus turns the organization's SSO on or off, and whether it is required. Turning it on needs a test login
// with the current configuration. Requiring it needs a break-glass admin who keeps a password with two-factor
// authentication. Turning it off ends the sessions that came through it, and with revokeKeys the API keys made in
// them too, which are otherwise kept. It returns the users whose sessions were ended, so their connections can be
// closed: those that came through the SSO when it is turned off, and those it now requires that didn't come through it.
func (d *Service) SetStatus(ctx context.Context, orgID string, actorID string, enabled bool, enforced bool, breakGlassID string, revokeKeys bool) ([]string, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("set org sso status begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var wasEnabled, wasEnforced, tested bool
	err = tx.QueryRowContext(ctx,
		`SELECT enabled, enforced, tested_version IS NOT DISTINCT FROM version
			FROM thunderdome.org_sso_config WHERE organization_id = $1 FOR UPDATE`,
		orgID,
	).Scan(&wasEnabled, &wasEnforced, &tested)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrOrgSSONotFound
	} else if err != nil {
		return nil, fmt.Errorf("set org sso status lock query error: %w", err)
	}

	if enabled && !tested {
		return nil, thunderdome.ErrOrgSSONotTested
	}
	if enforced && !enabled {
		return nil, thunderdome.ErrOrgSSONotEnabled
	}
	if enforced || breakGlassID != "" {
		if breakGlassID == "" {
			return nil, thunderdome.ErrOrgSSOBreakGlassInvalid
		}
		var valid bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.active_organization_user ou
				JOIN thunderdome.auth_credential c ON c.user_id = ou.user_id
				JOIN thunderdome.users u ON u.id = ou.user_id
				WHERE ou.organization_id = $1 AND ou.user_id = $2 AND ou.role = 'ADMIN'
					AND c.mfa_enabled AND c.password IS NOT NULL AND NOT u.disabled)`,
			orgID, breakGlassID,
		).Scan(&valid); err != nil {
			return nil, fmt.Errorf("set org sso status break glass query error: %w", err)
		}
		if !valid {
			return nil, thunderdome.ErrOrgSSOBreakGlassInvalid
		}
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.org_sso_config SET enabled = $2, enforced = $3,
			break_glass_user_id = NULLIF($4, '')::uuid, updated_date = NOW()
			WHERE organization_id = $1`,
		orgID, enabled, enforced, breakGlassID,
	); err != nil {
		return nil, fmt.Errorf("set org sso status query error: %w", err)
	}

	events := make([]string, 0, 2)
	if enabled != wasEnabled {
		events = append(events, map[bool]string{true: thunderdome.OrgSSOEventEnabled, false: thunderdome.OrgSSOEventDisabled}[enabled])
	}
	if enforced != wasEnforced {
		events = append(events, map[bool]string{true: thunderdome.OrgSSOEventEnforced, false: thunderdome.OrgSSOEventUnenforced}[enforced])
	}
	for _, event := range events {
		if err := audit(ctx, tx, orgID, actorID, event, nil); err != nil {
			return nil, err
		}
	}

	revoked := make([]string, 0)
	if wasEnabled && !enabled {
		if revoked, err = revokeOrgSessions(ctx, tx, orgID, ""); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.org_sso_link_pass WHERE organization_id = $1`, orgID); err != nil {
			return nil, fmt.Errorf("set org sso status link pass query error: %w", err)
		}
		if revokeKeys {
			n, err := revokeOrgKeys(ctx, tx, orgID, "")
			if err != nil {
				return nil, err
			}
			if err := audit(ctx, tx, orgID, actorID, thunderdome.OrgSSOEventKeysRevoked,
				map[string]string{"count": strconv.FormatInt(n, 10)}); err != nil {
				return nil, err
			}
		}
	}
	if enforced {
		blocked, err := endBlockedSessions(ctx, tx)
		if err != nil {
			return nil, err
		}
		revoked = append(revoked, blocked...)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("set org sso status commit error: %w", err)
	}

	return revoked, nil
}

// RecordTest notes that an admin signed in through the identity provider with the configuration of version, which
// lets SSO be turned on. A configuration changed since the test started isn't the one that was tested.
func (d *Service) RecordTest(ctx context.Context, orgID string, actorID string, version int) error {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("record org sso test begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.org_sso_config SET tested_version = version, tested_date = NOW()
			WHERE organization_id = $1 AND version = $2`,
		orgID, version,
	)
	if err != nil {
		return fmt.Errorf("record org sso test query error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return thunderdome.ErrOrgSSOFlowInvalid
	}
	if err := audit(ctx, tx, orgID, actorID, thunderdome.OrgSSOEventTestSucceeded, nil); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("record org sso test commit error: %w", err)
	}

	return nil
}

// revokeOrgAccess ends the sessions and API keys that came through the organization's SSO, of one user or, when
// userID is empty, everyone. It returns the users whose sessions were ended.
func revokeOrgAccess(ctx context.Context, tx *sql.Tx, orgID string, userID string) ([]string, error) {
	if _, err := revokeOrgKeys(ctx, tx, orgID, userID); err != nil {
		return nil, err
	}
	// apps connected with OAuth in a session that came through the SSO
	for _, table := range []string{"mcp_oauth_request", "mcp_oauth_grant"} {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.`+table+
				` WHERE sso_organization_id = $1 AND ($2 = '' OR user_id = NULLIF($2, '')::uuid)`,
			orgID, userID,
		); err != nil {
			return nil, fmt.Errorf("revoke org sso oauth apps query error: %w", err)
		}
	}

	return revokeOrgSessions(ctx, tx, orgID, userID)
}

// revokeOrgKeys deletes the API keys made in sessions that came through the organization's SSO, of one user or, when
// userID is empty, everyone. It returns how many were deleted.
func revokeOrgKeys(ctx context.Context, tx *sql.Tx, orgID string, userID string) (int64, error) {
	res, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.api_key WHERE sso_organization_id = $1 AND ($2 = '' OR user_id = NULLIF($2, '')::uuid)`,
		orgID, userID,
	)
	if err != nil {
		return 0, fmt.Errorf("revoke org sso api keys query error: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("revoke org sso api keys rows error: %w", err)
	}

	return n, nil
}

// revokeOrgSessions ends the sessions that came through the organization's SSO, of one user or, when userID is empty,
// everyone. It returns the users whose sessions were ended.
func revokeOrgSessions(ctx context.Context, tx *sql.Tx, orgID string, userID string) ([]string, error) {
	rows, err := tx.QueryContext(ctx,
		`DELETE FROM thunderdome.user_session
			WHERE sso_organization_id = $1 AND ($2 = '' OR user_id = NULLIF($2, '')::uuid)
			RETURNING user_id`,
		orgID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("revoke org sso sessions query error: %w", err)
	}

	return collectUserIDs(rows)
}

// endBlockedSessions removes the sessions an organization's SSO requirement now refuses. They are refused on use
// anyway, this finds whose connections to close.
func endBlockedSessions(ctx context.Context, tx *sql.Tx) ([]string, error) {
	rows, err := tx.QueryContext(ctx,
		`DELETE FROM thunderdome.user_session us USING thunderdome.users u
			WHERE u.id = us.user_id AND `+db.SSOBlockedSQL(true, "u.id", "u.email", "us.sso_organization_id")+`
			RETURNING us.user_id`,
	)
	if err != nil {
		return nil, fmt.Errorf("end blocked sessions query error: %w", err)
	}

	return collectUserIDs(rows)
}

func collectUserIDs(rows *sql.Rows) ([]string, error) {
	defer rows.Close()
	seen := make(map[string]bool)
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan user id error: %w", err)
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("user id rows error: %w", err)
	}

	return ids, nil
}

// RevokeMemberAccess ends the sessions and API keys a removed member got through the organization's SSO. It reports
// whether any session was ended, so their connections can be closed.
func (d *Service) RevokeMemberAccess(ctx context.Context, orgID string, userID string, actorID string) (bool, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("revoke member sso access begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	revoked, err := revokeOrgAccess(ctx, tx, orgID, userID)
	if err != nil {
		return false, err
	}
	if len(revoked) > 0 {
		if err := audit(ctx, tx, orgID, actorID, thunderdome.OrgSSOEventSessionsRevoked,
			map[string]string{"userId": userID}); err != nil {
			return false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("revoke member sso access commit error: %w", err)
	}

	return len(revoked) > 0, nil
}

// Audit records something that happened to the organization's SSO. Detail must never hold tokens or secrets.
func (d *Service) Audit(ctx context.Context, orgID string, userID string, event string, detail map[string]string) error {
	return audit(ctx, d.DB, orgID, userID, event, detail)
}

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func audit(ctx context.Context, ex execer, orgID string, userID string, event string, detail map[string]string) error {
	if detail == nil {
		detail = map[string]string{}
	}
	raw, err := json.Marshal(detail)
	if err != nil {
		return fmt.Errorf("marshal org sso audit detail: %w", err)
	}
	if _, err := ex.ExecContext(ctx,
		`INSERT INTO thunderdome.org_sso_audit (organization_id, user_id, event, detail)
			VALUES ($1, NULLIF($2, '')::uuid, $3, $4)`,
		orgID, userID, event, raw,
	); err != nil {
		return fmt.Errorf("org sso audit query error: %w", err)
	}

	return nil
}

// ListAudit returns the organization's SSO events, newest first, and how many there are
func (d *Service) ListAudit(ctx context.Context, orgID string, limit int, offset int) ([]*thunderdome.OrgSSOAuditEvent, int, error) {
	var count int
	if err := d.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.org_sso_audit WHERE organization_id = $1`, orgID,
	).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count org sso audit query error: %w", err)
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT a.id, a.user_id, COALESCE(u.name, ''), a.event, a.detail, a.created_date
			FROM thunderdome.org_sso_audit a
			LEFT JOIN thunderdome.users u ON u.id = a.user_id
			WHERE a.organization_id = $1
			ORDER BY a.created_date DESC, a.id
			LIMIT $2 OFFSET $3`,
		orgID, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list org sso audit query error: %w", err)
	}
	defer rows.Close()

	events := make([]*thunderdome.OrgSSOAuditEvent, 0)
	for rows.Next() {
		var e thunderdome.OrgSSOAuditEvent
		var userID sql.NullString
		var detail []byte
		if err := rows.Scan(&e.ID, &userID, &e.UserName, &e.Event, &detail, &e.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan org sso audit error: %w", err)
		}
		if userID.Valid {
			e.UserID = &userID.String
		}
		e.Detail = make(map[string]string)
		if err := json.Unmarshal(detail, &e.Detail); err != nil {
			return nil, 0, fmt.Errorf("unmarshal org sso audit detail: %w", err)
		}
		events = append(events, &e)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("org sso audit rows error: %w", err)
	}

	return events, count, nil
}

func sealSecret(secret string, passphrase string) (string, error) {
	gcm, err := secretCipher(passphrase)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("org sso secret nonce: %w", err)
	}

	return base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(secret), nil)), nil
}

func openSecret(stored string, version int, passphrase string) (string, error) {
	if version != secretVersion {
		return "", fmt.Errorf("unknown org sso secret version %d", version)
	}
	data, err := base64.StdEncoding.DecodeString(stored)
	if err != nil {
		return "", fmt.Errorf("decode org sso secret: %w", err)
	}
	gcm, err := secretCipher(passphrase)
	if err != nil {
		return "", err
	}
	if len(data) < gcm.NonceSize() {
		return "", errors.New("org sso secret is too short")
	}
	plaintext, err := gcm.Open(nil, data[:gcm.NonceSize()], data[gcm.NonceSize():], nil)
	if err != nil {
		return "", fmt.Errorf("decrypt org sso secret: %w", err)
	}

	return string(plaintext), nil
}

func secretCipher(passphrase string) (cipher.AEAD, error) {
	key, err := hkdf.Key(sha256.New, []byte(passphrase), nil, secretKeyInfo, 32)
	if err != nil {
		return nil, fmt.Errorf("derive org sso secret key: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("org sso secret cipher: %w", err)
	}

	return cipher.NewGCM(block)
}
