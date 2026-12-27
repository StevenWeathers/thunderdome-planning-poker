package thunderdome

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// FeedbackSlugMinLength and FeedbackSlugMaxLength bound the public address of a portal
	FeedbackSlugMinLength = 3
	FeedbackSlugMaxLength = 40
	// FeedbackPortalTitleMaxLength is the longest portal title, FeedbackPortalDescriptionMaxLength the longest
	// description, in characters
	FeedbackPortalTitleMaxLength       = 100
	FeedbackPortalDescriptionMaxLength = 1000
	// FeedbackPostTitleMaxLength is the longest title of a post and FeedbackPostBodyMaxLength the longest text, in
	// characters
	FeedbackPostTitleMaxLength = 120
	FeedbackPostBodyMaxLength  = 2000
	// FeedbackAuthorNameMaxLength is the longest name a person gives, FeedbackEmailMaxLength the longest address
	FeedbackAuthorNameMaxLength = 60
	FeedbackEmailMaxLength      = 254
	// FeedbackCategoryNameMaxLength is the longest category name and FeedbackMaxCategories the most a portal has
	FeedbackCategoryNameMaxLength = 40
	FeedbackMaxCategories         = 20
	// FeedbackMaxPendingPosts is how many posts may wait for approval before the portal stops taking new ones, so
	// that nobody can bury the moderators
	FeedbackMaxPendingPosts = 200
	// FeedbackPageSize is how many posts a page of the portal lists, FeedbackMaxPageSize the most it may be asked for
	FeedbackPageSize    = 20
	FeedbackMaxPageSize = 50
	// FeedbackSearchMaxLength is the longest search text
	FeedbackSearchMaxLength = 100
	// FeedbackVoterKeyMaxLength is the longest key a voter is known by
	FeedbackVoterKeyMaxLength = 80
	// FeedbackUnsubscribeTokenLength is the length of the token in an unsubscribe link
	FeedbackUnsubscribeTokenLength = 43
)

// Whether a post is shown and open. A pending post waits for a moderator, a closed one is shown but takes no more
// votes and a merged one was folded into another post.
const (
	FeedbackStatePending = "pending"
	FeedbackStateOpen    = "open"
	FeedbackStateClosed  = "closed"
	FeedbackStateMerged  = "merged"
)

// What is happening to a post
const (
	FeedbackStatusUnderReview = "under_review"
	FeedbackStatusPlanned     = "planned"
	FeedbackStatusInProgress  = "in_progress"
	FeedbackStatusShipped     = "shipped"
	FeedbackStatusDeclined    = "declined"
)

// FeedbackStatuses are the statuses a post may have, in the order the work moves through them
var FeedbackStatuses = []string{
	FeedbackStatusUnderReview, FeedbackStatusPlanned, FeedbackStatusInProgress, FeedbackStatusShipped,
	FeedbackStatusDeclined,
}

// How a list of posts is ordered
const (
	FeedbackSortVotes  = "votes"
	FeedbackSortRecent = "recent"
)

var (
	// ErrFeedbackPortalNotFound is returned when there is no portal at the address, or it is off
	ErrFeedbackPortalNotFound = errors.New("FEEDBACK_PORTAL_NOT_FOUND")
	// ErrFeedbackPortalInvalid is returned when a portal has an address that can't be used or text that is too long
	ErrFeedbackPortalInvalid = errors.New("FEEDBACK_PORTAL_INVALID")
	// ErrFeedbackSlugTaken is returned when another portal has the address
	ErrFeedbackSlugTaken = errors.New("FEEDBACK_SLUG_TAKEN")
	// ErrFeedbackPostNotFound is returned when the portal has no such post
	ErrFeedbackPostNotFound = errors.New("FEEDBACK_POST_NOT_FOUND")
	// ErrFeedbackPostInvalid is returned when a post has no title, text that is too long or an address that isn't one
	ErrFeedbackPostInvalid = errors.New("FEEDBACK_POST_INVALID")
	// ErrFeedbackPostClosed is returned when a closed post is voted on
	ErrFeedbackPostClosed = errors.New("FEEDBACK_POST_CLOSED")
	// ErrFeedbackLoginRequired is returned when the portal asks for an account to post or vote and there is no session
	ErrFeedbackLoginRequired = errors.New("FEEDBACK_LOGIN_REQUIRED")
	// ErrFeedbackQueueFull is returned when as many posts wait for approval as may
	ErrFeedbackQueueFull = errors.New("FEEDBACK_QUEUE_FULL")
	// ErrFeedbackCategoryNotFound is returned when the portal has no such category
	ErrFeedbackCategoryNotFound = errors.New("FEEDBACK_CATEGORY_NOT_FOUND")
	// ErrFeedbackCategoryInvalid is returned when a category has no name or one that is too long
	ErrFeedbackCategoryInvalid = errors.New("FEEDBACK_CATEGORY_INVALID")
	// ErrFeedbackCategoryExists is returned when the portal has a category of that name
	ErrFeedbackCategoryExists = errors.New("FEEDBACK_CATEGORY_EXISTS")
	// ErrFeedbackLimitReached is returned when a portal has as many categories as it may
	ErrFeedbackLimitReached = errors.New("FEEDBACK_LIMIT_REACHED")
	// ErrFeedbackMergeInvalid is returned when a post is merged into itself, or into one that was merged away
	ErrFeedbackMergeInvalid = errors.New("FEEDBACK_MERGE_INVALID")
	// ErrFeedbackLinkInvalid is returned when a post is linked to something that isn't in its project
	ErrFeedbackLinkInvalid = errors.New("FEEDBACK_LINK_INVALID")
	// ErrFeedbackPostLinked is returned when work is made for a post that is already tied to work
	ErrFeedbackPostLinked = errors.New("FEEDBACK_POST_LINKED")
	// ErrFeedbackRateLimited is returned when someone sends more than the portal takes
	ErrFeedbackRateLimited = errors.New("FEEDBACK_RATE_LIMITED")
	// ErrFeedbackTokenInvalid is returned when a post or vote has no form token, or one that was tampered with or is
	// too old
	ErrFeedbackTokenInvalid = errors.New("FEEDBACK_TOKEN_INVALID")
	// ErrFeedbackTooFast is returned when a post is sent sooner after the form loaded than a person could write it
	ErrFeedbackTooFast = errors.New("FEEDBACK_TOO_FAST")
	// ErrFeedbackContentRejected is returned when a post has more links than the portal takes, or text it blocks
	ErrFeedbackContentRejected = errors.New("FEEDBACK_CONTENT_REJECTED")
	// ErrFeedbackDuplicate is returned when the same text is posted again by one client within the window
	ErrFeedbackDuplicate = errors.New("FEEDBACK_DUPLICATE")
	// ErrFeedbackUnsubscribeNotFound is returned when an unsubscribe link isn't one that was sent
	ErrFeedbackUnsubscribeNotFound = errors.New("FEEDBACK_UNSUBSCRIBE_NOT_FOUND")
)

var feedbackSlugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// feedbackEmailPattern is deliberately loose, the address is only there to be written to
var feedbackEmailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// FeedbackCategory groups the posts of a portal
type FeedbackCategory struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Position int    `json:"position"`
}

// FeedbackCategoryInput is a category's name
type FeedbackCategoryInput struct {
	Name string `json:"name" validate:"required"`
}

// Normalize trims the name and checks it
func (i *FeedbackCategoryInput) Normalize() error {
	i.Name = strings.TrimSpace(i.Name)
	if i.Name == "" || utf8.RuneCountInString(i.Name) > FeedbackCategoryNameMaxLength {
		return ErrFeedbackCategoryInvalid
	}

	return nil
}

// FeedbackPortal is how a project's feedback portal is set up
type FeedbackPortal struct {
	ProjectID   string `json:"projectId"`
	Enabled     bool   `json:"enabled"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	// Moderate holds new posts until a moderator approves them
	Moderate bool `json:"moderate"`
	// RequireLogin is the portal's own setting, RequireLoginLocked is set when the instance makes every portal need
	// an account, which the portal can't undo
	RequireLogin       bool                `json:"requireLogin"`
	RequireLoginLocked bool                `json:"requireLoginLocked"`
	Categories         []*FeedbackCategory `json:"categories"`
	// Blocked is what the checks against bots turned away in the last 30 days
	Blocked FeedbackBlockedCounts `json:"blocked"`
	// Lock is an admin's lock on the portal, nil while it isn't locked
	Lock *ShareLock `json:"lock"`
}

// FeedbackPortalInput is what the admins of a project set for its portal
type FeedbackPortalInput struct {
	Enabled bool `json:"enabled"`
	// Slug is the public address, made up when it is left empty
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Moderate    bool   `json:"moderate"`
	// RequireLogin asks for an account to post and vote
	RequireLogin bool `json:"requireLogin"`
}

// Normalize trims the text and checks it
func (i *FeedbackPortalInput) Normalize() error {
	i.Slug = strings.ToLower(strings.TrimSpace(i.Slug))
	i.Title = strings.TrimSpace(i.Title)
	i.Description = strings.TrimSpace(i.Description)
	if i.Slug != "" && (utf8.RuneCountInString(i.Slug) < FeedbackSlugMinLength ||
		utf8.RuneCountInString(i.Slug) > FeedbackSlugMaxLength || !feedbackSlugPattern.MatchString(i.Slug)) {
		return ErrFeedbackPortalInvalid
	}
	if utf8.RuneCountInString(i.Title) > FeedbackPortalTitleMaxLength ||
		utf8.RuneCountInString(i.Description) > FeedbackPortalDescriptionMaxLength {
		return ErrFeedbackPortalInvalid
	}

	return nil
}

// FeedbackLink is the work item or release a post is tied to
type FeedbackLink struct {
	ItemID      string `json:"itemId,omitempty"`
	ItemKey     string `json:"itemKey,omitempty"`
	ItemTitle   string `json:"itemTitle,omitempty"`
	ReleaseID   string `json:"releaseId,omitempty"`
	ReleaseName string `json:"releaseName,omitempty"`
}

// FeedbackPost is a post as the project's admins see it
type FeedbackPost struct {
	ID           string        `json:"id"`
	Title        string        `json:"title"`
	Body         string        `json:"body"`
	State        string        `json:"state"`
	Status       string        `json:"status"`
	CategoryID   string        `json:"categoryId"`
	CategoryName string        `json:"categoryName"`
	AuthorName   string        `json:"authorName"`
	AuthorEmail  string        `json:"authorEmail"`
	VoteCount    int           `json:"voteCount"`
	Subscribers  int           `json:"subscribers"`
	MergedIntoID string        `json:"mergedIntoId"`
	Link         *FeedbackLink `json:"link"`
	CreatedAt    time.Time     `json:"createdAt"`
}

// FeedbackPostFilter picks the posts admins list
type FeedbackPostFilter struct {
	// State is one of the states, or empty for all but the merged
	State  string
	Search string
}

// FeedbackPostPatch changes a post. Only what is set changes.
type FeedbackPostPatch struct {
	Title      *string `json:"title"`
	Body       *string `json:"body"`
	CategoryID *string `json:"categoryId"`
	State      *string `json:"state"`
	Status     *string `json:"status"`
}

// Normalize trims the text and checks what is set
func (p *FeedbackPostPatch) Normalize() error {
	if p.Title != nil {
		trimmed := strings.TrimSpace(*p.Title)
		if trimmed == "" || utf8.RuneCountInString(trimmed) > FeedbackPostTitleMaxLength {
			return ErrFeedbackPostInvalid
		}
		p.Title = &trimmed
	}
	if p.Body != nil {
		trimmed := strings.TrimSpace(*p.Body)
		if utf8.RuneCountInString(trimmed) > FeedbackPostBodyMaxLength {
			return ErrFeedbackPostInvalid
		}
		p.Body = &trimmed
	}
	if p.State != nil && !slices.Contains(
		[]string{FeedbackStatePending, FeedbackStateOpen, FeedbackStateClosed}, *p.State) {
		return ErrFeedbackPostInvalid
	}
	if p.Status != nil && !slices.Contains(FeedbackStatuses, *p.Status) {
		return ErrFeedbackPostInvalid
	}

	return nil
}

// FeedbackLinkInput ties a post to a work item or a release, or to neither to untie it
type FeedbackLinkInput struct {
	ItemID    string `json:"itemId" validate:"omitempty,uuid"`
	ReleaseID string `json:"releaseId" validate:"omitempty,uuid"`
}

// The reasons the checks against bots turn a post or vote away, as counted for moderators
const (
	FeedbackBlockHoneypot  = "honeypot"
	FeedbackBlockToken     = "token"
	FeedbackBlockTooFast   = "too_fast"
	FeedbackBlockLinks     = "links"
	FeedbackBlockTerms     = "blocked_terms"
	FeedbackBlockDuplicate = "duplicate"
	FeedbackBlockVoter     = "voter_limit"
)

// FeedbackBlockedCounts is how many posts and votes were turned away lately, by reason
type FeedbackBlockedCounts map[string]int

// FeedbackBlockedDays is how far back moderators see what was turned away
const FeedbackBlockedDays = 30

// FeedbackPublicPortal is what anyone sees of a portal
type FeedbackPublicPortal struct {
	// FormToken is signed when the portal is loaded, and sent back with a post or vote to show it came from the form
	FormToken string `json:"formToken,omitempty"`
	// FormMinSeconds is how long after the portal loaded a post is taken, so the form waits it out instead of failing
	FormMinSeconds int    `json:"formMinSeconds,omitempty"`
	Slug           string `json:"slug"`
	ProjectName    string `json:"projectName"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	Moderated      bool   `json:"moderated"`
	// RequireLogin is whether posting and voting needs an account, from the portal or the instance
	RequireLogin bool                `json:"requireLogin"`
	Categories   []*FeedbackCategory `json:"categories"`
	// HasReleaseNotes is whether any release notes are published, shown as What's new
	HasReleaseNotes bool `json:"hasReleaseNotes"`
}

// FeedbackPublicPost is what anyone sees of a post. Nothing about the work it is linked to, but its status.
type FeedbackPublicPost struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Body         string    `json:"body"`
	Status       string    `json:"status"`
	Closed       bool      `json:"closed"`
	CategoryID   string    `json:"categoryId"`
	CategoryName string    `json:"categoryName"`
	AuthorName   string    `json:"authorName"`
	VoteCount    int       `json:"voteCount"`
	Voted        bool      `json:"voted"`
	CreatedAt    time.Time `json:"createdAt"`
	// ReleaseNotesID is the release whose published notes say what shipped, empty when there are none
	ReleaseNotesID string `json:"releaseNotesId,omitempty"`
}

// FeedbackPublicPage is a page of posts
type FeedbackPublicPage struct {
	Posts []*FeedbackPublicPost `json:"posts"`
	Total int                   `json:"total"`
}

// FeedbackPublicQuery picks the posts the portal lists
type FeedbackPublicQuery struct {
	Sort       string
	Search     string
	CategoryID string
	Status     string
	Limit      int
	Offset     int
	// VoterKey marks the posts that voter voted on
	VoterKey string
}

// Normalize puts the query in bounds
func (q *FeedbackPublicQuery) Normalize() {
	q.Search = strings.TrimSpace(q.Search)
	if utf8.RuneCountInString(q.Search) > FeedbackSearchMaxLength {
		q.Search = string([]rune(q.Search)[:FeedbackSearchMaxLength])
	}
	if q.Sort != FeedbackSortRecent {
		q.Sort = FeedbackSortVotes
	}
	if q.Status != "" && !slices.Contains(FeedbackStatuses, q.Status) {
		q.Status = ""
	}
	if q.Limit <= 0 {
		q.Limit = FeedbackPageSize
	}
	q.Limit = min(q.Limit, FeedbackMaxPageSize)
	q.Offset = max(q.Offset, 0)
}

// FeedbackPostInput is what a person sends to the portal
type FeedbackPostInput struct {
	Title      string `json:"title"`
	Body       string `json:"body"`
	CategoryID string `json:"categoryId" validate:"omitempty,uuid"`
	// AuthorName and AuthorEmail are optional. The address is for being told what happens to the post, and is never
	// shown.
	AuthorName  string `json:"authorName"`
	AuthorEmail string `json:"authorEmail"`
	// VoterID is the ID the browser made for itself, which counts the author's own vote when they have no account
	VoterID string `json:"voterId"`
	// Website is a field people don't see. Whoever fills it in is a program.
	Website string `json:"website"`
	// Token is the FormToken the portal gave when it loaded
	Token string `json:"token"`
	// Hold keeps the post waiting for a moderator, set by the checks and never by the sender
	Hold bool `json:"-"`
}

// Normalize trims the text and checks it
func (i *FeedbackPostInput) Normalize() error {
	i.Title = strings.TrimSpace(i.Title)
	i.Body = strings.TrimSpace(i.Body)
	i.AuthorName = strings.TrimSpace(i.AuthorName)
	i.AuthorEmail = strings.TrimSpace(i.AuthorEmail)
	if i.Title == "" || utf8.RuneCountInString(i.Title) > FeedbackPostTitleMaxLength ||
		utf8.RuneCountInString(i.Body) > FeedbackPostBodyMaxLength ||
		utf8.RuneCountInString(i.AuthorName) > FeedbackAuthorNameMaxLength {
		return ErrFeedbackPostInvalid
	}

	return NormalizeFeedbackEmail(&i.AuthorEmail)
}

// NormalizeFeedbackEmail checks an address that may be left empty
func NormalizeFeedbackEmail(email *string) error {
	*email = strings.TrimSpace(*email)
	if *email != "" && (len(*email) > FeedbackEmailMaxLength || !feedbackEmailPattern.MatchString(*email)) {
		return ErrFeedbackPostInvalid
	}

	return nil
}

// FeedbackVoteInput is who votes. The address, when given, is for being told what happens to the post.
type FeedbackVoteInput struct {
	VoterID string `json:"voterId"`
	Email   string `json:"email"`
	// Website is a field people don't see. Whoever fills it in is a program.
	Website string `json:"website"`
	// Token is the FormToken the portal gave when it loaded
	Token string `json:"token"`
}

// FeedbackVoter is who sends a post or a vote, as far as the portal knows
type FeedbackVoter struct {
	// Key tells voters apart: the user's ID or the ID their browser made
	Key    string
	UserID string
	Name   string
	Email  string
}

// FeedbackItemSummary is what the portal says of a work item or release it is linked to
type FeedbackItemSummary struct {
	Posts      int `json:"posts"`
	Votes      int `json:"votes"`
	Requesters int `json:"requesters"`
}

// QueuedFeedbackEmail is an email to send to someone who follows a post
type QueuedFeedbackEmail struct {
	ID          string
	Email       string
	Token       string
	Status      string
	PostTitle   string
	ProjectName string
	PortalSlug  string
	PostID      string
	// ReleaseNotesID is the release whose published notes say what shipped, set for shipped emails that have them
	ReleaseNotesID string
}

// FeedbackStatusFor is the status of a post that follows work, given the category of its work item's status and
// whether it was delivered, or whether its release was released
func FeedbackStatusFor(category string, notDelivered bool) string {
	switch {
	case notDelivered:
		return FeedbackStatusDeclined
	case category == ItemCategoryDone:
		return FeedbackStatusShipped
	case category == ItemCategoryInProgress:
		return FeedbackStatusInProgress
	}

	return FeedbackStatusPlanned
}

// FeedbackSubmission is what a person gets back for sending a post. A post that waits for a moderator isn't shown
// yet, so there is nothing of it to give back.
type FeedbackSubmission struct {
	Pending bool                `json:"pending"`
	Post    *FeedbackPublicPost `json:"post"`
}
