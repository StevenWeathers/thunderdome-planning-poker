package thunderdome

// OrganizationAttentionPlace is where something awaits an organization admin: the organization itself when neither ID
// is set, a department, or a team
type OrganizationAttentionPlace struct {
	// DepartmentID is the department itself, or that of a team in one
	DepartmentID string `json:"departmentId,omitempty"`
	TeamID       string `json:"teamId,omitempty"`
	Name         string `json:"name"`
	Count        int    `json:"count"`
}

// OrganizationAttentionMember is a member something awaits the admins about
type OrganizationAttentionMember struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// OrganizationAttention is what in an organization awaits its admins. Disabled members aren't counted as members.
type OrganizationAttention struct {
	// PendingInvites and ExpiredInvites are by where they were sent from, expired ones for as long as they are kept
	PendingInvites     []OrganizationAttentionPlace  `json:"pendingInvites"`
	ExpiredInvites     []OrganizationAttentionPlace  `json:"expiredInvites"`
	MembersWithoutTeam []OrganizationAttentionMember `json:"membersWithoutTeam"`
	TeamsWithoutAdmin  []OrganizationAttentionPlace  `json:"teamsWithoutAdmin"`
	// ExpiringCredentials counts the records that have expired or soon will, none while profiles are off
	ExpiringCredentials int `json:"expiringCredentials"`
	// Onboardings are the teams with checklists in progress
	Onboardings []OrganizationAttentionPlace `json:"onboardings"`
}
