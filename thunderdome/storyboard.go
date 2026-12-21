package thunderdome

import (
	"errors"
	"slices"
)

// StoryboardStoryPointsMaxLength is the number of characters a storyboard story's points can hold
const StoryboardStoryPointsMaxLength = 8

// StoryboardGoalDescriptionMaxLength is the number of characters a storyboard goal's description can hold
const StoryboardGoalDescriptionMaxLength = 1000

// The statuses of a storyboard story, matching the categories of project work item statuses
const (
	StoryboardStoryStatusToDo       = ItemCategoryToDo
	StoryboardStoryStatusInProgress = ItemCategoryInProgress
	StoryboardStoryStatusDone       = ItemCategoryDone
)

// The kinds of storyboard story note
const (
	StoryboardStoryNoteKindRisk       = "risk"
	StoryboardStoryNoteKindQuestion   = "question"
	StoryboardStoryNoteKindDependency = "dependency"
	StoryboardStoryNoteKindAssumption = "assumption"
)

var (
	storyboardStoryStatuses  = []string{StoryboardStoryStatusToDo, StoryboardStoryStatusInProgress, StoryboardStoryStatusDone}
	storyboardStoryNoteKinds = []string{
		StoryboardStoryNoteKindRisk, StoryboardStoryNoteKindQuestion, StoryboardStoryNoteKindDependency,
		StoryboardStoryNoteKindAssumption,
	}
)

// ErrStoryboardStoryLocked is returned when someone else is in the middle of dragging the story
var ErrStoryboardStoryLocked = errors.New("STORYBOARD_STORY_LOCKED")

// ErrStoryboardStoryStatusInvalid is returned when a story status isn't one of the known statuses
var ErrStoryboardStoryStatusInvalid = errors.New("STORYBOARD_STORY_STATUS_INVALID")

// IsStoryboardStoryStatus reports whether status is a known story status
func IsStoryboardStoryStatus(status string) bool {
	return slices.Contains(storyboardStoryStatuses, status)
}

// IsStoryboardStoryNoteKind reports whether kind is a known story note kind
func IsStoryboardStoryNoteKind(kind string) bool {
	return slices.Contains(storyboardStoryNoteKinds, kind)
}

// ErrStoryboardEstimationScaleNotFound is returned when an estimation scale doesn't exist or isn't available to a storyboard
var ErrStoryboardEstimationScaleNotFound = errors.New("ESTIMATION_SCALE_NOT_FOUND")

// StoryboardUser aka user
type StoryboardUser struct {
	// MemberDisabled is set while the person is disabled where the session belongs
	MemberDisabled bool   `json:"memberDisabled,omitempty"`
	ID             string `json:"id"`
	Name           string `json:"name"`
	Active         bool   `json:"active"`
	Avatar         string `json:"avatar"`
	Abandoned      bool   `json:"abandoned"`
	GravatarHash   string `json:"gravatarHash"`
	PictureURL     string `json:"pictureUrl"`
}

// Storyboard A story mapping board
type Storyboard struct {
	ID              string               `json:"id"`
	OwnerID         string               `json:"owner_id"`
	Name            string               `json:"name"`
	Users           []*StoryboardUser    `json:"users"`
	Facilitators    []string             `json:"facilitators"`
	Goals           []*StoryboardGoal    `json:"goals"`
	ColorLegend     []*Color             `json:"color_legend"`
	Personas        []*StoryboardPersona `json:"personas"`
	JoinCode        string               `json:"joinCode" db:"join_code"`
	FacilitatorCode string               `json:"facilitatorCode" db:"facilitator_code"`
	TeamID          string               `json:"teamId" db:"team_id"`
	TeamName        string               `json:"teamName"`
	CreatedDate     string               `json:"createdDate" db:"created_date"`
	UpdatedDate     string               `json:"updatedDate" db:"updated_date"`
	// EstimationScaleID is empty when story points are free text
	EstimationScaleID string           `json:"estimationScaleId,omitempty" db:"estimation_scale_id"`
	EstimationScale   *EstimationScale `json:"estimationScale,omitempty"`
	// ProjectID is the project the storyboard belongs to, empty unless it belongs to exactly one
	ProjectID string               `json:"projectId,omitempty"`
	Releases  []*StoryboardRelease `json:"releases"`
	// Labels is the palette of labels stories are given
	Labels []*StoryboardLabel `json:"labels"`
	// ProjectUsers are the members of the storyboard's project, who a story can be assigned to as well as the
	// storyboard's own users
	ProjectUsers []*StoryboardUser `json:"projectUsers"`
	// Workshop is the state of the workshop the facilitator runs
	Workshop *StoryboardWorkshop `json:"workshop"`
	// Journey is the journey rows shown above the stories when turned on
	Journey *StoryboardJourney `json:"journey"`
	// StoryTemplate makes new stories start from the "As a, I want, so that" template
	StoryTemplate bool `json:"storyTemplate"`
	// HasPublicLink is set while anyone with the storyboard's share link can read it
	HasPublicLink bool `json:"hasPublicLink"`
	// CanModerateComments is sent only to the person joining, telling them they may edit and delete anyone's
	// comments
	CanModerateComments bool `json:"canModerateComments,omitempty"`
}

// StoryboardGoal A row in a story mapping board
type StoryboardGoal struct {
	ID                string               `json:"id"`
	Name              string               `json:"name"`
	Description       string               `json:"description"`
	DefaultStoryColor *string              `json:"default_story_color"`
	Personas          []*StoryboardPersona `json:"personas"`
	Columns           []*StoryboardColumn  `json:"columns"`
	SortOrder         string               `json:"sort_order"`
	// Activities are the headings over the goal's columns, in the order of the columns
	Activities []*StoryboardActivity `json:"activities"`
}

// StoryboardColumn A column in a storyboard goal
type StoryboardColumn struct {
	ID                string               `json:"id"`
	Name              string               `json:"name"`
	DefaultStoryColor *string              `json:"default_story_color"`
	Personas          []*StoryboardPersona `json:"personas"`
	Stories           []*StoryboardStory   `json:"stories"`
	SortOrder         string               `json:"sort_order"`
	// ActivityID is the activity the column is in, nil while it is in none
	ActivityID *string `json:"activity_id"`
}

// StoryboardStory A story in a storyboard goal column
type StoryboardStory struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Content string `json:"content"`
	Color   string `json:"color"`
	Points  string `json:"points"`
	// Status is todo, in_progress or done
	Status string `json:"status"`
	// StatusID is the project status the story was given, empty for the default statuses
	StatusID *string `json:"status_id"`
	// ReleaseID is the release the story is scheduled into, nil while it is unscheduled
	ReleaseID *string `json:"release_id"`
	// Closed is derived from Status, it is true when the story is done
	Closed    bool                   `json:"closed"`
	Link      string                 `json:"link"`
	SortOrder string                 `json:"sort_order"`
	Comments  []*StoryComment        `json:"comments"`
	Notes     []*StoryboardStoryNote `json:"notes"`
	// AssigneeID is the user the story is assigned to, nil while it has none
	AssigneeID *string `json:"assignee_id"`
	// DueDate is a YYYY-MM-DD date, nil while the story has none
	DueDate *string `json:"due_date"`
	// LabelIDs are the labels of the storyboard the story is given
	LabelIDs []string `json:"label_ids"`
	// Criteria are the acceptance criteria of the story, done or not
	Criteria []*StoryboardCriterion `json:"criteria"`
	// DependsOn are the stories that have to be done before this one
	DependsOn []string `json:"depends_on"`
	// AttachmentCount is how many files are attached to the story
	AttachmentCount int `json:"attachment_count"`
	// Hidden is set on stories added during a brainstorm, until the facilitator reveals them
	Hidden bool `json:"hidden"`
	// AuthorID is who added the story, nil for stories from before it was kept or whose author is gone
	AuthorID *string `json:"author_id"`
	// Masked is set on a hidden story the viewer may not read, whose details are blank
	Masked bool `json:"masked,omitempty"`
	// PokerGameID is the Planning Poker game the story was last sent to, nil while it never was
	PokerGameID *string `json:"poker_game_id"`
}

// StoryboardStoryNote A risk, question, dependency or assumption noted on a story
type StoryboardStoryNote struct {
	ID          string `json:"id"`
	StoryID     string `json:"story_id"`
	Kind        string `json:"kind"`
	Text        string `json:"text"`
	UserID      string `json:"user_id"`
	CreatedDate string `json:"created_date"`
}

// StoryComment A story comment by a user
type StoryComment struct {
	ID          string `json:"id"`
	StoryID     string `json:"story_id"`
	UserID      string `json:"user_id"`
	Comment     string `json:"comment"`
	CreateDate  string `json:"created_date"`
	UpdatedDate string `json:"updated_date"`
	// ParentID is the comment this replies to, empty for one that starts a thread
	ParentID  *string                 `json:"parent_id"`
	Reactions []*StoryCommentReaction `json:"reactions"`
}

// StoryboardPersona A storyboards personas
type StoryboardPersona struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	Description string `json:"description"`
}

// StoryboardStoryBulkUpdate holds the changes to apply to many stories at once, nil leaves a field as it is
type StoryboardStoryBulkUpdate struct {
	StoryIDs []string `json:"storyIds"`
	Color    *string  `json:"color"`
	Status   *string  `json:"status"`
	// ReleaseID schedules the stories into a release, an empty ID returns them to unscheduled
	ReleaseID *string `json:"releaseId"`
}

// StoryboardStoryBulkMaxStories limits how many stories one bulk update can change
const StoryboardStoryBulkMaxStories = 500

// ErrStoryboardBulkUpdateInvalid is returned when a bulk update has no stories or nothing to change
var ErrStoryboardBulkUpdateInvalid = errors.New("STORYBOARD_BULK_UPDATE_INVALID")
