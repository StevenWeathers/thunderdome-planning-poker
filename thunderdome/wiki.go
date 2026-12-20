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
	// WikiPageTitleMaxLength is the longest title of a wiki page, in characters
	WikiPageTitleMaxLength = 200
	// WikiPageMaxBytes is the largest request that saves a wiki page
	WikiPageMaxBytes = 1 << 20
	// WikiPagesMax is the most pages a wiki holds, those in the trash included
	WikiPagesMax = 2000
)

var (
	// ErrWikiPageNotFound is returned when the wiki has no such page
	ErrWikiPageNotFound = errors.New("WIKI_PAGE_NOT_FOUND")
	// ErrWikiPageInvalid is returned when a page has no title, or one that is too long
	ErrWikiPageInvalid = errors.New("WIKI_PAGE_INVALID")
	// ErrWikiPageTooComplex is returned for Markdown that would take too much to render
	ErrWikiPageTooComplex = errors.New("WIKI_PAGE_TOO_COMPLEX")
	// ErrWikiPageChanged is returned when a page was saved by someone else since the version being saved over
	ErrWikiPageChanged = errors.New("WIKI_PAGE_CHANGED")
	// ErrWikiParentInvalid is returned when a page is put under itself, one below it, or one that isn't in the wiki
	ErrWikiParentInvalid = errors.New("WIKI_PARENT_INVALID")
	// ErrWikiFull is returned when a wiki already has as many pages as it can
	ErrWikiFull = errors.New("WIKI_FULL")
	// ErrWikiPageForbidden is returned when someone other than an admin deletes or restores pages that others made
	ErrWikiPageForbidden = errors.New("WIKI_PAGE_FORBIDDEN")
	// ErrWikiTransferInvalid is returned when a page is sent to the wiki it is in, or to one that isn't in the chain of
	// owners above or below its own, or that the person can't write
	ErrWikiTransferInvalid = errors.New("WIKI_TRANSFER_INVALID")
	// ErrWikiExportTooLarge is returned when what is to be exported would be larger than WikiExportMaxBytes
	ErrWikiExportTooLarge = errors.New("WIKI_EXPORT_TOO_LARGE")
	// ErrWikiExportFormatInvalid is returned when an export is asked for in a format there isn't
	ErrWikiExportFormatInvalid = errors.New("WIKI_EXPORT_FORMAT_INVALID")
)

// How a wiki page is written
const (
	WikiFormatRich     = "rich"
	WikiFormatMarkdown = "markdown"
)

// WikiScope says whose wiki it is, which is one of these
type WikiScope struct {
	ProjectID      string
	TeamID         string
	DepartmentID   string
	OrganizationID string
}

// WikiPageInput is what a save of a page holds
type WikiPageInput struct {
	Title string
	// Format is how the page is written, rich text when empty
	Format string
	// BodyHTML is a rich text page's body
	BodyHTML string
	// Markdown is a Markdown page's source
	Markdown string
}

// Normalize tidies and validates the input, keeping the body of the format it is written in. The body is rendered and
// sanitized where it is stored.
func (p *WikiPageInput) Normalize() error {
	p.Title = strings.TrimSpace(strings.ToValidUTF8(p.Title, ""))
	p.BodyHTML = strings.ToValidUTF8(p.BodyHTML, "")
	if p.Title == "" || utf8.RuneCountInString(p.Title) > WikiPageTitleMaxLength {
		return ErrWikiPageInvalid
	}
	switch p.Format {
	case "", WikiFormatRich:
		p.Format, p.Markdown = WikiFormatRich, ""
	case WikiFormatMarkdown:
		p.BodyHTML = ""
		// NUL can't be stored, the rest of the source is kept as it is
		p.Markdown = strings.ReplaceAll(strings.ToValidUTF8(p.Markdown, ""), "\x00", "")
	default:
		return ErrWikiPageInvalid
	}

	return nil
}

// WikiPageSummary is a page's place in the tree
type WikiPageSummary struct {
	ID string `json:"id"`
	// ParentID is nil for a page at the top
	ParentID *string `json:"parentId"`
	Title    string  `json:"title"`
	Position int     `json:"position"`
	// Icon is an emoji shown with the title, empty for none
	Icon string `json:"icon"`
	// LabelIDs are the labels the page has
	LabelIDs []string `json:"labelIds"`
	// ReviewOverdue is whether the date the page is to be reviewed by has passed
	ReviewOverdue bool `json:"reviewOverdue"`
	// Verification is unverified, verified, expiring or expired
	Verification string `json:"verification"`
	// UpdatedAt is when the page was last saved, which the pages under a page are ordered by when they are by change
	UpdatedAt time.Time `json:"updatedAt"`
	// ChildrenSort is how the pages under this one are ordered, and ShowChildren whether they are listed below it
	ChildrenSort string `json:"childrenSort"`
	ShowChildren bool   `json:"showChildren"`
	// Restricted is whether the page limits who can read it or change it, by itself or by a page above it
	Restricted bool `json:"restricted"`
	// RestrictedHere is whether the page has a restriction of its own, which the pages under it are held to while they
	// are under it
	RestrictedHere bool `json:"restrictedHere"`
	// ReadOnly is whether the reader may read the page but not change it, as it is restricted
	ReadOnly bool `json:"readOnly"`
	// ApprovalStatus is where the page is in being signed off, empty when it has no reviewers, and ApprovalChanged
	// whether it was changed since it was approved
	ApprovalStatus  string `json:"approvalStatus"`
	ApprovalChanged bool   `json:"approvalChanged"`
}

// WikiPage is a page as it was last saved
type WikiPage struct {
	WikiPageSummary
	// Format is rich or markdown
	Format string `json:"format"`
	// Markdown is the source of a Markdown page, empty for a rich text one
	Markdown string `json:"markdown"`
	// BodyHTML is sanitized
	BodyHTML string `json:"bodyHtml"`
	// Cover is what is across the top of the page, as WikiPageLook has it
	Cover string `json:"cover"`
	// Version goes up with each save, which must say the one it started from
	Version int `json:"version"`
	// Shared is whether the page has a public link, which whoever writes it needs to know
	Shared bool `json:"shared"`
	// CreatedByID is empty when their account is gone
	CreatedByID   string    `json:"createdById"`
	UpdatedByName string    `json:"updatedByName"`
	UpdatedAt     time.Time `json:"updatedAt"`
	// Backlinks are the other pages of the wiki that link to this one, by title
	Backlinks []*WikiPageLink `json:"backlinks"`
	// Items are the work items the page names by key, of those the reader can open
	Items []*WikiLinkedItem `json:"items"`
	// Embeds say where each embed of content from another service is shown from, those the instance allows
	Embeds []*WikiEmbed `json:"embeds"`
	// Links say how each link to a page, work item, retro, storyboard or Planning Poker game reads to the reader
	Links []*WikiResolvedLink `json:"links"`
	// Labels are the wiki labels the page has
	Labels []*WikiLabel `json:"labels"`
	// OwnerID is who the page belongs to, its creator until someone else is chosen, empty when neither has an account
	OwnerID   string `json:"ownerId"`
	OwnerName string `json:"ownerName"`
	// ReviewBy is the day the page is to be reviewed by, empty for none
	ReviewBy string `json:"reviewBy"`
	// Verification says whether, by whom and until when the page was checked and found right
	Verification WikiVerification `json:"verification"`
	// Decision is set when the page is a decision record
	Decision *WikiDecision `json:"decision"`
	// Runbook is set when the page is a runbook
	Runbook *WikiRunbook `json:"runbook"`
}

// WikiPageLink names a page to link to
type WikiPageLink struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// WikiPageVersionSummary is one save of a page
type WikiPageVersionSummary struct {
	Version       int       `json:"version"`
	Title         string    `json:"title"`
	CreatedByName string    `json:"createdByName"`
	CreatedAt     time.Time `json:"createdAt"`
}

// WikiPageVersion is a page as it was saved
type WikiPageVersion struct {
	WikiPageVersionSummary
	Format   string `json:"format"`
	Markdown string `json:"markdown"`
	// BodyHTML is sanitized
	BodyHTML string `json:"bodyHtml"`
}

const (
	// WikiMaxMentions is the most people one save of a page notifies by mentioning
	WikiMaxMentions = 50
	// WikiMentionableMax is the most people offered to be mentioned in a wiki
	WikiMentionableMax = 500
)

// WikiMentionable is a person who can be mentioned in a wiki page
type WikiMentionable struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// WikiAttachment is a file put into a wiki's pages, which is checked as a work item's attachments are
type WikiAttachment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
}

// WikiTrashedPage is a page that was deleted, along with those that were under it then
type WikiTrashedPage struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Pages counts it and those deleted with it
	Pages         int       `json:"pages"`
	CreatedByID   string    `json:"createdById"`
	DeletedByName string    `json:"deletedByName"`
	DeletedAt     time.Time `json:"deletedAt"`
}

// WikiMaxItemLinks is the most work items one page links to
const WikiMaxItemLinks = 200

// WikiLinkedItem is a work item a wiki page names by its key
type WikiLinkedItem struct {
	ID        string `json:"id"`
	Key       string `json:"key"`
	Title     string `json:"title"`
	ProjectID string `json:"projectId"`
	// The rest is what a card in the page shows
	Status         string   `json:"status"`
	StatusCategory string   `json:"statusCategory"`
	StatusKey      string   `json:"statusKey"`
	StatusGlobal   bool     `json:"statusGlobal"`
	Type           string   `json:"type"`
	TypeKey        string   `json:"typeKey"`
	TypeGlobal     bool     `json:"typeGlobal"`
	Priority       string   `json:"priority"`
	PriorityKey    string   `json:"priorityKey"`
	PriorityGlobal bool     `json:"priorityGlobal"`
	Assignees      []string `json:"assignees"`
}

// WikiItemPage is a wiki page that names a work item, with the IDs that say where it is
type WikiItemPage struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// ProjectID or TeamID or neither is set, and DepartmentID and OrganizationID are those above the owner
	ProjectID      string `json:"projectId"`
	TeamID         string `json:"teamId"`
	DepartmentID   string `json:"departmentId"`
	OrganizationID string `json:"organizationId"`
}

var (
	htmlTagPattern = regexp.MustCompile(`<[^>]*>`)
	itemKeyPattern = regexp.MustCompile(`\b[A-Z0-9]{2,10}-[0-9]{1,9}\b`)
)

// MentionedItemKeys finds what reads as work item keys in the text of sanitized HTML, each once and no more than max
// of them. Keys are written in capitals, so that words such as "utf-8" aren't taken for them.
func MentionedItemKeys(html string, max int) []string {
	keys := make([]string, 0)
	for _, key := range itemKeyPattern.FindAllString(htmlTagPattern.ReplaceAllString(html, " "), -1) {
		if len(keys) < max && !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}

	return keys
}

// WikiSearchResult is a wiki page found by a search, with the IDs that say where it is
type WikiSearchResult struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	OwnerName      string `json:"ownerName"`
	ProjectID      string `json:"projectId"`
	TeamID         string `json:"teamId"`
	DepartmentID   string `json:"departmentId"`
	OrganizationID string `json:"organizationId"`
	// Verification is unverified, verified, expiring or expired
	Verification string `json:"verification"`
	// Snippet is the text around a word found in the page, when the title doesn't have them all
	Snippet string `json:"snippet"`
}

// WikiImportPage is a page brought from another tool, which is given its ID before it is saved so that the others can
// link to it
type WikiImportPage struct {
	ID string
	// ParentID is that of a page imported with it, empty for one at the top
	ParentID string
	Title    string
	BodyHTML string
}

// WikiImportResult says what an import brought across
type WikiImportResult struct {
	Pages  int `json:"pages"`
	Images int `json:"images"`
	Files  int `json:"files"`
	// SkippedImages and SkippedFiles are those of a type or size the wiki doesn't take, or that there is no room for
	SkippedImages int `json:"skippedImages"`
	SkippedFiles  int `json:"skippedFiles"`
	// EmptiedPages are those too large to save, which were made without their content
	EmptiedPages int `json:"emptiedPages"`
	// SkippedDatabases are the names of the other tool's databases, which a wiki has no place for
	SkippedDatabases []string `json:"skippedDatabases"`
	// SkippedBlocks counts the parts of pages, such as embeds and synced content, that couldn't be brought across
	SkippedBlocks int `json:"skippedBlocks"`
}

// The kinds of owner a wiki has, from the narrowest to the widest, which is the order of its audience
const (
	WikiOwnerProject      = "project"
	WikiOwnerTeam         = "team"
	WikiOwnerDepartment   = "department"
	WikiOwnerOrganization = "organization"
)

// WikiTargetsMax is the most wikis a page is offered to be sent to
const WikiTargetsMax = 300

// WikiTarget is a wiki that a page can be sent to: one of an owner above or below the page's wiki
type WikiTarget struct {
	// Kind is project, team, department or organization
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Name string `json:"name"`
	// DepartmentID and OrganizationID are those the owner is in, empty for none
	DepartmentID   string `json:"departmentId"`
	OrganizationID string `json:"organizationId"`
	// APIPrefix is where the owner is in the API, which the wiki's routes are under, and WikiPath where its wiki is in
	// the app. Neither has the instance's path prefix.
	APIPrefix string `json:"apiPrefix"`
	WikiPath  string `json:"wikiPath"`
}

// Scope is the wiki's owner as a scope
func (t *WikiTarget) Scope() WikiScope {
	switch t.Kind {
	case WikiOwnerProject:
		return WikiScope{ProjectID: t.ID}
	case WikiOwnerTeam:
		return WikiScope{TeamID: t.ID}
	case WikiOwnerDepartment:
		return WikiScope{DepartmentID: t.ID}
	}

	return WikiScope{OrganizationID: t.ID}
}

// Level is how wide the owner's audience is, a project's being the narrowest
func (t *WikiTarget) Level() int {
	return WikiOwnerLevel(t.Kind)
}

// WikiOwnerLevel is how wide the audience of a kind of owner is, 0 for a project up to 3 for an organization
func WikiOwnerLevel(kind string) int {
	switch kind {
	case WikiOwnerProject:
		return 0
	case WikiOwnerTeam:
		return 1
	case WikiOwnerDepartment:
		return 2
	}

	return 3
}

// WikiTransfer is a page sent to another wiki, with those below it when asked
type WikiTransfer struct {
	SourceWikiID string
	PageID       string
	DestWikiID   string
	DestScope    WikiScope
	// ParentID is the destination's page it goes under, nil for the top
	ParentID *string
	// Title is the page's new one, its own when empty
	Title string
	// IncludeChildren copies those below the page too, which a move always does
	IncludeChildren bool
	// Move trashes the pages in the source wiki once they are in the destination
	Move   bool
	UserID string
	// Admin lets a move take pages that others made
	Admin bool
	// FilesAddress and PagesAddress are where the destination's images and files, and its pages, are in the API and
	// the app, without the instance's path prefix, as links to them are written
	FilesAddress string
	PagesAddress string
	// MaxImagesBytes and MaxAttachmentsBytes are the most the destination's images, and its files, may take up in all
	MaxImagesBytes      int64
	MaxAttachmentsBytes int64
	// AttachmentsAllowed is whether the destination may take files, which needs a subscription where one is required
	AttachmentsAllowed bool
}

// WikiExportMaxBytes is the most a wiki export may hold, its pages and its images and files together
const WikiExportMaxBytes = 1 << 30

// WikiExportFile says what an image or file of a wiki is, without its bytes
type WikiExportFile struct {
	ID string `json:"id"`
	// Image is false for a file
	Image bool `json:"image"`
	// Name is empty for an image
	Name        string `json:"name"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
}

// WikiPageWatchEntry is a page a person watches
type WikiPageWatchEntry struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	IncludeChildren bool   `json:"includeChildren"`
}

// WikiPageWatch is whether a person watches a page, to be told when it is saved, commented on, moved or deleted, and
// whether the pages under it are watched too
type WikiPageWatch struct {
	Watching        bool `json:"watching"`
	IncludeChildren bool `json:"includeChildren"`
}
