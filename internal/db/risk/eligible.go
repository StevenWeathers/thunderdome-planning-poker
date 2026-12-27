package risk

import (
	"context"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// orgAdmin is the condition that the user administers the organization the SQL expression names
func orgAdmin(org string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.active_organization_user x
		WHERE x.organization_id = ` + org + ` AND x.user_id = {user} AND x.role = 'ADMIN')`
}

// member is the condition that the user is in what the table holds, and more than a viewer there
func member(table string, column string, id string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.` + table + ` x
		WHERE x.` + column + ` = ` + id + ` AND x.user_id = {user} AND x.role <> 'VIEWER')`
}

// projectWriter is the condition that the user works in the project of `r`, not only views it, by the rules of
// project.Service.IsUserProjectMember
func projectWriter() string {
	return `EXISTS (SELECT 1 FROM thunderdome.project p
		LEFT JOIN thunderdome.team t ON t.id = p.team_id
		LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
		WHERE p.id = r.project_id AND (
			` + projectAdmin() + `
			-- a role on the project itself is the most specific
			OR ` + member("active_project_user", "project_id", "p.id") + `
			OR (NOT EXISTS (SELECT 1 FROM thunderdome.active_project_user x
					WHERE x.project_id = p.id AND x.user_id = {user})
				AND (` + member("active_team_user", "team_id", "p.team_id") + `
					OR (p.is_public AND p.team_id IS NULL AND ` + member("active_department_user", "department_id",
		"p.department_id") + `)
					OR (p.is_public AND p.team_id IS NULL AND p.department_id IS NULL
						AND ` + member("active_organization_user", "organization_id", "p.organization_id") + `)
					OR EXISTS (SELECT 1 FROM thunderdome.project_team pt
						JOIN thunderdome.team at ON at.id = pt.team_id
						JOIN thunderdome.active_team_user x ON x.team_id = pt.team_id AND x.user_id = {user}
							AND x.role <> 'VIEWER'
						WHERE pt.project_id = p.id AND ` + project.TeamEligible("p", "at") + `)))))`
}

// departmentAdmin is the condition that the user administers the department the SQL expression names
func departmentAdmin(department string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.active_department_user x
		WHERE x.department_id = ` + department + ` AND x.user_id = {user} AND x.role = 'ADMIN')`
}

// projectAdmin is the condition that the user administers the project `p` from above it: its team `t`, its
// department `od` or its organization. A role on the project itself is checked by each user of this.
func projectAdmin() string {
	return `EXISTS (SELECT 1 FROM thunderdome.active_team_user x
			WHERE x.team_id = p.team_id AND x.user_id = {user} AND x.role = 'ADMIN')
		OR ` + departmentAdmin("od.id") + `
		OR ` + orgAdmin("COALESCE(p.organization_id, t.organization_id, od.organization_id)")
}

// eligible is the condition over `r`, anything with the owner columns of a risk, that the user named by the SQL
// expression may own a risk there: an active member who is more than a viewer, or an admin of what is above
func eligible(user string) string {
	teamOrg := `(SELECT COALESCE(t.organization_id, od.organization_id) FROM thunderdome.team t
		LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id WHERE t.id = r.team_id)`
	departmentOrg := `(SELECT organization_id FROM thunderdome.organization_department WHERE id = r.department_id)`

	return strings.ReplaceAll(`(EXISTS (SELECT 1 FROM thunderdome.users u WHERE u.id = {user} AND u.disabled IS NOT TRUE)
		AND CASE
		WHEN r.organization_id IS NOT NULL THEN `+
		member("active_organization_user", "organization_id", "r.organization_id")+`
		WHEN r.department_id IS NOT NULL THEN `+
		member("active_department_user", "department_id", "r.department_id")+` OR `+orgAdmin(departmentOrg)+`
		WHEN r.team_id IS NOT NULL THEN `+member("active_team_user", "team_id", "r.team_id")+`
			OR EXISTS (SELECT 1 FROM thunderdome.team t
				JOIN thunderdome.active_department_user x ON x.department_id = t.department_id
				WHERE t.id = r.team_id AND x.user_id = {user} AND x.role = 'ADMIN')
			OR `+orgAdmin(teamOrg)+`
		ELSE `+projectWriter()+`
		END)`, "{user}", user)
}

// scopeRow is a row `r` with the owner columns of a risk for the scope given as the first four parameters
const scopeRow = `(SELECT NULLIF($1, '')::uuid AS organization_id, NULLIF($2, '')::uuid AS department_id,
	NULLIF($3, '')::uuid AS team_id, NULLIF($4, '')::uuid AS project_id) r`

func scopeArgs(scope thunderdome.RiskScope, more ...any) []any {
	return append([]any{scope.OrganizationID, scope.DepartmentID, scope.TeamID, scope.ProjectID}, more...)
}

// requireOwner checks that the user may own a risk of the scope
func requireOwner(ctx context.Context, q querier, scope thunderdome.RiskScope, ownerID string) error {
	var may bool
	if err := q.QueryRowContext(ctx, `SELECT `+eligible("$5::uuid")+` FROM `+scopeRow, scopeArgs(scope, ownerID)...,
	).Scan(&may); err != nil {
		return fmt.Errorf("check risk owner error: %w", err)
	}
	if !may {
		return thunderdome.ErrRiskOwnerInvalid
	}

	return nil
}

// ListRiskOwners lists those who may own a risk of the scope, by name
func (s *Service) ListRiskOwners(ctx context.Context, scope thunderdome.RiskScope) ([]*thunderdome.RiskOwner, error) {
	// narrowed to the people near the scope before the rules are applied to each
	rows, err := s.DB.QueryContext(ctx,
		`WITH r AS (SELECT * FROM `+scopeRow+`),
		near_team AS (
			SELECT team_id AS id FROM r
			UNION SELECT p.team_id FROM r JOIN thunderdome.project p ON p.id = r.project_id
			UNION SELECT pt.team_id FROM r JOIN thunderdome.project_team pt ON pt.project_id = r.project_id
		),
		near_department AS (
			SELECT department_id AS id FROM r
			UNION SELECT t.department_id FROM thunderdome.team t JOIN near_team n ON n.id = t.id
			UNION SELECT p.department_id FROM r JOIN thunderdome.project p ON p.id = r.project_id
		),
		near_organization AS (
			SELECT organization_id AS id FROM r
			UNION SELECT t.organization_id FROM thunderdome.team t JOIN near_team n ON n.id = t.id
			UNION SELECT od.organization_id FROM thunderdome.organization_department od
				JOIN near_department n ON n.id = od.id
			UNION SELECT p.organization_id FROM r JOIN thunderdome.project p ON p.id = r.project_id
		),
		near AS (
			SELECT user_id FROM thunderdome.active_organization_user
				WHERE organization_id IN (SELECT id FROM near_organization)
			UNION SELECT user_id FROM thunderdome.active_department_user
				WHERE department_id IN (SELECT id FROM near_department)
			UNION SELECT user_id FROM thunderdome.active_team_user WHERE team_id IN (SELECT id FROM near_team)
			UNION SELECT pu.user_id FROM thunderdome.active_project_user pu JOIN r ON r.project_id = pu.project_id
		)
		SELECT u.id, u.name FROM near JOIN thunderdome.users u ON u.id = near.user_id CROSS JOIN r
		WHERE `+eligible("u.id")+`
		ORDER BY lower(u.name), u.id`,
		scopeArgs(scope)...)
	if err != nil {
		return nil, fmt.Errorf("list risk owners error: %w", err)
	}
	defer rows.Close()

	owners := make([]*thunderdome.RiskOwner, 0)
	for rows.Next() {
		o := &thunderdome.RiskOwner{}
		if err := rows.Scan(&o.ID, &o.Name); err != nil {
			return nil, fmt.Errorf("scan risk owner error: %w", err)
		}
		owners = append(owners, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list risk owners error: %w", err)
	}

	return owners, nil
}
