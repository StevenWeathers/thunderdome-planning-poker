package thunderdome

// OrganizationTreePageSize is the most people of one branch of the org chart that are listed at once
const OrganizationTreePageSize = 100

// OrganizationTreeUnassigned names the branch of people without a reporting link
const OrganizationTreeUnassigned = "unassigned"

// OrganizationStructureSettings is how an organization uses roles and reporting lines
type OrganizationStructureSettings struct {
	Enabled bool `json:"enabled"`
	// TreeAdminsOnly limits the org chart to admins: members still see their own leads and direct reports, and
	// department admins their part of it
	TreeAdminsOnly bool `json:"treeAdminsOnly"`
}

// OrganizationTreeLead is someone a person reports to, or is supported by
type OrganizationTreeLead struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	RoleName string `json:"roleName"`
	// RoleKind is reporting or support
	RoleKind  string `json:"roleKind"`
	IsPrimary bool   `json:"isPrimary"`
	// Disabled is only set for those who manage members, as others aren't shown the line
	Disabled bool `json:"disabled,omitempty"`
}

// OrganizationTreeNode is a person in the org chart
type OrganizationTreeNode struct {
	DirectoryEntry
	// Roles are the names of the person's org roles, the primary one first
	Roles []string               `json:"roles"`
	Leads []OrganizationTreeLead `json:"leads"`
	// ReportCount is how many people under them in the chart can be opened
	ReportCount int `json:"reportCount"`
	// Secondary marks someone listed under a lead who isn't their primary one
	Secondary bool `json:"secondary"`
}

// OrganizationTreeBranch is a page of the people in one branch of the org chart
type OrganizationTreeBranch struct {
	Nodes []*OrganizationTreeNode `json:"nodes"`
	Total int                     `json:"total"`
	// UnassignedTotal is how many people have no reporting link, given with the top of the chart
	UnassignedTotal int `json:"unassignedTotal"`
}
