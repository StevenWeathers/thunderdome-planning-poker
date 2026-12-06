package thunderdome

import (
	"errors"
	"time"
)

// StoryboardMaxSnapshots is the most named snapshots a storyboard keeps
const StoryboardMaxSnapshots = 20

// StoryboardSnapshotNameMaxLength is the most characters the name of a snapshot can have
const StoryboardSnapshotNameMaxLength = 255

// StoryboardHistoryDefaultDays is how long events are kept when nothing else is configured
const StoryboardHistoryDefaultDays = 30

// StoryboardHistoryMaxLimit is the most events one request lists
const StoryboardHistoryMaxLimit = 200

// ErrStoryboardSnapshotNotFound is returned when a snapshot isn't one of the storyboard
var ErrStoryboardSnapshotNotFound = errors.New("STORYBOARD_SNAPSHOT_NOT_FOUND")

// ErrStoryboardSnapshotLimit is returned when a storyboard already has the most snapshots it keeps
var ErrStoryboardSnapshotLimit = errors.New("STORYBOARD_SNAPSHOT_LIMIT")

// ErrStoryboardStoriesInvalid is returned when stories to archive or restore aren't stories of the storyboard
var ErrStoryboardStoriesInvalid = errors.New("STORYBOARD_STORIES_INVALID")

// StoryboardEvent is something that someone did on a storyboard
type StoryboardEvent struct {
	ID       int64  `json:"id"`
	UserID   string `json:"userId"`
	UserName string `json:"userName"`
	Type     string `json:"type"`
	StoryID  string `json:"storyId,omitempty"`
	// Subject is what it was done to, a name
	Subject string `json:"subject"`
	// Detail is what it was changed to, for the changes that have a short value
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"createdAt"`
}

// StoryboardSnapshot is a named copy of a storyboard, the copy itself is only used to restore it
type StoryboardSnapshot struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	CreatedBy     string    `json:"createdBy"`
	CreatedByName string    `json:"createdByName"`
	CreatedAt     time.Time `json:"createdAt"`
	Goals         int       `json:"goals"`
	Stories       int       `json:"stories"`
}

// StoryboardArchivedStory is a story that was archived, with where it will be when restored
type StoryboardArchivedStory struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	GoalName       string    `json:"goalName"`
	ColumnName     string    `json:"columnName"`
	ArchivedBy     string    `json:"archivedBy"`
	ArchivedByName string    `json:"archivedByName"`
	ArchivedAt     time.Time `json:"archivedAt"`
}
