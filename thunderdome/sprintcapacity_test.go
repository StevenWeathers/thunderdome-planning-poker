package thunderdome

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWorkingDays(t *testing.T) {
	tests := []struct {
		name, start, end string
		want             int
	}{
		{"two weeks", "2027-01-04", "2027-01-15", 10},
		{"weekend only", "2027-01-02", "2027-01-03", 0},
		{"one day", "2027-01-04", "2027-01-04", 1},
		{"spanning weekends", "2027-01-01", "2027-01-11", 7},
		{"no dates", "", "", 0},
		{"no end", "2027-01-04", "", 0},
		{"backwards", "2027-01-15", "2027-01-04", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, WorkingDays(tt.start, tt.end))
		})
	}
}

func TestEffective(t *testing.T) {
	tests := []struct {
		name       string
		amount     float64
		allocation int
		daysOff    float64
		days       int
		want       float64
	}{
		{"fully available", 20, 100, 0, 10, 20},
		{"two days off", 20, 100, 2, 10, 16},
		{"allocation", 20, 50, 0, 10, 10},
		{"both", 20, 80, 2.5, 10, 12},
		{"all off", 20, 100, 12, 10, 0},
		{"days off ignored without dates", 20, 100, 3, 0, 20},
		{"nothing allocated", 20, 0, 0, 10, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.InDelta(t, tt.want, Effective(tt.amount, tt.allocation, tt.daysOff, tt.days), 0.001)
		})
	}
}

func TestSprintCapacityInputNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input SprintCapacityInput
		err   error
	}{
		{"valid", SprintCapacityInput{Points: 10, Hours: 60, DaysOff: 1.5, AllocationPercent: 100}, nil},
		{"negative points", SprintCapacityInput{Points: -1, AllocationPercent: 100}, ErrSprintCapacityInvalid},
		{"negative days off", SprintCapacityInput{DaysOff: -1, AllocationPercent: 100}, ErrSprintCapacityInvalid},
		{"too many hours", SprintCapacityInput{Hours: 10000, AllocationPercent: 100}, ErrSprintCapacityInvalid},
		{"over allocated", SprintCapacityInput{AllocationPercent: 101}, ErrSprintCapacityInvalid},
		{"under allocated", SprintCapacityInput{AllocationPercent: -1}, ErrSprintCapacityInvalid},
		{"not a number", SprintCapacityInput{Points: math.NaN(), AllocationPercent: 100}, ErrSprintCapacityInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ErrorIs(t, tt.input.Normalize(), tt.err)
		})
	}
}
