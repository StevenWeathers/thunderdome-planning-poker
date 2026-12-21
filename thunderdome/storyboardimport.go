package thunderdome

import "errors"

// StoryboardImportMaxRows is the most stories one import adds
const StoryboardImportMaxRows = 1000

// StoryboardImportNameMaxLength is the longest a goal, column or story name may be
const StoryboardImportNameMaxLength = 256

// ErrStoryboardImportInvalid is returned when an import has no rows or too many
var ErrStoryboardImportInvalid = errors.New("STORYBOARD_IMPORT_INVALID")

// Import issue codes, which the UI words in the reader's language
const (
	StoryboardImportNameRequired     = "name_required"
	StoryboardImportNameTooLong      = "name_too_long"
	StoryboardImportPointsDropped    = "points_dropped"
	StoryboardImportColorUnknown     = "color_unknown"
	StoryboardImportLinkInvalid      = "link_invalid"
	StoryboardImportDueInvalid       = "due_invalid"
	StoryboardImportReleaseUnknown   = "release_unknown"
	StoryboardImportAssigneeUnknown  = "assignee_unknown"
	StoryboardImportLabelsDropped    = "labels_dropped"
	StoryboardImportCriteriaDropped  = "criteria_dropped"
	StoryboardImportLabelLimit       = "label_limit"
	StoryboardImportAssigneeAmbigous = "assignee_ambiguous"
	StoryboardImportActivityDropped  = "activity_dropped"
)

// StoryboardImportCriterion is an acceptance criterion of an imported story
type StoryboardImportCriterion struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

// StoryboardImportRow is one story to add, in the columns of the CSV export
type StoryboardImportRow struct {
	Goal     string                      `json:"goal"`
	Column   string                      `json:"column"`
	Story    string                      `json:"story"`
	Points   string                      `json:"points"`
	Closed   bool                        `json:"closed"`
	Color    string                      `json:"color"`
	Link     string                      `json:"link"`
	Release  string                      `json:"release"`
	Assignee string                      `json:"assignee"`
	Due      string                      `json:"due"`
	Labels   []string                    `json:"labels"`
	Criteria []StoryboardImportCriterion `json:"criteria"`
	// Activity is the activity of the column, empty when it is in none
	Activity string `json:"activity"`
}

// StoryboardImportIssue is something about a row of an import, by its position in the file
type StoryboardImportIssue struct {
	Row  int    `json:"row"`
	Code string `json:"code"`
}

// StoryboardImportResult is what an import added, or with a dry run would add. Errors stop it from being applied,
// warnings are values that were left out of a story.
type StoryboardImportResult struct {
	Applied  bool                    `json:"applied"`
	Goals    int                     `json:"goals"`
	Columns  int                     `json:"columns"`
	Stories  int                     `json:"stories"`
	Labels   int                     `json:"labels"`
	Errors   []StoryboardImportIssue `json:"errors"`
	Warnings []StoryboardImportIssue `json:"warnings"`
}
