package thunderdome

import "errors"

const (
	// CheckinCommentMaxMentions is the most people one check-in comment notifies by mentioning
	CheckinCommentMaxMentions = 50
	// CheckinCommentMaxLength is the longest a check-in comment may be, as sanitized HTML
	CheckinCommentMaxLength = 20000
)

var (
	// ErrCheckinCommentInvalid is returned when a comment is empty, too long or for a check-in that isn't there
	ErrCheckinCommentInvalid = errors.New("CHECKIN_COMMENT_INVALID")
	// ErrCheckinCommentParentInvalid is returned when a reply is to a comment that isn't there, is on another
	// check-in or is itself a reply, as threads go only one level deep
	ErrCheckinCommentParentInvalid = errors.New("CHECKIN_COMMENT_PARENT_INVALID")
)

type TeamCheckin struct {
	ID          string            `json:"id"`
	User        *TeamUser         `json:"user"`
	Yesterday   string            `json:"yesterday"`
	Today       string            `json:"today"`
	Blockers    string            `json:"blockers"`
	Discuss     string            `json:"discuss"`
	GoalsMet    bool              `json:"goalsMet"`
	CheckinDate string            `json:"checkinDate"`
	CreatedDate string            `json:"createdDate"`
	UpdatedDate string            `json:"updatedDate"`
	Comments    []*CheckinComment `json:"comments"`
	// WorkItems are the work items named under yesterday, today and blockers, oldest first. They are only given where
	// Projects are on.
	WorkItems []*CheckinWorkItem `json:"workItems"`
}

// CheckinComment A checkin comment by a user
type CheckinComment struct {
	ID          string `json:"id"`
	CheckinID   string `json:"checkin_id"`
	UserID      string `json:"user_id"`
	Comment     string `json:"comment"`
	CreateDate  string `json:"created_date"`
	UpdatedDate string `json:"updated_date"`
	// ParentID is the comment this replies to, empty for one that starts a thread
	ParentID  *string                   `json:"parent_id"`
	Reactions []*CheckinCommentReaction `json:"reactions"`
}

// CheckinCommentReaction is a person's emoji reaction to a check-in comment
type CheckinCommentReaction struct {
	ID          string `json:"id"`
	CommentID   string `json:"comment_id"`
	UserID      string `json:"user_id"`
	Reaction    string `json:"reaction"`
	CreatedDate string `json:"created_date"`
}
