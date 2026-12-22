package thunderdome

import (
	"errors"
	"math"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ItemLookupNameMaxLength is the longest name of an item type, status or priority
	ItemLookupNameMaxLength = 50
	// ItemTitleMaxLength is the longest work item title
	ItemTitleMaxLength = 255
	// ItemStoryPointsMaxLength is the longest story points value
	ItemStoryPointsMaxLength = 8
	// ItemExternalIDMaxLength is the longest external reference ID
	ItemExternalIDMaxLength = 100
	// ItemExternalLinkMaxLength is the longest external reference link
	ItemExternalLinkMaxLength = 2048
	// ItemMaxAssignees is the most people a work item can be assigned to
	ItemMaxAssignees = 20
	// ItemMaxLabels is the most labels a work item can have
	ItemMaxLabels = 10
	// ItemLabelMaxLength is the longest label
	ItemLabelMaxLength = 50
	// ItemMaxMentions is the most people one description or comment notifies by mentioning
	ItemMaxMentions = 50
	// ItemReporterSearchLimit is the most people one search for a reporter returns
	ItemReporterSearchLimit = 20
	// ItemBulkMaxItems is the most work items one request changes at once
	ItemBulkMaxItems = 500
	// ItemOriginalEstimateMaxHours is the most hours an item's original estimate can be
	ItemOriginalEstimateMaxHours = 1000
)

// The hierarchy levels of item types, an item's parent is exactly one level above it
const (
	ItemLevelEpic     = 0
	ItemLevelStandard = 1
	ItemLevelSubTask  = 2
)

// The categories every item status belongs to
const (
	ItemCategoryToDo       = "todo"
	ItemCategoryInProgress = "in_progress"
	ItemCategoryDone       = "done"
)

var itemCategories = []string{ItemCategoryToDo, ItemCategoryInProgress, ItemCategoryDone}

// ItemColors are the colors an item type, status or priority can have
var ItemColors = []string{
	"red", "orange", "amber", "yellow", "lime", "green", "emerald", "teal", "cyan", "sky", "blue", "indigo", "violet",
	"purple", "fuchsia", "pink", "rose",
}

var (
	// ErrItemLookupNotFound is returned when the scope has no such type, status or priority
	ErrItemLookupNotFound = errors.New("ITEM_LOOKUP_NOT_FOUND")
	// ErrItemLookupInvalid is returned when a type, status or priority has a bad name, color or category
	ErrItemLookupInvalid = errors.New("ITEM_LOOKUP_INVALID")
	// ErrItemLookupExists is returned when the name is already used here or by a parent
	ErrItemLookupExists = errors.New("ITEM_LOOKUP_EXISTS")
	// ErrItemPriorityLevelExists is returned when another priority of the scope has the same level
	ErrItemPriorityLevelExists = errors.New("ITEM_PRIORITY_LEVEL_EXISTS")
	// ErrItemLookupInUse is returned when deleting a type, status or priority work items use
	ErrItemLookupInUse = errors.New("ITEM_LOOKUP_IN_USE")
	// ErrItemLookupRequired is returned when a change would leave no standard type, open status or final status
	ErrItemLookupRequired = errors.New("ITEM_LOOKUP_REQUIRED")

	// ErrItemLocked is returned when someone else is in the middle of dragging the work item
	ErrItemLocked = errors.New("ITEM_LOCKED")
	// ErrItemNotFound is returned when the project has no such work item
	ErrItemNotFound = errors.New("ITEM_NOT_FOUND")
	// ErrItemInvalid is returned when a work item field is missing or too long
	ErrItemInvalid = errors.New("ITEM_INVALID")
	// ErrItemDatesInvalid is returned when a date can't be read or the end is before the start
	ErrItemDatesInvalid = errors.New("ITEM_DATES_INVALID")
	// ErrItemLinkInvalid is returned when the external reference link isn't a web address
	ErrItemLinkInvalid = errors.New("ITEM_LINK_INVALID")
	// ErrItemTypeUnavailable is returned when the project doesn't offer the type
	ErrItemTypeUnavailable = errors.New("ITEM_TYPE_UNAVAILABLE")
	// ErrItemStatusUnavailable is returned when the project doesn't offer the status
	ErrItemStatusUnavailable = errors.New("ITEM_STATUS_UNAVAILABLE")
	// ErrItemPriorityUnavailable is returned when the project doesn't offer the priority
	ErrItemPriorityUnavailable = errors.New("ITEM_PRIORITY_UNAVAILABLE")
	// ErrItemParentInvalid is returned when the parent isn't an item of the project one level up
	ErrItemParentInvalid = errors.New("ITEM_PARENT_INVALID")
	// ErrItemChildrenInvalid is returned when a type change would leave children at the wrong level
	ErrItemChildrenInvalid = errors.New("ITEM_CHILDREN_INVALID")
	// ErrItemAssigneeInvalid is returned when an assignee has no access to the project
	ErrItemAssigneeInvalid = errors.New("ITEM_ASSIGNEE_INVALID")
	// ErrItemLabelInvalid is returned when a label is too long or there are too many
	ErrItemLabelInvalid = errors.New("ITEM_LABEL_INVALID")
	// ErrItemReporterInvalid is returned when the session user can't name that person as reporter
	ErrItemReporterInvalid = errors.New("ITEM_REPORTER_INVALID")
	// ErrItemArchived is returned when changing an archived work item, which must be restored first
	ErrItemArchived = errors.New("ITEM_ARCHIVED")
	// ErrItemParentArchived is returned when restoring a work item whose parent is still archived
	ErrItemParentArchived = errors.New("ITEM_PARENT_ARCHIVED")
	// ErrItemRankInvalid is returned when the items to rank between aren't neighbors of the project
	ErrItemRankInvalid = errors.New("ITEM_RANK_INVALID")
	// ErrItemDeleteForbidden is returned when someone other than the creator or a project admin deletes an item
	ErrItemDeleteForbidden = errors.New("ITEM_DELETE_FORBIDDEN")
	// ErrProjectItemLookupsUnavailable is returned when moving a project away from entries its items use
	ErrProjectItemLookupsUnavailable = errors.New("PROJECT_ITEM_LOOKUPS_UNAVAILABLE")
)

// ItemLookupKind is one of the lists work items pick values from
type ItemLookupKind string

const (
	ItemLookupType     ItemLookupKind = "type"
	ItemLookupStatus   ItemLookupKind = "status"
	ItemLookupPriority ItemLookupKind = "priority"
)

// ItemScope names the organization, department, team or project that owns or offers item lookups. Only the most
// specific ID is needed, its parents are looked up. A project's parents are its owner and the owner's parents.
type ItemScope struct {
	OrganizationID string
	DepartmentID   string
	TeamID         string
	ProjectID      string
}

// ItemLookup is an item type, status or priority
type ItemLookup struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Key identifies the entry within its owner, global entries are translated by it
	Key         string `json:"key"`
	Description string `json:"description"`
	Color       string `json:"color"`
	// SortOrder is a status's position or a priority's level, lower comes first
	SortOrder int `json:"sortOrder"`
	// Category is a status's: todo, in_progress or done. Empty for types and priorities
	Category string `json:"category"`
	// NotDelivered is set on a done status that closes work without delivering it, such as Canceled. Reports and
	// progress leave such work out.
	NotDelivered bool `json:"notDelivered"`
	// HierarchyLevel is a type's level: 0 epic, 1 standard, 2 sub-task
	HierarchyLevel int `json:"hierarchyLevel"`
	// IsIncident is set on the type incidents are made with
	IsIncident bool `json:"isIncident"`
	// IsPitch is set on the type pitches are made with
	IsPitch bool `json:"isPitch"`
	// IsRequirement is set on the type requirements are made with
	IsRequirement bool `json:"isRequirement"`
	IsGlobal      bool `json:"isGlobal"`
	// Inherited entries belong to a parent of the scope listed, or are global
	Inherited bool `json:"inherited"`
	// Hidden entries are not offered for new use
	Hidden bool `json:"hidden"`
	// HiddenByParent entries can't be shown again by the scope listed
	HiddenByParent bool `json:"hiddenByParent"`
}

// ItemLookups are the types, statuses and priorities of a scope, including hidden ones
type ItemLookups struct {
	Types      []*ItemLookup `json:"types"`
	Statuses   []*ItemLookup `json:"statuses"`
	Priorities []*ItemLookup `json:"priorities"`
	// CustomFields are the custom fields the scope has, which its settings offer to a workflow. Only a scope's own
	// lookups include them.
	CustomFields []*CustomField `json:"customFields,omitempty"`
}

// ItemAssignee is a person a work item is assigned to, or could be
type ItemAssignee struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	GravatarHash string `json:"gravatarHash"`
	PictureURL   string `json:"pictureUrl"`
	// Disabled is set while the person is disabled in what owns the project
	Disabled bool `json:"disabled,omitempty"`
}

// EpicTimeline is what the project timeline draws on the epics of a project, by item ID
type EpicTimeline struct {
	// Progress counts the work directly under an epic, left out for epics with none
	Progress map[string]*ItemProgress `json:"progress"`
	// BlockedBy lists the epics that block an epic
	BlockedBy map[string][]string `json:"blockedBy"`
}

// ItemProgress counts a group of work items, such as a release's, by the category of their status
type ItemProgress struct {
	ToDo       int `json:"toDo"`
	InProgress int `json:"inProgress"`
	Done       int `json:"done"`
	// Points adds up the story points that are numbers, DonePoints those of finished items
	Points     float64 `json:"points"`
	DonePoints float64 `json:"donePoints"`
	// Unestimated is how many items have no story points that are a number
	Unestimated int `json:"unestimated"`
}

// Item is a work item of a project
type Item struct {
	ID          string  `json:"id"`
	ProjectID   string  `json:"projectId"`
	ParentID    *string `json:"parentId"`
	ParentKey   string  `json:"parentKey"`
	ParentTitle string  `json:"parentTitle"`
	ItemKey     string  `json:"itemKey"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	TypeID      string  `json:"typeId"`
	StatusID    string  `json:"statusId"`
	PriorityID  *string `json:"priorityId"`
	StoryPoints string  `json:"storyPoints"`
	// OriginalEstimateHours is how long the work was first expected to take, 0 when nobody estimated it
	OriginalEstimateHours float64 `json:"originalEstimateHours"`
	// Rank orders the items of a project, compare byte by byte
	Rank string `json:"rank"`
	// StartDate and EndDate are YYYY-MM-DD, empty when not set
	StartDate             string          `json:"startDate"`
	EndDate               string          `json:"endDate"`
	CreatedBy             *string         `json:"createdBy"`
	ExternalReferenceID   string          `json:"externalReferenceId"`
	ExternalReferenceLink string          `json:"externalReferenceLink"`
	Assignees             []*ItemAssignee `json:"assignees"`
	// Skills are the catalog skills the item needs, only given for a single item
	Skills []*ItemSkill `json:"skills,omitempty"`
	// Reporter is who raised the item, nil when their account is gone
	Reporter *ItemAssignee `json:"reporter"`
	// ImportedReporter and ImportedAssignee are the names written on the issue an item was imported from, for people
	// who have no account here. They can't be notified or filtered by.
	ImportedReporter string   `json:"importedReporter"`
	ImportedAssignee string   `json:"importedAssignee"`
	Labels           []string `json:"labels"`
	// ReleaseID is the release the item is in, nil when in none
	ReleaseID   *string `json:"releaseId"`
	ReleaseName string  `json:"releaseName"`
	// SprintID is the sprint the item is in, nil when in none
	SprintID   *string `json:"sprintId"`
	SprintName string  `json:"sprintName"`
	// CooldownSprintID is the sprint whose cooldown the item is in, nil when in none. An item is in a sprint or a
	// cooldown, never both.
	CooldownSprintID   *string `json:"cooldownSprintId"`
	CooldownSprintName string  `json:"cooldownSprintName"`
	// ApprovalStatus is where a requirement is in its sign off, empty when it has no reviewers, and ApprovalChanged
	// whether it was changed since it was approved
	ApprovalStatus  string `json:"approvalStatus"`
	ApprovalChanged bool   `json:"approvalChanged"`
	// Flag says the item needs attention and why, nil when it isn't flagged
	Flag *ItemFlag `json:"flag"`
	// TechDebt says the work pays down tech debt, with how much the debt hurts and how much work it takes to pay down,
	// ratings that are empty when not rated. TechDebtAt is when it was flagged.
	TechDebt   bool       `json:"techDebt"`
	TechDebtAt *time.Time `json:"techDebtAt"`
	DebtImpact string     `json:"debtImpact"`
	DebtEffort string     `json:"debtEffort"`
	// Score is what the project's scoring model gives the item, empty when the project has no model or the item lacks
	// an input of it
	Score *float64 `json:"score"`
	// CustomFields holds the values of the organization's custom fields that are set, by field ID
	CustomFields map[string]any `json:"customFields"`
	// ChecklistTotal and ChecklistDone count the entries of the item's checklist, and those that are checked
	ChecklistTotal int `json:"checklistTotal"`
	ChecklistDone  int `json:"checklistDone"`
	// AcceptanceTotal and AcceptanceMet count the item's acceptance criteria, and those that are met
	AcceptanceTotal int `json:"acceptanceTotal"`
	AcceptanceMet   int `json:"acceptanceMet"`
	// ArchivedAt is set while the item is archived: kept with its history, but out of the way and read only
	ArchivedAt *time.Time `json:"archivedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
	// Pitch is what a pitch has beside its description, left out for other items. Lists leave its texts empty.
	Pitch *ItemPitch `json:"pitch,omitempty"`
	// NiceToHave is set on a scope of a pitch that can be cut
	NiceToHave bool `json:"niceToHave"`
	// HillPosition is where the item's dot was last put on the hill chart, 0 to 100
	HillPosition int `json:"hillPosition,omitempty"`
}

// The stages unstarted work goes through
const (
	// ItemStageBacklog is work in one of the project's backlog statuses
	ItemStageBacklog = "backlog"
	// ItemStageReady is the rest of the work still to do
	ItemStageReady = "ready"
)

// ItemInput holds the values a work item is created or updated with
type ItemInput struct {
	ParentID    string
	Title       string
	Description string
	TypeID      string
	// StatusID may be empty to take the first status offered when creating, or keep the current one when updating
	StatusID    string
	PriorityID  string
	StoryPoints string
	// OriginalEstimateHours is 0 for none, and at most ItemOriginalEstimateMaxHours with two decimals
	OriginalEstimateHours float64
	// TechDebt flags the work as paying down tech debt. DebtImpact and DebtEffort rate it, a rating of an item that
	// isn't tech debt is dropped.
	TechDebt              bool
	DebtImpact            string
	DebtEffort            string
	StartDate             string
	EndDate               string
	ExternalReferenceID   string
	ExternalReferenceLink string
	AssigneeIDs           []string
	// SkillIDs are the catalog skills the item needs, nil to keep those it has
	SkillIDs *[]string
	// ReporterID may be empty to name whoever creates the item, or keep the current reporter when updating
	ReporterID string
	Labels     []string
	// ReleaseID is nil to keep the current release, or when creating to take the parent's if it is upcoming. Empty puts
	// the item in none.
	ReleaseID *string
	// SprintID is kept, inherited or cleared as ReleaseID is, a new item taking its parent's sprint unless completed
	SprintID *string
	// CooldownSprintID is kept when nil. Naming a sprint's cooldown takes the item out of its sprint.
	CooldownSprintID *string
	// ActorID is who is saving, which decides who they may name as reporter
	ActorID string
	// ActorIsAdmin is set for global admins
	ActorIsAdmin bool
	// ActorIsProjectAdmin is set for project and global admins, who may take an item out of a released release
	ActorIsProjectAdmin bool
	// SkipDefaultAssignee keeps a new item from being given the project's default assignee, for a copy of an item
	SkipDefaultAssignee bool
	// TemplateID is the item template a new item is made from, which adds its sub-items. Only creating reads it.
	TemplateID string
	// CustomFields are the values of the custom fields a new item is given, by field ID, which creating checks against
	// the project's fields. Updating ignores them.
	CustomFields map[string]any
}

// ItemPatch changes some of a work item's fields, the nil ones stay as they are
type ItemPatch struct {
	ParentID, Title, Description, TypeID, StatusID, PriorityID, StoryPoints *string
	StartDate, EndDate, ExternalReferenceID, ExternalReferenceLink          *string
	ReporterID, ReleaseID, SprintID, CooldownSprintID                       *string
	AssigneeIDs, Labels, SkillIDs                                           *[]string
	// OriginalEstimateHours is 0 to clear the estimate
	OriginalEstimateHours *float64
	// TechDebt, DebtImpact and DebtEffort are as in ItemInput
	TechDebt               *bool
	DebtImpact, DebtEffort *string
	// ActorID is who is saving, as in ItemInput
	ActorID             string
	ActorIsAdmin        bool
	ActorIsProjectAdmin bool
}

// Apply puts the changed fields over the item's current values
func (p ItemPatch) Apply(in *ItemInput) {
	set := func(target *string, value *string) {
		if value != nil {
			*target = *value
		}
	}
	set(&in.ParentID, p.ParentID)
	set(&in.Title, p.Title)
	set(&in.Description, p.Description)
	set(&in.TypeID, p.TypeID)
	set(&in.StatusID, p.StatusID)
	set(&in.PriorityID, p.PriorityID)
	set(&in.StoryPoints, p.StoryPoints)
	set(&in.StartDate, p.StartDate)
	set(&in.EndDate, p.EndDate)
	set(&in.ExternalReferenceID, p.ExternalReferenceID)
	set(&in.ExternalReferenceLink, p.ExternalReferenceLink)
	set(&in.ReporterID, p.ReporterID)
	if p.OriginalEstimateHours != nil {
		in.OriginalEstimateHours = *p.OriginalEstimateHours
	}
	set(&in.DebtImpact, p.DebtImpact)
	set(&in.DebtEffort, p.DebtEffort)
	if p.TechDebt != nil {
		in.TechDebt = *p.TechDebt
	}
	if p.ReleaseID != nil {
		in.ReleaseID = p.ReleaseID
	}
	if p.SprintID != nil {
		in.SprintID = p.SprintID
	}
	if p.CooldownSprintID != nil {
		in.CooldownSprintID = p.CooldownSprintID
	}
	if p.AssigneeIDs != nil {
		in.AssigneeIDs = *p.AssigneeIDs
	}
	if p.SkillIDs != nil {
		in.SkillIDs = p.SkillIDs
	}
	if p.Labels != nil {
		in.Labels = *p.Labels
	}
	in.ActorID, in.ActorIsAdmin, in.ActorIsProjectAdmin = p.ActorID, p.ActorIsAdmin, p.ActorIsProjectAdmin
}

// ItemBulkChange is what to do to several work items at once, the nil and empty values leave them as they are
type ItemBulkChange struct {
	StatusID *string
	// ReleaseID and SprintID are empty to take the items out of their release or sprint
	ReleaseID *string
	SprintID  *string
	// CooldownSprintID is empty to take the items out of their cooldown
	CooldownSprintID *string
	// AssigneeIDs replaces the assignees, empty unassigns everyone
	AssigneeIDs *[]string
	// TypeID is the type to give the items, which must fit where each sits in its hierarchy
	TypeID *string
	// PriorityID and ParentID are empty to take the priority or parent off the items
	PriorityID *string
	ParentID   *string
	// StartDate and EndDate are YYYY-MM-DD, empty to clear them
	StartDate *string
	EndDate   *string
	// OriginalEstimateHours is 0 to clear the estimates
	OriginalEstimateHours *float64
	// TechDebt flags or unflags the items, DebtImpact and DebtEffort rate those that are flagged, empty to clear
	TechDebt               *bool
	DebtImpact, DebtEffort *string
	// CustomFields are the values to set by field ID, a nil value clearing the field. The others stay as they are.
	CustomFields map[string]any
	// AddLabels and RemoveLabels change the labels each item has, keeping the others
	AddLabels    []string
	RemoveLabels []string
	// Archive archives the items and those under them, after any other changes
	Archive bool
	// ActorID is who is saving, as in ItemInput
	ActorID             string
	ActorIsAdmin        bool
	ActorIsProjectAdmin bool
}

// Edits gets whether any field of the items is to change
func (c ItemBulkChange) Edits() bool {
	return c.StatusID != nil || c.ReleaseID != nil || c.SprintID != nil || c.CooldownSprintID != nil || c.AssigneeIDs != nil || c.TypeID != nil ||
		c.PriorityID != nil || c.ParentID != nil || c.StartDate != nil || c.EndDate != nil ||
		c.OriginalEstimateHours != nil || c.TechDebt != nil || c.DebtImpact != nil || c.DebtEffort != nil ||
		len(c.CustomFields) > 0 || len(c.AddLabels) > 0 || len(c.RemoveLabels) > 0
}

// ItemFilter narrows a work item listing, empty values don't filter
type ItemFilter struct {
	TypeID     string
	StatusID   string
	PriorityID string
	AssigneeID string
	// ReporterID lists the items raised by this user
	ReporterID string
	ParentID   string
	// Label matches ignoring case
	Label string
	// Search matches items holding all its words in their key, title, description or comments, ignoring case
	Search string
	// Archived lists the archived items instead of the active ones
	Archived bool
	// ReleaseID is a release, or ItemFilterNoRelease for the items in none
	ReleaseID string
	// SprintID is a sprint, or ItemFilterNoSprint for the items in none
	SprintID string
	// CooldownSprintID lists the items in the cooldown after a sprint
	CooldownSprintID string
	// Backlog lists the unfinished items that aren't in a planned or active sprint
	Backlog bool
	// Level lists the items whose type is on this hierarchy level, as when choosing a parent
	Level string
	// Open lists the unfinished items
	Open bool
	// BoardID is the board whose settings HideOldDone, HideBacklog and Stage follow, the default board when empty
	BoardID string
	// HideOldDone leaves out the done items a board no longer shows, see BoardSettings.HideDoneAfterDays
	HideOldDone bool
	// HideBacklog leaves out the items in a backlog status, see BoardSettings.BacklogStatusIDs, unless one sprint's
	// items are asked for
	HideBacklog bool
	// Stage is ItemStageBacklog or ItemStageReady to list only the unstarted items at that stage, empty for any
	Stage string
	// Flagged lists the items that are flagged
	Flagged bool
	// TechDebt lists the items that are tech debt
	TechDebt bool
	// UnmetAcceptance lists the items with acceptance criteria that aren't met
	UnmetAcceptance bool
	// Approval lists the requirements in this state of sign off, one of ItemApprovalStatuses
	Approval string
	// ScheduledFrom and ScheduledTo, YYYY-MM-DD, list the items whose start to end dates meet those days. An item with
	// one date counts on that day.
	ScheduledFrom string
	ScheduledTo   string
	// Unscheduled lists the items with neither a start nor an end date
	Unscheduled bool
	// RecentFirst orders by when the items last changed, newest first, instead of by rank
	RecentFirst bool
	// CustomFields narrows the list by custom fields, each value as ParseCustomFieldFilter reads it, by the field's
	// CustomFieldRef
	CustomFields map[string]string
	// Scored lists the items that have a score for "true", and those that have none for "false"
	Scored string
	// MinScore lists the items whose score is at least this number
	MinScore string
	// Sort is one of ItemSorts or a CustomFieldRef, empty for rank order
	Sort string
	// Descending reverses Sort
	Descending bool
	// GroupBy is one of ItemGroups or the CustomFieldRef of a choice or checkbox field. The items are put in order by group first, then by Sort.
	GroupBy string
	// Query is the text query the items must meet, beside the other filters. Its ORDER BY takes the place of Sort.
	Query string
	// QueryUserID is who me() stands for in the query
	QueryUserID string
	// QueryTimeZone is the IANA zone the query's days are in, UTC when empty
	QueryTimeZone string
	// HideUnbetPitches leaves out pitches that are in no sprint and everything under them, as backlogs and boards do
	HideUnbetPitches bool
}

// ItemSorts are the orders a list of items can be asked for
var ItemSorts = []string{
	"rank", "key", "title", "type", "status", "priority", "points", "estimate", "assignee", "sprint", "release", "startDate",
	"endDate", "created", "updated", "score",
}

// ItemGroups are what a list of items can be grouped by
var ItemGroups = []string{"type", "status", "priority", "assignee", "sprint", "release", "parent"}

// NormalizeItemLookup tidies and validates the name, color and category of a type, status or priority, deriving its key
func NormalizeItemLookup(entry *ItemLookup) error {
	entry.Name = strings.Join(strings.Fields(strings.ToValidUTF8(entry.Name, "")), " ")
	entry.Description = strings.TrimSpace(entry.Description)
	if entry.Name == "" || utf8.RuneCountInString(entry.Name) > ItemLookupNameMaxLength {
		return ErrItemLookupInvalid
	}
	if entry.Color != "" && !slices.Contains(ItemColors, entry.Color) {
		return ErrItemLookupInvalid
	}

	if entry.Category != "" && !slices.Contains(itemCategories, entry.Category) {
		return ErrItemLookupInvalid
	}
	// only closed work can have been delivered or not
	entry.NotDelivered = entry.NotDelivered && entry.Category == ItemCategoryDone

	// global keys separate words with hyphens, so "In Progress" matches the global in-progress status
	entry.Key = strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(entry.Name, "_", " ")), "-"))
	if entry.Key == "" || utf8.RuneCountInString(entry.Key) > ItemLookupNameMaxLength {
		return ErrItemLookupInvalid
	}

	return nil
}

// notDeliveredNames are the parts of a status name that say work was closed without being done
var notDeliveredNames = []string{"cancel", "won't do", "wont do", "won’t do", "duplicate", "not planned", "reject", "removed"}

// StatusNameNotDelivered guesses from its name whether a done status of another tool closes work without delivering it
func StatusNameNotDelivered(name string) bool {
	name = strings.ToLower(strings.Join(strings.Fields(strings.NewReplacer("-", " ", "_", " ").Replace(name)), " "))

	return slices.ContainsFunc(notDeliveredNames, func(part string) bool { return strings.Contains(name, part) })
}

// NormalizeItemLabels collapses whitespace in labels and drops blank ones and those repeating another in a different
// case, keeping the first
func NormalizeItemLabels(labels []string) ([]string, error) {
	normalized := make([]string, 0, len(labels))
	seen := make(map[string]bool, len(labels))
	for _, label := range labels {
		label = strings.Join(strings.Fields(strings.ToValidUTF8(label, "")), " ")
		if label == "" || seen[strings.ToLower(label)] {
			continue
		}
		if utf8.RuneCountInString(label) > ItemLabelMaxLength {
			return nil, ErrItemLabelInvalid
		}
		seen[strings.ToLower(label)] = true
		normalized = append(normalized, label)
	}
	if len(normalized) > ItemMaxLabels {
		return nil, ErrItemLabelInvalid
	}

	return normalized, nil
}

// Normalize trims and validates the values that don't depend on the database
func (i *ItemInput) Normalize() error {
	i.Title = strings.TrimSpace(i.Title)
	i.StoryPoints = strings.TrimSpace(i.StoryPoints)
	i.ExternalReferenceID = strings.TrimSpace(i.ExternalReferenceID)
	i.ExternalReferenceLink = strings.TrimSpace(i.ExternalReferenceLink)

	if i.Title == "" || utf8.RuneCountInString(i.Title) > ItemTitleMaxLength ||
		utf8.RuneCountInString(i.StoryPoints) > ItemStoryPointsMaxLength ||
		utf8.RuneCountInString(i.ExternalReferenceID) > ItemExternalIDMaxLength {
		return ErrItemInvalid
	}

	// NaN fails both comparisons, so it is refused with the rest
	if !(i.OriginalEstimateHours >= 0 && i.OriginalEstimateHours <= ItemOriginalEstimateMaxHours) {
		return ErrItemInvalid
	}
	i.OriginalEstimateHours = math.Round(i.OriginalEstimateHours*100) / 100
	if err := i.normalizeDebt(); err != nil {
		return ErrItemInvalid
	}

	var dates [2]time.Time
	for index, value := range []string{i.StartDate, i.EndDate} {
		if value == "" {
			continue
		}
		date, err := time.Parse(time.DateOnly, value)
		if err != nil || date.Year() < 1 {
			return ErrItemDatesInvalid
		}
		dates[index] = date
	}
	if i.StartDate != "" && i.EndDate != "" && dates[1].Before(dates[0]) {
		return ErrItemDatesInvalid
	}

	if i.ExternalReferenceLink != "" {
		link, err := url.Parse(i.ExternalReferenceLink)
		if err != nil || (link.Scheme != "http" && link.Scheme != "https") || link.Host == "" ||
			len(i.ExternalReferenceLink) > ItemExternalLinkMaxLength {
			return ErrItemLinkInvalid
		}
	}

	labels, err := NormalizeItemLabels(i.Labels)
	if err != nil {
		return err
	}
	i.Labels = labels

	if err := normalizeItemSkills(i.SkillIDs); err != nil {
		return err
	}

	slices.Sort(i.AssigneeIDs)
	i.AssigneeIDs = slices.Compact(i.AssigneeIDs)
	if len(i.AssigneeIDs) > ItemMaxAssignees {
		return ErrItemAssigneeInvalid
	}

	return nil
}
