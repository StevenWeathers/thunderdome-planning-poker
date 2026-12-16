package thunderdome

import (
	"errors"
	"time"
)

// Frequencies a member can choose for their team's digest
const (
	DigestFrequencyEvery  = "every"
	DigestFrequencyWeekly = "weekly"
	DigestFrequencyOff    = "off"
)

// Most of each list a digest shows, the rest is counted
const (
	DigestMaxItems    = 10
	DigestMaxCheckins = 50
	// DigestMaxDays is the longest stretch a digest looks back over
	DigestMaxDays = 7
)

// ErrInvalidDigest is for a schedule or choice that isn't allowed
var ErrInvalidDigest = errors.New("INVALID_DIGEST")

// DigestSetting is how a team's digest is scheduled
type DigestSetting struct {
	Enabled bool `json:"enabled"`
	// Weekdays is a bitmask, Sunday is 1, Monday 2, Tuesday 4 and so on
	Weekdays int `json:"weekdays"`
	// SendHour is the hour of the day, 0 to 23, in Timezone
	SendHour int `json:"sendHour"`
	// Timezone is an IANA zone name, the team's check-in zone or UTC when blank
	Timezone string `json:"timezone"`
}

// DigestMember is what a member chose about their team's digest
type DigestMember struct {
	Frequency string `json:"frequency"`
}

// DigestCheckin is one person's check-in in a digest
type DigestCheckin struct {
	Name        string `json:"name"`
	CheckinDate string `json:"checkinDate"`
	Yesterday   string `json:"yesterday"`
	Today       string `json:"today"`
	Blockers    string `json:"blockers"`
	GoalsMet    bool   `json:"goalsMet"`
}

// DigestItem is a work item in a digest
type DigestItem struct {
	ID          string `json:"id"`
	Key         string `json:"key"`
	Title       string `json:"title"`
	ProjectID   string `json:"projectId"`
	ProjectName string `json:"projectName"`
	Status      string `json:"status"`
}

// DigestItems is the work items of one kind, the first few and how many there are
type DigestItems struct {
	Total int           `json:"total"`
	Items []*DigestItem `json:"items"`
}

// TeamDigest is what happened in a team over a stretch of time, for one reader. It holds only what the reader can open.
type TeamDigest struct {
	TeamID   string `json:"teamId"`
	TeamName string `json:"teamName"`
	Since    string `json:"since"`
	Until    string `json:"until"`
	// Checkins are the check-ins made in the stretch, and CheckinTotal how many there are
	Checkins       []*DigestCheckin `json:"checkins"`
	CheckinTotal   int              `json:"checkinTotal"`
	GoalsMetTotal  int              `json:"goalsMetTotal"`
	BlockerTotal   int              `json:"blockerTotal"`
	ItemsCompleted DigestItems      `json:"itemsCompleted"`
	ItemsStarted   DigestItems      `json:"itemsStarted"`
	ItemsBlocked   DigestItems      `json:"itemsBlocked"`
	ItemsAdded     DigestItems      `json:"itemsAdded"`
}

// IsEmpty is whether there is nothing in the digest worth sending
func (d *TeamDigest) IsEmpty() bool {
	return d.CheckinTotal == 0 && d.ItemsCompleted.Total == 0 && d.ItemsStarted.Total == 0 &&
		d.ItemsBlocked.Total == 0 && d.ItemsAdded.Total == 0
}

// DigestRecipient is a member due their team's digest
type DigestRecipient struct {
	UserID string
	Name   string
	Email  string
	// Since is where the digest starts, when they were last sent one, zero if never
	Since time.Time
}
