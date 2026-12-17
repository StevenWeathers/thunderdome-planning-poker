package thunderdome

import "errors"

// Limits of importing reporting lines
const (
	OrganizationReportingImportMaxRows  = 2000
	OrganizationReportingImportMaxBytes = 1 << 20
	// OrganizationReportingSuggestionMax is the most suggested links that are listed
	OrganizationReportingSuggestionMax = 500
)

// Why a row of an import can't be saved
const (
	ImportUnknownPerson   = "UNKNOWN_PERSON"
	ImportUnknownRole     = "UNKNOWN_ROLE"
	ImportLeadWithoutRole = "LEAD_WITHOUT_ROLE"
	ImportMissingLead     = "MISSING_LEAD"
	ImportMissingLeadRole = "MISSING_LEAD_ROLE"
	ImportSelf            = "SELF"
	ImportLoop            = "LOOP"
	ImportSecondPrimary   = "SECOND_PRIMARY"
	ImportNotInDepartment = "NOT_IN_DEPARTMENT"
	ImportAmbiguousRole   = "AMBIGUOUS_ROLE"
)

var (
	ErrOrganizationImportInvalid = errors.New("ORGANIZATION_IMPORT_INVALID_FILE")
	ErrOrganizationImportTooMany = errors.New("ORGANIZATION_IMPORT_TOO_MANY_ROWS")
)

// OrganizationReportingRow is a line of the reporting lines file: a member, the roles they hold and one of their leads
type OrganizationReportingRow struct {
	// Row is the line of the file
	Row   int
	Email string
	Name  string
	// Roles are role names, the primary one first
	Roles     []string
	LeadEmail string
	LeadRole  string
	// Primary is whether this is the member's primary lead, nil when the file doesn't say
	Primary *bool
}

// OrganizationImportError is why a row of an import can't be saved
type OrganizationImportError struct {
	Row   int    `json:"row"`
	Code  string `json:"code"`
	Value string `json:"value"`
}

// OrganizationImportResult is what an import changes, or would change
type OrganizationImportResult struct {
	Rows int `json:"rows"`
	// RoleChanges is how many members have their roles changed
	RoleChanges    int                       `json:"roleChanges"`
	LinksAdded     int                       `json:"linksAdded"`
	PrimaryChanged int                       `json:"primaryChanged"`
	Errors         []OrganizationImportError `json:"errors"`
	// Applied is whether the changes were saved
	Applied bool `json:"applied"`
}

// OrganizationReportingSuggestion is a reporting line a team's admin suggests
type OrganizationReportingSuggestion struct {
	UserID   string `json:"userId"`
	UserName string `json:"userName"`
	LeadID   string `json:"leadId"`
	LeadName string `json:"leadName"`
	TeamName string `json:"teamName"`
}
