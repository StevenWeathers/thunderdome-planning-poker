package thunderdome

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNextOneOnOneDate(t *testing.T) {
	day := func(value string) time.Time {
		parsed, err := time.Parse(time.DateOnly, value)
		assert.NoError(t, err)

		return parsed
	}
	tests := []struct{ name, last, frequency, today, next string }{
		{"weekly", "2027-01-04", "weekly", "2027-01-04", "2027-01-11"},
		{"never in the past", "2027-01-04", "biweekly", "2027-02-10", "2027-02-15"},
		{"a short month takes its last day", "2027-01-31", "monthly", "2027-01-31", "2027-02-28"},
		{"and the day returns after", "2027-01-31", "monthly", "2027-03-01", "2027-03-31"},
		{"one off", "2027-01-04", "", "2027-02-10", "2027-01-04"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, day(tt.next), NextOneOnOneDate(day(tt.last), tt.frequency, day(tt.today)))
		})
	}
}
