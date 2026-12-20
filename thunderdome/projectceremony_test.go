package thunderdome

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func day(value string) time.Time {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}

	return parsed
}

func validCeremony() CeremonyInput {
	return CeremonyInput{
		CategoryID: "c1", Title: "Standup", DurationMinutes: 15, StartTime: "09:00", TimeZone: "America/New_York",
		Weekdays: []int{1, 2, 3, 4, 5}, StartDate: "2026-12-01", AllMembers: true,
	}
}

func TestCeremonyInputNormalize(t *testing.T) {
	tests := []struct {
		name   string
		change func(*CeremonyInput)
		err    error
	}{
		{"valid", func(*CeremonyInput) {}, nil},
		{"no category", func(c *CeremonyInput) { c.CategoryID = " " }, ErrCeremonyInvalid},
		{"no title", func(c *CeremonyInput) { c.Title = " " }, ErrCeremonyInvalid},
		{"a title too long", func(c *CeremonyInput) { c.Title = strings.Repeat("a", CeremonyMaxTitleLength+1) }, ErrCeremonyInvalid},
		{"no duration", func(c *CeremonyInput) { c.DurationMinutes = 0 }, ErrCeremonyInvalid},
		{"a duration over a day", func(c *CeremonyInput) { c.DurationMinutes = 1441 }, ErrCeremonyInvalid},
		{"a start time that is not a time", func(c *CeremonyInput) { c.StartTime = "9am" }, ErrCeremonyInvalid},
		{"a start time past the day", func(c *CeremonyInput) { c.StartTime = "24:00" }, ErrCeremonyInvalid},
		{"no zone", func(c *CeremonyInput) { c.TimeZone = "" }, ErrCeremonyInvalid},
		{"the zone Local", func(c *CeremonyInput) { c.TimeZone = "Local" }, ErrCeremonyInvalid},
		{"a zone that does not exist", func(c *CeremonyInput) { c.TimeZone = "Mars/Olympus" }, ErrCeremonyInvalid},
		{"no weekdays", func(c *CeremonyInput) { c.Weekdays = nil }, ErrCeremonyInvalid},
		{"a weekday past Saturday", func(c *CeremonyInput) { c.Weekdays = []int{7} }, ErrCeremonyInvalid},
		{"a negative weekday", func(c *CeremonyInput) { c.Weekdays = []int{-1} }, ErrCeremonyInvalid},
		{"too many weeks apart", func(c *CeremonyInput) { c.IntervalWeeks = 53 }, ErrCeremonyInvalid},
		{"a start date that is not a date", func(c *CeremonyInput) { c.StartDate = "soon" }, ErrCeremonyInvalid},
		{"an end before the start", func(c *CeremonyInput) { c.EndDate = "2026-11-30" }, ErrCeremonyInvalid},
		{"an end on the start", func(c *CeremonyInput) { c.EndDate = "2026-12-01" }, nil},
		{"some people and none named", func(c *CeremonyInput) { c.AllMembers = false }, ErrCeremonyInvalid},
		{"some people named", func(c *CeremonyInput) { c.AllMembers, c.AttendeeIDs = false, []string{"u1"} }, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := validCeremony()
			tt.change(&input)

			assert.ErrorIs(t, input.Normalize(), tt.err)
		})
	}

	t.Run("everything is trimmed and the weeks default to every one", func(t *testing.T) {
		input := validCeremony()
		input.Title, input.Weekdays = "  Standup ", []int{5, 1, 1, 3}

		require.NoError(t, input.Normalize())
		assert.Equal(t, "Standup", input.Title)
		assert.Equal(t, []int{1, 3, 5}, input.Weekdays)
		assert.Equal(t, 1, input.IntervalWeeks)
	})

	t.Run("a ceremony for everyone names no one", func(t *testing.T) {
		input := validCeremony()
		input.AttendeeIDs = []string{"u1"}

		require.NoError(t, input.Normalize())
		assert.Empty(t, input.AttendeeIDs)
	})

	t.Run("attendees are sorted and named once", func(t *testing.T) {
		input := validCeremony()
		input.AllMembers, input.AttendeeIDs = false, []string{"u2", "u1", "u2"}

		require.NoError(t, input.Normalize())
		assert.Equal(t, []string{"u1", "u2"}, input.AttendeeIDs)
	})
}

func TestCeremonyWeekdaysMask(t *testing.T) {
	assert.Equal(t, 0b0111110, CeremonyWeekdaysMask([]int{1, 2, 3, 4, 5}))
	assert.Equal(t, []int{0, 6}, CeremonyWeekdays(0b1000001))
	assert.Equal(t, []int{1, 2, 3, 4, 5}, CeremonyWeekdays(CeremonyWeekdaysMask([]int{1, 2, 3, 4, 5})))
}

func ceremony(change func(*ProjectCeremony)) *ProjectCeremony {
	c := &ProjectCeremony{
		ID: "cer1", DurationMinutes: 15, StartTime: "09:00", TimeZone: "America/New_York",
		Weekdays: []int{1, 2, 3, 4, 5}, IntervalWeeks: 1, StartDate: "2026-12-01", Active: true,
	}
	change(c)

	return c
}

func dates(occurrences []CeremonyOccurrence) []string {
	list := make([]string, 0, len(occurrences))
	for _, occurrence := range occurrences {
		list = append(list, occurrence.Date)
	}

	return list
}

func TestCeremonyOccurrences(t *testing.T) {
	t.Run("a daily standup is held on the weekdays picked", func(t *testing.T) {
		got := ceremony(func(*ProjectCeremony) {}).Occurrences(day("2026-12-01"), day("2026-12-08"))

		assert.Equal(t, []string{
			"2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-07", "2026-12-08",
		}, dates(got))
	})

	t.Run("it starts at the time of day in its own zone, standard time in winter", func(t *testing.T) {
		got := ceremony(func(*ProjectCeremony) {}).Occurrences(day("2026-12-01"), day("2026-12-01"))

		require.Len(t, got, 1)
		assert.Equal(t, time.Date(2026, 12, 1, 14, 0, 0, 0, time.UTC), got[0].StartsAt)
		assert.Equal(t, time.Date(2026, 12, 1, 14, 15, 0, 0, time.UTC), got[0].EndsAt)
		assert.Equal(t, "cer1", got[0].CeremonyID)
	})

	t.Run("9am stays 9am through daylight saving", func(t *testing.T) {
		c := ceremony(func(c *ProjectCeremony) { c.StartDate = "2026-03-01" })

		// the clocks in New York went forward on the 8th of March 2026
		got := c.Occurrences(day("2026-03-06"), day("2026-03-09"))

		require.Len(t, got, 2)
		assert.Equal(t, time.Date(2026, 3, 6, 14, 0, 0, 0, time.UTC), got[0].StartsAt, "before, UTC-5")
		assert.Equal(t, time.Date(2026, 3, 9, 13, 0, 0, 0, time.UTC), got[1].StartsAt, "after, UTC-4")
	})

	t.Run("every other week from the Monday of the week it starts in, on Thursday", func(t *testing.T) {
		c := ceremony(func(c *ProjectCeremony) {
			c.Weekdays, c.IntervalWeeks, c.StartTime = []int{4}, 2, "15:00"
			c.StartDate = "2026-12-03" // a Thursday
		})

		got := c.Occurrences(day("2026-12-01"), day("2027-01-31"))

		assert.Equal(t, []string{"2026-12-03", "2026-12-17", "2026-12-31", "2027-01-14", "2027-01-28"}, dates(got))
		assert.Equal(t, time.Date(2026, 12, 3, 20, 0, 0, 0, time.UTC), got[0].StartsAt, "3pm Eastern")
	})

	t.Run("an every other week ceremony counts its weeks from its start, wherever the list begins", func(t *testing.T) {
		c := ceremony(func(c *ProjectCeremony) { c.Weekdays, c.IntervalWeeks = []int{4}, 2; c.StartDate = "2026-12-03" })

		got := c.Occurrences(day("2026-12-18"), day("2027-01-20"))

		assert.Equal(t, []string{"2026-12-31", "2027-01-14"}, dates(got))
	})

	t.Run("nothing is held before the start date or after the end date", func(t *testing.T) {
		c := ceremony(func(c *ProjectCeremony) { c.StartDate, c.EndDate = "2026-12-03", "2026-12-07" })

		got := c.Occurrences(day("2026-11-01"), day("2026-12-31"))

		assert.Equal(t, []string{"2026-12-03", "2026-12-04", "2026-12-07"}, dates(got))
	})

	t.Run("a paused ceremony is never held", func(t *testing.T) {
		got := ceremony(func(c *ProjectCeremony) { c.Active = false }).Occurrences(day("2026-12-01"), day("2026-12-31"))

		assert.NotNil(t, got)
		assert.Empty(t, got)
	})

	t.Run("a zone that cannot be read holds nothing", func(t *testing.T) {
		got := ceremony(func(c *ProjectCeremony) { c.TimeZone = "Mars/Olympus" }).Occurrences(day("2026-12-01"), day("2026-12-31"))

		assert.Empty(t, got)
	})

	t.Run("a day is the date wherever the ceremony is held", func(t *testing.T) {
		// 9am on Tuesday in Auckland is still Monday in New York, and its date is the Auckland one
		c := ceremony(func(c *ProjectCeremony) { c.TimeZone, c.Weekdays = "Pacific/Auckland", []int{2} })

		got := c.Occurrences(day("2026-12-01"), day("2026-12-01"))

		require.Len(t, got, 1)
		assert.Equal(t, "2026-12-01", got[0].Date)
		assert.Equal(t, time.Date(2026, 11, 30, 20, 0, 0, 0, time.UTC), got[0].StartsAt)
	})

	t.Run("a start time that does not exist on a day the clocks jump is moved on", func(t *testing.T) {
		c := ceremony(func(c *ProjectCeremony) { c.StartTime, c.Weekdays, c.StartDate = "02:30", []int{0}, "2026-03-01" })

		got := c.Occurrences(day("2026-03-08"), day("2026-03-08"))

		require.Len(t, got, 1)
		assert.Equal(t, "2026-03-08", got[0].Date)
	})

	t.Run("a very long range is held to a year", func(t *testing.T) {
		c := ceremony(func(c *ProjectCeremony) { c.Weekdays = []int{0, 1, 2, 3, 4, 5, 6} })

		got := c.Occurrences(day("2026-01-01"), day("2030-01-01"))

		assert.Len(t, got, CeremonyMaxOccurrenceDays)
	})
}

func TestCeremonyOccurrencesCancelled(t *testing.T) {
	c := ceremony(func(c *ProjectCeremony) { c.CancelledDates = []string{"2026-12-02"} })

	got := c.Occurrences(day("2026-12-01"), day("2026-12-03"))

	require.Len(t, got, 3)
	assert.False(t, got[0].Cancelled)
	assert.True(t, got[1].Cancelled, "called off, though still listed so it can be brought back")
	assert.False(t, got[2].Cancelled)
}

func TestNewCeremonyOccurrenceDay(t *testing.T) {
	got, err := NewCeremonyOccurrenceDay(" 2026-12-25 ")
	require.NoError(t, err)
	assert.Equal(t, day("2026-12-25"), got)

	for _, bad := range []string{"", "tomorrow", "2026-12-25T00:00:00Z", "2026-02-30"} {
		_, err := NewCeremonyOccurrenceDay(bad)
		assert.ErrorIs(t, err, ErrCeremonyOccurrenceInvalid, bad)
	}
}

func TestCeremonyFinished(t *testing.T) {
	// a Friday at noon in New York, and the standup is held at 09:00 for 15 minutes
	now := time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC)

	t.Run("lists the last 14 days of days it was held", func(t *testing.T) {
		got := dates(ceremony(func(*ProjectCeremony) {}).Finished(now))

		assert.Equal(t, []string{
			"2026-12-07", "2026-12-08", "2026-12-09", "2026-12-10", "2026-12-11",
			"2026-12-14", "2026-12-15", "2026-12-16", "2026-12-17", "2026-12-18",
		}, got)
	})

	t.Run("leaves one that hasn't ended", func(t *testing.T) {
		got := dates(ceremony(func(*ProjectCeremony) {}).Finished(time.Date(2026, 12, 18, 14, 10, 0, 0, time.UTC)))

		assert.NotContains(t, got, "2026-12-18", "it ends at 14:15 UTC")
		assert.Contains(t, got, "2026-12-17")
	})

	t.Run("leaves a day called off", func(t *testing.T) {
		got := dates(ceremony(func(c *ProjectCeremony) { c.CancelledDates = []string{"2026-12-17"} }).Finished(now))

		assert.NotContains(t, got, "2026-12-17")
	})

	t.Run("leaves a paused ceremony and days before its start", func(t *testing.T) {
		assert.Empty(t, ceremony(func(c *ProjectCeremony) { c.Active = false }).Finished(now))
		assert.Equal(t, []string{"2026-12-17", "2026-12-18"},
			dates(ceremony(func(c *ProjectCeremony) { c.StartDate = "2026-12-17" }).Finished(now)))
	})
}

func TestCeremonyAsksAbout(t *testing.T) {
	everyone := ceremony(func(c *ProjectCeremony) { c.AllMembers = true })
	some := ceremony(func(c *ProjectCeremony) {
		c.AllMembers = false
		c.Attendees = []*ItemAssignee{{ID: "u1"}}
	})

	assert.True(t, everyone.AsksAbout("anyone"))
	assert.True(t, some.AsksAbout("u1"))
	assert.False(t, some.AsksAbout("u2"))
}

func TestCeremonyOccurrenceOverlaps(t *testing.T) {
	at := func(hour int, minute int) time.Time { return time.Date(2026, 12, 17, hour, minute, 0, 0, time.UTC) }
	occurrence := CeremonyOccurrence{StartsAt: at(20, 0), EndsAt: at(21, 0)}

	tests := []struct {
		name       string
		start, end time.Time
		want       bool
	}{
		{"inside", at(20, 10), at(20, 50), true},
		{"around", at(19, 0), at(22, 0), true},
		{"over the start", at(19, 30), at(20, 15), true},
		{"over the end", at(20, 45), at(21, 30), true},
		{"a moment inside", at(20, 30), at(20, 30), true},
		{"ending as it starts", at(19, 0), at(20, 0), false},
		{"starting as it ends", at(21, 0), at(22, 0), false},
		{"long before", at(8, 0), at(9, 0), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, occurrence.Overlaps(tt.start, tt.end))
		})
	}
}

func TestTimeSuggestionSpan(t *testing.T) {
	ended := time.Date(2026, 12, 17, 21, 0, 0, 0, time.UTC)
	minutes := 45

	start, end := (&TimeSuggestion{Minutes: &minutes, EndedAt: ended}).Span()
	assert.Equal(t, ended.Add(-45*time.Minute), start)
	assert.Equal(t, ended, end)

	start, end = (&TimeSuggestion{EndedAt: ended}).Span()
	assert.Equal(t, ended, start, "without minutes it is the moment it ended")
	assert.Equal(t, ended, end)
}

func TestCeremonyHoursInSprint(t *testing.T) {
	// the standup is 15 minutes on weekdays, and the sprint is the two weeks from Monday 2026-12-07
	standup := ceremony(func(c *ProjectCeremony) { c.AllMembers = true })
	retro := ceremony(func(c *ProjectCeremony) {
		c.AllMembers = true
		c.ID, c.DurationMinutes, c.Weekdays, c.IntervalWeeks, c.StartDate = "retro", 60, []int{4}, 2, "2026-12-03"
	})
	hours := func(userID string, ceremonies ...*ProjectCeremony) float64 {
		return CeremonyHoursInSprint(ceremonies, userID, "2026-12-07", "2026-12-18")
	}

	t.Run("adds up the time on the working days", func(t *testing.T) {
		assert.Equal(t, 2.5, hours("u1", standup), "ten standups of 15 minutes")
		assert.Equal(t, 1.0, hours("u1", retro), "one Thursday in two, 2026-12-17")
		assert.Equal(t, 3.5, hours("u1", standup, retro))
	})

	t.Run("leaves what is called off, paused, on a weekend or not theirs", func(t *testing.T) {
		called := ceremony(func(c *ProjectCeremony) { c.AllMembers = true; c.CancelledDates = []string{"2026-12-07", "2026-12-08"} })
		paused := ceremony(func(c *ProjectCeremony) { c.AllMembers, c.Active = true, false })
		weekend := ceremony(func(c *ProjectCeremony) { c.AllMembers, c.Weekdays = true, []int{0, 6} })
		others := ceremony(func(c *ProjectCeremony) {
			c.AllMembers, c.Attendees = false, []*ItemAssignee{{ID: "u2"}}
		})

		assert.Equal(t, 2.0, hours("u1", called))
		assert.Zero(t, hours("u1", paused))
		assert.Zero(t, hours("u1", weekend))
		assert.Zero(t, hours("u1", others))
		assert.Equal(t, 2.5, hours("u2", others))
	})

	t.Run("is nothing without readable sprint dates", func(t *testing.T) {
		assert.Zero(t, CeremonyHoursInSprint([]*ProjectCeremony{ceremony(func(*ProjectCeremony) {})}, "u1", "", ""))
		assert.Zero(t, CeremonyHoursInSprint([]*ProjectCeremony{ceremony(func(*ProjectCeremony) {})}, "u1", "2026-12-18", "2026-12-07"))
	})
}

func TestCeremonyFraction(t *testing.T) {
	tests := []struct {
		name          string
		ceremonyHours float64
		allocation    int
		availableDays int
		daysOff       float64
		workingDays   int
		want          float64
	}{
		{"6 of 80 hours", 6, 100, 10, 0, 10, 0.925},
		{"half allocated has half the hours to give", 6, 50, 10, 0, 10, 0.85},
		{"time off takes its share of ceremonies too", 6, 100, 10, 5, 10, 0.925},
		{"ceremonies can't take more than there is", 100, 100, 10, 0, 10, 0},
		{"no ceremonies leaves it as it is", 0, 100, 10, 0, 10, 1},
		{"no working days known leaves it as it is", 6, 100, 10, 0, 0, 1},
		{"nobody there leaves it as it is, being nothing anyway", 6, 100, 0, 0, 10, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CeremonyFraction(tt.ceremonyHours, tt.allocation, tt.availableDays, tt.daysOff, tt.workingDays)

			assert.InDelta(t, tt.want, got, 0.0001)
		})
	}
}
