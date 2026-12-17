package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/jackc/pgx/v5/pgconn"
)

// seedOrganizationRoles gives a new organization the default roles
func seedOrganizationRoles(ctx context.Context, tx *sql.Tx, orgID string) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.organization_role
			(organization_id, name, role_group, kind, position, can_request_feedback, can_write_reviews, review_access)
		SELECT $1, name, role_group, kind, position, can_request_feedback, can_write_reviews, review_access
		FROM thunderdome.organization_role_default;`,
		orgID,
	)
	if err != nil {
		return fmt.Errorf("organization role seed query error: %v", err)
	}

	return nil
}

// OrganizationRoleList gets the roles of an organization in the order its admins gave them
func (d *OrganizationService) OrganizationRoleList(ctx context.Context, organizationID string) ([]*thunderdome.OrganizationRole, error) {
	roles := make([]*thunderdome.OrganizationRole, 0)

	rows, err := d.DB.QueryContext(ctx,
		`SELECT r.id, r.organization_id, r.name, r.role_group, r.kind, r.position,
			r.can_request_feedback, r.can_write_reviews, r.review_access, r.created_at, r.updated_at,
			(SELECT count(*) FROM thunderdome.organization_user_role ur WHERE ur.role_id = r.id)
		FROM thunderdome.organization_role r
		WHERE r.organization_id = $1
		ORDER BY r.position, lower(r.name);`,
		organizationID,
	)
	if err != nil {
		return nil, fmt.Errorf("organization role list query error: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		r := &thunderdome.OrganizationRole{}
		if err := rows.Scan(&r.ID, &r.OrganizationID, &r.Name, &r.Group, &r.Kind, &r.Position,
			&r.CanRequestFeedback, &r.CanWriteReviews, &r.ReviewAccess, &r.CreatedAt, &r.UpdatedAt,
			&r.MemberCount); err != nil {
			return nil, fmt.Errorf("organization role list scan error: %v", err)
		}
		roles = append(roles, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("organization role list rows error: %v", err)
	}

	return roles, nil
}

// OrganizationRoleCreate adds a role to the end of an organization's list
func (d *OrganizationService) OrganizationRoleCreate(ctx context.Context, role *thunderdome.OrganizationRole) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		// locks the organization so that roles added at once can't pass the limit or share a position
		if err := lockOrganization(ctx, tx, role.OrganizationID, "FOR UPDATE"); err != nil {
			return err
		}

		var count, last int
		if err := tx.QueryRowContext(ctx,
			`SELECT count(*), COALESCE(max(position), 0) FROM thunderdome.organization_role WHERE organization_id = $1;`,
			role.OrganizationID,
		).Scan(&count, &last); err != nil {
			return fmt.Errorf("organization role count query error: %v", err)
		}
		if count >= thunderdome.OrganizationRoleMaxPerOrganization {
			return thunderdome.ErrOrganizationRoleLimit
		}

		role.Position = last + 1
		err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.organization_role
				(organization_id, name, role_group, kind, position, can_request_feedback, can_write_reviews, review_access)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id, created_at, updated_at;`,
			role.OrganizationID, role.Name, role.Group, role.Kind, role.Position,
			role.CanRequestFeedback, role.CanWriteReviews, role.ReviewAccess,
		).Scan(&role.ID, &role.CreatedAt, &role.UpdatedAt)
		if err != nil {
			return organizationRoleWriteError("organization role create", err)
		}

		return nil
	})
}

// OrganizationRoleUpdate changes a role, keeping its place in the list
func (d *OrganizationService) OrganizationRoleUpdate(ctx context.Context, role *thunderdome.OrganizationRole) error {
	err := d.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.organization_role
		SET name = $3, role_group = $4, kind = $5, can_request_feedback = $6, can_write_reviews = $7,
			review_access = $8, updated_at = CURRENT_TIMESTAMP
		WHERE organization_id = $1 AND id = $2
		RETURNING position, created_at, updated_at;`,
		role.OrganizationID, role.ID, role.Name, role.Group, role.Kind,
		role.CanRequestFeedback, role.CanWriteReviews, role.ReviewAccess,
	).Scan(&role.Position, &role.CreatedAt, &role.UpdatedAt)
	if err != nil {
		return organizationRoleWriteError("organization role update", err)
	}

	return nil
}

// OrganizationRoleDelete removes a role from an organization. Its members are given replacementRoleID, or lose the
// role when that is empty. Whoever had it as their primary role keeps a primary one.
func (d *OrganizationService) OrganizationRoleDelete(ctx context.Context, organizationID string, roleID string, replacementRoleID string) error {
	if replacementRoleID == roleID {
		return thunderdome.ErrOrganizationRoleInvalid
	}

	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}

		if replacementRoleID != "" {
			var found string
			if err := tx.QueryRowContext(ctx,
				`SELECT id FROM thunderdome.organization_role WHERE organization_id = $1 AND id = $2;`,
				organizationID, replacementRoleID,
			).Scan(&found); err != nil {
				return organizationRoleWriteError("organization role replacement", err)
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.organization_user_role (organization_id, user_id, role_id)
				SELECT organization_id, user_id, $3::uuid FROM thunderdome.organization_user_role
				WHERE organization_id = $1 AND role_id = $2
				ON CONFLICT DO NOTHING;`,
				organizationID, roleID, replacementRoleID,
			); err != nil {
				return fmt.Errorf("organization role replace query error: %v", err)
			}
		}

		// those left without a primary role get the replacement, or else the first of their other roles
		if _, err := tx.ExecContext(ctx,
			`WITH removed AS (
				DELETE FROM thunderdome.organization_user_role
				WHERE organization_id = $1 AND role_id = $2
				RETURNING user_id, is_primary
			), next AS (
				SELECT DISTINCT ON (ur.user_id) ur.user_id, ur.role_id
				FROM removed
				JOIN thunderdome.organization_user_role ur
					ON ur.organization_id = $1 AND ur.user_id = removed.user_id AND ur.role_id <> $2
				JOIN thunderdome.organization_role r ON r.id = ur.role_id
				WHERE removed.is_primary
				ORDER BY ur.user_id, (ur.role_id = NULLIF($3::text, '')::uuid) IS TRUE DESC, r.position
			)
			UPDATE thunderdome.organization_user_role ur
			SET is_primary = TRUE
			FROM next
			WHERE ur.organization_id = $1 AND ur.user_id = next.user_id AND ur.role_id = next.role_id;`,
			organizationID, roleID, replacementRoleID,
		); err != nil {
			return fmt.Errorf("organization role unassign query error: %v", err)
		}

		var id string
		if err := tx.QueryRowContext(ctx,
			`DELETE FROM thunderdome.organization_role WHERE organization_id = $1 AND id = $2 RETURNING id;`,
			organizationID, roleID,
		).Scan(&id); err != nil {
			return organizationRoleWriteError("organization role delete", err)
		}

		return nil
	})
}

// OrganizationRoleReorder puts the organization's roles in the order given, IDs of other organizations are ignored
func (d *OrganizationService) OrganizationRoleReorder(ctx context.Context, organizationID string, roleIDs []string) error {
	_, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.organization_role r
		SET position = o.position, updated_at = CURRENT_TIMESTAMP
		FROM unnest($2::text[]::uuid[]) WITH ORDINALITY AS o(id, position)
		WHERE r.organization_id = $1 AND r.id = o.id;`,
		organizationID, roleIDs,
	)
	if err != nil {
		return fmt.Errorf("organization role reorder query error: %v", err)
	}

	return nil
}

func organizationRoleWriteError(action string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrOrganizationRoleNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrDuplicateOrganizationRole
	}

	return fmt.Errorf("%s query error: %v", action, err)
}
