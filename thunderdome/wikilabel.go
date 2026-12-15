package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// WikiLabelNameMaxLength is the longest name of a wiki label, in characters
	WikiLabelNameMaxLength = 30
	// WikiLabelsMax is the most labels a wiki has
	WikiLabelsMax = 100
	// WikiPageLabelsMax is the most labels a page has
	WikiPageLabelsMax = 10
	// WikiReviewDateLayout is how a review date is written, as a day
	WikiReviewDateLayout = "2006-01-02"
)

var (
	// ErrWikiLabelNotFound is returned when a wiki has no such label
	ErrWikiLabelNotFound = errors.New("WIKI_LABEL_NOT_FOUND")
	// ErrWikiLabelInvalid is returned for a label with no name, or one that is too long
	ErrWikiLabelInvalid = errors.New("WIKI_LABEL_INVALID")
	// ErrWikiLabelExists is returned for a label named as another of the wiki is, whatever the case
	ErrWikiLabelExists = errors.New("WIKI_LABEL_EXISTS")
	// ErrWikiLabelsFull is returned when a wiki has as many labels as it can, or a page as many as it can hold
	ErrWikiLabelsFull = errors.New("WIKI_LABELS_FULL")
	// ErrWikiOwnerInvalid is returned for a page's new owner who can't read the page
	ErrWikiOwnerInvalid = errors.New("WIKI_OWNER_INVALID")
	// ErrWikiReviewDateInvalid is returned for a review date that isn't a day
	ErrWikiReviewDateInvalid = errors.New("WIKI_REVIEW_DATE_INVALID")
)

// WikiLabel is a name a wiki's pages are grouped by
type WikiLabel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Pages is how many pages have it, which is left out of one listed for a page
	Pages int `json:"pages"`
}

// NormalizeWikiLabelName tidies the name of a label and checks it
func NormalizeWikiLabelName(name string) (string, error) {
	name = strings.Join(strings.Fields(strings.ToValidUTF8(name, "")), " ")
	if name == "" || utf8.RuneCountInString(name) > WikiLabelNameMaxLength {
		return "", ErrWikiLabelInvalid
	}

	return name, nil
}

// ParseWikiReviewDate reads a review date, nil for none when the date is empty
func ParseWikiReviewDate(date string) (*time.Time, error) {
	date = strings.TrimSpace(date)
	if date == "" {
		return nil, nil
	}
	parsed, err := time.Parse(WikiReviewDateLayout, date)
	if err != nil {
		return nil, ErrWikiReviewDateInvalid
	}

	return &parsed, nil
}
