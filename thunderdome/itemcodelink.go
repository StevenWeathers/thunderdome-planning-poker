package thunderdome

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	// CodeLinkMaxPerItem is the most commits and pull requests a work item keeps, more are ignored
	CodeLinkMaxPerItem = 200
	// CodeLinkMaxTitleLength is the longest title kept, in characters, a longer one is cut
	CodeLinkMaxTitleLength = 300
	// CodeLinkMaxFieldLength is the longest repository, reference, author or branch kept, in characters
	CodeLinkMaxFieldLength = 200
	// CodeLinkSecretLength is the number of random bytes in a project's code webhook secret
	CodeLinkSecretLength = 32
)

// The kinds of code a work item is linked to
const (
	CodeLinkCommit      = "commit"
	CodeLinkPullRequest = "pullRequest"
)

// The states a pull request is in, commits have none
const (
	CodeLinkOpen   = "open"
	CodeLinkMerged = "merged"
	CodeLinkClosed = "closed"
)

// The pull request events a project can move work items on
const (
	CodeEventOpened = "opened"
	CodeEventMerged = "merged"
	CodeEventClosed = "closed"
)

// CodeEvents are the events that can have a rule, in the order they are shown
var CodeEvents = []string{CodeEventOpened, CodeEventMerged, CodeEventClosed}

var (
	// ErrCodeStatusRuleInvalid is returned when a rule is for an event that doesn't exist, or a status the project doesn't offer
	ErrCodeStatusRuleInvalid = errors.New("CODE_STATUS_RULE_INVALID")
	// ErrCodeEventInvalid is returned when a code event is missing what it needs or isn't one that is understood
	ErrCodeEventInvalid = errors.New("CODE_EVENT_INVALID")
	// ErrCodeWebhookNotFound is returned when the project has no code webhook secret
	ErrCodeWebhookNotFound = errors.New("CODE_WEBHOOK_NOT_FOUND")
	// ErrCodeWebhookUnauthorized is returned when a code webhook doesn't prove it knows the project's secret
	ErrCodeWebhookUnauthorized = errors.New("CODE_WEBHOOK_UNAUTHORIZED")
)

// ItemCodeLink is a commit or pull request, from any code host, that mentions a work item
type ItemCodeLink struct {
	ID     string `json:"id"`
	ItemID string `json:"itemId"`
	// Kind is CodeLinkCommit or CodeLinkPullRequest
	Kind string `json:"kind"`
	// Repository is the name of the repository on its host, as the host gives it
	Repository string `json:"repository"`
	// Reference is the commit hash, or the number of the pull request
	Reference string `json:"reference"`
	URL       string `json:"url"`
	Title     string `json:"title"`
	// Status is the state of a pull request, empty for a commit
	Status    string    `json:"status"`
	Author    string    `json:"author"`
	Branch    string    `json:"branch"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// CodeEvent is a commit or pull request told of by a code host's webhook, in a form that is the same for every host
type CodeEvent struct {
	Kind       string `json:"kind"`
	Repository string `json:"repository"`
	Reference  string `json:"reference"`
	URL        string `json:"url"`
	Title      string `json:"title"`
	Status     string `json:"status"`
	Author     string `json:"author"`
	Branch     string `json:"branch"`
	// Text is everything that may name work items, such as a commit message or the description of a pull request
	Text string `json:"text"`
	// ItemKeys are work items the sender names itself, along with those found in the text
	ItemKeys []string `json:"itemKeys"`
	// Draft is set for a pull request that isn't ready for review, which doesn't move work items until it is
	Draft bool `json:"draft"`
}

// CodeEventResult is what a code event did to a project's work items
type CodeEventResult struct {
	// Linked are the keys of the work items the event was linked to
	Linked []string `json:"linked"`
	// Moved are the keys of the work items whose status the project's rules changed
	Moved []string `json:"moved"`
	// Skipped are the keys of the work items a rule couldn't move, because their workflow didn't allow it
	Skipped []string `json:"skipped"`
}

// CodeWebhook is a project's code webhook, with its secret only when it was just made
type CodeWebhook struct {
	ProjectID string `json:"projectId"`
	// Secret is only given when it is created or rotated, it can't be read again
	Secret    string    `json:"secret,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func truncateRunes(value string, limit int) string {
	if utf8.RuneCountInString(value) <= limit {
		return value
	}

	return string([]rune(value)[:limit])
}

// Normalize checks a code event and trims its fields to what is kept. Only a commit or pull request that can be told
// apart and visited is kept, titles are cut instead of refused because a host decides what they are.
func (e CodeEvent) Normalize() (CodeEvent, error) {
	e.Kind = strings.TrimSpace(e.Kind)
	e.Repository = truncateRunes(strings.TrimSpace(e.Repository), CodeLinkMaxFieldLength)
	e.Reference = strings.TrimSpace(e.Reference)
	e.Status = strings.ToLower(strings.TrimSpace(e.Status))
	e.Author = truncateRunes(strings.TrimSpace(e.Author), CodeLinkMaxFieldLength)
	e.Branch = truncateRunes(strings.TrimSpace(e.Branch), CodeLinkMaxFieldLength)
	e.Title = truncateRunes(strings.TrimSpace(e.Title), CodeLinkMaxTitleLength)

	switch e.Kind {
	case CodeLinkCommit:
		e.Status = ""
	case CodeLinkPullRequest:
		if e.Status == "" {
			e.Status = CodeLinkOpen
		}
		if e.Status != CodeLinkOpen && e.Status != CodeLinkMerged && e.Status != CodeLinkClosed {
			return e, ErrCodeEventInvalid
		}
	default:
		return e, ErrCodeEventInvalid
	}
	if e.Reference == "" || utf8.RuneCountInString(e.Reference) > CodeLinkMaxFieldLength {
		return e, ErrCodeEventInvalid
	}

	link, err := NewItemWebLinkInput(e.URL, "")
	if err != nil {
		return e, ErrCodeEventInvalid
	}
	e.URL = link.URL
	if e.Title == "" {
		e.Title = e.Reference
	}

	return e, nil
}

// MentionedItemNumbers finds the work items of a project named in the texts, as numbers. A key is the project's key, a
// dash and the number, in any case, as in "TD-12" or a branch called "feature/td-12-fix". It isn't one when it is part
// of a longer word or number, as in "XTD-12" or "TD-123" for 12.
func MentionedItemNumbers(projectKey string, texts ...string) []int {
	if projectKey == "" {
		return nil
	}
	pattern := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(projectKey) + `-(\d{1,9})`)
	isWord := func(b byte) bool {
		return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b == '_'
	}

	seen := map[int]bool{}
	numbers := make([]int, 0)
	for _, text := range texts {
		for _, at := range pattern.FindAllStringSubmatchIndex(text, -1) {
			start, end := at[0], at[1]
			if start > 0 && isWord(text[start-1]) {
				continue
			}
			// the number goes on, so it is another item
			if end < len(text) && text[end] >= '0' && text[end] <= '9' {
				continue
			}
			number := 0
			for _, digit := range text[at[2]:at[3]] {
				number = number*10 + int(digit-'0')
			}
			if number > 0 && !seen[number] {
				seen[number] = true
				numbers = append(numbers, number)
			}
		}
	}

	return numbers
}

// CodeStatusRules are the statuses a project's work items move to when a pull request that names them is opened,
// merged or closed without being merged, by event. An event without one moves nothing.
type CodeStatusRules map[string]string

// Normalize checks the events and drops those without a status
func (r CodeStatusRules) Normalize() error {
	for event, statusID := range r {
		if !slices.Contains(CodeEvents, event) {
			return ErrCodeStatusRuleInvalid
		}
		if statusID == "" {
			delete(r, event)
			continue
		}
		if _, err := uuid.Parse(statusID); err != nil {
			return ErrCodeStatusRuleInvalid
		}
	}

	return nil
}

const closingPattern = `(?i)\b(?:fix(?:e[sd])?|close[sd]?|resolve[sd]?)\b:?[ \t]+%[1]s-\d+(?:[ \t]*(?:,|and|&)[ \t]*%[1]s-\d+)*`

// ClosingItemNumbers finds the work items of a project that the texts say they finish, with a keyword and the key,
// as in "Fixes TD-12", "closed: td-12" or "resolves TD-1, TD-2 and TD-3". A key that only is mentioned isn't one.
func ClosingItemNumbers(projectKey string, texts ...string) []int {
	if projectKey == "" {
		return nil
	}
	pattern := regexp.MustCompile(fmt.Sprintf(closingPattern, regexp.QuoteMeta(projectKey)))

	numbers := make([]int, 0)
	for _, text := range texts {
		for _, phrase := range pattern.FindAllString(text, -1) {
			for _, number := range MentionedItemNumbers(projectKey, phrase) {
				if !slices.Contains(numbers, number) {
					numbers = append(numbers, number)
				}
			}
		}
	}

	return numbers
}
