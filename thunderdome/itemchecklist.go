package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ItemChecklistMaxPerItem is the most checklist entries a work item has
	ItemChecklistMaxPerItem = 100
	// ItemChecklistMaxTextLength is the longest an entry's text is, in characters
	ItemChecklistMaxTextLength = 255
)

var (
	// ErrChecklistEntryNotFound is returned when the item has no such checklist entry
	ErrChecklistEntryNotFound = errors.New("CHECKLIST_ENTRY_NOT_FOUND")
	// ErrChecklistEntryInvalid is returned when an entry has no text, or too much
	ErrChecklistEntryInvalid = errors.New("CHECKLIST_ENTRY_INVALID")
	// ErrChecklistLimitReached is returned when the item has as many checklist entries as it may
	ErrChecklistLimitReached = errors.New("CHECKLIST_LIMIT_REACHED")
	// ErrChecklistNoSubItemType is returned when an item's type has no level below it to make a sub-item of
	ErrChecklistNoSubItemType = errors.New("CHECKLIST_NO_SUB_ITEM_TYPE")
)

// ItemChecklistEntry is one step in a work item's checklist
type ItemChecklistEntry struct {
	ID      string `json:"id"`
	ItemID  string `json:"itemId"`
	Text    string `json:"text"`
	Checked bool   `json:"checked"`
	// CriterionID is the criterion of the project's definitions it comes from, empty for an entry of the item's own
	CriterionID string `json:"criterionId"`
	// Position orders the entries of an item from 0
	Position  int       `json:"position"`
	CreatedAt time.Time `json:"createdAt"`
}

// ItemChecklistEntryPatch changes an entry, the nil fields stay as they are
type ItemChecklistEntryPatch struct {
	Text    *string
	Checked *bool
	// Position moves the entry to this place in the checklist, counting from 0
	Position *int
}

// NormalizeItemChecklistTexts splits text into the entries it adds, one for each line that isn't blank, so that a
// pasted list adds an entry for each of its lines
func NormalizeItemChecklistTexts(text string) ([]string, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	texts := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if utf8.RuneCountInString(line) > ItemChecklistMaxTextLength {
			return nil, ErrChecklistEntryInvalid
		}
		texts = append(texts, line)
	}
	if len(texts) == 0 || len(texts) > ItemChecklistMaxPerItem {
		return nil, ErrChecklistEntryInvalid
	}

	return texts, nil
}

// NormalizeItemChecklistText trims the text of one entry, which has to be a single line
func NormalizeItemChecklistText(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" || strings.ContainsAny(text, "\r\n") || utf8.RuneCountInString(text) > ItemChecklistMaxTextLength {
		return "", ErrChecklistEntryInvalid
	}

	return text, nil
}
