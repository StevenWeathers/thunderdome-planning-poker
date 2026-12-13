package thunderdome

import (
	"errors"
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
	// ErrWikiPageChanged is returned when a page was saved by someone else since the version being saved over
	ErrWikiPageChanged = errors.New("WIKI_PAGE_CHANGED")
	// ErrWikiParentInvalid is returned when a page is put under itself, one below it, or one that isn't in the wiki
	ErrWikiParentInvalid = errors.New("WIKI_PARENT_INVALID")
	// ErrWikiFull is returned when a wiki already has as many pages as it can
	ErrWikiFull = errors.New("WIKI_FULL")
	// ErrWikiPageForbidden is returned when someone other than an admin deletes pages that others made
	ErrWikiPageForbidden = errors.New("WIKI_PAGE_FORBIDDEN")
)

// WikiPageInput is what a save of a page holds
type WikiPageInput struct {
	Title    string
	BodyHTML string
}

// Normalize tidies and validates the title, the body is sanitized where it is stored
func (p *WikiPageInput) Normalize() error {
	p.Title = strings.TrimSpace(strings.ToValidUTF8(p.Title, ""))
	p.BodyHTML = strings.ToValidUTF8(p.BodyHTML, "")
	if p.Title == "" || utf8.RuneCountInString(p.Title) > WikiPageTitleMaxLength {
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
}

// WikiPage is a page as it was last saved
type WikiPage struct {
	WikiPageSummary
	// BodyHTML is sanitized
	BodyHTML string `json:"bodyHtml"`
	// Version goes up with each save, which must say the one it started from
	Version int `json:"version"`
	// CreatedByID is empty when their account is gone
	CreatedByID   string    `json:"createdById"`
	UpdatedByName string    `json:"updatedByName"`
	UpdatedAt     time.Time `json:"updatedAt"`
}
