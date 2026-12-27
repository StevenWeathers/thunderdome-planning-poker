package risk

import (
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// kindOf is the kind and ID of what a scope is
func kindOf(scope thunderdome.RiskScope) (string, string) {
	switch {
	case scope.ProjectID != "":
		return thunderdome.RiskScopeProject, scope.ProjectID
	case scope.TeamID != "":
		return thunderdome.RiskScopeTeam, scope.TeamID
	case scope.DepartmentID != "":
		return thunderdome.RiskScopeDepartment, scope.DepartmentID
	}

	return thunderdome.RiskScopeOrganization, scope.OrganizationID
}

// scopeOf is the scope of a kind with the ID
func scopeOf(kind string, id string) thunderdome.RiskScope {
	switch kind {
	case thunderdome.RiskScopeProject:
		return thunderdome.RiskScope{ProjectID: id}
	case thunderdome.RiskScopeTeam:
		return thunderdome.RiskScope{TeamID: id}
	case thunderdome.RiskScopeDepartment:
		return thunderdome.RiskScope{DepartmentID: id}
	}

	return thunderdome.RiskScope{OrganizationID: id}
}

// rolledUp is the condition, added to that for the scope's own risks, for those of the departments, teams and projects
// below it that the viewer can read. Its parameters follow rollUpArgs.
func rolledUp(column string) string {
	var teams, departments, projects string
	switch column {
	case "organization_id":
		departments = `SELECT id FROM thunderdome.organization_department WHERE organization_id = $1`
		teams = `organization_id = $1 OR department_id IN (` + departments + `)`
		projects = project.OwnerProjects(column, "$1")
	case "department_id":
		teams = `department_id = $1`
		projects = project.OwnerProjects(column, "$1")
	case "team_id":
		// those of a project another team owns are not below this one
		projects = `project.team_id = $1`
	default:
		return ""
	}

	// $3 is the viewer and $4 whether they can read everything, $5 whether there are Projects
	condition := `
		OR ($5 AND r.project_id IN (SELECT project.id FROM thunderdome.project
			WHERE ` + projects + ` AND ($4 OR ` + project.VisibleTo("$3") + `)))`
	if teams != "" {
		condition += `
		OR r.team_id IN (SELECT team.id FROM thunderdome.team
			LEFT JOIN thunderdome.organization_department od ON od.id = team.department_id
			WHERE team.id IN (SELECT id FROM thunderdome.team WHERE ` + teams + `)
				AND ($4 OR EXISTS (SELECT 1 FROM thunderdome.active_team_user x
						WHERE x.team_id = team.id AND x.user_id = {user})
					OR ` + departmentAdmin("team.department_id") + `
					OR ` + orgAdmin("COALESCE(team.organization_id, od.organization_id)") + `))`
	}
	if column == "organization_id" {
		condition += `
		OR r.department_id IN (SELECT dep.id FROM thunderdome.organization_department dep
			WHERE dep.organization_id = $1 AND ($4
				OR EXISTS (SELECT 1 FROM thunderdome.active_department_user x
					WHERE x.department_id = dep.id AND x.user_id = {user})
				OR ` + orgAdmin("dep.organization_id") + `))`
	}

	return strings.ReplaceAll(condition, "{user}", "NULLIF($3, '')::uuid")
}

// rollUpArgs are the parameters of a list: the scope's ID, the state, and for what rolls up, who is looking
func rollUpArgs(column string, scopeID string, actor thunderdome.RiskActor, filter thunderdome.RiskFilter) []any {
	if column == "project_id" {
		return []any{scopeID, filter.State}
	}

	return []any{scopeID, filter.State, actor.UserID, actor.Global, filter.Projects}
}
