package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// How often a 1:1 recurs, empty for one that doesn't
var oneOnOneFrequencies = []string{"", "weekly", "biweekly", "monthly"}

// Limits of what a 1:1 holds
const (
	OneOnOneContentMaxLength = 2000
	OneOnOneNoteMaxLength    = 10000
	OneOnOneMaxItems         = 100
	// ten years of weekly meetings
	OneOnOneMeetingsLimit      = 520
	OneOnOneTalkingPointsLimit = 50
	OneOnOneTitleLength        = 120
)

// Agenda and action items of a meeting
const (
	OneOnOneTopic  = "topic"
	OneOnOneAction = "action"
)

// What can be brought to a 1:1 to talk about
const (
	OneOnOneRefGoal     = "goal"
	OneOnOneRefShoutout = "shoutout"
	OneOnOneRefFeedback = "feedback"
	OneOnOneRefGrowth   = "growth"
)

var (
	// ErrOneOnOneNotFound is no such 1:1, meeting or item, or one the person isn't part of
	ErrOneOnOneNotFound = errors.New("ONE_ON_ONE_NOT_FOUND")
	// ErrOneOnOneInvalid is something that can't be saved as given
	ErrOneOnOneInvalid = errors.New("ONE_ON_ONE_INVALID")
	// ErrOneOnOneUnavailable is a person there can't be a 1:1 with, or a feature turned off
	ErrOneOnOneUnavailable = errors.New("ONE_ON_ONE_UNAVAILABLE")
	// ErrOneOnOneReadOnly is a 1:1 that has ended, or isn't agreed to yet
	ErrOneOnOneReadOnly = errors.New("ONE_ON_ONE_READ_ONLY")
	// ErrOneOnOneExists is a 1:1 or open meeting that is already there
	ErrOneOnOneExists = errors.New("ONE_ON_ONE_EXISTS")
	// ErrOneOnOneFull is a meeting with as many items as it may have
	ErrOneOnOneFull = errors.New("ONE_ON_ONE_FULL")
)

// OneOnOneOrganization is an organization the person has or can have 1:1s in
type OneOnOneOrganization struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// CanWrite is false for someone who only looks on
	CanWrite bool `json:"canWrite"`
}

// OneOnOnePerson is someone a 1:1 can be started with
type OneOnOnePerson struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Linked people report one to the other, and need not agree first
	Linked bool `json:"linked"`
}

// OneOnOne is the regular conversation between the person asking and one other
type OneOnOne struct {
	ID               string `json:"id"`
	OrganizationID   string `json:"organizationId"`
	OrganizationName string `json:"organizationName"`
	// OtherID and OtherName are empty once their account is deleted
	OtherID   string `json:"otherId"`
	OtherName string `json:"otherName"`
	Frequency string `json:"frequency"`
	// Requested waits for the other to agree, RequestedByMe says who is waiting on whom
	Requested     bool `json:"requested"`
	RequestedByMe bool `json:"requestedByMe"`
	// CanWrite is false for a 1:1 that has ended, which both can still read
	CanWrite bool `json:"canWrite"`
	// NextDate is the date of the open meeting, YYYY-MM-DD, empty when there is none
	NextDate string `json:"nextDate"`
	// LastDate is the date of the latest meeting held, YYYY-MM-DD, empty when none has been
	LastDate string `json:"lastDate"`
	// OpenTopics and OpenActions are what is yet to be talked over or done
	OpenTopics  int `json:"openTopics"`
	OpenActions int `json:"openActions"`
}

// OneOnOneItem is an agenda topic or action of a meeting
type OneOnOneItem struct {
	ID         string `json:"id"`
	Kind       string `json:"kind" enums:"topic,action"`
	Content    string `json:"content"`
	AuthorID   string `json:"authorId"`
	AssigneeID string `json:"assigneeId"`
	Done       bool   `json:"done"`
	// RefType and RefTitle name what was brought to talk about. The title is empty for a reader who can't open it.
	RefType  string `json:"refType"`
	RefTitle string `json:"refTitle"`
}

// OneOnOneMeeting is one occasion, with the note only the person asking can read
type OneOnOneMeeting struct {
	ID     string          `json:"id"`
	Date   string          `json:"date"`
	Closed bool            `json:"closed"`
	Note   string          `json:"note"`
	Items  []*OneOnOneItem `json:"items"`
}

// OneOnOneDetail is a 1:1 with its meetings, the latest first
type OneOnOneDetail struct {
	OneOnOne
	Meetings []*OneOnOneMeeting `json:"meetings"`
}

// OneOnOneTalkingPoint is something both can read that can be put on the agenda
type OneOnOneTalkingPoint struct {
	Type  string `json:"type" enums:"goal,shoutout,feedback"`
	ID    string `json:"id"`
	Title string `json:"title"`
}

// ValidOneOnOneFrequency says whether a 1:1 can recur this often
func ValidOneOnOneFrequency(frequency string) bool {
	return slices.Contains(oneOnOneFrequencies, frequency)
}

// NextOneOnOneDate is the date of the meeting after one, never before today
func NextOneOnOneDate(last time.Time, frequency string, today time.Time) time.Time {
	for n := 1; ; n++ {
		var next time.Time
		switch frequency {
		case "weekly":
			next = last.AddDate(0, 0, 7*n)
		case "biweekly":
			next = last.AddDate(0, 0, 14*n)
		case "monthly":
			// the same day of the month, or its last where it is shorter
			first := time.Date(last.Year(), last.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
			next = first.AddDate(0, 0, min(last.Day(), first.AddDate(0, 1, -1).Day())-1)
		default:
			return last
		}
		if !next.Before(today) {
			return next
		}
	}
}

// OneOnOneItemInput is an agenda topic or action to add
type OneOnOneItemInput struct {
	Kind       string
	Content    string
	AssigneeID string
	RefType    string
	RefID      string
}

// Normalize tidies and validates the input. A topic may be only what was brought to talk about.
func (i *OneOnOneItemInput) Normalize() error {
	i.Content = strings.TrimSpace(strings.ToValidUTF8(strings.ReplaceAll(i.Content, "\x00", ""), ""))
	refs := []string{"", OneOnOneRefGoal, OneOnOneRefShoutout, OneOnOneRefFeedback, OneOnOneRefGrowth}
	if (i.Kind != OneOnOneTopic && i.Kind != OneOnOneAction) || !slices.Contains(refs, i.RefType) ||
		(i.RefType == "") != (i.RefID == "") || (i.Content == "" && i.RefType == "") ||
		utf8.RuneCountInString(i.Content) > OneOnOneContentMaxLength {
		return ErrOneOnOneInvalid
	}

	return nil
}
