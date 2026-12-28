package risk

import (
	"context"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// registers selects the organizations, departments, teams and projects near the user $1 where they may add risks, those
// that hide risk registers left out, and projects only when $2 is true
func registers() string {
	// the hidden condition is that of the audiences of a feature, whose rows are called a
	audiences := db.FeatureAudiences(thunderdome.ScopeFeatureRisks)
	organizationShows, departmentShows, teamShows := audiences[0].Enabled, audiences[1].Enabled, audiences[2].Enabled

	return strings.ReplaceAll(`WITH my_team AS (
			SELECT team_id AS id FROM thunderdome.active_team_user WHERE user_id = $1
		), my_department AS (
			SELECT department_id AS id FROM thunderdome.active_department_user WHERE user_id = $1
		), my_organization AS (
			SELECT organization_id AS id FROM thunderdome.active_organization_user WHERE user_id = $1
		), near_department AS (
			SELECT id FROM my_department
			UNION SELECT id FROM thunderdome.organization_department
				WHERE organization_id IN (SELECT id FROM my_organization)
		), near_team AS (
			SELECT id FROM my_team
			UNION SELECT id FROM thunderdome.team WHERE department_id IN (SELECT id FROM near_department)
				OR organization_id IN (SELECT id FROM my_organization)
		), near_project AS (
			SELECT project_id AS id FROM thunderdome.active_project_user WHERE user_id = $1
			UNION SELECT project_id FROM thunderdome.project_team WHERE team_id IN (SELECT id FROM near_team)
			UNION SELECT id FROM thunderdome.project WHERE team_id IN (SELECT id FROM near_team)
				OR department_id IN (SELECT id FROM near_department)
				OR organization_id IN (SELECT id FROM my_organization)
		)
		SELECT pl.kind, pl.id, pl.name, pl.organization_id, pl.department_id FROM (
			SELECT 'organization' AS kind, a.id, a.name, '' AS organization_id, '' AS department_id
			FROM thunderdome.organization a
			WHERE a.id IN (SELECT id FROM my_organization) AND `+orgAdmin("a.id")+` AND `+organizationShows+`
			UNION ALL SELECT 'department', a.id, a.name, a.organization_id::text, ''
			FROM thunderdome.organization_department a
			WHERE a.id IN (SELECT id FROM near_department)
				AND (`+departmentAdmin("a.id")+` OR `+orgAdmin("a.organization_id")+`) AND `+departmentShows+`
			UNION ALL SELECT 'team', a.id, a.name, COALESCE(a.organization_id::text, od.organization_id::text, ''),
				COALESCE(a.department_id::text, '')
			FROM thunderdome.team a
			LEFT JOIN thunderdome.organization_department od ON od.id = a.department_id
			WHERE a.id IN (SELECT id FROM near_team)
				AND (`+member("active_team_user", "team_id", "a.id")+` OR `+departmentAdmin("a.department_id")+`
					OR `+orgAdmin("COALESCE(a.organization_id, od.organization_id)")+`)
				AND `+teamShows+`
			UNION ALL SELECT 'project', r.project_id, proj.name, '', ''
			FROM (SELECT id AS project_id FROM near_project) r
			JOIN thunderdome.project proj ON proj.id = r.project_id
			WHERE $2 AND proj.archived_at IS NULL AND `+projectWriter()+`
				AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
					WHERE f.project_id = proj.id AND f.feature = '`+thunderdome.ProjectFeatureRisks+`')
		) pl
		ORDER BY array_position(ARRAY['organization', 'department', 'team', 'project'], pl.kind), lower(pl.name), pl.id`,
		"{user}", "$1::uuid")
}

// ListRiskRegisters lists where the user may add risks
func (s *Service) ListRiskRegisters(ctx context.Context, userID string, projects bool) ([]*thunderdome.RiskSource,
	error) {
	rows, err := s.DB.QueryContext(ctx, registers(), userID, projects)
	if err != nil {
		return nil, fmt.Errorf("list risk registers error: %w", err)
	}
	defer rows.Close()

	places := make([]*thunderdome.RiskSource, 0)
	for rows.Next() {
		p := &thunderdome.RiskSource{}
		if err := rows.Scan(&p.Kind, &p.ID, &p.Name, &p.OrganizationID, &p.DepartmentID); err != nil {
			return nil, fmt.Errorf("scan risk register error: %w", err)
		}
		places = append(places, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list risk registers error: %w", err)
	}

	return places, nil
}
