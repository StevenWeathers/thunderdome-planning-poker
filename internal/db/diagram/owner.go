package diagram

import "github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

// owner is the column of a diagram, label or template that holds what it belongs to, and the owner's ID
func owner(scope thunderdome.DiagramScope) (string, string, error) {
	switch {
	case scope.ProjectID != "":
		return "project_id", scope.ProjectID, nil
	case scope.TeamID != "":
		return "team_id", scope.TeamID, nil
	case scope.DepartmentID != "":
		return "department_id", scope.DepartmentID, nil
	case scope.OrganizationID != "":
		return "organization_id", scope.OrganizationID, nil
	}

	return "", "", thunderdome.ErrDiagramNotFound
}
