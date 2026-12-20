package availabilityapi

import "github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

func organizationOwner(id string) thunderdome.ProjectOwnerFilter {
	return thunderdome.ProjectOwnerFilter{OrganizationID: id}
}

func departmentOwner(id string) thunderdome.ProjectOwnerFilter {
	return thunderdome.ProjectOwnerFilter{DepartmentID: id}
}

func teamOwner(id string) thunderdome.ProjectOwnerFilter {
	return thunderdome.ProjectOwnerFilter{TeamID: id}
}
