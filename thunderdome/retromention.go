package thunderdome

import "errors"

// RetroCommentMaxMentions is the most people one retro comment notifies by mentioning
const RetroCommentMaxMentions = 50

// ErrRetroCommentParentInvalid is returned when a reply is to a comment that isn't there, is on another item or
// action, or is itself a reply
var ErrRetroCommentParentInvalid = errors.New("RETRO_COMMENT_PARENT_INVALID")

// RetroMentionable is a person who can be mentioned in a retro comment
type RetroMentionable struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
