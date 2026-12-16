package thunderdome

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIncidentInputNormalize(t *testing.T) {
	sev1, bad := IncidentSeverity1, "sev5"
	now := time.Now()

	t.Run("accepts the severities", func(t *testing.T) {
		for _, severity := range IncidentSeverities {
			in := IncidentInput{Severity: &severity}
			assert.NoError(t, in.Normalize(), severity)
		}
	})

	for name, in := range map[string]IncidentInput{
		"a severity that is not one":    {Severity: &bad},
		"the same service twice":        {ServiceIDs: &[]string{"a", "a"}},
		"resolving and reopening":       {ResolvedAt: &now, ClearResolvedAt: true},
		"no severity named but invalid": {Severity: new(string)},
	} {
		t.Run("fails with "+name, func(t *testing.T) {
			assert.ErrorIs(t, in.Normalize(), ErrIncidentInvalid)
		})
	}

	t.Run("fails with more services than may be affected", func(t *testing.T) {
		ids := make([]string, IncidentMaxServices+1)
		for i := range ids {
			ids[i] = string(rune('a' + i))
		}
		in := IncidentInput{ServiceIDs: &ids}
		assert.ErrorIs(t, in.Normalize(), ErrIncidentLimitReached)
	})

	t.Run("leaves what is not sent", func(t *testing.T) {
		in := IncidentInput{Severity: &sev1}
		require.NoError(t, in.Normalize())
		assert.Nil(t, in.ServiceIDs)
	})
}

func TestCheckIncidentTimes(t *testing.T) {
	start := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	detected := start.Add(10 * time.Minute)
	resolved := detected.Add(time.Hour)
	before := start.Add(-time.Minute)

	assert.NoError(t, CheckIncidentTimes(start, detected, nil))
	assert.NoError(t, CheckIncidentTimes(start, detected, &resolved))
	assert.NoError(t, CheckIncidentTimes(start, start, &start), "all at once")
	assert.ErrorIs(t, CheckIncidentTimes(detected, start, nil), ErrIncidentInvalid, "noticed before it began")
	assert.ErrorIs(t, CheckIncidentTimes(start, detected, &before), ErrIncidentInvalid, "resolved before it was noticed")
}

func TestIncidentEventInputNormalize(t *testing.T) {
	at := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

	t.Run("trims the note", func(t *testing.T) {
		in := IncidentEventInput{OccurredAt: at, Note: "  Rolled back \n"}
		require.NoError(t, in.Normalize())
		assert.Equal(t, "Rolled back", in.Note)
	})

	for name, in := range map[string]IncidentEventInput{
		"a blank note":    {OccurredAt: at, Note: " \n"},
		"a note too long": {OccurredAt: at, Note: strings.Repeat("a", IncidentEventNoteMaxLength+1)},
		"no time":         {Note: "Paged"},
	} {
		t.Run("fails with "+name, func(t *testing.T) {
			assert.ErrorIs(t, in.Normalize(), ErrIncidentEventInvalid)
		})
	}

	t.Run("counts characters, not bytes", func(t *testing.T) {
		in := IncidentEventInput{OccurredAt: at, Note: strings.Repeat("é", IncidentEventNoteMaxLength)}
		assert.NoError(t, in.Normalize())
	})
}

func TestIncidentInputRunbooks(t *testing.T) {
	t.Run("fails with the same runbook twice", func(t *testing.T) {
		in := IncidentInput{RunbookIDs: &[]string{"a", "a"}}
		assert.ErrorIs(t, in.Normalize(), ErrIncidentInvalid)
	})
	t.Run("fails with more runbooks than may be used", func(t *testing.T) {
		ids := make([]string, IncidentMaxRunbooks+1)
		for i := range ids {
			ids[i] = string(rune('a' + i))
		}
		in := IncidentInput{RunbookIDs: &ids}
		assert.ErrorIs(t, in.Normalize(), ErrIncidentLimitReached)
	})
	t.Run("accepts none, which takes them all off", func(t *testing.T) {
		in := IncidentInput{RunbookIDs: &[]string{}}
		assert.NoError(t, in.Normalize())
	})
}
