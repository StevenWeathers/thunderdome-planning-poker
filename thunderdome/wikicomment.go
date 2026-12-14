package thunderdome

import (
	"errors"
	"time"
)

var (
	// ErrWikiCommentNotFound is returned when a wiki has no such comment or reaction
	ErrWikiCommentNotFound = errors.New("WIKI_COMMENT_NOT_FOUND")
	// ErrWikiCommentInvalid is returned for a comment with nothing to say or too long, or a reaction likewise
	ErrWikiCommentInvalid = errors.New("WIKI_COMMENT_INVALID")
	// ErrWikiCommentParentInvalid is returned for a reply to what can't be replied to
	ErrWikiCommentParentInvalid = errors.New("WIKI_COMMENT_PARENT_INVALID")
	// ErrWikiCommentForbidden is returned for a change to someone else's comment by one who isn't an admin
	ErrWikiCommentForbidden = errors.New("REQUIRES_COMMENT_OWNER")
)

// WikiComment is what someone said about a wiki page. Its fields are named as those of check-in comments are, which
// the threads they are shown in expect.
type WikiComment struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	UserName string `json:"user_name"`
	Avatar   string `json:"avatar"`
	// GravatarHash stands in for the email, which isn't shared
	GravatarHash string `json:"gravatarHash"`
	PictureURL   string `json:"pictureUrl"`
	// Comment is sanitized HTML
	Comment     string    `json:"comment"`
	CreatedDate time.Time `json:"created_date"`
	UpdatedDate time.Time `json:"updated_date"`
	// ParentID is the comment this replies to, null for one that starts a thread
	ParentID  *string                `json:"parent_id"`
	Reactions []*WikiCommentReaction `json:"reactions"`
}

// WikiCommentReaction is a person's emoji reaction to a comment on a wiki page
type WikiCommentReaction struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	Reaction string `json:"reaction"`
}
