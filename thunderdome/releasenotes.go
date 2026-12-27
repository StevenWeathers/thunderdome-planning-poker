package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ReleaseNotesTitleMaxLength is the longest title of release notes
	ReleaseNotesTitleMaxLength = 200
	// ReleaseNotesBodyMaxLength is the longest HTML of release notes
	ReleaseNotesBodyMaxLength = 100000
)

var (
	// ErrReleaseNotesInvalid is returned when the title of release notes is missing, or a field is too long
	ErrReleaseNotesInvalid = errors.New("RELEASE_NOTES_INVALID")
	// ErrReleaseNotesChanged is returned when someone else saved the notes since they were opened
	ErrReleaseNotesChanged = errors.New("RELEASE_NOTES_CHANGED")
	// ErrReleaseNotesNotFound is returned when no notes are written, or none are published at the address
	ErrReleaseNotesNotFound = errors.New("RELEASE_NOTES_NOT_FOUND")
	// ErrReleaseNotReleased is returned when publishing the notes of a release that isn't released
	ErrReleaseNotReleased = errors.New("RELEASE_NOT_RELEASED")
	// ErrReleaseNotesPortalOff is returned when publishing without a feedback portal that can show the notes
	ErrReleaseNotesPortalOff = errors.New("RELEASE_NOTES_PORTAL_OFF")
)

// ReleaseNotes says what shipped in a release
type ReleaseNotes struct {
	ReleaseID string `json:"releaseId"`
	// Title is the release's name until notes are saved
	Title string `json:"title"`
	// Body is sanitized HTML
	Body string `json:"body"`
	// Version counts the saves, 0 before the first. A save names the one it started from.
	Version int `json:"version"`
	// PublishedAt is set while the notes are published on the feedback portal, until then they are a draft
	PublishedAt *time.Time `json:"publishedAt"`
	UpdatedAt   *time.Time `json:"updatedAt"`
	// PortalSlug is the address of the feedback portal that can show the notes, empty when there is none
	PortalSlug string `json:"portalSlug"`
}

// ReleaseNotesInput holds the values release notes are saved with
type ReleaseNotesInput struct {
	Title string
	Body  string
	// Version is that of the notes when they were opened, 0 when there were none
	Version int
}

// Normalize tidies and validates the values that don't depend on the database
func (r *ReleaseNotesInput) Normalize() error {
	r.Title = strings.Join(strings.Fields(strings.ToValidUTF8(r.Title, "")), " ")
	r.Body = strings.TrimSpace(strings.ToValidUTF8(r.Body, ""))
	if r.Title == "" || utf8.RuneCountInString(r.Title) > ReleaseNotesTitleMaxLength ||
		utf8.RuneCountInString(r.Body) > ReleaseNotesBodyMaxLength || r.Version < 0 {
		return ErrReleaseNotesInvalid
	}

	return nil
}

// ReleaseNotesItemGroup is the delivered work items of one type, for notes to start from
type ReleaseNotesItemGroup struct {
	TypeName string   `json:"typeName"`
	Titles   []string `json:"titles"`
}

// FeedbackReleaseNotes is what anyone sees of published release notes
type FeedbackReleaseNotes struct {
	ReleaseID string `json:"releaseId"`
	Title     string `json:"title"`
	// Body is sanitized HTML
	Body       string    `json:"body"`
	ReleasedAt time.Time `json:"releasedAt"`
	// Ideas are the public posts linked to the release or to its work items
	Ideas []*FeedbackReleaseIdea `json:"ideas"`
}

// FeedbackReleaseIdea is a public post that release notes answer
type FeedbackReleaseIdea struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

// FeedbackReleaseNotesPage is a page of published release notes, newest release first
type FeedbackReleaseNotesPage struct {
	Entries []*FeedbackReleaseNotes `json:"entries"`
	Total   int                     `json:"total"`
}
