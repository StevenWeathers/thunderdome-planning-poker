package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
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

const (
	// WikiCommentAnchorQuoteMax is the most text, in characters, that a comment can quote from the page
	WikiCommentAnchorQuoteMax = 500
	// WikiCommentAnchorContextMax is the most text, in characters, kept before and after the quote to find it again
	WikiCommentAnchorContextMax = 64
)

// WikiCommentAnchor is the text of a page that a comment is about. It is found again by the quote, and by what is
// around it when the quote is there more than once, so it follows the text through edits, and is lost only when the
// text is.
type WikiCommentAnchor struct {
	Quote  string `json:"quote"`
	Prefix string `json:"prefix"`
	Suffix string `json:"suffix"`
}

// Normalize tidies the anchor and checks its sizes, giving nil for one that quotes nothing
func (a *WikiCommentAnchor) Normalize() (*WikiCommentAnchor, error) {
	if a == nil {
		return nil, nil
	}
	clean := func(text string) string { return strings.ReplaceAll(strings.ToValidUTF8(text, ""), "\x00", "") }
	a.Quote, a.Prefix, a.Suffix = clean(a.Quote), clean(a.Prefix), clean(a.Suffix)
	if strings.TrimSpace(a.Quote) == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(a.Quote) > WikiCommentAnchorQuoteMax ||
		utf8.RuneCountInString(a.Prefix) > WikiCommentAnchorContextMax ||
		utf8.RuneCountInString(a.Suffix) > WikiCommentAnchorContextMax {
		return nil, ErrWikiCommentInvalid
	}

	return a, nil
}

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
	// Anchor is the text of the page the thread is about, nil for one about the page as a whole
	Anchor *WikiCommentAnchor `json:"anchor"`
	// ResolvedAt is when the thread was marked done, nil while it is open. Only the comment that starts a thread has it.
	ResolvedAt *time.Time `json:"resolvedAt"`
	// ResolvedByName is who did, empty when their account is gone
	ResolvedByName string `json:"resolvedByName"`
}

// WikiCommentReaction is a person's emoji reaction to a comment on a wiki page
type WikiCommentReaction struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	Reaction string `json:"reaction"`
}
