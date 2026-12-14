package thunderdome

import (
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The ways a work item can be a person's work
const (
	WorkViewAssigned = "assigned"
	WorkViewReported = "reported"
	WorkViewWatching = "watching"
)

const (
	// ItemSearchMaxLength is the longest text searched for
	ItemSearchMaxLength = 200
	// ItemSearchMaxTerms is the most words of a search that are matched
	ItemSearchMaxTerms = 8
	// ItemListMaxLimit is the most items one request of work or search results returns
	ItemListMaxLimit = 100
)

// Where a search found what it was looking for
const (
	MatchedTitle       = "title"
	MatchedReference   = "reference"
	MatchedDescription = "description"
	MatchedComment     = "comment"
)

// SearchExcerpt is the text around the first of the terms found in it, empty when none are
func SearchExcerpt(text string, terms []string) string {
	runes := []rune(text)
	lowered := make([]rune, len(runes))
	for index, r := range runes {
		lowered[index] = unicode.ToLower(r)
	}
	haystack := string(lowered)

	at := -1
	for _, term := range terms {
		if found := strings.Index(haystack, term); found >= 0 {
			if position := utf8.RuneCountInString(haystack[:found]); at < 0 || position < at {
				at = position
			}
		}
	}
	if at < 0 {
		return ""
	}

	start, end := max(0, at-40), min(len(runes), at+100)
	result := strings.TrimSpace(string(runes[start:end]))
	if start > 0 {
		result = "…" + result
	}
	if end < len(runes) {
		result += "…"
	}

	return result
}

// SearchTerms splits a search into the words to match, lowercased and each once
func SearchTerms(search string) []string {
	terms := make([]string, 0)
	for _, term := range strings.Fields(strings.ToLower(strings.ToValidUTF8(search, ""))) {
		if len(terms) < ItemSearchMaxTerms && !slices.Contains(terms, term) {
			terms = append(terms, term)
		}
	}

	return terms
}

// LookupSummary names a type or priority of a project whose own may not be at hand
type LookupSummary struct {
	Name     string `json:"name"`
	Key      string `json:"key"`
	IsGlobal bool   `json:"isGlobal"`
	Color    string `json:"color"`
}

// FoundItem is a work item listed from across projects
type FoundItem struct {
	ID          string           `json:"id"`
	ProjectID   string           `json:"projectId"`
	ProjectName string           `json:"projectName"`
	ItemKey     string           `json:"itemKey"`
	Title       string           `json:"title"`
	Type        LookupSummary    `json:"type"`
	Status      LinkedItemStatus `json:"status"`
	Priority    *LookupSummary   `json:"priority"`
	SprintName  string           `json:"sprintName"`
	// EndDate is YYYY-MM-DD, empty when not set
	EndDate   string    `json:"endDate"`
	Archived  bool      `json:"archived"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ItemSearchResult is a work item matching a search, with why it did
type ItemSearchResult struct {
	FoundItem
	// MatchedIn is title, reference, description or comment
	MatchedIn string `json:"matchedIn"`
	// Snippet is the text around a match outside the title and key, or the whole external reference
	Snippet string `json:"snippet"`
}
