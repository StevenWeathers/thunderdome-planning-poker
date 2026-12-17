package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// OrganizationUserRoleList gets the roles held by the members of an organization, each member's primary role first
// A department, when given, narrows them to the roles of its members.
func (d *OrganizationService) OrganizationUserRoleList(ctx context.Context, organizationID string, scope ...string) ([]*thunderdome.OrganizationUserRole, error) {
	departmentID := ""
	if len(scope) > 0 {
		departmentID = scope[0]
	}
	roles := make([]*thunderdome.OrganizationUserRole, 0)

	rows, err := d.DB.QueryContext(ctx,
		`SELECT ur.user_id, ur.role_id, r.name, ur.is_primary, COALESCE(r.department_id::text, '')
		FROM thunderdome.organization_user_role ur
		JOIN thunderdome.organization_role r ON r.id = ur.role_id
		WHERE ur.organization_id = $1 AND ($2::text = '' OR ur.user_id IN
			(SELECT user_id FROM thunderdome.department_user WHERE department_id = NULLIF($2, '')::uuid))
		ORDER BY ur.user_id, ur.is_primary DESC, r.position, lower(r.name);`,
		organizationID, departmentID,
	)
	if err != nil {
		return nil, fmt.Errorf("organization user role list query error: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		role := &thunderdome.OrganizationUserRole{}
		if err := rows.Scan(&role.UserID, &role.RoleID, &role.Name, &role.IsPrimary, &role.DepartmentID); err != nil {
			return nil, fmt.Errorf("organization user role list scan error: %v", err)
		}
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("organization user role list rows error: %v", err)
	}

	return roles, nil
}

// OrganizationUserRoleSet replaces the roles a member holds, primaryRoleID being one of roleIDs.
// fillTitle gives a member without a title the name of their primary role, a title never changes their roles.
func (d *OrganizationService) OrganizationUserRoleSet(ctx context.Context, actorID string, organizationID string, userID string, roleIDs []string, primaryRoleID string, fillTitle bool) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		// keeps roles and links from changing while this member's are
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}

		var id string
		err := tx.QueryRowContext(ctx,
			`SELECT user_id FROM thunderdome.organization_user
			WHERE organization_id = $1 AND user_id = $2 FOR UPDATE;`,
			organizationID, userID,
		).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrOrganizationMemberNotFound
		} else if err != nil {
			return fmt.Errorf("organization user role member query error: %v", err)
		}

		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.organization_user_role WHERE organization_id = $1 AND user_id = $2;`,
			organizationID, userID,
		); err != nil {
			return fmt.Errorf("organization user role delete query error: %v", err)
		}
		ended, err := endLinks(ctx, tx, organizationID, actorID,
			`lead_id = $3::uuid AND NOT COALESCE(role_id = ANY($4::text[]::uuid[]), FALSE)`, userID, roleIDs)
		if err != nil {
			return err
		}
		if err := notifyStructure(ctx, tx, organizationID, actorID, thunderdome.NotificationTypeOrgReportingChanged, linkPeople(ended)); err != nil {
			return err
		}
		if err := logStructure(ctx, tx, organizationID, actorID, thunderdome.StructureMemberRolesChanged, userID, ""); err != nil {
			return err
		}
		if len(roleIDs) == 0 {
			return nil
		}

		result, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.organization_user_role (organization_id, user_id, role_id, is_primary)
			SELECT $1, $2, id, id = $4::uuid
			FROM thunderdome.organization_role
			WHERE organization_id = $1 AND id = ANY($3::text[]::uuid[]) AND (department_id IS NULL OR department_id IN
				(SELECT department_id FROM thunderdome.department_user WHERE user_id = $2));`,
			organizationID, userID, append(make([]string, 0, len(roleIDs)), roleIDs...), primaryRoleID,
		)
		if err != nil {
			return fmt.Errorf("organization user role insert query error: %v", err)
		}
		if added, err := result.RowsAffected(); err != nil {
			return fmt.Errorf("organization user role insert result error: %v", err)
		} else if int(added) != len(roleIDs) {
			return thunderdome.ErrOrganizationRoleNotFound
		}

		if !fillTitle {
			return nil
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.organization_user
			SET title = (SELECT name FROM thunderdome.organization_role WHERE organization_id = $1 AND id = $3),
				updated_date = NOW()
			WHERE organization_id = $1 AND user_id = $2 AND title = '';`,
			organizationID, userID, primaryRoleID,
		); err != nil {
			return fmt.Errorf("organization user role title query error: %v", err)
		}

		return nil
	})
}

// lockOrganization holds the organization for the rest of the transaction, so changes to its roles take turns
func lockOrganization(ctx context.Context, tx *sql.Tx, organizationID string, strength string) error {
	var id string
	err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.organization WHERE id = $1 `+strength+`;`, organizationID,
	).Scan(&id)
	if err != nil {
		return organizationRoleWriteError("organization lock", err)
	}

	return nil
}
