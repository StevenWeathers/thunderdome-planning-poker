package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ProjectTemplateNameMaxLength is the most characters a template's name can have
	ProjectTemplateNameMaxLength = 60
	// ProjectTemplateMaxItems is the most sample work items a template holds, so that one small request can't make a
	// huge project
	ProjectTemplateMaxItems = 100
	// ProjectTemplateVersion is the version of the content saved with a template
	ProjectTemplateVersion = 1
)

var (
	// ErrProjectTemplateNotFound is returned when the owner has no such template, or it isn't offered to the project
	ErrProjectTemplateNotFound = errors.New("PROJECT_TEMPLATE_NOT_FOUND")
	// ErrProjectTemplateExists is returned when the owner already has a template with the name
	ErrProjectTemplateExists = errors.New("PROJECT_TEMPLATE_EXISTS")
	// ErrProjectTemplateInvalid is returned for a template that has no name or a name that is too long, or one made from
	// a project that isn't the owner's
	ErrProjectTemplateInvalid = errors.New("PROJECT_TEMPLATE_INVALID")
	// ErrProjectTemplateTooManyItems is returned when more work items would be kept than a template holds
	ErrProjectTemplateTooManyItems = errors.New("PROJECT_TEMPLATE_TOO_MANY_ITEMS")
	// ErrProjectTemplateSubscriptionRequired is returned when a project that isn't subscribed would start from a template
	ErrProjectTemplateSubscriptionRequired = errors.New("ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED")
)

// ProjectTemplate is the setup of a project saved to start other projects from. It belongs to the organization,
// department or team that owned the project it was made from, and to the projects created in it or below it.
type ProjectTemplate struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// ItemCount is how many sample work items it holds
	ItemCount int `json:"itemCount"`
	// DisabledFeatures are the project features it starts a project without
	DisabledFeatures []string `json:"disabledFeatures"`
	// Inherited templates belong to a parent of the scope listed
	Inherited bool      `json:"inherited"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ProjectTemplateInput is what a template is made, or replaced, from
type ProjectTemplateInput struct {
	Name string `json:"name"`
	// ItemIDs are the sample work items to keep, the project's unarchived ones when empty. The parents of those kept
	// are kept too.
	ItemIDs []string `json:"itemIds"`
}

// Normalize tidies the name
func (i *ProjectTemplateInput) Normalize() error {
	i.Name = strings.Join(strings.Fields(strings.ToValidUTF8(i.Name, "")), " ")
	if i.Name == "" || utf8.RuneCountInString(i.Name) > ProjectTemplateNameMaxLength {
		return ErrProjectTemplateInvalid
	}

	return i.NormalizeItems()
}

// NormalizeItems checks the sample work items asked for, which can't be more than a template holds
func (i *ProjectTemplateInput) NormalizeItems() error {
	if len(i.ItemIDs) > ProjectTemplateMaxItems {
		return ErrProjectTemplateTooManyItems
	}

	return nil
}

// ProjectTemplateContent is what a template holds, a snapshot of the project it was made from. Entries of the types,
// statuses and priorities are named by their key, so that they are found again in the project made from it.
type ProjectTemplateContent struct {
	Version          int                `json:"version"`
	DisabledFeatures []string           `json:"disabledFeatures"`
	Board            TemplateBoard      `json:"board"`
	Automation       TemplateAutomation `json:"automation"`
	// SprintWeeks is left out by templates made before projects had a sprint length
	SprintWeeks int `json:"sprintWeeks,omitempty"`
	// CycleWeeks is left out by templates made before projects had a cycle length
	CycleWeeks    int `json:"cycleWeeks,omitempty"`
	CooldownWeeks int `json:"cooldownWeeks,omitempty"`
	// BigAppetiteWeeks and SmallAppetiteWeeks are how long the appetites of pitches are
	BigAppetiteWeeks   int                    `json:"bigAppetiteWeeks,omitempty"`
	SmallAppetiteWeeks int                    `json:"smallAppetiteWeeks,omitempty"`
	Labels             []ProjectLabelInput    `json:"labels"`
	ItemTemplates      []TemplateItemTemplate `json:"itemTemplates"`
	// SharedViews are the project's shared saved views, with the filters that fit another project
	SharedViews []TemplateView `json:"sharedViews"`
	// The entries the project made for itself
	Types      []TemplateLookup `json:"types"`
	Statuses   []TemplateLookup `json:"statuses"`
	Priorities []TemplateLookup `json:"priorities"`
	// The keys of the entries the project hides for itself
	Hidden     TemplateHidden     `json:"hidden"`
	Workflows  []TemplateWorkflow `json:"workflows"`
	Definition TemplateDefinition `json:"definition"`
	// Scoring is how the project scored its items, left out when it did not
	Scoring *TemplateScoring `json:"scoring,omitempty"`
	Items   []TemplateItem   `json:"items"`
	// TestFolders and TestCases are the project's tests, without images and files
	TestFolders []TemplateTestFolder `json:"testFolders,omitempty"`
	TestCases   []TemplateTestCase   `json:"testCases,omitempty"`
}

// TemplateTestFolder is a test folder. Parent is the Ref of the folder it is in, 0 for none, and parents come first.
type TemplateTestFolder struct {
	Ref    int    `json:"ref"`
	Parent int    `json:"parent"`
	Name   string `json:"name"`
}

// TemplateTestCase is the text of a test case. Folder is the Ref of its folder, 0 for the top level.
type TemplateTestCase struct {
	Folder        int        `json:"folder"`
	Title         string     `json:"title"`
	Preconditions string     `json:"preconditions"`
	Steps         []TestStep `json:"steps"`
	Priority      string     `json:"priority"`
	Labels        []string   `json:"labels"`
}

// TemplateBoard is how the project's board was set up. Limits are by category, or by status as "status:<key>".
type TemplateBoard struct {
	ColumnMode        string         `json:"columnMode"`
	HideDoneAfterDays *int           `json:"hideDoneAfterDays"`
	BlockFullColumns  bool           `json:"blockFullColumns"`
	BacklogStatuses   []string       `json:"backlogStatuses"`
	Limits            map[string]int `json:"limits"`
}

// TemplateAutomation is what the project did on its own, without the person new work was assigned to
type TemplateAutomation struct {
	ArchiveDoneAfterDays *int `json:"archiveDoneAfterDays"`
	CloseParentWhenDone  bool `json:"closeParentWhenDone"`
}

// TemplateLookup is a type, status or priority a project made for itself
type TemplateLookup struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Color        string `json:"color"`
	SortOrder    int    `json:"sortOrder"`
	Category     string `json:"category"`
	NotDelivered bool   `json:"notDelivered"`
}

// TemplateHidden are the keys of the entries a project hides
type TemplateHidden struct {
	Types      []string `json:"types"`
	Statuses   []string `json:"statuses"`
	Priorities []string `json:"priorities"`
}

// TemplateWorkflow is the rules a project set for an item type
type TemplateWorkflow struct {
	Type         string                `json:"type"`
	Transitions  []TemplateTransition  `json:"transitions"`
	Requirements []TemplateRequirement `json:"requirements"`
}

// TemplateTransition says an item can move from one status to another
type TemplateTransition struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// TemplateRequirement lists the fields an item needs to enter a status
type TemplateRequirement struct {
	Status string   `json:"status"`
	Fields []string `json:"fields"`
}

// TemplateView is a shared saved view. Its type, status and priority filters hold the keys of the entries.
type TemplateView struct {
	Name    string            `json:"name"`
	Filters map[string]string `json:"filters"`
}

// TemplateItemTemplate is an item template of the project, which refers to its type and priority by key
type TemplateItemTemplate struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Priority    string   `json:"priority"`
	TitlePrefix string   `json:"titlePrefix"`
	Description string   `json:"description"`
	Labels      []string `json:"labels"`
	StoryPoints string   `json:"storyPoints"`
	SubItems    []string `json:"subItems"`
	Checklist   []string `json:"checklist"`
	// AcceptanceCriteria are the acceptance criteria a new item starts with
	AcceptanceCriteria []ItemAcceptanceCriterionInput `json:"acceptanceCriteria,omitempty"`
	IsForm             bool                           `json:"isForm"`
	FormIntro          string                         `json:"formIntro"`
	FormFields         []string                       `json:"formFields"`
}

// TemplateItem is a sample work item. Parent is the Ref of the item above it, 0 for none, and parents come first.
type TemplateItem struct {
	Ref                   int      `json:"ref"`
	Parent                int      `json:"parent"`
	Title                 string   `json:"title"`
	Description           string   `json:"description"`
	Type                  string   `json:"type"`
	Status                string   `json:"status"`
	Priority              string   `json:"priority"`
	StoryPoints           string   `json:"storyPoints"`
	OriginalEstimateHours float64  `json:"originalEstimateHours"`
	Labels                []string `json:"labels"`
	// Solution, RabbitHoles, NoGos and Appetite are what a pitch has beside its description
	Solution    string `json:"solution,omitempty"`
	RabbitHoles string `json:"rabbitHoles,omitempty"`
	NoGos       string `json:"noGos,omitempty"`
	Appetite    string `json:"appetite,omitempty"`
	// NiceToHave is set on a scope of a pitch that can be cut
	NiceToHave bool `json:"niceToHave,omitempty"`
}

// TemplateDefinition is the criteria and rules of a project's definitions of done and ready
type TemplateDefinition struct {
	Criteria []TemplateCriterion `json:"criteria"`
	Rules    []TemplateRule      `json:"rules"`
}

// TemplateCriterion is a criterion, with the key of the item type it is for, empty for every type
type TemplateCriterion struct {
	Kind string `json:"kind"`
	Type string `json:"type"`
	Text string `json:"text"`
}

// TemplateRule is a rule of a definition, with the key of the status it is for when it is for one
type TemplateRule struct {
	Kind   string `json:"kind"`
	Status string `json:"status"`
	Mode   string `json:"mode"`
}
