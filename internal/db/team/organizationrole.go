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
func (d *OrganizationService) OrganizationRoleList(ctx context.Context, organizationID string, filter ...thunderdome.OrganizationRoleFilter) ([]*thunderdome.OrganizationRole, error) {
	var only thunderdome.OrganizationRoleFilter
	if len(filter) > 0 {
		only = filter[0]
	}
	roles := make([]*thunderdome.OrganizationRole, 0)

	rows, err := d.DB.QueryContext(ctx,
		`SELECT r.id, r.organization_id, r.name, r.role_group, r.kind, r.position,
			r.can_request_feedback, r.can_write_reviews, r.review_access, r.created_at, r.updated_at,
			(SELECT count(*) FROM thunderdome.organization_user_role ur WHERE ur.role_id = r.id),
			COALESCE(r.department_id::text, ''), COALESCE(dept.name, '')
		FROM thunderdome.organization_role r
		LEFT JOIN thunderdome.organization_department dept ON dept.id = r.department_id
		WHERE r.organization_id = $1
			AND ($2::text = '' OR r.department_id IS NULL OR r.department_id = NULLIF($2, '')::uuid)
			AND ($3::text = '' OR r.department_id IS NULL OR r.department_id IN
				(SELECT department_id FROM thunderdome.department_user WHERE user_id = NULLIF($3, '')::uuid))
		ORDER BY r.department_id IS NOT NULL, lower(dept.name), r.position, lower(r.name);`,
		organizationID, only.DepartmentID, only.UserID,
	)
	if err != nil {
		return nil, fmt.Errorf("organization role list query error: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		r := &thunderdome.OrganizationRole{}
		if err := rows.Scan(&r.ID, &r.OrganizationID, &r.Name, &r.Group, &r.Kind, &r.Position,
			&r.CanRequestFeedback, &r.CanWriteReviews, &r.ReviewAccess, &r.CreatedAt, &r.UpdatedAt,
			&r.MemberCount, &r.DepartmentID, &r.DepartmentName); err != nil {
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
func (d *OrganizationService) OrganizationRoleCreate(ctx context.Context, actorID string, role *thunderdome.OrganizationRole) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		// locks the organization so that roles added at once can't pass the limit or share a position
		if err := lockOrganization(ctx, tx, role.OrganizationID, "FOR UPDATE"); err != nil {
			return err
		}

		if err := checkRoleName(ctx, tx, role.OrganizationID, role.DepartmentID, role.Name); err != nil {
			return err
		}
		if role.KeepReviewSettings {
			role.CanWriteReviews, role.ReviewAccess = false, thunderdome.OrganizationRoleReviewAccessNone
		}

		var count, last int
		if err := tx.QueryRowContext(ctx,
			`SELECT count(*) FILTER (WHERE department_id IS NOT DISTINCT FROM NULLIF($2, '')::uuid),
				COALESCE(max(position), 0)
			FROM thunderdome.organization_role WHERE organization_id = $1;`,
			role.OrganizationID, role.DepartmentID,
		).Scan(&count, &last); err != nil {
			return fmt.Errorf("organization role count query error: %v", err)
		}
		if count >= thunderdome.OrganizationRoleMaxPerOrganization {
			return thunderdome.ErrOrganizationRoleLimit
		}

		role.Position = last + 1
		err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.organization_role
				(organization_id, name, role_group, kind, position, can_request_feedback, can_write_reviews, review_access,
					department_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, '')::uuid)
			RETURNING id, created_at, updated_at;`,
			role.OrganizationID, role.Name, role.Group, role.Kind, role.Position,
			role.CanRequestFeedback, role.CanWriteReviews, role.ReviewAccess, role.DepartmentID,
		).Scan(&role.ID, &role.CreatedAt, &role.UpdatedAt)
		if err != nil {
			return organizationRoleWriteError("organization role create", err)
		}

		return logStructure(ctx, tx, role.OrganizationID, actorID, thunderdome.StructureRoleAdded, "", role.Name)
	})
}

// OrganizationRoleUpdate changes a role, keeping its place in the list. A role that links are under keeps its kind.
func (d *OrganizationService) OrganizationRoleUpdate(ctx context.Context, actorID string, role *thunderdome.OrganizationRole) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := lockOrganization(ctx, tx, role.OrganizationID, "FOR UPDATE"); err != nil {
			return err
		}

		// a department changes only its own roles, the organization's admins change any
		departmentID, err := roleDepartment(ctx, tx, role.OrganizationID, role.ID)
		if err != nil {
			return err
		}
		if role.DepartmentID != "" && role.DepartmentID != departmentID {
			return thunderdome.ErrOrganizationRoleNotFound
		}
		role.DepartmentID = departmentID
		if err := checkRoleName(ctx, tx, role.OrganizationID, departmentID, role.Name); err != nil {
			return err
		}

		var inUse bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.organization_reporting_link
			WHERE organization_id = $1 AND role_id = $2 AND ended_at IS NULL AND role_kind <> $3);`,
			role.OrganizationID, role.ID, role.Kind,
		).Scan(&inUse); err != nil {
			return fmt.Errorf("organization role use query error: %v", err)
		}
		if inUse {
			return thunderdome.ErrOrganizationRoleInUse
		}

		err = tx.QueryRowContext(ctx,
			`UPDATE thunderdome.organization_role
			SET name = $3, role_group = $4, kind = $5, can_request_feedback = $6,
				can_write_reviews = CASE WHEN $9 THEN can_write_reviews ELSE $7 END,
				review_access = CASE WHEN $9 THEN review_access ELSE $8 END, updated_at = CURRENT_TIMESTAMP
			WHERE organization_id = $1 AND id = $2
			RETURNING position, can_write_reviews, review_access, created_at, updated_at;`,
			role.OrganizationID, role.ID, role.Name, role.Group, role.Kind,
			role.CanRequestFeedback, role.CanWriteReviews, role.ReviewAccess, role.KeepReviewSettings,
		).Scan(&role.Position, &role.CanWriteReviews, &role.ReviewAccess, &role.CreatedAt, &role.UpdatedAt)
		if err != nil {
			return organizationRoleWriteError("organization role update", err)
		}

		return logStructure(ctx, tx, role.OrganizationID, actorID, thunderdome.StructureRoleChanged, "", role.Name)
	})
}

// OrganizationRoleDelete removes a role from an organization. Its members are given replacementRoleID, or lose the
// role when that is empty. Whoever had it as their primary role keeps a primary one.
// A department, when given, can only remove its own roles.
func (d *OrganizationService) OrganizationRoleDelete(ctx context.Context, actorID string, organizationID string, roleID string, replacementRoleID string, scope ...string) error {
	if replacementRoleID == roleID {
		return thunderdome.ErrOrganizationRoleInvalid
	}

	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}

		departmentID, err := roleDepartment(ctx, tx, organizationID, roleID)
		if err != nil {
			return err
		}
		if len(scope) > 0 && scope[0] != departmentID {
			return thunderdome.ErrOrganizationRoleNotFound
		}

		if replacementRoleID != "" {
			// a replacement reaches the same people the removed role did
			replacementDepartment, err := roleDepartment(ctx, tx, organizationID, replacementRoleID)
			if err != nil {
				return err
			}
			if replacementDepartment != departmentID {
				return thunderdome.ErrOrganizationRoleNotFound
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

		if err := replaceRoleLinks(ctx, tx, actorID, organizationID, roleID, replacementRoleID); err != nil {
			return err
		}

		var name string
		if err := tx.QueryRowContext(ctx,
			`DELETE FROM thunderdome.organization_role WHERE organization_id = $1 AND id = $2 RETURNING name;`,
			organizationID, roleID,
		).Scan(&name); err != nil {
			return organizationRoleWriteError("organization role delete", err)
		}

		return logStructure(ctx, tx, organizationID, actorID, thunderdome.StructureRoleRemoved, "", name)
	})
}

// OrganizationRoleReorder puts the organization's roles in the order given, IDs of other organizations are ignored
func (d *OrganizationService) OrganizationRoleReorder(ctx context.Context, actorID string, organizationID string, roleIDs []string) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.organization_role r
			SET position = o.position, updated_at = CURRENT_TIMESTAMP
			FROM unnest($2::text[]::uuid[]) WITH ORDINALITY AS o(id, position)
			WHERE r.organization_id = $1 AND r.id = o.id AND r.department_id IS NULL;`,
			organizationID, roleIDs,
		); err != nil {
			return fmt.Errorf("organization role reorder query error: %v", err)
		}

		return logStructure(ctx, tx, organizationID, actorID, thunderdome.StructureRolesReordered, "", "")
	})
}

// replaceRoleLinks ends the links under a role being removed, and starts them again under the replacement when it is
// of the same kind
func replaceRoleLinks(ctx context.Context, tx *sql.Tx, actorID string, organizationID string, roleID string, replacementRoleID string) error {
	// taken before the links are ended, so the new ones can copy who was primary
	rows, err := tx.QueryContext(ctx,
		`SELECT l.user_id, l.lead_id, r.name, l.is_primary, l.review_history
		FROM thunderdome.organization_reporting_link l
		JOIN thunderdome.organization_role r ON r.organization_id = l.organization_id AND r.kind = l.role_kind
		WHERE l.organization_id = $1 AND l.role_id = $2 AND l.ended_at IS NULL AND r.id = NULLIF($3::text, '')::uuid;`,
		organizationID, roleID, replacementRoleID,
	)
	if err != nil {
		return fmt.Errorf("organization role links query error: %v", err)
	}
	defer rows.Close()

	type moved struct {
		userID, leadID, roleName string
		primary, reviewHistory   bool
	}
	links := make([]moved, 0)
	for rows.Next() {
		var l moved
		if err := rows.Scan(&l.userID, &l.leadID, &l.roleName, &l.primary, &l.reviewHistory); err != nil {
			return fmt.Errorf("organization role links scan error: %v", err)
		}
		links = append(links, l)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("organization role links rows error: %v", err)
	}

	ended, err := endLinks(ctx, tx, organizationID, actorID, `role_id = $3::uuid`, roleID)
	if err != nil || len(ended) == 0 {
		return err
	}

	for _, l := range links {
		// a lead may already have the member under the replacement
		result, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.organization_reporting_link
				(organization_id, user_id, lead_id, role_id, role_name, role_kind, review_history)
			SELECT $1, $2, $3, id, name, kind, $5 FROM thunderdome.organization_role WHERE organization_id = $1 AND id = $4
			ON CONFLICT DO NOTHING;`,
			organizationID, l.userID, l.leadID, replacementRoleID, l.reviewHistory,
		)
		if err != nil {
			return fmt.Errorf("organization role link move query error: %v", err)
		}
		if added, err := result.RowsAffected(); err != nil {
			return fmt.Errorf("organization role link move result error: %v", err)
		} else if added > 0 {
			if err := logStructureLink(ctx, tx, organizationID, actorID, thunderdome.StructureLinkAdded, l.userID, l.leadID, l.roleName); err != nil {
				return err
			}
		}
		if l.primary {
			for _, query := range []string{
				`UPDATE thunderdome.organization_reporting_link SET is_primary = FALSE
				WHERE organization_id = $1 AND user_id = $2 AND ended_at IS NULL AND is_primary AND $3::uuid IS NOT NULL;`,
				`UPDATE thunderdome.organization_reporting_link SET is_primary = TRUE
				WHERE organization_id = $1 AND user_id = $2 AND lead_id = $3 AND ended_at IS NULL AND role_kind = 'reporting'
					AND id = (SELECT id FROM thunderdome.organization_reporting_link
						WHERE organization_id = $1 AND user_id = $2 AND lead_id = $3 AND ended_at IS NULL
							AND role_kind = 'reporting' ORDER BY started_at DESC, id LIMIT 1);`,
			} {
				if _, err := tx.ExecContext(ctx, query, organizationID, l.userID, l.leadID); err != nil {
					return fmt.Errorf("organization role link primary query error: %v", err)
				}
			}
		}
	}

	return notifyStructure(ctx, tx, organizationID, actorID, thunderdome.NotificationTypeOrgReportingChanged, linkPeople(ended))
}

// roleDepartment gets the department a role belongs to, empty for an organization role
func roleDepartment(ctx context.Context, tx *sql.Tx, organizationID string, roleID string) (string, error) {
	var departmentID string
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(department_id::text, '') FROM thunderdome.organization_role
		WHERE organization_id = $1 AND id = $2;`,
		organizationID, roleID,
	).Scan(&departmentID); err != nil {
		return "", organizationRoleWriteError("organization role department", err)
	}

	return departmentID, nil
}

// checkRoleName keeps organization and department roles from sharing a name, the unique indexes only guard each alone
func checkRoleName(ctx context.Context, tx *sql.Tx, organizationID string, departmentID string, name string) error {
	var taken bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.organization_role
			WHERE organization_id = $1 AND lower(name) = lower($3)
				AND (department_id IS NULL) <> ($2 = ''));`,
		organizationID, departmentID, name,
	).Scan(&taken); err != nil {
		return fmt.Errorf("organization role name query error: %v", err)
	}
	if !taken {
		return nil
	}
	if departmentID == "" {
		return thunderdome.ErrOrganizationRoleUsedByDepartment
	}

	return thunderdome.ErrDuplicateOrganizationRole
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
