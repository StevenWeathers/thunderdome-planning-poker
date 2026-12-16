package thunderdome

import (
	"errors"
	"time"
)

// ImportPerson is someone named by a tool being imported from. Its email is only there when the tool shows it, which
// Jira Cloud does not for people who have hidden it.
type ImportPerson struct {
	// ID is the tool's own identifier for the person, such as Jira's account ID
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// ImportLink is a link from an imported issue to another
type ImportLink struct {
	// Kind is the tool's name for the type of link, such as "Blocks" or "Duplicate"
	Kind string `json:"kind"`
	// Key is the issue at the other end
	Key string `json:"key"`
	// Outward is set when this issue is the one the kind is said of: it blocks, rather than is blocked by, the other
	Outward bool `json:"outward"`
}

// ImportMaxCommentsPerItem is the most comments imported for one issue, the first ones
const ImportMaxCommentsPerItem = 500

// ImportCommentMaxBytes is the longest comment imported, as HTML. A longer one is left out.
const ImportCommentMaxBytes = 200_000

// ImportComment is a comment on an issue of another tool
type ImportComment struct {
	ID     string        `json:"id"`
	Author *ImportPerson `json:"author"`
	// BodyHTML comes from the tool, so it must be sanitized before it is stored or shown
	BodyHTML string `json:"bodyHtml"`
	// ImagesHTML is the body again with the pictures of the tool's own site left in it, where there are any. They are
	// copied, if asked for, and what is shown here is changed to show the copies.
	ImagesHTML string    `json:"imagesHtml,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// the states of a sprint in another tool
const (
	ImportSprintFuture = "future"
	ImportSprintActive = "active"
	ImportSprintClosed = "closed"
)

// ImportSprint is a sprint an issue of another tool is or was in
type ImportSprint struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	State string `json:"state"`
	Goal  string `json:"goal"`
	// StartDate and EndDate are when it was planned to run, CompleteDate is when it was completed. Zero when not set.
	StartDate    time.Time `json:"startDate"`
	EndDate      time.Time `json:"endDate"`
	CompleteDate time.Time `json:"completeDate"`
}

// ImportRelease is a version an issue of another tool is to be fixed in
type ImportRelease struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Released    bool   `json:"released"`
	// StartDate and ReleaseDate are zero when not set
	StartDate   time.Time `json:"startDate"`
	ReleaseDate time.Time `json:"releaseDate"`
}

// ImportMaxAttachmentsPerItem is the most files imported for one issue, the first ones
const ImportMaxAttachmentsPerItem = 50

// ImportAttachment is a file attached to an issue of another tool. Only what is known of it is kept with the issue, its
// bytes are fetched when the import copies the files.
type ImportAttachment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	// URL is where the tool gives the file, to be fetched with the importer's own connection
	URL       string        `json:"url"`
	Author    *ImportPerson `json:"author"`
	CreatedAt time.Time     `json:"createdAt"`
}

// ImportFieldsMax is the most custom fields of the other tool read from one issue, the first ones
const ImportFieldsMax = 50

// ImportField is the value an issue has for a field of the other tool that Thunderdome has no place for, which a
// mapping can choose a custom field for. The value is text as the tool shows it.
type ImportField struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// ImportChecklistEntry is one step of an issue's checklist
type ImportChecklistEntry struct {
	Text    string `json:"text"`
	Checked bool   `json:"checked"`
}

// ImportAcceptanceCriterion is one acceptance criterion of an issue
type ImportAcceptanceCriterion struct {
	Text string `json:"text"`
	Met  bool   `json:"met"`
}

// ImportWebLink is a web page an issue points to
type ImportWebLink struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

// ImportItem is an issue of another tool in the shape every source is turned into before it becomes a work item
type ImportItem struct {
	// ID stays the same when the issue is moved, Key is what people call it
	ID  string `json:"id"`
	Key string `json:"key"`
	URL string `json:"url"`

	Title string `json:"title"`
	// DescriptionHTML comes from the tool, so it must be sanitized before it is stored or shown. It is kept with the
	// staged issue and never sent to a browser.
	DescriptionHTML string `json:"descriptionHtml"`
	// DescriptionImagesHTML is the description with its pictures left in, as ImportComment.ImagesHTML is
	DescriptionImagesHTML string `json:"descriptionImagesHtml,omitempty"`
	// Pictures is how many the description and the comments have
	Pictures int `json:"pictures"`

	// Type, Status and Priority are the tool's own names
	Type string `json:"type"`
	// IsSubTask is set for a kind of issue that needs a parent
	IsSubTask bool   `json:"isSubTask"`
	Status    string `json:"status"`
	// StatusCategory is ItemCategoryToDo, ItemCategoryInProgress or ItemCategoryDone
	StatusCategory string `json:"statusCategory"`
	Priority       string `json:"priority"`
	// PriorityRank is where the priority comes in the tool's own order, 1 being the highest, and 0 when it isn't known
	PriorityRank int `json:"priorityRank,omitempty"`

	Labels      []string `json:"labels"`
	StoryPoints string   `json:"storyPoints"`
	// ParentKey is the epic or parent of a sub-task, empty when there is none
	ParentKey string `json:"parentKey"`

	Assignee *ImportPerson `json:"assignee"`
	// CoAssignees are those assigned besides Assignee, for a tool that allows several
	CoAssignees []ImportPerson `json:"coAssignees,omitempty"`
	Reporter    *ImportPerson  `json:"reporter"`
	Links       []ImportLink   `json:"links"`

	// StartDate and DueDate are zero when the issue has none
	StartDate time.Time `json:"startDate"`
	DueDate   time.Time `json:"dueDate"`
	// Archived is set for an issue that was put away, which becomes an archived work item or is left out
	Archived bool `json:"archived,omitempty"`

	// Checklist and WebLinks are within a work item's limits. ChecklistCut counts the entries that were shortened to
	// fit, ChecklistOver and WebLinksOver those left out.
	Checklist     []ImportChecklistEntry `json:"checklist,omitempty"`
	ChecklistCut  int                    `json:"checklistCut,omitempty"`
	ChecklistOver int                    `json:"checklistOver,omitempty"`
	// AcceptanceCriteria are within a work item's limits, longer ones shortened and those over the limit left out
	AcceptanceCriteria []ImportAcceptanceCriterion `json:"acceptanceCriteria,omitempty"`
	// TechDebt flags the issue as tech debt, with ratings of its impact and effort that are empty when not given
	TechDebt     bool            `json:"techDebt,omitempty"`
	DebtImpact   string          `json:"debtImpact,omitempty"`
	DebtEffort   string          `json:"debtEffort,omitempty"`
	WebLinks     []ImportWebLink `json:"webLinks,omitempty"`
	WebLinksOver int             `json:"webLinksOver,omitempty"`
	// FilesLinked is how many of the web links are files the tool holds, which aren't copied
	FilesLinked int `json:"filesLinked,omitempty"`
	// CommentsMissing is set when the source says the issue has more comments than it gave
	CommentsMissing bool `json:"commentsMissing,omitempty"`

	// Sprints and Releases are all those the issue has been in, and is to be fixed in. A work item has one of each.
	Sprints  []ImportSprint  `json:"sprints"`
	Releases []ImportRelease `json:"releases"`
	// ResolvedAt is when the issue was done, zero while it is not
	ResolvedAt time.Time `json:"resolvedAt"`

	// Comments are those that can be imported, oldest first, up to ImportMaxCommentsPerItem. The others are counted.
	Comments []ImportComment `json:"comments"`
	// CommentCount is how many comments will be imported, which a summary can say without holding their text
	CommentCount int `json:"commentCount"`
	// CommentAuthors are those who wrote them, each once
	CommentAuthors []ImportPerson `json:"commentAuthors"`
	// CommentsRestricted is how many comments were left out for being visible to only some people in the tool, which
	// they would not be here, and CommentsOver how many for being too many or too long
	CommentsRestricted int `json:"commentsRestricted"`
	CommentsOver       int `json:"commentsOver"`

	// Attachments are the files attached to the issue, the first ImportMaxAttachmentsPerItem of them, and
	// AttachmentsOver how many more there were
	Attachments     []ImportAttachment `json:"attachments"`
	AttachmentsOver int                `json:"attachmentsOver"`

	// Fields are the values of the tool's other fields that the issue has, which are kept with the staged issue
	Fields []ImportField `json:"fields,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ImportPage is one page of the issues of a container, with an empty NextCursor on the last
type ImportPage struct {
	Items      []ImportItem `json:"items"`
	NextCursor string       `json:"nextCursor"`
}

// ImportMaxItems is the most issues one import reads, a larger project is imported in parts
const ImportMaxItems = 10000

// where an import has got to
const (
	ImportStateScanning  = "scanning"
	ImportStateReady     = "ready"
	ImportStateRunning   = "running"
	ImportStateDone      = "done"
	ImportStateFailed    = "failed"
	ImportStateCancelled = "cancelled"
)

// why an import failed, which the interface words
const (
	ImportReasonFailed       = "FAILED"
	ImportReasonUnauthorized = "CONNECTION_UNAUTHORIZED"
	ImportReasonUnavailable  = "CONNECTION_UNAVAILABLE"
	ImportReasonSubscription = "REQUIRES_SUBSCRIBED_USER"
)

var (
	// ErrImportNotFound is returned when the project has no such import
	ErrImportNotFound = errors.New("IMPORT_NOT_FOUND")
	// ErrImportActive is returned when the project already has an import that hasn't finished or been cancelled
	ErrImportActive = errors.New("IMPORT_ACTIVE")
	// ErrImportState is returned when asking for something the import's state doesn't allow
	ErrImportState = errors.New("IMPORT_STATE_INVALID")
)

// ImportCount is how many issues have one of the tool's own names for a type, status or priority
type ImportCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
	// IsSubTask is set for a type that needs a parent
	IsSubTask bool `json:"isSubTask,omitempty"`
	// Category is the category of a status
	Category string `json:"category,omitempty"`
	// ArchivedOnly is set for a status that only archived issues have, which needs no match when they are left out
	ArchivedOnly bool `json:"archivedOnly,omitempty"`
	// Rank is a priority's place in the other tool's own order, 1 being the highest, and 0 when that isn't known
	Rank int `json:"rank,omitempty"`
}

// ImportPersonCount is how many issues a person is named on
type ImportPersonCount struct {
	ImportPerson
	Count int `json:"count"`
}

// the things an import changes or leaves out to fit, said before it runs
const (
	ImportFindingTitleCut           = "TITLE_CUT"
	ImportFindingPointsDropped      = "STORY_POINTS_DROPPED"
	ImportFindingLabelsDropped      = "LABELS_DROPPED"
	ImportFindingLabelCut           = "LABEL_CUT"
	ImportFindingParentMissing      = "PARENT_NOT_IN_IMPORT"
	ImportFindingTooDeep            = "HIERARCHY_TOO_DEEP"
	ImportFindingLinkConverted      = "LINK_CONVERTED"
	ImportFindingLinkMissing        = "LINK_NOT_IN_IMPORT"
	ImportFindingReleasesDropped    = "RELEASES_DROPPED"
	ImportFindingSprintsNotStarted  = "SPRINTS_NOT_STARTED"
	ImportFindingCommentsRestricted = "COMMENTS_RESTRICTED"
	ImportFindingCommentsOver       = "COMMENTS_OVER"
	ImportFindingCommentsMissing    = "COMMENTS_MISSING"
	ImportFindingChecklistCut       = "CHECKLIST_CUT"
	ImportFindingChecklistOver      = "CHECKLIST_OVER"
	ImportFindingWebLinksOver       = "WEB_LINKS_OVER"
	ImportFindingFilesLinked        = "FILES_LINKED"
)

// ImportFinding counts the issues something is true of
type ImportFinding struct {
	Code  string `json:"code"`
	Count int    `json:"count"`
}

// ImportGroupCount is how many issues are in a sprint or release of another tool
type ImportGroupCount struct {
	Name string `json:"name"`
	// State is a sprint's, future, active or closed, and a release's, released or upcoming
	State string `json:"state"`
	Count int    `json:"count"`
}

// ImportSummary is what a scan found, from which the person chooses how to import
type ImportSummary struct {
	Total int `json:"total"`
	// Archived is how many of the issues are archived
	Archived int `json:"archived,omitempty"`
	// Comments is how many comments will be imported
	Comments int `json:"comments"`
	// Attachments is how many files the issues have, and AttachmentBytes how large they are altogether
	Attachments     int   `json:"attachments"`
	AttachmentBytes int64 `json:"attachmentBytes"`
	// Pictures is how many the descriptions and comments show
	Pictures int `json:"pictures"`
	// Truncated is set when the project has more issues than ImportMaxItems
	Truncated  bool                `json:"truncated"`
	Types      []ImportCount       `json:"types"`
	Statuses   []ImportCount       `json:"statuses"`
	Priorities []ImportCount       `json:"priorities"`
	Sprints    []ImportGroupCount  `json:"sprints"`
	Releases   []ImportGroupCount  `json:"releases"`
	People     []ImportPersonCount `json:"people"`
	// Fields are the tool's other fields the issues have values for, with how many have one
	Fields   []ImportCount   `json:"fields"`
	Findings []ImportFinding `json:"findings"`
}

// ProjectImport is a project's import of another tool's issues, from reading them to writing them as work items
type ProjectImport struct {
	ID           string         `json:"id"`
	ProjectID    string         `json:"projectId"`
	UserID       string         `json:"userId"`
	ConnectionID string         `json:"connectionId"`
	Provider     string         `json:"provider"`
	BaseURL      string         `json:"baseUrl"`
	ContainerKey string         `json:"containerKey"`
	State        string         `json:"state"`
	Reason       string         `json:"reason"`
	Scanned      int            `json:"scanned"`
	Summary      *ImportSummary `json:"summary"`
	// Mapping is what was chosen, nil until it has been
	Mapping *ImportMapping `json:"mapping"`
	// Progress is filled in for an import that has started
	Progress  *ImportProgress `json:"progress"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
	// Cursor is where the scan goes on from
	Cursor   string `json:"-"`
	Attempts int    `json:"-"`
	// StartNumber is the number the project had issued when the import was started
	StartNumber int `json:"-"`
	// CopyingFiles is set once the issues are written, while the files attached to them are copied
	CopyingFiles bool `json:"-"`
}

// ErrImportMappingInvalid is returned when a mapping leaves out something the issues use, or names an entry or person
// the project doesn't offer
var ErrImportMappingInvalid = errors.New("IMPORT_MAPPING_INVALID")

// Key identifies the person among those of an import: the tool's own ID, or the name where it gave none
func (p ImportPerson) Key() string {
	if p.ID != "" {
		return p.ID
	}

	return p.Name
}

// ImportMapping says which of a project's own entries each of the other tool's names becomes
type ImportMapping struct {
	// Types and Statuses map every name the issues use to the ID of a type or status of the project
	Types    map[string]string `json:"types"`
	Statuses map[string]string `json:"statuses"`
	// Priorities map a name to the ID of a priority, or to nothing for an issue to have none
	Priorities map[string]string `json:"priorities"`
	// People map a person's key to the ID of a user. Anyone left out is kept as the name written on the issue.
	People map[string]string `json:"people"`
	// Fields map the name of a field of the other tool to the ID of a custom field of the project, or to
	// ImportMappingCreate for a text field the import makes. A field left out is not imported.
	Fields map[string]string `json:"fields"`
	// IncludeAttachments has the files of the issues copied too, which needs files to be kept outside the database
	IncludeAttachments bool `json:"includeAttachments"`
	// IncludeArchived has archived issues made as archived work items, they are left out otherwise
	IncludeArchived bool `json:"includeArchived"`
}

// ImportPreview is what importing with a mapping would do
type ImportPreview struct {
	// Create is how many work items are made
	Create int `json:"create"`
	// Comments is how many comments are made on them
	Comments int `json:"comments"`
	// Attachments is how many files are copied, AttachmentBytes how large they are, and AttachmentsLeftOut how many
	// can't be: of a type that isn't accepted, too large, or more than an issue may have
	Attachments        int   `json:"attachments"`
	AttachmentBytes    int64 `json:"attachmentBytes"`
	AttachmentsLeftOut int   `json:"attachmentsLeftOut"`
	// Pictures is how many in descriptions and comments are copied, those of the other tool's own site
	Pictures int `json:"pictures"`
	// NewSprints and NewReleases are those made, the others have a name the project already uses and are joined
	NewSprints  int `json:"newSprints"`
	NewReleases int `json:"newReleases"`
	// ParentDropped is how many issues' parents can't be kept because of the types they became, as a work item's
	// parent must be one level above it. The issue is linked to its parent as related instead.
	ParentDropped int `json:"parentDropped"`
	// PeopleMatched and PeopleAsText count the people named, by whether they became a user
	PeopleMatched int `json:"peopleMatched"`
	PeopleAsText  int `json:"peopleAsText"`
	// NewTypes, NewStatuses and NewPriorities are how many entries are made before the work items
	// NewFields are the custom fields made, and FieldValuesDropped the values that don't suit the field they go to
	NewFields          int `json:"newFields"`
	FieldValuesDropped int `json:"fieldValuesDropped"`
	NewTypes           int `json:"newTypes"`
	NewStatuses        int `json:"newStatuses"`
	NewPriorities      int `json:"newPriorities"`
}

// ImportMappingOptions is what a mapping is chosen from, with what is suggested and what was chosen before
type ImportMappingOptions struct {
	Suggested  ImportMapping  `json:"suggested"`
	Saved      *ImportMapping `json:"saved"`
	Types      []*ItemLookup  `json:"types"`
	Statuses   []*ItemLookup  `json:"statuses"`
	Priorities []*ItemLookup  `json:"priorities"`
	// CanCreate is set when the person may have the import make the types, statuses and priorities that are missing
	CanCreate bool `json:"canCreate"`
	// Users are the people issues can be assigned to
	Users []*ItemAssignee `json:"users"`
	// Fields are the project's custom fields the other tool's fields can be put in
	Fields []*CustomField `json:"fields"`
}

// ImportProgress counts the staged issues of an import by what became of them
type ImportProgress struct {
	Pending int `json:"pending"`
	Created int `json:"created"`
	// Skipped issues were imported before
	Skipped int `json:"skipped"`
	Failed  int `json:"failed"`
	// Files are the attachments copied, left out for being of a type or size that isn't accepted or for the project being
	// full, and failed. CopyingFiles is set while the files of the issues written are being copied.
	FilesCopied  int  `json:"filesCopied"`
	FilesSkipped int  `json:"filesSkipped"`
	FilesFailed  int  `json:"filesFailed"`
	CopyingFiles bool `json:"copyingFiles"`
}

// ItemHistoryImported records where an imported work item came from, with the issue's key as the name
const ItemHistoryImported = "imported"

// ImportFailedReason says why an issue wasn't imported, which the interface words
const (
	ImportItemFailed          = "FAILED"
	ImportItemAlreadyImported = "ALREADY_IMPORTED"
)

// ImportMaxKeptNumber is the highest issue number that is kept, a larger one would use up the project's numbers
const ImportMaxKeptNumber = 100_000_000

// ImportMappingCreate, in place of an entry's ID in a mapping, has the import make a new type, status or priority with
// the name Jira uses, in the project's owner, before it starts
const ImportMappingCreate = "create"

// ErrImportCreateForbidden is returned when a mapping has entries to make and the person can't make them, which needs
// administering the project's owner and the owner's subscription
var ErrImportCreateForbidden = errors.New("IMPORT_CREATE_FORBIDDEN")

// ImportFiles are the files attached to an issue that was written as a work item, which are still to be copied
type ImportFiles struct {
	SourceKey   string
	ItemID      string
	Attachments []ImportAttachment
	// Description and Comments are there when they show pictures to copy, with the text as it was written and with the
	// pictures in it
	Description ImportPictures
	Comments    []ImportCommentPictures
}

// ImportPictures is a text as it was written to a work item, and again with the pictures of the other tool in it
type ImportPictures struct {
	HTML       string
	ImagesHTML string
}

// ImportCommentPictures is that for a comment, which the tool's own ID tells from the others
type ImportCommentPictures struct {
	ID string
	ImportPictures
}

// the providers of an import read from a file a person uploads rather than from a connection to a tool
const (
	ImportProviderCSV     = "csv"
	ImportProviderJiraXML = "jira_xml"
	// ImportProviderTrello is a Trello board, and ImportTrelloBaseURL where its cards are, so that a card is known again
	// however it was read
	ImportProviderTrello = ProviderTrello
	ImportTrelloBaseURL  = "https://trello.com"
)

// the most an uploaded file of issues may be, in bytes
const ImportFileMaxBytes = 10 << 20

var (
	// ErrImportFileInvalid is returned when an uploaded file can't be read as the format it was said to be
	ErrImportFileInvalid = errors.New("IMPORT_FILE_INVALID")
	// ErrImportFileEmpty is returned when an uploaded file has no issues in it
	ErrImportFileEmpty = errors.New("IMPORT_FILE_EMPTY")
	// ErrImportFileTooLarge is returned when an uploaded file is over ImportFileMaxBytes
	ErrImportFileTooLarge = errors.New("IMPORT_FILE_TOO_LARGE")
	// ErrImportFileTooMany is returned when an uploaded file has more issues than ImportMaxItems
	ErrImportFileTooMany = errors.New("IMPORT_FILE_TOO_MANY")
	// ErrImportFileDuplicateKey is returned when two issues of an uploaded file have the same key
	ErrImportFileDuplicateKey = errors.New("IMPORT_FILE_DUPLICATE_KEY")
	// ErrImportFileDisabled is returned when the instance doesn't allow importing from that kind of file
	ErrImportFileDisabled = errors.New("IMPORT_FILE_DISABLED")
)
