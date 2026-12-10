package thunderdome

import "errors"

var (
	// ErrRetroCommentInvalid is returned when a comment is empty or too long, or a reaction to one is
	ErrRetroCommentInvalid = errors.New("RETRO_COMMENT_INVALID")
	// ErrRetroCommentParentInvalid is returned when a reply is to a comment that isn't there, is on another item or
	// action, or is itself a reply
	ErrRetroCommentParentInvalid = errors.New("RETRO_COMMENT_PARENT_INVALID")
	// ErrRetroActionNotFound is returned when a comment is on an action that isn't in the retro
	ErrRetroActionNotFound = errors.New("RETRO_ACTION_NOT_FOUND")
)

// RetroMentionable is a person who can be mentioned in a retro comment
type RetroMentionable struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
