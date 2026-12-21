// Package orgscim keeps organizations' SCIM provisioning, and makes the changes to their members it asks for
package orgscim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/orgsso"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/scim"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

// Service implements scim.Store
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
	Teams  *team.OrganizationService
	SSO    *orgsso.Service
	// SubscriptionsEnabled limits provisioning to subscribed organizations
	SubscriptionsEnabled bool
}

var _ scim.Store = (*Service)(nil)

// Lock makes changes to one organization take turns, on every instance
func (d *Service) Lock(ctx context.Context, orgID string) (func(), error) {
	conn, err := d.DB.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("scim lock connection error: %w", err)
	}
	key := "org_scim:" + orgID
	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock(hashtextextended($1, 0))`, key); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("scim lock query error: %w", err)
	}

	return func() {
		// the request may be gone, the lock has to be given up either way
		_, _ = conn.ExecContext(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock(hashtextextended($1, 0))`, key)
		_ = conn.Close()
	}, nil
}

// Config returns the organization's provisioning, nil while it is off
func (d *Service) Config(ctx context.Context, orgID string) (*thunderdome.OrgSCIMConfig, error) {
	c := thunderdome.OrgSCIMConfig{OrganizationID: orgID}
	err := d.DB.QueryRowContext(ctx,
		`SELECT token_created_date, last_used_date, applied_date, COALESCE(reporting_role_id::text, '')
			FROM thunderdome.org_scim_config WHERE organization_id = $1`, orgID,
	).Scan(&c.TokenCreated, &c.LastUsed, &c.Applied, &c.ReportingRoleID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("get scim config query error: %w", err)
	}

	return &c, nil
}

const recordColumns = `id, organization_id, user_name, external_id, email, display_name, given_name, family_name,
	title, department, manager_id, active, created_date, updated_date, COALESCE(user_id::text, ''),
	COALESCE(created_user_id::text, ''), invited_date, disabled, deprovisioned_date, held, deleted_date, remove_after,
	removed_date, COALESCE(synced_department_id::text, ''), issue, invited_email`

type scanner interface{ Scan(dest ...any) error }

func scanRecord(row scanner) (*thunderdome.OrgSCIMUser, error) {
	var r thunderdome.OrgSCIMUser
	err := row.Scan(&r.ID, &r.OrganizationID, &r.UserName, &r.ExternalID, &r.Email, &r.DisplayName, &r.GivenName,
		&r.FamilyName, &r.Title, &r.Department, &r.ManagerID, &r.Active, &r.Created, &r.Updated, &r.UserID,
		&r.CreatedUserID, &r.Invited, &r.Disabled, &r.Deprovisioned, &r.Held, &r.Deleted, &r.RemoveAfter, &r.Removed,
		&r.SyncedDepartmentID, &r.Issue, &r.InvitedEmail)

	return &r, err
}

func (d *Service) queryRecords(ctx context.Context, query string, args ...any) ([]*thunderdome.OrgSCIMUser, error) {
	rows, err := d.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("scim users query error: %w", err)
	}
	defer rows.Close()

	records := make([]*thunderdome.OrgSCIMUser, 0)
	for rows.Next() {
		r, err := scanRecord(rows)
		if err != nil {
			return nil, fmt.Errorf("scim users scan error: %w", err)
		}
		records = append(records, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("scim users rows error: %w", err)
	}

	return records, nil
}

// Records returns every user the identity provider sent
func (d *Service) Records(ctx context.Context, orgID string) ([]*thunderdome.OrgSCIMUser, error) {
	return d.queryRecords(ctx,
		`SELECT `+recordColumns+` FROM thunderdome.org_scim_user WHERE organization_id = $1
			ORDER BY created_date, id`, orgID)
}

// each runs fn for every row of the query
func (d *Service) each(ctx context.Context, fn func(scanner) error, query string, args ...any) error {
	rows, err := d.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("scim directory query error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		if err := fn(rows); err != nil {
			return fmt.Errorf("scim directory scan error: %w", err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("scim directory rows error: %w", err)
	}

	return nil
}

// Directory returns what of the organization the records are planned against
func (d *Service) Directory(ctx context.Context, orgID string, records []*thunderdome.OrgSCIMUser) (scim.Directory, error) {
	dir := scim.Directory{
		Members: map[string]*scim.Member{}, Accounts: map[string]string{}, Domains: map[string]bool{},
		Departments: map[string]string{}, DepartmentNames: map[string]string{}, LeadRoles: map[string]string{},
	}
	err := d.DB.QueryRowContext(ctx,
		`SELECT o.structure_enabled, COALESCE(s.break_glass_user_id::text, ''),
				COALESCE(c.reporting_role_id::text, '')
			FROM thunderdome.organization o
			LEFT JOIN thunderdome.org_sso_config s ON s.organization_id = o.id
			LEFT JOIN thunderdome.org_scim_config c ON c.organization_id = o.id
			WHERE o.id = $1`, orgID,
	).Scan(&dir.StructureEnabled, &dir.BreakGlassUserID, &dir.ReportingRole)
	if err != nil {
		return dir, fmt.Errorf("scim directory organization query error: %w", err)
	}

	// provisioning covers every member, the disabled ones too
	if err := d.each(ctx, func(row scanner) error {
		var m scim.Member
		if err := row.Scan(&m.UserID, &m.Name, &m.Email, &m.ExternalID, &m.Role, &m.Title, &m.Disabled); err != nil {
			return err
		}
		dir.Members[m.UserID] = &m
		return nil
	}, `SELECT u.id, u.name, lower(COALESCE(u.email, '')), COALESCE(ou.external_id, ''), ou.role,
			COALESCE(ou.title, ''), ou.disabled_date IS NOT NULL
		FROM thunderdome.organization_user ou JOIN thunderdome.users u ON u.id = ou.user_id
		WHERE ou.organization_id = $1`, orgID); err != nil {
		return dir, err
	}

	if err := d.each(ctx, func(row scanner) error {
		var id, name string
		if err := row.Scan(&id, &name); err != nil {
			return err
		}
		dir.Departments[strings.ToLower(strings.TrimSpace(name))] = id
		dir.DepartmentNames[id] = name
		return nil
	}, `SELECT id, name FROM thunderdome.organization_department WHERE organization_id = $1`, orgID); err != nil {
		return dir, err
	}

	if err := d.each(ctx, func(row scanner) error {
		var userID, departmentID string
		if err := row.Scan(&userID, &departmentID); err != nil {
			return err
		}
		if m := dir.Members[userID]; m != nil {
			m.DepartmentIDs = append(m.DepartmentIDs, departmentID)
		}
		return nil
	}, `SELECT du.user_id, du.department_id FROM thunderdome.department_user du
		JOIN thunderdome.organization_department od ON od.id = du.department_id
		WHERE od.organization_id = $1`, orgID); err != nil {
		return dir, err
	}

	if err := d.each(ctx, func(row scanner) error {
		var userID, leadID string
		if err := row.Scan(&userID, &leadID); err != nil {
			return err
		}
		if m := dir.Members[userID]; m != nil {
			m.LeadID = leadID
		}
		return nil
	}, `SELECT user_id, lead_id FROM thunderdome.organization_reporting_link
		WHERE organization_id = $1 AND ended_at IS NULL AND is_primary`, orgID); err != nil {
		return dir, err
	}

	// only organization wide roles, as a department's role can't take reports from outside it
	if err := d.each(ctx, func(row scanner) error {
		var userID, roleID string
		if err := row.Scan(&userID, &roleID); err != nil {
			return err
		}
		if _, ok := dir.LeadRoles[userID]; !ok {
			dir.LeadRoles[userID] = roleID
		}
		return nil
	}, `SELECT ur.user_id, ur.role_id FROM thunderdome.organization_user_role ur
		JOIN thunderdome.organization_role r ON r.id = ur.role_id
		WHERE ur.organization_id = $1 AND r.kind = 'reporting' AND r.department_id IS NULL
		ORDER BY ur.is_primary DESC, r.position, r.id`, orgID); err != nil {
		return dir, err
	}

	if err := d.each(ctx, func(row scanner) error {
		var domain string
		if err := row.Scan(&domain); err != nil {
			return err
		}
		dir.Domains[domain] = true
		return nil
	}, `SELECT domain FROM thunderdome.org_sso_domain
		WHERE organization_id = $1 AND verified_date IS NOT NULL AND failing_since IS NULL`, orgID); err != nil {
		return dir, err
	}

	emails := make([]string, 0, len(records))
	for _, r := range records {
		if r.Email != "" {
			emails = append(emails, strings.ToLower(r.Email))
		}
	}

	return dir, d.each(ctx, func(row scanner) error {
		var id, email string
		if err := row.Scan(&id, &email); err != nil {
			return err
		}
		dir.Accounts[email] = id
		return nil
	}, `SELECT id, lower(email) FROM thunderdome.users WHERE lower(email) = ANY($1::text[]) AND type <> 'GUEST'
		UNION SELECT user_id, lower(email) FROM thunderdome.auth_credential WHERE lower(email) = ANY($1::text[])
		UNION SELECT user_id, lower(email) FROM thunderdome.auth_identity WHERE lower(email) = ANY($1::text[])`,
		emails)
}

// Save keeps what was done with a record, leaving what the provider sent as it is
func (d *Service) Save(ctx context.Context, r *thunderdome.OrgSCIMUser) error {
	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.org_scim_user SET user_id = NULLIF($2::text, '')::uuid,
				created_user_id = NULLIF($3::text, '')::uuid, invited_date = $4, disabled = $5, deprovisioned_date = $6,
				held = $7, remove_after = $8, removed_date = $9, synced_department_id = NULLIF($10::text, '')::uuid,
				issue = $11, invited_email = $13
			WHERE id = $1 AND organization_id = $12`,
		r.ID, r.UserID, r.CreatedUserID, r.Invited, r.Disabled, r.Deprovisioned, r.Held, r.RemoveAfter, r.Removed,
		r.SyncedDepartmentID, r.Issue, r.OrganizationID, r.InvitedEmail,
	); err != nil {
		return fmt.Errorf("save scim user query error: %w", err)
	}

	return nil
}

// Log records an entry of the organization's SCIM audit log, without an actor when the provider made the change
func (d *Service) Log(ctx context.Context, orgID string, actorID string, event string, userID string, email string,
	detail string) error {
	if _, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.org_scim_audit (organization_id, actor_id, event, user_id, email, detail)
			VALUES ($1, NULLIF($2::text, '')::uuid, $3, NULLIF($4::text, '')::uuid, $5, $6)`,
		orgID, actorID, event, userID, email, detail,
	); err != nil {
		return fmt.Errorf("scim audit query error: %w", err)
	}

	return nil
}

// CreateAccount makes the account of a user in a verified domain, a member with the lowest role who signs in with
// the organization's SSO
func (d *Service) CreateAccount(ctx context.Context, orgID string, r *thunderdome.OrgSCIMUser) (string, error) {
	email := strings.ToLower(r.Email)
	name := r.DisplayName
	if name == "" {
		name, _, _ = strings.Cut(email, "@")
	}
	if runes := []rune(name); len(runes) > thunderdome.SCIMMaxName {
		name = string(runes[:thunderdome.SCIMMaxName])
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("scim create account begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// the lock every sign up of an address takes, so two can't both find it unused
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('account_email:' || $1, 0))`,
		email); err != nil {
		return "", fmt.Errorf("scim create account lock error: %w", err)
	}
	var taken bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.users WHERE lower(email) = $1)
			OR EXISTS (SELECT 1 FROM thunderdome.auth_credential WHERE lower(email) = $1)
			OR EXISTS (SELECT 1 FROM thunderdome.auth_identity WHERE lower(email) = $1)`, email,
	).Scan(&taken); err != nil {
		return "", fmt.Errorf("scim create account email query error: %w", err)
	}
	if taken {
		return "", thunderdome.ErrOrgSSOAccountExists
	}

	var userID string
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.users (name, email, type, verified) VALUES ($1, $2, $3, true) RETURNING id`,
		name, email, thunderdome.RegisteredUserType,
	).Scan(&userID); err != nil {
		return "", fmt.Errorf("scim create account query error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)`,
		orgID, userID, thunderdome.EntityViewerUserType,
	); err != nil {
		return "", fmt.Errorf("scim create account membership query error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("scim create account commit error: %w", err)
	}

	return userID, d.Link(ctx, orgID, userID, r.ExternalID)
}

// AddMember makes the account a member again, with the lowest role
func (d *Service) AddMember(ctx context.Context, orgID string, userID string) error {
	_, err := d.Teams.OrganizationUpsertUser(ctx, orgID, userID, thunderdome.EntityViewerUserType)

	return err
}

// Link records the external ID of a member who has none, unless another member has it
func (d *Service) Link(ctx context.Context, orgID string, userID string, externalID string) error {
	if externalID == "" {
		return nil
	}
	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.organization_user SET external_id = $3, updated_date = NOW()
			WHERE organization_id = $1 AND user_id = $2 AND external_id IS NULL AND NOT EXISTS (
				SELECT 1 FROM thunderdome.organization_user
				WHERE organization_id = $1 AND lower(external_id) = lower($3))`,
		orgID, userID, externalID,
	); err != nil {
		return fmt.Errorf("scim link external id query error: %w", err)
	}

	return nil
}

// Invite makes an ordinary invitation to the organization, which its receiver has to accept
func (d *Service) Invite(ctx context.Context, orgID string, email string) (string, error) {
	return d.Teams.OrganizationInviteUser(ctx, orgID, email, thunderdome.EntityViewerUserType)
}

// RevokeInvite deletes the organization's invitations to the email
func (d *Service) RevokeInvite(ctx context.Context, orgID string, email string) error {
	if _, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.organization_user_invite WHERE organization_id = $1 AND LOWER(email) = LOWER($2)`,
		orgID, email,
	); err != nil {
		return fmt.Errorf("scim revoke invite query error: %w", err)
	}

	return nil
}

// endSSOAccountAccess ends every session, API key and connected app of an account the organization's SSO or SCIM
// made, which has no use apart from it. Other accounts are the person's own and keep theirs.
func (d *Service) endSSOAccountAccess(ctx context.Context, orgID string, userID string) error {
	var made bool
	if err := d.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.org_scim_user
				WHERE organization_id = $1 AND created_user_id = $2)
			OR EXISTS (SELECT 1 FROM thunderdome.org_sso_audit
				WHERE organization_id = $1 AND user_id = $2 AND event = $3)`,
		orgID, userID, thunderdome.OrgSSOEventUserProvisioned,
	).Scan(&made); err != nil {
		return fmt.Errorf("scim sso account query error: %w", err)
	}
	if !made {
		return nil
	}
	for _, table := range []string{"user_session", "api_key", "mcp_oauth_request", "mcp_oauth_grant"} {
		if _, err := d.DB.ExecContext(ctx, `DELETE FROM thunderdome.`+table+` WHERE user_id = $1`, userID); err != nil {
			return fmt.Errorf("scim end %s query error: %w", table, err)
		}
	}

	return nil
}

// SetDisabled disables or enables a member, ending the access of an account SSO made
func (d *Service) SetDisabled(ctx context.Context, orgID string, userID string, disabled bool) ([]string, error) {
	if err := d.Teams.OrganizationSetUserDisabled(ctx, "", orgID, userID, disabled); err != nil {
		return nil, err
	}
	if !disabled {
		return nil, nil
	}

	return []string{userID}, d.endSSOAccountAccess(ctx, orgID, userID)
}

// Remove takes a member out of the organization, the account stays
func (d *Service) Remove(ctx context.Context, orgID string, userID string) ([]string, error) {
	if err := d.Teams.OrganizationRemoveUser(ctx, orgID, userID); err != nil {
		return nil, err
	}
	if _, err := d.SSO.RevokeMemberAccess(ctx, orgID, userID, ""); err != nil {
		return []string{userID}, err
	}

	return []string{userID}, d.endSSOAccountAccess(ctx, orgID, userID)
}

// SetTitle sets the member's organization title
func (d *Service) SetTitle(ctx context.Context, orgID string, userID string, title string) error {
	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.organization_user SET title = $3, updated_date = NOW()
			WHERE organization_id = $1 AND user_id = $2`,
		orgID, userID, title,
	); err != nil {
		return fmt.Errorf("scim set title query error: %w", err)
	}

	return nil
}

// SetDepartment adds a member to a department, and takes them out of the one they are moved from, if any
func (d *Service) SetDepartment(ctx context.Context, orgID string, userID string, from string, to string) error {
	var role string
	var already bool
	if err := d.DB.QueryRowContext(ctx,
		`SELECT ou.role, EXISTS (SELECT 1 FROM thunderdome.department_user WHERE department_id = $3 AND user_id = $2)
			FROM thunderdome.organization_user ou WHERE ou.organization_id = $1 AND ou.user_id = $2`,
		orgID, userID, to,
	).Scan(&role, &already); err != nil {
		return fmt.Errorf("scim department member query error: %w", err)
	}
	if !already {
		if role != thunderdome.EntityViewerUserType {
			role = thunderdome.EntityMemberUserType
		}
		if _, err := d.Teams.DepartmentAddUser(ctx, to, userID, role); err != nil {
			return err
		}
	}
	if from == "" {
		return nil
	}

	return d.Teams.DepartmentRemoveUser(ctx, from, userID)
}

// SetLead makes leadID the member's primary lead under the role. The line to the lead it replaces ends, and stays in
// the history. Support lines are left as they are.
func (d *Service) SetLead(ctx context.Context, orgID string, userID string, leadID string, roleID string,
	giveRole bool) error {
	if giveRole {
		if err := d.giveRole(ctx, orgID, leadID, roleID); err != nil {
			return err
		}
	}

	var replaced, existing string
	if err := d.DB.QueryRowContext(ctx,
		`SELECT
			COALESCE((SELECT id::text FROM thunderdome.organization_reporting_link
				WHERE organization_id = $1 AND user_id = $2 AND ended_at IS NULL AND is_primary AND lead_id <> $3), ''),
			COALESCE((SELECT id::text FROM thunderdome.organization_reporting_link
				WHERE organization_id = $1 AND user_id = $2 AND ended_at IS NULL AND lead_id = $3
					AND role_kind = 'reporting' ORDER BY started_at LIMIT 1), '')`,
		orgID, userID, leadID,
	).Scan(&replaced, &existing); err != nil {
		return fmt.Errorf("scim lead query error: %w", err)
	}

	if existing != "" {
		if err := d.Teams.OrganizationReportingSetPrimary(ctx, "", orgID, existing); err != nil {
			return err
		}
	} else if err := d.Teams.OrganizationReportingAdd(ctx, "", orgID, []string{userID}, leadID, roleID, true); err != nil {
		return err
	}
	if replaced == "" {
		return nil
	}

	return d.Teams.OrganizationReportingEnd(ctx, "", orgID, replaced)
}

// giveRole adds a role to those the member holds
func (d *Service) giveRole(ctx context.Context, orgID string, userID string, roleID string) error {
	roleIDs := []string{roleID}
	primary := roleID
	if err := d.each(ctx, func(row scanner) error {
		var id string
		var isPrimary bool
		if err := row.Scan(&id, &isPrimary); err != nil {
			return err
		}
		if id != roleID {
			roleIDs = append(roleIDs, id)
		}
		if isPrimary {
			primary = id
		}
		return nil
	}, `SELECT role_id, is_primary FROM thunderdome.organization_user_role
		WHERE organization_id = $1 AND user_id = $2`, orgID, userID); err != nil {
		return err
	}

	return d.Teams.OrganizationUserRoleSet(ctx, "", orgID, userID, roleIDs, primary, false)
}
