package thunderdome

import (
	"errors"
	"time"
)

// ItemExportMaxItems is the most work items one export holds, as exporting a whole project could be too large
const ItemExportMaxItems = 500

// ErrItemExportInvalid is returned when no items or too many are asked for
var ErrItemExportInvalid = errors.New("ITEM_EXPORT_INVALID")

// ExportedItem is a work item written out to a file, with names in place of IDs so that it reads on its own
type ExportedItem struct {
	Key   string `json:"key" xml:"key"`
	Type  string `json:"type" xml:"type"`
	Title string `json:"title" xml:"title"`
	// Description is HTML without its images
	Description    string `json:"description" xml:"description"`
	Status         string `json:"status" xml:"status"`
	StatusCategory string `json:"statusCategory" xml:"statusCategory"`
	Priority       string `json:"priority" xml:"priority"`
	// Approval is where a requirement is in its sign off, left out for other items
	Approval string `json:"approval,omitempty" xml:"approval,omitempty"`
	// TechDebt says the item is tech debt, DebtImpact and DebtEffort rate it and are empty when not rated
	TechDebt    bool   `json:"techDebt" xml:"techDebt"`
	DebtImpact  string `json:"debtImpact" xml:"debtImpact"`
	DebtEffort  string `json:"debtEffort" xml:"debtEffort"`
	StoryPoints string `json:"storyPoints" xml:"storyPoints"`
	// Score is what the project's scoring model gives the item, left out when it has none. The inputs are among the
	// custom fields.
	Score *float64 `json:"score,omitempty" xml:"score,omitempty"`
	// Solution, RabbitHoles, NoGos, Appetite and PitchState are what a pitch has, left out for other items. Its problem
	// is the description.
	Solution    string `json:"solution,omitempty" xml:"solution,omitempty"`
	RabbitHoles string `json:"rabbitHoles,omitempty" xml:"rabbitHoles,omitempty"`
	NoGos       string `json:"noGos,omitempty" xml:"noGos,omitempty"`
	Appetite    string `json:"appetite,omitempty" xml:"appetite,omitempty"`
	PitchState  string `json:"pitchState,omitempty" xml:"pitchState,omitempty"`
	// NiceToHave is set on a scope of a pitch that can be cut
	NiceToHave bool `json:"niceToHave,omitempty" xml:"niceToHave,omitempty"`
	// HillPosition is where the item is on the hill chart, 0 to 100
	HillPosition int `json:"hillPosition,omitempty" xml:"hillPosition,omitempty"`
	// ParentKey may name an item that isn't in the export
	ParentKey string   `json:"parentKey" xml:"parentKey"`
	Assignees []string `json:"assignees" xml:"assignees>assignee"`
	Reporter  string   `json:"reporter" xml:"reporter"`
	Labels    []string `json:"labels" xml:"labels>label"`
	Release   string   `json:"release" xml:"release"`
	Sprint    string   `json:"sprint" xml:"sprint"`
	Cooldown  string   `json:"cooldown" xml:"cooldown"`
	// StartDate and EndDate are YYYY-MM-DD, empty when not set
	StartDate             string     `json:"startDate" xml:"startDate"`
	EndDate               string     `json:"endDate" xml:"endDate"`
	ExternalReferenceID   string     `json:"externalReferenceId" xml:"externalReferenceId"`
	ExternalReferenceLink string     `json:"externalReferenceLink" xml:"externalReferenceLink"`
	CreatedAt             time.Time  `json:"createdAt" xml:"createdAt"`
	UpdatedAt             time.Time  `json:"updatedAt" xml:"updatedAt"`
	ArchivedAt            *time.Time `json:"archivedAt" xml:"archivedAt,omitempty"`
	// AcceptanceCriteria are the item's acceptance criteria in order, none for an item that has none
	AcceptanceCriteria []ExportedAcceptanceCriterion `json:"acceptanceCriteria" xml:"acceptanceCriteria>criterion"`
	// CustomFields has every custom field of the project, in order, with an empty value for those the item has none of
	CustomFields []ExportedCustomField `json:"customFields" xml:"customFields>customField"`
}

// ExportedAcceptanceCriterion is an acceptance criterion of an exported item, with who met it by name
type ExportedAcceptanceCriterion struct {
	Text  string     `json:"text" xml:"text"`
	Given string     `json:"given" xml:"given"`
	When  string     `json:"when" xml:"when"`
	Then  string     `json:"then" xml:"then"`
	Met   bool       `json:"met" xml:"met"`
	MetBy string     `json:"metBy" xml:"metBy"`
	MetAt *time.Time `json:"metAt" xml:"metAt,omitempty"`
}

// ExportedCustomField is the value an item holds for a custom field. A number is written as it is, a date as
// YYYY-MM-DD and a checkbox as true or false.
type ExportedCustomField struct {
	Name  string          `json:"name" xml:"name"`
	Type  CustomFieldType `json:"type" xml:"type"`
	Value string          `json:"value" xml:"value"`
}
