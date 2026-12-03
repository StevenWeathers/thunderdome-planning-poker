package thunderdome

import (
	"errors"
	"math"
	"time"
)

const (
	// SprintCapacityMaxAmount is the most points or hours one person can give a sprint
	SprintCapacityMaxAmount = 9999
	// SprintCapacityMaxDaysOff is the most days off one person can take in a sprint
	SprintCapacityMaxDaysOff = 366
)

var (
	// ErrSprintCapacityInvalid is returned when a capacity value is negative, too large or not a number
	ErrSprintCapacityInvalid = errors.New("SPRINT_CAPACITY_INVALID")
	// ErrSprintCapacityMemberInvalid is returned when capacity is set for someone who isn't a member of the project
	ErrSprintCapacityMemberInvalid = errors.New("SPRINT_CAPACITY_MEMBER_INVALID")
)

// SprintCapacityInput is what a person has to give a sprint when fully available
type SprintCapacityInput struct {
	Points  float64 `json:"points"`
	Hours   float64 `json:"hours"`
	DaysOff float64 `json:"daysOff"`
	// AllocationPercent is how much of their time goes to this project's sprint, 0 to 100
	AllocationPercent int `json:"allocationPercent"`
}

// Normalize rounds the amounts to what is stored and validates them
func (c *SprintCapacityInput) Normalize() error {
	c.Points, c.Hours, c.DaysOff = round2(c.Points), round2(c.Hours), math.Round(c.DaysOff*2)/2
	for _, v := range []float64{c.Points, c.Hours, c.DaysOff} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return ErrSprintCapacityInvalid
		}
	}
	if c.Points > SprintCapacityMaxAmount || c.Hours > SprintCapacityMaxAmount || c.DaysOff > SprintCapacityMaxDaysOff ||
		c.AllocationPercent < 0 || c.AllocationPercent > 100 {
		return ErrSprintCapacityInvalid
	}

	return nil
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// SprintCapacityMember is a person's part of a sprint's capacity. Points and Hours are what they have fully available,
// the effective ones what is left after time off and allocation.
type SprintCapacityMember struct {
	User ItemAssignee `json:"user"`
	// Set is whether capacity has been entered for them, those who haven't give nothing
	Set bool `json:"set"`
	SprintCapacityInput
	EffectivePoints float64 `json:"effectivePoints"`
	EffectiveHours  float64 `json:"effectiveHours"`
}

// SprintCapacity is what a sprint's team can take on, set against the work planned in it
type SprintCapacity struct {
	// WorkingDays counts the weekdays from the sprint's start to its end, 0 when it has no dates
	WorkingDays int                     `json:"workingDays"`
	Members     []*SprintCapacityMember `json:"members"`
	// Points and Hours add up what the members can effectively give
	Points float64 `json:"points"`
	Hours  float64 `json:"hours"`
	// PlannedPoints is the points of the work in the sprint
	PlannedPoints float64 `json:"plannedPoints"`
	// AverageVelocity is the mean of the points finished by the latest completed sprints, nil when there are none
	AverageVelocity *float64 `json:"averageVelocity"`
}

// WorkingDays counts the Monday to Friday days from start to end inclusive, both YYYY-MM-DD. It is 0 when either is
// missing or unreadable.
func WorkingDays(start string, end string) int {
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
		if wd := day.Weekday(); wd != time.Saturday && wd != time.Sunday {
			days++
		}
	}

	return days
}

// Effective is what a person gives of an amount once their allocation and days off are taken from it. Days off only
// count when the sprint's working days are known.
func Effective(amount float64, allocationPercent int, daysOff float64, workingDays int) float64 {
	available := 1.0
	if workingDays > 0 {
		available = math.Max(0, float64(workingDays)-daysOff) / float64(workingDays)
	}

	return round2(amount * float64(allocationPercent) / 100 * available)
}
