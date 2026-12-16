package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAvailabilityNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input Availability
		want  []int
		err   error
	}{
		{name: "sorts and removes repeats", input: Availability{WorkingDays: []int{5, 1, 1, 3}, FocusPercent: 70},
			want: []int{1, 3, 5}},
		{name: "no working days", input: Availability{FocusPercent: 100}, err: ErrAvailabilityInvalid},
		{name: "weekday out of range", input: Availability{WorkingDays: []int{7}, FocusPercent: 100},
			err: ErrAvailabilityInvalid},
		{name: "negative weekday", input: Availability{WorkingDays: []int{-1}, FocusPercent: 100},
			err: ErrAvailabilityInvalid},
		{name: "focus too low", input: Availability{WorkingDays: []int{1}, FocusPercent: 0}, err: ErrAvailabilityInvalid},
		{name: "focus too high", input: Availability{WorkingDays: []int{1}, FocusPercent: 101}, err: ErrAvailabilityInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()
			if tt.err != nil {
				assert.ErrorIs(t, err, tt.err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, tt.input.WorkingDays)
		})
	}
}

func TestWorkingDaysMask(t *testing.T) {
	assert.Equal(t, 62, WorkingDaysMask(DefaultWorkingDays))
	assert.Equal(t, DefaultWorkingDays, WorkingDaysFromMask(62))
	assert.Equal(t, []int{0, 6}, WorkingDaysFromMask(WorkingDaysMask([]int{6, 0})))
}

func TestTimeOffInputNormalize(t *testing.T) {
	tests := []struct {
		name       string
		start, end string
		err        error
	}{
		{name: "one day", start: "2027-01-05", end: "2027-01-05"},
		{name: "a week", start: "2027-01-05", end: "2027-01-12"},
		{name: "ends before it starts", start: "2027-01-05", end: "2027-01-04", err: ErrTimeOffInvalid},
		{name: "not a date", start: "soon", end: "2027-01-04", err: ErrTimeOffInvalid},
		{name: "no end", start: "2027-01-05", err: ErrTimeOffInvalid},
		{name: "too long", start: "2027-01-01", end: "2028-06-01", err: ErrTimeOffInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := TimeOffInput{DateRange{Start: tt.start, End: tt.end}}
			if tt.err != nil {
				assert.ErrorIs(t, in.Normalize(), tt.err)
				return
			}
			assert.NoError(t, in.Normalize())
		})
	}
}

func TestHolidayInputNormalize(t *testing.T) {
	h := HolidayInput{Name: "  New Year  ", Date: "2027-01-01"}
	assert.NoError(t, h.Normalize())
	assert.Equal(t, "New Year", h.Name)

	for _, bad := range []HolidayInput{
		{Name: " ", Date: "2027-01-01"},
		{Name: "Day", Date: "01/01/2027"},
		{Name: string(make([]rune, HolidayNameMaxLength+1)), Date: "2027-01-01"},
	} {
		assert.ErrorIs(t, bad.Normalize(), ErrHolidayInvalid)
	}
}

func TestAvailableDays(t *testing.T) {
	// 2027-01-04 is a Monday, so the sprint is two full weeks
	const start, end = "2027-01-04", "2027-01-15"
	tests := []struct {
		name     string
		days     []int
		timeOff  []DateRange
		holidays map[string]bool
		want     int
	}{
		{name: "full weeks", days: DefaultWorkingDays, want: 10},
		{name: "four day week", days: []int{1, 2, 3, 4}, want: 8},
		{name: "a week off", days: DefaultWorkingDays,
			timeOff: []DateRange{{Start: "2027-01-04", End: "2027-01-10"}}, want: 5},
		{name: "time off over a weekend only counts working days", days: DefaultWorkingDays,
			timeOff: []DateRange{{Start: "2027-01-08", End: "2027-01-11"}}, want: 8},
		{name: "time off outside the sprint", days: DefaultWorkingDays,
			timeOff: []DateRange{{Start: "2026-12-20", End: "2027-01-03"}}, want: 10},
		{name: "holiday", days: DefaultWorkingDays, holidays: map[string]bool{"2027-01-06": true}, want: 9},
		{name: "holiday during time off counts once", days: DefaultWorkingDays,
			timeOff: []DateRange{{Start: "2027-01-06", End: "2027-01-06"}}, holidays: map[string]bool{"2027-01-06": true},
			want: 9},
		{name: "holiday on a day not worked", days: []int{1, 2, 3, 4}, holidays: map[string]bool{"2027-01-08": true},
			want: 8},
		{name: "weekend work", days: []int{6}, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, AvailableDays(start, end, tt.days, tt.timeOff, tt.holidays))
		})
	}

	t.Run("no dates", func(t *testing.T) {
		assert.Zero(t, AvailableDays("", "", DefaultWorkingDays, nil, nil))
		assert.Zero(t, AvailableDays(end, start, DefaultWorkingDays, nil, nil))
	})
}

func TestEffectiveWith(t *testing.T) {
	tests := []struct {
		name                         string
		amount                       float64
		allocation, focus, available int
		daysOff                      float64
		workingDays                  int
		want                         float64
	}{
		{name: "fully available", amount: 20, allocation: 100, focus: 100, available: 10, workingDays: 10, want: 20},
		{name: "focus factor", amount: 20, allocation: 100, focus: 70, available: 10, workingDays: 10, want: 14},
		{name: "time off and holidays", amount: 20, allocation: 100, focus: 100, available: 8, workingDays: 10, want: 16},
		{name: "everything together", amount: 20, allocation: 50, focus: 80, available: 8, daysOff: 2, workingDays: 10,
			want: 4.8},
		{name: "sprint days off come on top", amount: 20, allocation: 100, focus: 100, available: 8, daysOff: 1,
			workingDays: 10, want: 14},
		{name: "away the whole sprint", amount: 20, allocation: 100, focus: 100, available: 0, workingDays: 10, want: 0},
		{name: "more days off than days", amount: 20, allocation: 100, focus: 100, available: 2, daysOff: 5,
			workingDays: 10, want: 0},
		{name: "extra working days don't add capacity", amount: 20, allocation: 100, focus: 100, available: 12,
			workingDays: 10, want: 20},
		{name: "no dates leaves days alone", amount: 20, allocation: 100, focus: 50, workingDays: 0, want: 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.InDelta(t, tt.want, EffectiveWith(tt.amount, tt.allocation, tt.focus, tt.available, tt.daysOff,
				tt.workingDays), 0.001)
		})
	}
}

func TestSprintCapacityMemberIsOver(t *testing.T) {
	tests := []struct {
		name string
		m    SprintCapacityMember
		want bool
	}{
		{name: "nothing set, nothing planned"},
		{name: "nothing set, work planned", m: SprintCapacityMember{PlannedPoints: 3}, want: true},
		{name: "within points", m: SprintCapacityMember{Set: true, SprintCapacityInput: SprintCapacityInput{Points: 10},
			EffectivePoints: 10, PlannedPoints: 10}},
		{name: "over points", m: SprintCapacityMember{Set: true, SprintCapacityInput: SprintCapacityInput{Points: 10},
			EffectivePoints: 6, PlannedPoints: 8}, want: true},
		{name: "over hours", m: SprintCapacityMember{Set: true, SprintCapacityInput: SprintCapacityInput{Hours: 40},
			EffectiveHours: 30, PlannedHours: 32}, want: true},
		{name: "hours planned where only points are used", m: SprintCapacityMember{Set: true,
			SprintCapacityInput: SprintCapacityInput{Points: 10}, EffectivePoints: 10, PlannedPoints: 5,
			PlannedHours: 100}},
		{name: "away the whole sprint with work", m: SprintCapacityMember{Set: true,
			SprintCapacityInput: SprintCapacityInput{Points: 10}, PlannedPoints: 2}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.m.IsOver())
		})
	}
}
