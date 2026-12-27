package thunderdome

import "time"

// RiskCommentReaction is an emoji someone added to a comment on a risk
type RiskCommentReaction struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	Reaction string `json:"reaction"`
} //	@name	thunderdome.RiskCommentReaction

// RiskComment is what someone said about a risk. Its fields are named as those of check-in comments are, which the
// threads they are shown in expect.
type RiskComment struct {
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
	Reactions []*RiskCommentReaction `json:"reactions"`
} //	@name	thunderdome.RiskComment

// RiskComments is the discussion of a risk
type RiskComments struct {
	Comments []*RiskComment `json:"comments"`
	// CanComment is whether the person asking may comment and react, CanModerate whether they may delete others'
	CanComment  bool `json:"canComment"`
	CanModerate bool `json:"canModerate"`
} //	@name	thunderdome.RiskComments
