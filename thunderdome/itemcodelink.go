package thunderdome

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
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

var (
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
