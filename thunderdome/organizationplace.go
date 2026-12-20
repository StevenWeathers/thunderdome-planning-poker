package thunderdome

// OrganizationPlaceGroup is a department or team someone is a member of
type OrganizationPlaceGroup struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
	// LogoVersion is when the logo was uploaded in milliseconds, 0 when there is none
	LogoVersion int64 `json:"logoVersion"`
	// DepartmentID is the department of a team that is in one
	DepartmentID string `json:"departmentId,omitempty"`
}

// OrganizationPlace is where someone fits in an organization
type OrganizationPlace struct {
	Departments []OrganizationPlaceGroup `json:"departments"`
	Teams       []OrganizationPlaceGroup `json:"teams"`
	// Managers are who they report to, the primary one first. Support roles, such as mentors, are left out.
	Managers []OrganizationTreeLead `json:"managers"`
	Reports  []MemberProfileReport  `json:"reports"`
}
