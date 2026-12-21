package thunderdome

import "time"

// AdminUserMembership is an organization, department, team or project a user belongs to, as app admins see it
type AdminUserMembership struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
	// Disabled is whether the membership grants nothing, whether disabled itself or by a disable higher up
	Disabled bool `json:"disabled"`
	// The parents are empty where there is none
	OrganizationID   string `json:"organizationId"`
	OrganizationName string `json:"organizationName"`
	DepartmentID     string `json:"departmentId"`
	DepartmentName   string `json:"departmentName"`
	TeamID           string `json:"teamId"`
	TeamName         string `json:"teamName"`
}

// AdminUserMemberships is everything a user belongs to, including disabled memberships
type AdminUserMemberships struct {
	Organizations []*AdminUserMembership `json:"organizations"`
	Departments   []*AdminUserMembership `json:"departments"`
	Teams         []*AdminUserMembership `json:"teams"`
	Projects      []*AdminUserMembership `json:"projects"`
}

// AdminUserSupportTicket is one of a user's support tickets in a list, without what was written in it
type AdminUserSupportTicket struct {
	ID             string     `json:"id"`
	CreatedAt      time.Time  `json:"createdAt"`
	AssignedTo     *string    `json:"assignedTo"`
	AssignedToName string     `json:"assignedToName"`
	ResolvedAt     *time.Time `json:"resolvedAt"`
}
