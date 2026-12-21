package thunderdome

import (
	"errors"
	"time"
)

// TimesheetMaxDays is the most days one timesheet covers
const TimesheetMaxDays = 366

// ErrTimesheetInvalid is returned when a timesheet is asked for with dates that can't be read, that end before they
// begin or that cover too many days
var ErrTimesheetInvalid = errors.New("TIMESHEET_INVALID")

// TimesheetMember is someone who logged time in the period
type TimesheetMember struct {
	// ID is empty for work whose author's account is gone
	ID   string `json:"id"`
	Name string `json:"name"`
	// TotalMinutes is all the time they logged in the period, on work items or not, whoever else the timesheet is limited to
	TotalMinutes int `json:"totalMinutes"`
}

// TimesheetRow is the time one member logged on one work item that day
type TimesheetRow struct {
	UserID    string `json:"userId"`
	ItemID    string `json:"itemId"`
	ItemKey   string `json:"itemKey"`
	ItemTitle string `json:"itemTitle"`
	// Date is YYYY-MM-DD in the viewer's time zone, the day the work started
	Date    string `json:"date"`
	Minutes int    `json:"minutes"`
}

// TimesheetCategoryRow is one time entry, which is time not on a work item. Entries are not added together.
type TimesheetCategoryRow struct {
	EntryID       string `json:"entryId"`
	UserID        string `json:"userId"`
	CategoryID    string `json:"categoryId"`
	CategoryName  string `json:"categoryName"`
	CategoryColor string `json:"categoryColor"`
	Description   string `json:"description"`
	// Date is YYYY-MM-DD in the viewer's time zone, the day the time started
	Date    string `json:"date"`
	Minutes int    `json:"minutes"`
}

// Timesheet is the time logged in a project over a period, by member, work item or category and day
type Timesheet struct {
	// From and To are the first and last day, YYYY-MM-DD
	From string `json:"from"`
	To   string `json:"to"`
	// Members is everyone who logged work in the period, so that one can be picked even when the rows are of another
	Members []*TimesheetMember `json:"members"`
	Rows    []*TimesheetRow    `json:"rows"`
	// CategoryRows is the time that is not on a work item, such as a standup
	CategoryRows []*TimesheetCategoryRow `json:"categoryRows"`
}

// NewTimesheetRange reads the first and last day of a timesheet, YYYY-MM-DD, which may be the same day
func NewTimesheetRange(from string, to string) (time.Time, time.Time, error) {
	start, err := time.Parse(time.DateOnly, from)
	if err != nil || start.Year() < 1 {
		return time.Time{}, time.Time{}, ErrTimesheetInvalid
	}
	end, err := time.Parse(time.DateOnly, to)
	if err != nil || end.Year() < 1 || end.Before(start) {
		return time.Time{}, time.Time{}, ErrTimesheetInvalid
	}
	if int(end.Sub(start).Hours()/24)+1 > TimesheetMaxDays {
		return time.Time{}, time.Time{}, ErrTimesheetInvalid
	}

	return start, end, nil
}
