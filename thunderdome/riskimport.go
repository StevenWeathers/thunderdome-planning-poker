package thunderdome

import "errors"

// Why a row of a risk file wasn't imported
const (
	RiskImportMissingTitle   = "MISSING_TITLE"
	RiskImportInvalidValue   = "INVALID_VALUE"
	RiskImportUnknownOwner   = "UNKNOWN_OWNER"
	RiskImportAmbiguousOwner = "AMBIGUOUS_OWNER"
	RiskImportUnknownLabel   = "UNKNOWN_LABEL"
	RiskImportLimitReached   = "LIMIT_REACHED"
)

var (
	// ErrRiskImportInvalid is a file that isn't CSV with the columns a risk needs
	ErrRiskImportInvalid = errors.New("RISK_IMPORT_INVALID")
	// ErrRiskImportTooMany is a file with more risks than a register holds
	ErrRiskImportTooMany = errors.New("RISK_IMPORT_TOO_MANY")
)

// RiskImportRow is a risk as a file has it, not yet checked
type RiskImportRow struct {
	// Row is the line of the file it starts on
	Row            int
	Title          string
	Description    string
	Likelihood     string
	Impact         string
	Response       string
	MitigationPlan string
	// Owner is the name of who owns it
	Owner      string
	ReviewDate string
	// Status is Closed for a closed risk, anything else for an open one
	Status string
	// Labels are the names of its labels
	Labels []string
}

// RiskImportError is a row that wasn't imported
type RiskImportError struct {
	Row int `json:"row"`
	// Code is why
	Code string `json:"code"`
	// Value is the column or the name at fault
	Value string `json:"value,omitempty"`
} //	@name	thunderdome.RiskImportError

// RiskImportResult is what an import did
type RiskImportResult struct {
	Imported int               `json:"imported"`
	Errors   []RiskImportError `json:"errors"`
} //	@name	thunderdome.RiskImportResult
