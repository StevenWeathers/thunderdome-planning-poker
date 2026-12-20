package thunderdome

import "errors"

var (
	// ErrCheckinCommentInvalid is returned when a comment is empty, too long or for a check-in that isn't there
	ErrCheckinCommentInvalid = errors.New("CHECKIN_COMMENT_INVALID")
	// ErrCheckinCommentParentInvalid is returned when a reply is to a comment that isn't there, is on another
	// check-in or is itself a reply, as threads go only one level deep
	ErrCheckinCommentParentInvalid = errors.New("CHECKIN_COMMENT_PARENT_INVALID")
)

// ErrCheckinHelpInvalid is returned when help is offered on one's own check-in, or one that has no blocker
var ErrCheckinHelpInvalid = errors.New("CHECKIN_HELP_INVALID")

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
	// HelpOffers are the teammates who offered to help with the blockers, the first to offer first
	HelpOffers []*CheckinHelpOffer `json:"helpOffers"`
}

// CheckinHelpOffer is a teammate's offer to help with the blockers of a check-in
type CheckinHelpOffer struct {
	UserID      string `json:"userId"`
	UserName    string `json:"userName"`
	CreatedDate string `json:"createdDate"`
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
