package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// errMergePreview rolls back a merge that was only to be looked at
var errMergePreview = errors.New("merge preview")

// DepartmentUserRoleSet replaces the department's own roles a member of it holds, their other roles stay
func (d *OrganizationService) DepartmentUserRoleSet(ctx context.Context, actorID string, organizationID string, departmentID string, userID string, roleIDs []string) error {
	roleIDs = append(make([]string, 0, len(roleIDs)), roleIDs...)

	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}

		var member bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.department_user du
				JOIN thunderdome.organization_user ou ON ou.organization_id = $1 AND ou.user_id = du.user_id
				WHERE du.department_id = $2 AND du.user_id = $3);`,
			organizationID, departmentID, userID,
		).Scan(&member); err != nil {
			return fmt.Errorf("department user role member query error: %v", err)
		}
		if !member {
			return thunderdome.ErrOrganizationMemberNotFound
		}

		var found int
		if err := tx.QueryRowContext(ctx,
			`SELECT count(*) FROM thunderdome.organization_role
			WHERE organization_id = $1 AND department_id = $2 AND id = ANY($3::text[]::uuid[]);`,
			organizationID, departmentID, roleIDs,
		).Scan(&found); err != nil {
			return fmt.Errorf("department user role query error: %v", err)
		}
		if found != len(roleIDs) {
			return thunderdome.ErrOrganizationRoleNotFound
		}

		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.organization_user_role
			WHERE organization_id = $1 AND user_id = $3 AND NOT role_id = ANY($4::text[]::uuid[]) AND role_id IN
				(SELECT id FROM thunderdome.organization_role WHERE organization_id = $1 AND department_id = $2);`,
			organizationID, departmentID, userID, roleIDs,
		); err != nil {
			return fmt.Errorf("department user role delete query error: %v", err)
		}
		ended, err := endLinks(ctx, tx, organizationID, actorID,
			`lead_id = $3::uuid AND NOT role_id = ANY($4::text[]::uuid[]) AND role_id IN
				(SELECT id FROM thunderdome.organization_role WHERE department_id = $5::uuid)`,
			userID, roleIDs, departmentID)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.organization_user_role (organization_id, user_id, role_id)
			SELECT $1, $2, id FROM unnest($3::text[]::uuid[]) AS id ON CONFLICT DO NOTHING;`,
			organizationID, userID, roleIDs,
		); err != nil {
			return fmt.Errorf("department user role insert query error: %v", err)
		}
		if err := promotePrimaryRoles(ctx, tx, organizationID); err != nil {
			return err
		}
		if err := logStructure(ctx, tx, organizationID, actorID, thunderdome.StructureMemberRolesChanged, userID, ""); err != nil {
			return err
		}

		return notifyStructure(ctx, tx, organizationID, actorID, thunderdome.NotificationTypeOrgReportingChanged, linkPeople(ended))
	})
}

// promotePrimaryRoles gives everyone with roles but no primary one the first of them
func promotePrimaryRoles(ctx context.Context, tx *sql.Tx, organizationID string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.organization_user_role ur SET is_primary = TRUE
		FROM (
			SELECT DISTINCT ON (x.user_id) x.user_id, x.role_id
			FROM thunderdome.organization_user_role x
			JOIN thunderdome.organization_role r ON r.id = x.role_id
			WHERE x.organization_id = $1 AND NOT EXISTS (SELECT 1 FROM thunderdome.organization_user_role p
				WHERE p.organization_id = $1 AND p.user_id = x.user_id AND p.is_primary)
			ORDER BY x.user_id, r.department_id IS NOT NULL, r.position, x.role_id
		) next
		WHERE ur.organization_id = $1 AND ur.user_id = next.user_id AND ur.role_id = next.role_id;`,
		organizationID,
	); err != nil {
		return fmt.Errorf("organization primary role query error: %v", err)
	}

	return nil
}

// endDepartmentRoles takes the department's roles from someone leaving it, or from everyone when userID is empty, and
// ends the links under them
func endDepartmentRoles(ctx context.Context, tx *sql.Tx, organizationID string, departmentID string, userID string) error {
	ended, err := endLinks(ctx, tx, organizationID, "",
		`role_id IN (SELECT id FROM thunderdome.organization_role WHERE department_id = $3::uuid)
			AND ($4::text = '' OR user_id = NULLIF($4, '')::uuid OR lead_id = NULLIF($4, '')::uuid)`,
		departmentID, userID)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.organization_user_role
		WHERE organization_id = $1 AND ($3::text = '' OR user_id = NULLIF($3, '')::uuid) AND role_id IN
			(SELECT id FROM thunderdome.organization_role WHERE department_id = $2);`,
		organizationID, departmentID, userID,
	); err != nil {
		return fmt.Errorf("department role removal query error: %v", err)
	}
	if err := promotePrimaryRoles(ctx, tx, organizationID); err != nil {
		return err
	}

	others := slices.DeleteFunc(linkPeople(ended), func(id string) bool { return id == userID })

	return notifyStructure(ctx, tx, organizationID, "", thunderdome.NotificationTypeOrgReportingChanged, others)
}

// endDepartmentRolesIn runs endDepartmentRoles for a department in its own transaction
func endDepartmentRolesIn(ctx context.Context, db *sql.DB, departmentID string, userID string, after func(tx *sql.Tx) error) error {
	return inTx(ctx, db, func(tx *sql.Tx) error {
		var organizationID string
		err := tx.QueryRowContext(ctx,
			`SELECT o.id FROM thunderdome.organization_department d
			JOIN thunderdome.organization o ON o.id = d.organization_id
			WHERE d.id = $1 FOR UPDATE OF o;`,
			departmentID,
		).Scan(&organizationID)
		if errors.Is(err, sql.ErrNoRows) {
			return after(tx)
		} else if err != nil {
			return fmt.Errorf("department organization query error: %v", err)
		}
		if err := endDepartmentRoles(ctx, tx, organizationID, departmentID, userID); err != nil {
			return err
		}

		return after(tx)
	})
}

// OrganizationRoleMerge adds an organization role that takes the place of the department roles with its name: their
// holders get it and their links move under it. A preview reports who would gain review access without changing anything.
func (d *OrganizationService) OrganizationRoleMerge(ctx context.Context, actorID string, role *thunderdome.OrganizationRole, preview bool) (*thunderdome.OrganizationRoleMergeResult, error) {
	result := &thunderdome.OrganizationRoleMergeResult{}

	err := inTx(ctx, d.DB, func(tx *sql.Tx) error {
		*result = thunderdome.OrganizationRoleMergeResult{Departments: []string{}, Gains: []thunderdome.OrganizationRoleGain{}}
		if err := lockOrganization(ctx, tx, role.OrganizationID, "FOR UPDATE"); err != nil {
			return err
		}

		var old []string
		var otherKindInUse bool
		rows, err := tx.QueryContext(ctx,
			`SELECT r.id, d.name, r.kind <> $3 AND EXISTS (SELECT 1 FROM thunderdome.organization_reporting_link l
				WHERE l.role_id = r.id AND l.ended_at IS NULL)
			FROM thunderdome.organization_role r
			JOIN thunderdome.organization_department d ON d.id = r.department_id
			WHERE r.organization_id = $1 AND lower(r.name) = lower($2)
			ORDER BY lower(d.name);`,
			role.OrganizationID, role.Name, role.Kind,
		)
		if err != nil {
			return fmt.Errorf("organization role merge query error: %v", err)
		}
		defer rows.Close()
		for rows.Next() {
			var id, department string
			var blocked bool
			if err := rows.Scan(&id, &department, &blocked); err != nil {
				return fmt.Errorf("organization role merge scan error: %v", err)
			}
			old = append(old, id)
			result.Departments = append(result.Departments, department)
			otherKindInUse = otherKindInUse || blocked
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("organization role merge rows error: %v", err)
		}
		if len(old) == 0 {
			return thunderdome.ErrOrganizationRoleNotFound
		}
		// links can't move to a role of another kind
		if otherKindInUse {
			return thunderdome.ErrOrganizationRoleInUse
		}

		if err := mergeGains(ctx, tx, role, old, result); err != nil {
			return err
		}

		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.organization_role
				(organization_id, name, role_group, kind, position, can_request_feedback, can_write_reviews, review_access)
			SELECT $1, $2, $3, $4, COALESCE(max(position), 0) + 1, $5, $6, $7
			FROM thunderdome.organization_role WHERE organization_id = $1
			RETURNING id, position, created_at, updated_at;`,
			role.OrganizationID, role.Name, role.Group, role.Kind,
			role.CanRequestFeedback, role.CanWriteReviews, role.ReviewAccess,
		).Scan(&role.ID, &role.Position, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return organizationRoleWriteError("organization role merge", err)
		}

		// someone in two of the departments may have the same lead under both roles
		if _, err := endLinks(ctx, tx, role.OrganizationID, actorID,
			`id IN (SELECT id FROM (SELECT id, row_number() OVER
					(PARTITION BY user_id, lead_id ORDER BY is_primary DESC, started_at, id) AS n
				FROM thunderdome.organization_reporting_link
				WHERE role_id = ANY($3::text[]::uuid[]) AND ended_at IS NULL) x WHERE n > 1)`,
			old); err != nil {
			return err
		}
		for _, step := range []struct {
			query string
			args  []any
		}{
			{`UPDATE thunderdome.organization_reporting_link SET role_id = $2, role_name = $3, role_kind = $4::text,
				is_primary = is_primary AND $4::text = 'reporting'
			WHERE role_id = ANY($1::text[]::uuid[]) AND ended_at IS NULL;`, []any{old, role.ID, role.Name, role.Kind}},
			{`INSERT INTO thunderdome.organization_user_role (organization_id, user_id, role_id)
			SELECT DISTINCT organization_id, user_id, $2::uuid FROM thunderdome.organization_user_role
			WHERE role_id = ANY($1::text[]::uuid[]);`, []any{old, role.ID}},
			// the new role is primary for those one of the merged roles was primary for
			{`WITH removed AS (
				DELETE FROM thunderdome.organization_user_role WHERE role_id = ANY($1::text[]::uuid[])
				RETURNING user_id, is_primary
			) SELECT set_config('thunderdome.merge_primary',
				COALESCE(string_agg(user_id::text, ',') FILTER (WHERE is_primary), ''), TRUE) FROM removed;`, []any{old}},
			{`UPDATE thunderdome.organization_user_role SET is_primary = TRUE
			WHERE role_id = $1 AND user_id = ANY(string_to_array(current_setting('thunderdome.merge_primary'), ',')::uuid[]);`,
				[]any{role.ID}},
			// the new role expects what the departments' did, the highest where they differ
			{`INSERT INTO thunderdome.organization_role_competency (role_id, competency_id, level)
			SELECT $2::uuid, competency_id, max(level) FROM thunderdome.organization_role_competency
			WHERE role_id = ANY($1::text[]::uuid[]) GROUP BY competency_id;`, []any{old, role.ID}},
			{`DELETE FROM thunderdome.organization_role WHERE id = ANY($1::text[]::uuid[]);`, []any{old}},
		} {
			if _, err := tx.ExecContext(ctx, step.query, step.args...); err != nil {
				return fmt.Errorf("organization role merge query error: %v", err)
			}
		}
		if err := logStructure(ctx, tx, role.OrganizationID, actorID, thunderdome.StructureRoleAdded, "", role.Name); err != nil {
			return err
		}
		if preview {
			return errMergePreview
		}

		return nil
	})
	if err != nil && !errors.Is(err, errMergePreview) {
		return nil, err
	}

	return result, nil
}

// mergeGains counts the holders of the roles being merged and lists those the new role would let do more with reviews
func mergeGains(ctx context.Context, tx *sql.Tx, role *thunderdome.OrganizationRole, old []string, result *thunderdome.OrganizationRoleMergeResult) error {
	if err := tx.QueryRowContext(ctx,
		`SELECT count(DISTINCT user_id) FROM thunderdome.organization_user_role WHERE role_id = ANY($1::text[]::uuid[]);`,
		old,
	).Scan(&result.Members); err != nil {
		return fmt.Errorf("organization role merge members query error: %v", err)
	}

	rows, err := tx.QueryContext(ctx,
		`SELECT u.name, d.name, $2 AND NOT r.can_write_reviews, r.review_access
		FROM thunderdome.organization_user_role ur
		JOIN thunderdome.organization_role r ON r.id = ur.role_id
		JOIN thunderdome.organization_department d ON d.id = r.department_id
		JOIN thunderdome.users u ON u.id = ur.user_id
		WHERE r.id = ANY($1::text[]::uuid[])
		ORDER BY lower(u.name), u.id, lower(d.name);`,
		old, role.CanWriteReviews,
	)
	if err != nil {
		return fmt.Errorf("organization role merge gains query error: %v", err)
	}
	defer rows.Close()

	reach := []string{
		thunderdome.OrganizationRoleReviewAccessNone, thunderdome.OrganizationRoleReviewAccessDirect,
		thunderdome.OrganizationRoleReviewAccessAll,
	}
	for rows.Next() {
		var gain thunderdome.OrganizationRoleGain
		var access string
		if err := rows.Scan(&gain.UserName, &gain.DepartmentName, &gain.WriteReviews, &access); err != nil {
			return fmt.Errorf("organization role merge gains scan error: %v", err)
		}
		if slices.Index(reach, role.ReviewAccess) > slices.Index(reach, access) {
			gain.ReviewAccess = role.ReviewAccess
		}
		if gain.WriteReviews || gain.ReviewAccess != "" {
			result.Gains = append(result.Gains, gain)
		}
	}

	return rows.Err()
}
