package thunderdome

import "time"

// SketchboardCommentReaction is an emoji a person reacted to a sketchboard comment with
type SketchboardCommentReaction struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	Reaction string `json:"reaction"`
}

// SketchboardComment is what someone said about a sketchboard, or about an element of it. Its fields are named as those
// of check-in comments are, which the threads they are shown in expect.
type SketchboardComment struct {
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
	ParentID  *string                       `json:"parent_id"`
	Reactions []*SketchboardCommentReaction `json:"reactions"`
	// TargetID is the element the thread is about, empty for one about the board. It may no longer be on it, so
	// TargetType and TargetText say what it was when it was commented on.
	TargetID   string `json:"targetId"`
	TargetType string `json:"targetType"`
	TargetText string `json:"targetText"`
	// ResolvedAt is when the thread was marked done, nil while it is open. Only the comment that starts a thread has it.
	ResolvedAt     *time.Time `json:"resolvedAt"`
	ResolvedByName string     `json:"resolvedByName"`
}
