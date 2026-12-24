package thunderdome

import (
	"strings"
	"time"
)

// DiagramCommentTargetConnector is the target type of a comment on a connector, those on shapes having the shape's type
const DiagramCommentTargetConnector = "connector"

// DiagramCommentReaction is an emoji a person reacted to a diagram comment with
type DiagramCommentReaction struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	Reaction string `json:"reaction"`
}

// DiagramComment is what someone said about a diagram, or about a shape or connector of it. It is kept apart from the
// drawing. Its fields are named as those of check-in comments are, which the threads they are shown in expect.
type DiagramComment struct {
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
	ParentID  *string                   `json:"parent_id"`
	Reactions []*DiagramCommentReaction `json:"reactions"`
	// TargetID is the shape or connector the thread is about, empty for one about the diagram. It may no longer be in
	// the drawing, so TargetType and TargetText say what it was when it was commented on.
	TargetID   string `json:"targetId"`
	TargetType string `json:"targetType"`
	TargetText string `json:"targetText"`
	// ResolvedAt is when the thread was marked done, nil while it is open. Only the comment that starts a thread has it.
	ResolvedAt *time.Time `json:"resolvedAt"`
	// ResolvedByName is who did, empty when their account is gone
	ResolvedByName string `json:"resolvedByName"`
}

// CommentTarget says what the shape or connector is, by its type and the first line of its label, a connector without
// one being named by what it joins. It is not found when the drawing has no such thing.
func (d DiagramData) CommentTarget(id string) (kind string, text string, found bool) {
	line := func(value string) string {
		first, _, _ := strings.Cut(strings.TrimSpace(value), "\n")
		if runes := []rune(first); len(runes) > DiagramNameMaxLength {
			first = string(runes[:DiagramNameMaxLength])
		}

		return strings.TrimSpace(first)
	}
	names := make(map[string]string, len(d.Nodes))
	for _, n := range d.Nodes {
		if n.ID == id {
			return n.Type, line(n.Text), true
		}
		names[n.ID] = line(n.Text)
	}
	for _, e := range d.Edges {
		if e.ID != id {
			continue
		}
		if label := line(e.Text); label != "" {
			return DiagramCommentTargetConnector, label, true
		}
		if names[e.From] != "" && names[e.To] != "" {
			return DiagramCommentTargetConnector, line(names[e.From] + " → " + names[e.To]), true
		}

		return DiagramCommentTargetConnector, "", true
	}

	return "", "", false
}
