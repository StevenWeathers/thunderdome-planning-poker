package thunderdome

// AdminSearchMinLength is the fewest characters the administrator lists can be searched for
const AdminSearchMinLength = 3

// AdminUserInactiveDays are the idle periods administrators can filter users by
var AdminUserInactiveDays = []int{30, 90, 180, 365}

// AdminUserFilter narrows the administrator's list of registered users, the zero value leaves them all in
type AdminUserFilter struct {
	// Search is part of a name or email
	Search string
	// Disabled and Unverified keep only the users that are, or aren't, so. Nil keeps both
	Disabled   *bool
	Unverified *bool
	// InactiveDays keeps the users not active in that many days, 0 keeps all
	InactiveDays int
}

// AdminTeam is a team in the administrator's list, named along with what it belongs to
type AdminTeam struct {
	Team
	OrganizationName string `json:"organizationName,omitempty"`
	DepartmentName   string `json:"departmentName,omitempty"`
}
