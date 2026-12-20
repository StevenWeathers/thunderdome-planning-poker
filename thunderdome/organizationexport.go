package thunderdome

import "errors"

// ErrOrganizationNotFound is returned when there is no organization by the ID
var ErrOrganizationNotFound = errors.New("ORGANIZATION_NOT_FOUND")

// ErrOrganizationExportBusy is returned while the people of an organization are already being exported
var ErrOrganizationExportBusy = errors.New("ORGANIZATION_EXPORT_BUSY")

// OrganizationPeople is who is in an organization and where they sit, as its admins see it. Guests are left out.
type OrganizationPeople struct {
	// StructureEnabled and ProfilesEnabled say whether what depends on them was read
	StructureEnabled bool
	ProfilesEnabled  bool
	// ContactFields are the names of the contact and about fields, in the order admins gave them
	ContactFields  []string
	Members        []*OrganizationPerson
	Teams          []OrganizationPersonTeam
	ReportingLines []OrganizationPersonLead
	Skills         []OrganizationPersonSkill
	Certifications []CredentialExportRow
}

// OrganizationPersonRef identifies a person in each of the files of an export
type OrganizationPersonRef struct {
	UserID     string
	Name       string
	Email      string
	ExternalID string
}

// OrganizationPerson is a member of an organization
type OrganizationPerson struct {
	OrganizationPersonRef
	Disabled bool
	Role     string
	// Roles are organization role names, the primary one first
	Roles      []string
	JobTitle   string
	StartDate  string
	Bio        string
	AskMeAbout string
	// Contacts are values by the name of their field
	Contacts map[string]string
}

// OrganizationPersonTeam is someone's membership of a department or a team. They need not be a member of the
// organization.
type OrganizationPersonTeam struct {
	OrganizationPersonRef
	OrganizationMember bool
	Department         string
	// Team is empty for a membership of the department itself
	Team     string
	Role     string
	Disabled bool
}

// OrganizationPersonLead is a reporting line in place
type OrganizationPersonLead struct {
	Person   OrganizationPersonRef
	Lead     OrganizationPersonRef
	LeadRole string
	// Primary is whether this is their primary lead, nil for a role that only supports
	Primary *bool
}

// OrganizationPersonSkill is a skill on a member's profile
type OrganizationPersonSkill struct {
	OrganizationPersonRef
	Skill    string
	Level    string
	Mentor   bool
	Learning bool
}
