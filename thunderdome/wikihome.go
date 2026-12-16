package thunderdome

import (
	"errors"
	"time"
)

// How the pages under a page are ordered
const (
	// WikiChildrenSortManual is the order set by hand
	WikiChildrenSortManual = "manual"
	// WikiChildrenSortTitle is by title, A to Z
	WikiChildrenSortTitle = "title"
	// WikiChildrenSortChanged is by when they were last saved, newest first
	WikiChildrenSortChanged = "changed"
)

const (
	// WikiPinnedMax is the most pages a wiki keeps pinned
	WikiPinnedMax = 20
	// WikiRecentShown is the most recently viewed pages of a wiki that are listed
	WikiRecentShown = 10
	// WikiRecentKept is the most a person's views of a wiki's pages that are kept
	WikiRecentKept = 20
)

var (
	// ErrWikiDisplayInvalid is returned for a way to order the pages under a page that isn't one
	ErrWikiDisplayInvalid = errors.New("WIKI_DISPLAY_INVALID")
	// ErrWikiPinnedFull is returned when a wiki already has as many pages pinned as it can
	ErrWikiPinnedFull = errors.New("WIKI_PINNED_FULL")
)

// WikiPageDisplay is how a page shows the pages under it
type WikiPageDisplay struct {
	// ChildrenSort is manual, title or changed
	ChildrenSort string `json:"childrenSort"`
	// ShowChildren lists the pages under the page, below its text
	ShowChildren bool `json:"showChildren"`
}

// Normalize checks the way the pages are ordered, which is by hand when empty
func (d *WikiPageDisplay) Normalize() error {
	switch d.ChildrenSort {
	case "":
		d.ChildrenSort = WikiChildrenSortManual
	case WikiChildrenSortManual, WikiChildrenSortTitle, WikiChildrenSortChanged:
	default:
		return ErrWikiDisplayInvalid
	}

	return nil
}

// WikiHome is where a wiki opens, and the pages kept above its tree
type WikiHome struct {
	// HomePageID is the page opened when none is named, empty for none
	HomePageID string `json:"homePageId"`
	// PinnedIDs are the pages pinned, in the order they were
	PinnedIDs []string `json:"pinnedIds"`
}

// WikiHomeInput chooses the page a wiki opens on, none when empty
type WikiHomeInput struct {
	PageID string `json:"pageId" validate:"omitempty,uuid"`
}

// WikiPinInput pins a page to the top of a wiki, or takes it off
type WikiPinInput struct {
	Pinned bool `json:"pinned"`
}

// WikiRecentPage is a page a person opened lately
type WikiRecentPage struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Icon     string    `json:"icon"`
	ViewedAt time.Time `json:"viewedAt"`
}

// WikiSearchParams is what a search of wiki pages asks for. Words that start with # are labels, as they always were.
type WikiSearchParams struct {
	// Search is the words, which pages need all of, or labels
	Search string
	// WikiID narrows the search to one wiki, empty for every wiki the person can read
	WikiID string
	// OwnerID narrows it to the pages a person owns, empty for any
	OwnerID string
	// ChangedFrom and ChangedTo are the first and last day a page was saved in, either may be empty
	ChangedFrom string
	ChangedTo   string
	// ApprovalStatus narrows it to the pages in one state of sign off, empty for any
	ApprovalStatus string
	Limit          int
	Offset         int
}

// WikiSearchMarkStart and WikiSearchMarkEnd surround the words found in a snippet, which no page text has
const (
	WikiSearchMarkStart = ""
	WikiSearchMarkEnd   = ""
)

// ParseWikiSearchDate checks a day a search is narrowed by, empty for none
func ParseWikiSearchDate(day string) (string, error) {
	if day == "" {
		return "", nil
	}
	if _, err := time.Parse(WikiReviewDateLayout, day); err != nil {
		return "", ErrWikiReviewDateInvalid
	}

	return day, nil
}
