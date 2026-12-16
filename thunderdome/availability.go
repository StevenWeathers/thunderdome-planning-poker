package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// HolidayNameMaxLength is the longest name a holiday can have
	HolidayNameMaxLength = 100
	// TimeOffMaxDays is the longest stretch of time off that can be recorded at once
	TimeOffMaxDays = 366
)

var (
	// ErrAvailabilityInvalid is returned when working days or the focus factor aren't ones a person can have
	ErrAvailabilityInvalid = errors.New("AVAILABILITY_INVALID")
	// ErrTimeOffInvalid is returned when the dates of time off are not dates, out of order or too far apart
	ErrTimeOffInvalid = errors.New("TIME_OFF_INVALID")
	// ErrTimeOffNotFound is returned when time off doesn't exist for the person asked about
	ErrTimeOffNotFound = errors.New("TIME_OFF_NOT_FOUND")
	// ErrHolidayInvalid is returned when a holiday has no name or its date isn't a date
	ErrHolidayInvalid = errors.New("HOLIDAY_INVALID")
	// ErrHolidayNotFound is returned when a holiday doesn't exist for the team, department or organization
	ErrHolidayNotFound = errors.New("HOLIDAY_NOT_FOUND")
	// ErrAvailabilityNotTeamMember is returned when availability is changed for someone who isn't in the team
	ErrAvailabilityNotTeamMember = errors.New("AVAILABILITY_USER_NOT_TEAM_MEMBER")
)

// DefaultWorkingDays are Monday to Friday, as time.Weekday numbers
var DefaultWorkingDays = []int{1, 2, 3, 4, 5}

// Availability is when a person works and how much of that time goes to planned work
type Availability struct {
	// WorkingDays are the weekdays worked, 0 for Sunday to 6 for Saturday
	WorkingDays []int `json:"workingDays"`
	// FocusPercent is how much of the working time goes to planned work, the rest to meetings and interruptions
	FocusPercent int `json:"focusPercent"`
}

// DefaultAvailability is a full week, Monday to Friday, all of it for planned work
func DefaultAvailability() Availability {
	return Availability{WorkingDays: slices.Clone(DefaultWorkingDays), FocusPercent: 100}
}

// Normalize sorts the working days and validates the availability
func (a *Availability) Normalize() error {
	slices.Sort(a.WorkingDays)
	a.WorkingDays = slices.Compact(a.WorkingDays)
	if len(a.WorkingDays) == 0 || a.FocusPercent < 1 || a.FocusPercent > 100 {
		return ErrAvailabilityInvalid
	}
	for _, d := range a.WorkingDays {
		if d < 0 || d > 6 {
			return ErrAvailabilityInvalid
		}
	}

	return nil
}

// WorkingDaysMask packs the working days into the bits they are stored as
func WorkingDaysMask(days []int) int {
	mask := 0
	for _, d := range days {
		mask |= 1 << d
	}

	return mask
}

// WorkingDaysFromMask unpacks stored working days, in weekday order
func WorkingDaysFromMask(mask int) []int {
	days := make([]int, 0, 7)
	for d := 0; d < 7; d++ {
		if mask&(1<<d) != 0 {
			days = append(days, d)
		}
	}

	return days
}

// DateRange is a stretch of days, both ends YYYY-MM-DD and included
type DateRange struct {
	Start string `json:"startDate"`
	End   string `json:"endDate"`
}

// TimeOff is a person's days away. It carries dates only, so that nobody has to say why.
type TimeOff struct {
	ID   string       `json:"id"`
	User ItemAssignee `json:"user"`
	DateRange
}

// TimeOffInput is the days a person is away
type TimeOffInput struct {
	DateRange
}

// Normalize validates the dates
func (t *TimeOffInput) Normalize() error {
	from, err := time.Parse(time.DateOnly, t.Start)
	if err != nil {
		return ErrTimeOffInvalid
	}
	to, err := time.Parse(time.DateOnly, t.End)
	if err != nil || to.Before(from) || to.Sub(from) > time.Duration(TimeOffMaxDays)*24*time.Hour {
		return ErrTimeOffInvalid
	}

	return nil
}

// TeamMemberAvailability is a team member's working days and focus factor
type TeamMemberAvailability struct {
	User ItemAssignee `json:"user"`
	Availability
}

// Holiday is a day off for everyone in a team, department or organization
type Holiday struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Date is YYYY-MM-DD
	Date string `json:"date"`
	// Scope is where it was set: team, department or organization
	Scope string `json:"scope"`
}

// HolidayInput is a holiday to add
type HolidayInput struct {
	Name string `json:"name"`
	Date string `json:"date"`
}

// Normalize trims the name and validates the holiday
func (h *HolidayInput) Normalize() error {
	h.Name = strings.TrimSpace(h.Name)
	if h.Name == "" || utf8.RuneCountInString(h.Name) > HolidayNameMaxLength {
		return ErrHolidayInvalid
	}
	if _, err := time.Parse(time.DateOnly, h.Date); err != nil {
		return ErrHolidayInvalid
	}

	return nil
}

// AvailableDays counts the days from start to end, both YYYY-MM-DD, a person works: those of their working days that
// aren't a holiday or in their time off. It is 0 when the dates are missing or unreadable.
func AvailableDays(start string, end string, workingDays []int, timeOff []DateRange, holidays map[string]bool) int {
	from, err := time.Parse(time.DateOnly, start)
	if err != nil {
		return 0
	}
	to, err := time.Parse(time.DateOnly, end)
	if err != nil || to.Before(from) {
		return 0
	}

	days := 0
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		date := day.Format(time.DateOnly)
		if !slices.Contains(workingDays, int(day.Weekday())) || holidays[date] {
			continue
		}
		away := false
		for _, off := range timeOff {
			if date >= off.Start && date <= off.End {
				away = true
				break
			}
		}
		if !away {
			days++
		}
	}

	return days
}
