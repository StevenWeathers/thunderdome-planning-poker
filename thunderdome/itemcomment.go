package thunderdome

import (
	"errors"
	"time"
)

var (
	// ErrCommentNotFound is returned when the item has no such comment, or it was deleted
	ErrCommentNotFound = errors.New("COMMENT_NOT_FOUND")
	// ErrCommentEmpty is returned when a comment has neither text nor an image
	ErrCommentEmpty = errors.New("COMMENT_EMPTY")
	// ErrCommentReplyInvalid is returned when replying to something other than a comment of the item, replies can't
	// be replied to
	ErrCommentReplyInvalid = errors.New("COMMENT_REPLY_INVALID")
	// ErrCommentForbidden is returned when changing someone else's comment
	ErrCommentForbidden = errors.New("COMMENT_FORBIDDEN")
	// ErrCommentReactionInvalid is returned when a reaction is empty or longer than CommentReactionMaxLength
	ErrCommentReactionInvalid = errors.New("COMMENT_REACTION_INVALID")
	// ErrCommentReactionNotFound is returned when removing a reaction that isn't the person's own on the comment
	ErrCommentReactionNotFound = errors.New("COMMENT_REACTION_NOT_FOUND")
)

// ItemCommentReaction is an emoji a person reacted to a work item comment with
type ItemCommentReaction struct {
	ID       string `json:"id"`
	Reaction string `json:"reaction"`
	UserID   string `json:"userId"`
	// UserName is who reacted
	UserName string `json:"userName"`
}

// ItemComment is a comment on a work item, or a reply to one
type ItemComment struct {
	ID       string  `json:"id"`
	ItemID   string  `json:"itemId"`
	ParentID *string `json:"parentId"`
	// Author is nil for deleted comments and users
	Author *ItemAssignee `json:"author"`
	// ImportedAuthor is the name written on a comment imported from another tool, whose author has no account here
	ImportedAuthor string `json:"importedAuthor"`
	// Content is sanitized HTML
	Content string `json:"content"`
	// IsDeleted comments are only kept while they have replies
	IsDeleted bool      `json:"isDeleted"`
	IsEdited  bool      `json:"isEdited"`
	CreatedAt time.Time `json:"createdAt"`
	// Reactions are oldest first, and none for a deleted comment
	Reactions []*ItemCommentReaction `json:"reactions"`
	// Replies are only on top level comments
	Replies []*ItemComment `json:"replies"`
}
