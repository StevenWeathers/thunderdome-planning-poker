package thunderdome

import (
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// The limits of what a Sprint Review holds
const (
	SprintReviewNameMaxLength      = 256
	SprintReviewTitleMaxLength     = 256
	SprintReviewTypeMaxLength      = 100
	SprintReviewKeyMaxLength       = 100
	SprintReviewLinkMaxLength      = 2048
	SprintReviewTextMaxLength      = 20000
	SprintReviewFeedbackMaxLength  = 2000
	SprintReviewPresenterMaxLength = 100
	SprintReviewTimeboxMaxMinutes  = 120
	SprintReviewMaxItems           = 200
)

// How an item of a Sprint Review stands
const (
	SprintReviewItemPending = "pending"
	SprintReviewItemShown   = "shown"
	SprintReviewItemSkipped = "skipped"
)

var (
	// ErrSprintReviewActionInvalid is returned for an action item that can't be made or changed as asked
	ErrSprintReviewActionInvalid = errors.New("SPRINT_REVIEW_ACTION_INVALID")
	// ErrSprintReviewNotFound is returned when there is no such Sprint Review
	ErrSprintReviewNotFound = errors.New("SPRINT_REVIEW_NOT_FOUND")
	// ErrSprintReviewCompleted is returned when changing a completed Sprint Review, which is read only
	ErrSprintReviewCompleted = errors.New("SPRINT_REVIEW_COMPLETED")
	// ErrSprintReviewItemInvalid is returned when an item has no title, too much text or isn't one of the review's
	ErrSprintReviewItemInvalid = errors.New("SPRINT_REVIEW_ITEM_INVALID")
	// ErrSprintReviewTooManyItems is returned when a review would hold more items than it may
	ErrSprintReviewTooManyItems = errors.New("SPRINT_REVIEW_TOO_MANY_ITEMS")
	// ErrSprintReviewFeedbackInvalid is returned when feedback is empty, too long or isn't the review's
	ErrSprintReviewFeedbackInvalid = errors.New("SPRINT_REVIEW_FEEDBACK_INVALID")
	// ErrSprintReviewNotAllowed is returned when changing what only its author or a facilitator may
	ErrSprintReviewNotAllowed = errors.New("SPRINT_REVIEW_NOT_ALLOWED")
	// ErrSprintReviewSprintInvalid is returned when the sprint isn't one the user can open
	ErrSprintReviewSprintInvalid = errors.New("SPRINT_REVIEW_SPRINT_INVALID")
	// ErrSprintReviewPresenterInvalid is returned when a presenter hasn't joined the review or the name is too long
	ErrSprintReviewPresenterInvalid = errors.New("SPRINT_REVIEW_PRESENTER_INVALID")
	// ErrSprintReviewInvalid is returned when the review's name or notes can't be kept
	ErrSprintReviewInvalid = errors.New("SPRINT_REVIEW_INVALID")
)

// SprintReview is a live review of what a team finished
type SprintReview struct {
	ID       string `json:"id"`
	OwnerID  string `json:"ownerId"`
	TeamID   string `json:"teamId"`
	TeamName string `json:"teamName"`
	Name     string `json:"name"`
	// SprintID, SprintName and ProjectID are those of the sprint the review is of, empty without one
	SprintID   string `json:"sprintId"`
	SprintName string `json:"sprintName"`
	ProjectID  string `json:"projectId"`
	// JoinCode and FacilitatorCode are only given to those who may see them
	JoinCode        string `json:"joinCode,omitempty"`
	FacilitatorCode string `json:"facilitatorCode,omitempty"`
	// Notes are the facilitator's overall notes
	Notes string `json:"notes"`
	// CurrentItemID is the item the facilitator is showing, empty when none is
	CurrentItemID        string                  `json:"currentItemId"`
	CurrentItemStartedAt *time.Time              `json:"currentItemStartedAt"`
	CompletedAt          *time.Time              `json:"completedAt"`
	Items                []*SprintReviewItem     `json:"items"`
	Feedback             []*SprintReviewFeedback `json:"feedback"`
	Users                []*SprintReviewUser     `json:"users"`
	// Actions are the action items made from the feedback
	Actions      []*RetroAction `json:"actions"`
	Facilitators []string       `json:"facilitators"`
	CreatedDate  time.Time      `json:"createdDate"`
	UpdatedDate  time.Time      `json:"updatedDate"`
}

// SprintReviewItem is something shown in a Sprint Review. It is a copy, so the review stays a record of what was
// shown however the work item it came from changes.
type SprintReviewItem struct {
	ID      string `json:"id"`
	ItemKey string `json:"itemKey"`
	Title   string `json:"title"`
	Type    string `json:"type"`
	// Description is sanitized HTML
	Description string `json:"description"`
	Link        string `json:"link"`
	// PresenterID is someone who joined, PresenterName their name or one that was typed
	PresenterID    string `json:"presenterId"`
	PresenterName  string `json:"presenterName"`
	TimeboxMinutes int    `json:"timeboxMinutes"`
	// Status is pending, shown or skipped
	Status string `json:"status"`
}

// SprintReviewItemInput is what a facilitator types of an item
type SprintReviewItemInput struct {
	ItemKey     string `json:"itemKey"`
	Title       string `json:"title"`
	Type        string `json:"type"`
	Description string `json:"description"`
	// Link is the web address of where an imported item came from
	Link string `json:"link"`
}

// Normalize trims the item and checks it has a title and nothing is too long
func (i *SprintReviewItemInput) Normalize() error {
	i.ItemKey = strings.TrimSpace(i.ItemKey)
	i.Title = strings.TrimSpace(i.Title)
	i.Type = strings.TrimSpace(i.Type)
	i.Description = strings.TrimSpace(i.Description)
	i.Link = strings.TrimSpace(i.Link)
	if i.Link != "" && !IsSprintReviewItemLink(i.Link) {
		return ErrSprintReviewItemInvalid
	}
	if i.Title == "" || tooLong(i.Title, SprintReviewTitleMaxLength) || tooLong(i.ItemKey, SprintReviewKeyMaxLength) ||
		tooLong(i.Type, SprintReviewTypeMaxLength) || tooLong(i.Description, SprintReviewTextMaxLength) {
		return ErrSprintReviewItemInvalid
	}

	return nil
}

// IsSprintReviewItemLink reports whether an item can link to the address: a web page, not too long
func IsSprintReviewItemLink(link string) bool {
	parsed, err := url.Parse(link)

	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != "" &&
		!tooLong(link, SprintReviewLinkMaxLength)
}

// SprintReviewItemDetails is who presents an item and how long they have
type SprintReviewItemDetails struct {
	// PresenterID is someone who joined, when empty PresenterName is taken as it was typed
	PresenterID    string `json:"presenterId"`
	PresenterName  string `json:"presenterName"`
	TimeboxMinutes int    `json:"timeboxMinutes"`
}

// Normalize trims the presenter's name and checks it and the time box, which is 0 when there is none
func (d *SprintReviewItemDetails) Normalize() error {
	d.PresenterName = strings.TrimSpace(d.PresenterName)
	if tooLong(d.PresenterName, SprintReviewPresenterMaxLength) {
		return ErrSprintReviewPresenterInvalid
	}
	if d.TimeboxMinutes < 0 || d.TimeboxMinutes > SprintReviewTimeboxMaxMinutes {
		return ErrSprintReviewItemInvalid
	}

	return nil
}

// IsSprintReviewItemStatus reports whether status is one an item can have
func IsSprintReviewItemStatus(status string) bool {
	return slices.Contains([]string{SprintReviewItemPending, SprintReviewItemShown, SprintReviewItemSkipped}, status)
}

// ParseSprintReviewFeedback trims feedback and checks there is some, and not too much
func ParseSprintReviewFeedback(content string) (string, error) {
	content = strings.TrimSpace(content)
	if content == "" || tooLong(content, SprintReviewFeedbackMaxLength) {
		return "", ErrSprintReviewFeedbackInvalid
	}

	return content, nil
}

func tooLong(s string, max int) bool {
	return utf8.RuneCountInString(s) > max
}

// SprintReviewFeedback is what someone said of an item, or of the review as a whole
type SprintReviewFeedback struct {
	ID string `json:"id"`
	// ItemID is empty for feedback on the review as a whole
	ItemID      string                  `json:"itemId"`
	UserID      string                  `json:"userId"`
	UserName    string                  `json:"userName"`
	Content     string                  `json:"content"`
	Reactions   []*SprintReviewReaction `json:"reactions"`
	CreatedDate time.Time               `json:"createdDate"`
}

// SprintReviewReaction is someone's emoji reaction to feedback
type SprintReviewReaction struct {
	ID       string `json:"id"`
	UserID   string `json:"userId"`
	Reaction string `json:"reaction"`
}

// SprintReviewUser is someone who joined a Sprint Review
type SprintReviewUser struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Active         bool   `json:"active"`
	Avatar         string `json:"avatar"`
	GravatarHash   string `json:"gravatarHash"`
	PictureURL     string `json:"pictureUrl"`
	MemberDisabled bool   `json:"memberDisabled,omitempty"`
	Email          string `json:"-"`
}

// SprintReviewItemLink is where the work item an item was copied from is, given only to those who can open it
type SprintReviewItemLink struct {
	ItemID        string `json:"itemId"`
	ProjectID     string `json:"projectId"`
	ProjectItemID string `json:"projectItemId"`
}

// SprintReviewCreate is what a Sprint Review is made with
type SprintReviewCreate struct {
	TeamID          string
	Name            string
	JoinCode        string
	FacilitatorCode string
	// SprintID is a sprint whose finished items are copied in
	SprintID   string
	ProjectIDs []string
	SprintReviewAddItems
}

// SprintReviewAddItems is what is added to a Sprint Review
type SprintReviewAddItems struct {
	// Items are typed by hand
	Items []SprintReviewItemInput `json:"items"`
	// WorkItemIDs are work items copied in
	WorkItemIDs []string `json:"workItemIds"`
	// Sprint adds the items of the review's sprint finished since they were last copied
	Sprint bool `json:"sprint"`
}

// ParseSprintReviewName trims a review's name and checks there is one, and not too long
func ParseSprintReviewName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || tooLong(name, SprintReviewNameMaxLength) {
		return "", ErrSprintReviewInvalid
	}

	return name, nil
}
