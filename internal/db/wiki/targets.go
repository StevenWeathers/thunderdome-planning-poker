package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// owners are the owners a wiki's owner is in, empty for none
type owners struct {
	teamID, departmentID, organizationID string
}

// ownersOf says which team, department and organization the wiki's owner is in or, for those that are one of them, is
func (s *Service) ownersOf(ctx context.Context, scope thunderdome.WikiScope) (owners, error) {
	var found owners
	var query string
	var id string
	switch {
	case scope.ProjectID != "":
		query, id = `SELECT COALESCE(p.team_id::text, ''), COALESCE(p.department_id::text, t.department_id::text, ''),
				COALESCE(p.organization_id::text, t.organization_id::text, od.organization_id::text, '')
			FROM thunderdome.project p
			LEFT JOIN thunderdome.team t ON t.id = p.team_id
			LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
			WHERE p.id = $1`, scope.ProjectID
	case scope.TeamID != "":
		query, id = `SELECT t.id::text, COALESCE(t.department_id::text, ''),
				COALESCE(t.organization_id::text, od.organization_id::text, '')
			FROM thunderdome.team t
			LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
			WHERE t.id = $1`, scope.TeamID
	case scope.DepartmentID != "":
		query, id = `SELECT '', od.id::text, od.organization_id::text FROM thunderdome.organization_department od
			WHERE od.id = $1`, scope.DepartmentID
	default:
		return owners{organizationID: scope.OrganizationID}, nil
	}

	err := s.DB.QueryRowContext(ctx, query, id).Scan(&found.teamID, &found.departmentID, &found.organizationID)
	if errors.Is(err, sql.ErrNoRows) {
		return found, thunderdome.ErrWikiPageNotFound
	}
	if err != nil {
		return found, fmt.Errorf("get wiki owners error: %w", err)
	}

	return found, nil
}

// TransferTargets gets the owners above and below the wiki's owner, each of whose wikis a page can be sent to, those
// above first and the widest of them last. Projects that are archived or have the wiki turned off are left out, and
// no more than WikiTargetsMax are given. Who may write them isn't told here.
func (s *Service) TransferTargets(ctx context.Context, scope thunderdome.WikiScope) ([]*thunderdome.WikiTarget, error) {
	in, err := s.ownersOf(ctx, scope)
	if err != nil {
		return nil, err
	}
	targets := make([]*thunderdome.WikiTarget, 0)

	// above: a project's team, then the department, then the organization
	if scope.ProjectID != "" && in.teamID != "" {
		if err := s.addTargets(ctx, &targets, `SELECT t.id, t.name, COALESCE(t.department_id::text, ''),
				COALESCE(t.organization_id::text, od.organization_id::text, '')
			FROM thunderdome.team t
			LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
			WHERE t.id = $1`, thunderdome.WikiOwnerTeam, in.teamID); err != nil {
			return nil, err
		}
	}
	if (scope.ProjectID != "" || scope.TeamID != "") && in.departmentID != "" {
		if err := s.addTargets(ctx, &targets, `SELECT id, name, id::text, organization_id::text
			FROM thunderdome.organization_department WHERE id = $1`, thunderdome.WikiOwnerDepartment,
			in.departmentID); err != nil {
			return nil, err
		}
	}
	if scope.OrganizationID == "" && in.organizationID != "" {
		if err := s.addTargets(ctx, &targets, `SELECT id, name, '', id::text FROM thunderdome.organization
			WHERE id = $1`, thunderdome.WikiOwnerOrganization, in.organizationID); err != nil {
			return nil, err
		}
	}

	// below
	var departments, teams, projects string
	var id string
	switch {
	case scope.OrganizationID != "":
		id = scope.OrganizationID
		departments = `SELECT od.id, od.name, od.id::text, od.organization_id::text
			FROM thunderdome.organization_department od WHERE od.organization_id = $1 ORDER BY lower(od.name), od.id`
		teams = `COALESCE(t.organization_id, od.organization_id) = $1`
		projects = `COALESCE(p.organization_id, t.organization_id, od.organization_id) = $1`
	case scope.DepartmentID != "":
		id = scope.DepartmentID
		teams = `t.department_id = $1`
		projects = `COALESCE(p.department_id, t.department_id) = $1`
	case scope.TeamID != "":
		id = scope.TeamID
		projects = `p.team_id = $1`
	}
	if departments != "" {
		if err := s.addTargets(ctx, &targets, departments, thunderdome.WikiOwnerDepartment, id); err != nil {
			return nil, err
		}
	}
	if teams != "" {
		if err := s.addTargets(ctx, &targets, `SELECT t.id, t.name, COALESCE(t.department_id::text, ''),
				COALESCE(t.organization_id::text, od.organization_id::text, '')
			FROM thunderdome.team t
			LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
			WHERE `+teams+` ORDER BY lower(t.name), t.id`, thunderdome.WikiOwnerTeam, id); err != nil {
			return nil, err
		}
	}
	if projects != "" {
		if err := s.addTargets(ctx, &targets, `SELECT p.id, p.name, COALESCE(p.department_id::text, t.department_id::text, ''),
				COALESCE(p.organization_id::text, t.organization_id::text, od.organization_id::text, '')
			FROM thunderdome.project p
			LEFT JOIN thunderdome.team t ON t.id = p.team_id
			LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
			WHERE p.archived_at IS NULL AND (`+projects+`)
				AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
					WHERE f.project_id = p.id AND f.feature = '`+thunderdome.ProjectFeatureWiki+`')
			ORDER BY lower(p.name), p.id`, thunderdome.WikiOwnerProject, id); err != nil {
			return nil, err
		}
	}

	return targets, nil
}

// addTargets adds what a query finds, as owners of a kind, until there are WikiTargetsMax. It selects the ID, name,
// department ID and organization ID, the last two empty for none.
func (s *Service) addTargets(ctx context.Context, targets *[]*thunderdome.WikiTarget, query string, kind string,
	id string,
) error {
	rows, err := s.DB.QueryContext(ctx, query+fmt.Sprintf(` LIMIT %d`, thunderdome.WikiTargetsMax), id)
	if err != nil {
		return fmt.Errorf("list wiki targets error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		target := &thunderdome.WikiTarget{Kind: kind}
		if err := rows.Scan(&target.ID, &target.Name, &target.DepartmentID, &target.OrganizationID); err != nil {
			return fmt.Errorf("scan wiki target error: %w", err)
		}
		if len(*targets) < thunderdome.WikiTargetsMax {
			*targets = append(*targets, target)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list wiki targets error: %w", err)
	}

	return nil
}
