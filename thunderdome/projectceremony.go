package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// CeremoniesMax is the most ceremonies a project has
	CeremoniesMax = 50
	// CeremonyMaxTitleLength is the longest ceremony title accepted, in characters
	CeremonyMaxTitleLength = 100
	// CeremonyMaxIntervalWeeks is the most weeks apart two ceremonies may be held
	CeremonyMaxIntervalWeeks = 52
	// CeremonyMaxAttendees is the most people a ceremony may be limited to
	CeremonyMaxAttendees = 500
	// CeremonyMaxOccurrenceDays is the most days one list of occurrences covers
	CeremonyMaxOccurrenceDays = 366
	// CeremonyStartTimeLayout is how the time of day a ceremony starts is written, on a 24 hour clock
	CeremonyStartTimeLayout = "15:04"
)

var (
	// ErrCeremonyNotFound is returned when the project has no such ceremony
	ErrCeremonyNotFound = errors.New("CEREMONY_NOT_FOUND")
	// ErrCeremonyInvalid is returned when the title, the time, the days or the people of a ceremony can't be used
	ErrCeremonyInvalid = errors.New("CEREMONY_INVALID")
	// ErrCeremonyOccurrenceInvalid is returned when cancelling a day the ceremony is not held on
	ErrCeremonyOccurrenceInvalid = errors.New("CEREMONY_OCCURRENCE_INVALID")
	// ErrCeremonyLimitReached is returned when the project has as many ceremonies as it may
	ErrCeremonyLimitReached = errors.New("CEREMONY_LIMIT_REACHED")
)

// ProjectCeremony is a meeting a project holds again and again, such as a standup
type ProjectCeremony struct {
	ID            string `json:"id"`
	ProjectID     string `json:"projectId"`
	CategoryID    string `json:"categoryId"`
	CategoryName  string `json:"categoryName"`
	CategoryColor string `json:"categoryColor"`
	Title         string `json:"title"`
	// DurationMinutes is how long it takes
	DurationMinutes int `json:"durationMinutes"`
	// StartTime is the time of day it starts, HH:MM, in TimeZone
	StartTime string `json:"startTime"`
	// TimeZone is an IANA zone such as America/New_York, so that 9am stays 9am through daylight saving
	TimeZone string `json:"timeZone"`
	// Weekdays are the days of the week it is held on, 0 for Sunday to 6 for Saturday
	Weekdays []int `json:"weekdays"`
	// IntervalWeeks is 1 when it is held every week, 2 every other week, and so on
	IntervalWeeks int `json:"intervalWeeks"`
	// StartDate is the first day it can be held, YYYY-MM-DD, and the weeks are counted from its Monday
	StartDate string `json:"startDate"`
	// EndDate is the last day it can be held, YYYY-MM-DD, empty when it has none
	EndDate string `json:"endDate"`
	// Active ceremonies are held, paused ones are not
	Active bool `json:"active"`
	// AllMembers is whether everyone with access to the project is asked, or only the Attendees
	AllMembers bool            `json:"allMembers"`
	Attendees  []*ItemAssignee `json:"attendees"`
	// CancelledDates are the days it is not held on though its weekdays say it is, YYYY-MM-DD
	CancelledDates []string  `json:"cancelledDates"`
	CreatedAt      time.Time `json:"createdAt"`
}

// CeremonyInput is what is needed to make or change a ceremony
type CeremonyInput struct {
	CategoryID      string
	Title           string
	DurationMinutes int
	StartTime       string
	TimeZone        string
	Weekdays        []int
	IntervalWeeks   int
	StartDate       string
	EndDate         string
	Active          bool
	AllMembers      bool
	AttendeeIDs     []string
}

// Normalize trims and checks a ceremony. Weekdays come out sorted and without repeats, and a ceremony for everyone
// has no attendees.
func (c *CeremonyInput) Normalize() error {
	c.CategoryID = strings.TrimSpace(c.CategoryID)
	c.Title = strings.TrimSpace(c.Title)
	c.StartTime = strings.TrimSpace(c.StartTime)
	c.TimeZone = strings.TrimSpace(c.TimeZone)
	c.StartDate = strings.TrimSpace(c.StartDate)
	c.EndDate = strings.TrimSpace(c.EndDate)
	if c.IntervalWeeks == 0 {
		c.IntervalWeeks = 1
	}

	if c.CategoryID == "" || c.Title == "" || utf8.RuneCountInString(c.Title) > CeremonyMaxTitleLength ||
		c.DurationMinutes < 1 || c.DurationMinutes > TimeEntryMaxMinutes ||
		c.IntervalWeeks < 1 || c.IntervalWeeks > CeremonyMaxIntervalWeeks {
		return ErrCeremonyInvalid
	}
	if _, err := time.Parse(CeremonyStartTimeLayout, c.StartTime); err != nil {
		return ErrCeremonyInvalid
	}
	if _, err := LoadCeremonyZone(c.TimeZone); err != nil {
		return err
	}

	slices.Sort(c.Weekdays)
	c.Weekdays = slices.Compact(c.Weekdays)
	if len(c.Weekdays) == 0 || c.Weekdays[0] < 0 || c.Weekdays[len(c.Weekdays)-1] > 6 {
		return ErrCeremonyInvalid
	}

	start, err := time.Parse(time.DateOnly, c.StartDate)
	if err != nil || start.Year() < 1 {
		return ErrCeremonyInvalid
	}
	if c.EndDate != "" {
		end, err := time.Parse(time.DateOnly, c.EndDate)
		if err != nil || end.Before(start) {
			return ErrCeremonyInvalid
		}
	}

	if c.AllMembers {
		c.AttendeeIDs = nil
		return nil
	}
	slices.Sort(c.AttendeeIDs)
	c.AttendeeIDs = slices.Compact(c.AttendeeIDs)
	if len(c.AttendeeIDs) == 0 || len(c.AttendeeIDs) > CeremonyMaxAttendees {
		return ErrCeremonyInvalid
	}

	return nil
}

// LoadCeremonyZone reads an IANA time zone name. Nothing else is one, not even "Local" or an empty name.
func LoadCeremonyZone(name string) (*time.Location, error) {
	if name == "" || strings.EqualFold(name, "local") || utf8.RuneCountInString(name) > 64 {
		return nil, ErrCeremonyInvalid
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, ErrCeremonyInvalid
	}

	return location, nil
}

// NewCeremonyOccurrenceDay reads the day of an occurrence, YYYY-MM-DD
func NewCeremonyOccurrenceDay(value string) (time.Time, error) {
	day, err := time.Parse(time.DateOnly, strings.TrimSpace(value))
	if err != nil || day.Year() < 1 {
		return time.Time{}, ErrCeremonyOccurrenceInvalid
	}

	return day, nil
}

// CeremonyWeekdaysMask writes the weekdays, 0 for Sunday to 6 for Saturday, as one bit each
func CeremonyWeekdaysMask(weekdays []int) int {
	mask := 0
	for _, weekday := range weekdays {
		mask |= 1 << weekday
	}

	return mask
}

// CeremonyWeekdays reads the weekdays out of the bits they are stored as
func CeremonyWeekdays(mask int) []int {
	weekdays := make([]int, 0, 7)
	for weekday := range 7 {
		if mask&(1<<weekday) != 0 {
			weekdays = append(weekdays, weekday)
		}
	}

	return weekdays
}

// CeremonyOccurrence is one time a ceremony is held
type CeremonyOccurrence struct {
	CeremonyID string `json:"ceremonyId"`
	// Date is the day it is held on in the ceremony's time zone, YYYY-MM-DD
	Date string `json:"date"`
	// StartsAt and EndsAt are the moments it begins and ends
	StartsAt time.Time `json:"startsAt"`
	EndsAt   time.Time `json:"endsAt"`
	// Cancelled is whether it was called off, which leaves the rest of the series alone
	Cancelled bool `json:"cancelled"`
}

// Occurrences lists the times the ceremony is held from the first to the last day, which are dates in its own time
// zone and are the date parts of from and to. A paused ceremony is never held, and one is only held between its start
// and end dates, on its weekdays, every IntervalWeeks weeks counted from the Monday of its start date. At most
// CeremonyMaxOccurrenceDays days are looked at.
func (c *ProjectCeremony) Occurrences(from time.Time, to time.Time) []CeremonyOccurrence {
	occurrences := make([]CeremonyOccurrence, 0)
	if !c.Active {
		return occurrences
	}
	location, err := LoadCeremonyZone(c.TimeZone)
	if err != nil {
		return occurrences
	}
	startClock, err := time.Parse(CeremonyStartTimeLayout, c.StartTime)
	if err != nil {
		return occurrences
	}
	start, err := time.Parse(time.DateOnly, c.StartDate)
	if err != nil {
		return occurrences
	}
	// calendar days are worked with as UTC dates, so that daylight saving never moves them
	day := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	last := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, time.UTC)
	if c.EndDate != "" {
		if end, err := time.Parse(time.DateOnly, c.EndDate); err == nil && end.Before(last) {
			last = end
		}
	}
	if day.Before(start) {
		day = start
	}

	firstMonday := start.AddDate(0, 0, -((int(start.Weekday()) + 6) % 7))
	interval := max(c.IntervalWeeks, 1)
	for checked := 0; !day.After(last) && checked < CeremonyMaxOccurrenceDays; checked++ {
		weeks := int(day.Sub(firstMonday).Hours()/24) / 7
		if weeks%interval == 0 && slices.Contains(c.Weekdays, int(day.Weekday())) {
			startsAt := time.Date(day.Year(), day.Month(), day.Day(), startClock.Hour(), startClock.Minute(), 0, 0, location)
			occurrences = append(occurrences, CeremonyOccurrence{
				CeremonyID: c.ID,
				Date:       day.Format(time.DateOnly),
				StartsAt:   startsAt.UTC(),
				EndsAt:     startsAt.Add(time.Duration(c.DurationMinutes) * time.Minute).UTC(),
				Cancelled:  slices.Contains(c.CancelledDates, day.Format(time.DateOnly)),
			})
		}
		day = day.AddDate(0, 0, 1)
	}

	return occurrences
}

const (
	// CeremonyResponseConfirmed marks an occurrence the person confirmed as time
	CeremonyResponseConfirmed = "CONFIRMED"
	// CeremonyResponseSkipped marks an occurrence the person skipped
	CeremonyResponseSkipped = "SKIPPED"
	// CeremonyResponseSuggested marks an occurrence a game or retro suggestion stands in for, so it isn't asked twice
	CeremonyResponseSuggested = "SUGGESTED"
)

// Overlaps says whether the occurrence runs at any time between start and end. Touching at an edge is not overlap.
func (o CeremonyOccurrence) Overlaps(start time.Time, end time.Time) bool {
	return start.Before(o.EndsAt) && end.After(o.StartsAt)
}

// CeremonyPendingDays is how far back occurrences are still asked about. Older time is logged by hand.
const CeremonyPendingDays = 14

// ErrCeremonyOccurrenceNotPending is returned when an occurrence isn't one the person can still answer: it hasn't
// ended, it is older than CeremonyPendingDays, it was called off, they aren't asked, or they already answered
var ErrCeremonyOccurrenceNotPending = errors.New("CEREMONY_OCCURRENCE_NOT_PENDING")

// PendingCeremonyOccurrence is an occurrence of a ceremony a person is asked to confirm or skip
type PendingCeremonyOccurrence struct {
	CeremonyID      string    `json:"ceremonyId"`
	Title           string    `json:"title"`
	CategoryID      string    `json:"categoryId"`
	CategoryName    string    `json:"categoryName"`
	CategoryColor   string    `json:"categoryColor"`
	DurationMinutes int       `json:"durationMinutes"`
	Date            string    `json:"date"`
	StartsAt        time.Time `json:"startsAt"`
	EndsAt          time.Time `json:"endsAt"`
}

// AsksAbout says whether the ceremony is for the person, who is a member of the project
func (c *ProjectCeremony) AsksAbout(userID string) bool {
	if c.AllMembers {
		return true
	}

	return slices.ContainsFunc(c.Attendees, func(attendee *ItemAssignee) bool { return attendee.ID == userID })
}

// Finished lists the occurrences that ended within the last CeremonyPendingDays days and weren't called off. Answers
// already given are not looked at here.
func (c *ProjectCeremony) Finished(now time.Time) []CeremonyOccurrence {
	since := now.AddDate(0, 0, -CeremonyPendingDays)
	// a day either side covers every time zone
	held := c.Occurrences(since.AddDate(0, 0, -1), now.AddDate(0, 0, 1))
	finished := make([]CeremonyOccurrence, 0, len(held))
	for _, occurrence := range held {
		if !occurrence.Cancelled && !occurrence.EndsAt.After(now) && !occurrence.StartsAt.Before(since) {
			finished = append(finished, occurrence)
		}
	}

	return finished
}

// CeremonySettings are how a project treats its ceremonies
type CeremonySettings struct {
	// SubtractFromCapacity takes the scheduled ceremony time from what members give a sprint. It is off by default,
	// as the capacity view only shows the hours until then.
	SubtractFromCapacity bool `json:"subtractFromCapacity"`
}
