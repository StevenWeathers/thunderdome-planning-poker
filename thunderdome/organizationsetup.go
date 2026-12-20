package thunderdome

// OrganizationSetup is how far the setting up of an organization has got, worked out from what it has
type OrganizationSetup struct {
	Departments bool `json:"departments"`
	Teams       bool `json:"teams"`
	// Invites is true once someone has been invited or has joined
	Invites bool `json:"invites"`
	// SSO is true while single sign on is switched on
	SSO bool `json:"sso"`
	// Roles is true once there is a role beyond those it started with, or a member holds one
	Roles bool `json:"roles"`
	// StructureEnabled tells whether the organization uses roles at all
	StructureEnabled bool `json:"structureEnabled"`
	// Dismissed is true once an admin has put the checklist away
	Dismissed bool `json:"dismissed"`
}
