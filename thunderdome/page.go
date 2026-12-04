package thunderdome

import "errors"

const (
	// PageTitleMaxLength is the longest title a page published to another tool may have
	PageTitleMaxLength = 255
	// PageMaxSections and PageMaxItems keep a page to what a retro can fill, as a guard against what is sent
	PageMaxSections = 30
	PageMaxItems    = 2000
	// PageTextMaxLength is the longest text of one item of a page
	PageTextMaxLength = 20000
)

// ErrPageInvalid is a page to publish that isn't one a tool could be asked to make
var ErrPageInvalid = errors.New("PAGE_INVALID")

// NewPage is a page to be made in a wiki. Its content is in a shape common to every tool, which each renders in its
// own markup, so that what a person wrote can only ever be shown as text.
type NewPage struct {
	// SpaceKey is where the page is made, and ParentID the page it goes under, empty for the top of the space
	SpaceKey string
	ParentID string
	Title    string
	Sections []PageSection
}

// PageSection is a heading with a list under it
type PageSection struct {
	Heading string
	Items   []PageItem
}

// PageItem is one entry of a list
type PageItem struct {
	Text string
	// Tags are shown after the text
	Tags []string
	// Done is nil for an entry that isn't a task
	Done *bool
	// Assignees are who a task is for
	Assignees []string
}

// PageParent is a page that another can be made under
type PageParent struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// PublishedPage is a page that was made
type PublishedPage struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

// ErrPageOutcomeUnknown is a page that may have been made, because the tool didn't answer. Whoever published it checks
// before trying again.
var ErrPageOutcomeUnknown = errors.New("PAGE_OUTCOME_UNKNOWN")
