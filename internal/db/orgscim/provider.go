package orgscim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/jackc/pgx/v5/pgconn"
)

// Ready is whether the organization has what provisioning needs: its SSO on, and a verified domain
func (d *Service) Ready(ctx context.Context, orgID string) (bool, error) {
	var ready bool
	if err := d.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.org_sso_config c WHERE c.organization_id = $1 AND c.enabled
			AND EXISTS (SELECT 1 FROM thunderdome.org_sso_domain dm WHERE dm.organization_id = c.organization_id
				AND dm.verified_date IS NOT NULL AND dm.failing_since IS NULL))`, orgID,
	).Scan(&ready); err != nil {
		return false, fmt.Errorf("scim ready query error: %w", err)
	}

	return ready, nil
}

// Active is whether the provider's changes are applied: the organization has what provisioning needs, and, where
// subscriptions are on, is subscribed
func (d *Service) Active(ctx context.Context, orgID string) (bool, error) {
	ready, err := d.Ready(ctx, orgID)
	if err != nil || !ready || !d.SubscriptionsEnabled {
		return ready, err
	}

	return d.Teams.OrganizationIsSubscribed(ctx, orgID)
}

// CreateToken turns provisioning on with a new token, or replaces the token it has. The token is returned once, only
// its hash is kept.
func (d *Service) CreateToken(ctx context.Context, orgID string, actorID string) (string, error) {
	ready, err := d.Ready(ctx, orgID)
	if err != nil {
		return "", err
	}
	if !ready {
		return "", thunderdome.ErrSCIMRequiresSSO
	}

	secret, err := db.RandomBase64String(32)
	if err != nil {
		return "", err
	}
	token := thunderdome.SCIMTokenPrefix + secret

	var rotated bool
	if err := d.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.org_scim_config (organization_id, token_hash) VALUES ($1, $2)
			ON CONFLICT (organization_id) DO UPDATE SET token_hash = EXCLUDED.token_hash, token_created_date = NOW(),
				last_used_date = NULL
			RETURNING xmax <> 0`,
		orgID, db.HashString(token),
	).Scan(&rotated); err != nil {
		return "", fmt.Errorf("create scim token query error: %w", err)
	}

	event := thunderdome.SCIMEventTokenCreated
	if rotated {
		event = thunderdome.SCIMEventTokenRotated
	}

	return token, d.Log(ctx, orgID, actorID, event, "", "", "")
}

// Authenticate returns the organization of the identity provider's token, ErrSCIMNotOn when it is nobody's
func (d *Service) Authenticate(ctx context.Context, token string) (string, error) {
	var orgID string
	err := d.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.org_scim_config SET last_used_date = NOW() WHERE token_hash = $1
			RETURNING organization_id`, db.HashString(token),
	).Scan(&orgID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrSCIMNotOn
	} else if err != nil {
		return "", fmt.Errorf("authenticate scim token query error: %w", err)
	}

	return orgID, nil
}

// TurnOff ends provisioning, its token no longer works. What the provider sent is kept.
func (d *Service) TurnOff(ctx context.Context, orgID string, actorID string) error {
	res, err := d.DB.ExecContext(ctx, `DELETE FROM thunderdome.org_scim_config WHERE organization_id = $1`, orgID)
	if err != nil {
		return fmt.Errorf("turn off scim query error: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("turn off scim rows error: %w", err)
	} else if n == 0 {
		return thunderdome.ErrSCIMNotOn
	}
	// what was waiting to be removed stays as it is, until provisioning is turned on and applied again
	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.org_scim_user SET held = false WHERE organization_id = $1`, orgID); err != nil {
		return fmt.Errorf("turn off scim held query error: %w", err)
	}

	return d.Log(ctx, orgID, actorID, thunderdome.SCIMEventTurnedOff, "", "", "")
}

// MarkApplied records that an admin approved the first sync
func (d *Service) MarkApplied(ctx context.Context, orgID string) error {
	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.org_scim_config SET applied_date = COALESCE(applied_date, NOW())
			WHERE organization_id = $1`, orgID,
	); err != nil {
		return fmt.Errorf("mark scim applied query error: %w", err)
	}

	return nil
}

// SetReportingRole picks the role given to a manager who holds no reporting role, none when roleID is empty. It has
// to be an organization wide reporting role.
func (d *Service) SetReportingRole(ctx context.Context, orgID string, actorID string, roleID string) error {
	res, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.org_scim_config SET reporting_role_id = NULLIF($2::text, '')::uuid
			WHERE organization_id = $1 AND ($2 = '' OR EXISTS (SELECT 1 FROM thunderdome.organization_role
				WHERE id = NULLIF($2, '')::uuid AND organization_id = $1 AND kind = 'reporting'
					AND department_id IS NULL))`,
		orgID, roleID,
	)
	if err != nil {
		return fmt.Errorf("set scim reporting role query error: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("set scim reporting role rows error: %w", err)
	} else if n == 0 {
		return thunderdome.ErrSCIMRoleInvalid
	}

	return d.Log(ctx, orgID, actorID, thunderdome.SCIMEventRoleSet, "", "", "")
}

// UserList returns a page of the organization's users the provider has not deleted, those matching the attribute when
// one is given, and how many there are
func (d *Service) UserList(ctx context.Context, orgID string, attribute string, value string, offset int,
	limit int) ([]*thunderdome.OrgSCIMUser, int, error) {
	condition := `organization_id = $1 AND deleted_date IS NULL AND $2::text IS NOT NULL`
	switch attribute {
	case "userName":
		condition += ` AND lower(user_name) = lower($2)`
	case "externalId":
		condition += ` AND external_id = $2`
	case "id":
		condition += ` AND id::text = $2`
	case "email":
		condition += ` AND email = lower($2)`
	}

	var total int
	if err := d.DB.QueryRowContext(ctx,
		`SELECT count(*) FROM thunderdome.org_scim_user WHERE `+condition, orgID, value,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count scim users query error: %w", err)
	}
	records, err := d.queryRecords(ctx,
		`SELECT `+recordColumns+` FROM thunderdome.org_scim_user WHERE `+condition+`
			ORDER BY created_date, id OFFSET $3 LIMIT $4`, orgID, value, offset, limit)

	return records, total, err
}

// UserGet returns a user the provider has not deleted
func (d *Service) UserGet(ctx context.Context, orgID string, id string) (*thunderdome.OrgSCIMUser, error) {
	r, err := scanRecord(d.DB.QueryRowContext(ctx,
		`SELECT `+recordColumns+` FROM thunderdome.org_scim_user
			WHERE organization_id = $1 AND id::text = $2 AND deleted_date IS NULL`, orgID, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSCIMUserNotFound
	} else if err != nil {
		return nil, fmt.Errorf("get scim user query error: %w", err)
	}

	return r, nil
}

func userWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return thunderdome.ErrSCIMUserExists
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		return thunderdome.ErrSCIMUserExists
	}

	return fmt.Errorf("%s query error: %w", action, err)
}

// UserCreate keeps a user the provider sent. One it had deleted, with the same user name, is brought back, which stops
// their removal; one already removed starts over.
func (d *Service) UserCreate(ctx context.Context, orgID string, r *thunderdome.OrgSCIMUser) (*thunderdome.OrgSCIMUser, error) {
	created, err := scanRecord(d.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.org_scim_user AS s (organization_id, user_name, external_id, email, display_name,
				given_name, family_name, title, department, manager_id, active)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			ON CONFLICT (organization_id, lower(user_name)) DO UPDATE SET user_name = EXCLUDED.user_name,
				external_id = EXCLUDED.external_id, email = EXCLUDED.email, display_name = EXCLUDED.display_name,
				given_name = EXCLUDED.given_name, family_name = EXCLUDED.family_name, title = EXCLUDED.title,
				department = EXCLUDED.department, manager_id = EXCLUDED.manager_id, active = EXCLUDED.active,
				updated_date = NOW(), deleted_date = NULL, remove_after = NULL, held = false,
				user_id = CASE WHEN s.removed_date IS NULL THEN s.user_id END,
				invited_date = CASE WHEN s.removed_date IS NULL THEN s.invited_date END,
				invited_email = CASE WHEN s.removed_date IS NULL THEN s.invited_email ELSE '' END,
				disabled = s.disabled AND s.removed_date IS NULL, removed_date = NULL, issue = ''
			WHERE s.deleted_date IS NOT NULL
			RETURNING `+recordColumns,
		orgID, r.UserName, r.ExternalID, r.Email, r.DisplayName, r.GivenName, r.FamilyName, r.Title, r.Department,
		r.ManagerID, r.Active))
	if err != nil {
		return nil, userWriteError("create scim user", err)
	}

	return created, nil
}

// UserUpdate replaces what the provider says of a user
func (d *Service) UserUpdate(ctx context.Context, orgID string, r *thunderdome.OrgSCIMUser) (*thunderdome.OrgSCIMUser, error) {
	updated, err := scanRecord(d.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.org_scim_user SET user_name = $3, external_id = $4, email = $5, display_name = $6,
				given_name = $7, family_name = $8, title = $9, department = $10, manager_id = $11, active = $12,
				updated_date = NOW()
			WHERE organization_id = $1 AND id::text = $2 AND deleted_date IS NULL
			RETURNING `+recordColumns,
		orgID, r.ID, r.UserName, r.ExternalID, r.Email, r.DisplayName, r.GivenName, r.FamilyName, r.Title,
		r.Department, r.ManagerID, r.Active))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSCIMUserNotFound
	} else if err != nil {
		return nil, userWriteError("update scim user", err)
	}

	return updated, nil
}

// UserDelete marks a user the provider deleted
func (d *Service) UserDelete(ctx context.Context, orgID string, id string) error {
	res, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.org_scim_user SET deleted_date = NOW(), active = false, updated_date = NOW()
			WHERE organization_id = $1 AND id::text = $2 AND deleted_date IS NULL`, orgID, id)
	if err != nil {
		return fmt.Errorf("delete scim user query error: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("delete scim user rows error: %w", err)
	} else if n == 0 {
		return thunderdome.ErrSCIMUserNotFound
	}

	return nil
}

// Waiting returns the users held for approval, and those a change couldn't be made for
func (d *Service) Waiting(ctx context.Context, orgID string) ([]*thunderdome.OrgSCIMUser, error) {
	return d.queryRecords(ctx,
		`SELECT `+recordColumns+` FROM thunderdome.org_scim_user
			WHERE organization_id = $1 AND (held OR issue <> '') ORDER BY held DESC, lower(user_name) LIMIT 500`, orgID)
}

// SyncedFields returns what of each member the identity provider keeps, or of one member when userID is given.
// Nothing is kept until the first sync is applied.
func (d *Service) SyncedFields(ctx context.Context, orgID string, userID string) ([]*thunderdome.SCIMSyncedFields, error) {
	fields := make([]*thunderdome.SCIMSyncedFields, 0)
	// nothing is kept while the provider's changes aren't taken, so admins keep them
	if active, err := d.Active(ctx, orgID); err != nil || !active {
		return fields, err
	}
	err := d.each(ctx, func(row scanner) error {
		var f thunderdome.SCIMSyncedFields
		if err := row.Scan(&f.UserID, &f.Title, &f.DepartmentID, &f.LeadID); err != nil {
			return err
		}
		if f.Title != "" || f.DepartmentID != "" || f.LeadID != "" {
			fields = append(fields, &f)
		}
		return nil
	}, `SELECT s.user_id, s.title,
			COALESCE((SELECT od.id::text FROM thunderdome.organization_department od
				WHERE od.id = s.synced_department_id AND lower(trim(od.name)) = lower(trim(s.department))), ''),
			COALESCE(l.lead_id::text, '')
		FROM thunderdome.org_scim_user s
		JOIN thunderdome.org_scim_config c ON c.organization_id = s.organization_id AND c.applied_date IS NOT NULL
		LEFT JOIN thunderdome.org_scim_user m ON m.organization_id = s.organization_id AND m.id::text = s.manager_id
		LEFT JOIN thunderdome.organization_reporting_link l ON l.organization_id = s.organization_id
			AND l.user_id = s.user_id AND l.lead_id = m.user_id AND l.ended_at IS NULL AND l.is_primary
		WHERE s.organization_id = $1 AND s.user_id IS NOT NULL AND s.deleted_date IS NULL AND s.removed_date IS NULL
			AND ($2 = '' OR s.user_id = NULLIF($2, '')::uuid)`, orgID, userID)

	return fields, err
}

// AuditList returns the newest entries of the organization's SCIM audit log
func (d *Service) AuditList(ctx context.Context, orgID string, limit int, offset int) ([]*thunderdome.OrgSCIMAuditEvent, error) {
	events := make([]*thunderdome.OrgSCIMAuditEvent, 0)
	err := d.each(ctx, func(row scanner) error {
		var e thunderdome.OrgSCIMAuditEvent
		if err := row.Scan(&e.ID, &e.Actor, &e.Event, &e.UserID, &e.Email, &e.Detail, &e.Created); err != nil {
			return err
		}
		events = append(events, &e)
		return nil
	}, `SELECT a.id, COALESCE(u.name, ''), a.event, COALESCE(a.user_id::text, ''), a.email, a.detail, a.created_date
		FROM thunderdome.org_scim_audit a LEFT JOIN thunderdome.users u ON u.id = a.actor_id
		WHERE a.organization_id = $1 ORDER BY a.created_date DESC, a.id LIMIT $2 OFFSET $3`, orgID, limit, offset)

	return events, err
}

// Organizations lists those whose provisioning is applied and has what it needs, and, where subscriptions are on, are
// subscribed
func (d *Service) Organizations(ctx context.Context) ([]string, error) {
	ids := make([]string, 0)
	if err := d.each(ctx, func(row scanner) error {
		var id string
		if err := row.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
		return nil
	}, `SELECT c.organization_id FROM thunderdome.org_scim_config c
		JOIN thunderdome.org_sso_config s ON s.organization_id = c.organization_id AND s.enabled
		WHERE c.applied_date IS NOT NULL AND EXISTS (SELECT 1 FROM thunderdome.org_sso_domain dm
			WHERE dm.organization_id = c.organization_id AND dm.verified_date IS NOT NULL AND dm.failing_since IS NULL)`); err != nil {
		return nil, err
	}
	if !d.SubscriptionsEnabled {
		return ids, nil
	}

	subscribed := make([]string, 0, len(ids))
	for _, id := range ids {
		ok, err := d.Teams.OrganizationIsSubscribed(ctx, id)
		if err != nil {
			return nil, err
		}
		if ok {
			subscribed = append(subscribed, id)
		}
	}

	return subscribed, nil
}
