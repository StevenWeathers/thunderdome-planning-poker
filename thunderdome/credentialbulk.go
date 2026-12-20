package thunderdome

// Limits of the CSV imports of skills and certification records
const (
	ProfileImportMaxRows  = 2000
	ProfileImportMaxBytes = 1 << 20
)

// CredentialExpiringDays is how long before its expiry a record counts as expiring, the first reminder going then
const CredentialExpiringDays = 60

// Why a row of a skill or certification import can't be saved, besides those of the reporting lines import
const (
	ImportUnknownSkill = "UNKNOWN_SKILL"
	ImportLimit        = "LIMIT"
	ImportMissingName  = "MISSING_NAME"
)

// SkillImportRow is a line of the skill catalog file
type SkillImportRow struct {
	// Row is the line of the file
	Row      int
	Name     string
	Category string
}

// CredentialImportRow is a line of the certification records file
type CredentialImportRow struct {
	Row        int
	ExternalID string
	Email      string
	// Skills are the names of related catalog skills
	Skills []string
	Record MemberCredentialInput
}

// ProfileImportResult is what an import of skills or certification records changes, or would change
type ProfileImportResult struct {
	Rows  int `json:"rows"`
	Added int `json:"added"`
	// Updated is how many skills have their category changed, records are only ever added
	Updated int `json:"updated"`
	// Unchanged is how many rows are there already
	Unchanged int                       `json:"unchanged"`
	Errors    []OrganizationImportError `json:"errors"`
	// Applied is whether the changes were saved
	Applied bool `json:"applied"`
}

// CredentialExportRow is a certification record as an organization admin may export it
type CredentialExportRow struct {
	UserID     string
	ExternalID string
	Email      string
	Name       string
	Record     MemberCredentialInput
	Skills     []string
	Verified   bool
}

// ExpiringCredential is a record that has expired or soon will
type ExpiringCredential struct {
	ID         string `json:"id"`
	UserID     string `json:"userId"`
	UserName   string `json:"userName"`
	Name       string `json:"name"`
	Issuer     string `json:"issuer"`
	ExpiryDate string `json:"expiryDate"`
	Expired    bool   `json:"expired"`
	Verified   bool   `json:"verified"`
}
