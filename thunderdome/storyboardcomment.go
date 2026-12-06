package thunderdome

import "errors"

const (
	// StoryboardCommentMaxMentions is the most people one storyboard comment notifies by mentioning
	StoryboardCommentMaxMentions = 50
	// StoryboardCommentMaxLength is the longest a story comment may be, as sanitized HTML
	StoryboardCommentMaxLength = 20000
)

var (
	// ErrStoryboardCommentInvalid is returned when a comment is empty, too long or for a story that isn't there
	ErrStoryboardCommentInvalid = errors.New("STORYBOARD_COMMENT_INVALID")
	// ErrStoryboardCommentParentInvalid is returned when a reply is to a comment that isn't there, is on another
	// story or is itself a reply, as threads go only one level deep
	ErrStoryboardCommentParentInvalid = errors.New("STORYBOARD_COMMENT_PARENT_INVALID")
	// ErrStoryboardCommentNotFound is returned when a reaction is to a comment that isn't on the storyboard
	ErrStoryboardCommentNotFound = errors.New("STORYBOARD_COMMENT_NOT_FOUND")
)

// StoryCommentReaction is a person's emoji reaction to a story comment
type StoryCommentReaction struct {
	ID          string `json:"id"`
	CommentID   string `json:"comment_id"`
	UserID      string `json:"user_id"`
	Reaction    string `json:"reaction"`
	CreatedDate string `json:"created_date"`
}

// StoryboardMentionable is a person who can be mentioned in a storyboard comment
type StoryboardMentionable struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
