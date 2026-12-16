package thunderdome

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestObjectiveInputNormalize(t *testing.T) {
	valid := ObjectiveInput{Title: " Grow ", PeriodStart: "2027-01-01", PeriodEnd: "2027-03-31"}

	tests := []struct {
		name   string
		change func(*ObjectiveInput)
		check  func(*testing.T, ObjectiveInput)
		err    error
	}{
		{name: "tidies and defaults to a quarter", change: func(*ObjectiveInput) {},
			check: func(t *testing.T, i ObjectiveInput) {
				assert.Equal(t, "Grow", i.Title)
				assert.Equal(t, ObjectivePeriodQuarter, i.PeriodKind)
			}},
		{name: "every quarter is accepted", change: func(i *ObjectiveInput) { i.PeriodStart, i.PeriodEnd = "2027-10-01", "2027-12-31" }},
		{name: "a leap year's first quarter", change: func(i *ObjectiveInput) { i.PeriodStart, i.PeriodEnd = "2028-01-01", "2028-03-31" }},
		{name: "a custom period is any range", change: func(i *ObjectiveInput) {
			i.PeriodKind, i.PeriodStart, i.PeriodEnd = ObjectivePeriodCustom, "2027-02-10", "2027-05-03"
		}},
		{name: "a one day custom period", change: func(i *ObjectiveInput) {
			i.PeriodKind, i.PeriodStart, i.PeriodEnd = ObjectivePeriodCustom, "2027-02-10", "2027-02-10"
		}},
		{name: "needs a title", change: func(i *ObjectiveInput) { i.Title = " " }, err: ErrObjectiveInvalid},
		{name: "title too long", change: func(i *ObjectiveInput) { i.Title = strings.Repeat("a", 201) }, err: ErrObjectiveInvalid},
		{name: "description too long", change: func(i *ObjectiveInput) { i.Description = strings.Repeat("a", 4001) },
			err: ErrObjectiveInvalid},
		{name: "a quarter must start with one", change: func(i *ObjectiveInput) { i.PeriodStart = "2027-01-02" },
			err: ErrObjectiveInvalid},
		{name: "a quarter must end with one", change: func(i *ObjectiveInput) { i.PeriodEnd = "2027-04-01" },
			err: ErrObjectiveInvalid},
		{name: "a quarter is not a month", change: func(i *ObjectiveInput) { i.PeriodStart, i.PeriodEnd = "2027-02-01", "2027-04-30" },
			err: ErrObjectiveInvalid},
		{name: "ends before it starts", change: func(i *ObjectiveInput) {
			i.PeriodKind, i.PeriodStart, i.PeriodEnd = ObjectivePeriodCustom, "2027-03-01", "2027-02-01"
		}, err: ErrObjectiveInvalid},
		{name: "not a date", change: func(i *ObjectiveInput) { i.PeriodStart = "soon" }, err: ErrObjectiveInvalid},
		{name: "unknown period kind", change: func(i *ObjectiveInput) { i.PeriodKind = "decade" }, err: ErrObjectiveInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := valid
			tt.change(&input)
			err := input.Normalize()
			if tt.err != nil {
				assert.ErrorIs(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			if tt.check != nil {
				tt.check(t, input)
			}
		})
	}
}

func TestKeyResultInputNormalize(t *testing.T) {
	t.Run("a manual key result keeps its values", func(t *testing.T) {
		input := KeyResultInput{Title: " Signups ", Unit: " users ", StartValue: 10, TargetValue: 50, CurrentValue: 20}
		require.NoError(t, input.Normalize())
		assert.Equal(t, "Signups", input.Title)
		assert.Equal(t, "users", input.Unit)
		assert.Equal(t, KeyResultSourceManual, input.Source)
		assert.Equal(t, 20.0, input.CurrentValue)
	})

	t.Run("a computed key result is a percentage", func(t *testing.T) {
		for _, source := range []string{KeyResultSourceItems, KeyResultSourceEpics, KeyResultSourceReleases, KeyResultSourceInitiatives} {
			input := KeyResultInput{Title: "Ship", Unit: "tickets", Source: source, StartValue: 5, TargetValue: 7, CurrentValue: 6}
			require.NoError(t, input.Normalize())
			assert.Equal(t, "%", input.Unit)
			assert.Equal(t, 0.0, input.StartValue)
			assert.Equal(t, 100.0, input.TargetValue)
			assert.Equal(t, 0.0, input.CurrentValue)
		}
	})

	for name, input := range map[string]KeyResultInput{
		"needs a title":    {Title: " "},
		"title too long":   {Title: strings.Repeat("a", 201)},
		"unit too long":    {Title: "a", Unit: strings.Repeat("a", 21)},
		"unknown source":   {Title: "a", Source: "guess"},
		"not a number":     {Title: "a", TargetValue: math.NaN()},
		"infinite":         {Title: "a", CurrentValue: math.Inf(1)},
		"too large":        {Title: "a", TargetValue: ObjectiveMaxValue * 10},
		"too small":        {Title: "a", StartValue: -ObjectiveMaxValue * 10},
		"not a number now": {Title: "a", StartValue: math.NaN()},
	} {
		t.Run(name, func(t *testing.T) {
			assert.ErrorIs(t, input.Normalize(), ErrObjectiveInvalid)
		})
	}
}

func TestObjectiveCheckInNormalize(t *testing.T) {
	t.Run("tidies the note", func(t *testing.T) {
		checkIn := ObjectiveCheckIn{Status: ObjectiveStatusAtRisk, Note: "  late "}
		require.NoError(t, checkIn.Normalize())
		assert.Equal(t, "late", checkIn.Note)
	})

	for name, checkIn := range map[string]ObjectiveCheckIn{
		"needs a status":     {},
		"unknown status":     {Status: "fine"},
		"note too long":      {Status: ObjectiveStatusOnTrack, Note: strings.Repeat("a", 2001)},
		"a key result twice": {Status: ObjectiveStatusOnTrack, Values: []ObjectiveCheckInValue{{KeyResultID: "a"}, {KeyResultID: "a"}}},
		"no key result":      {Status: ObjectiveStatusOnTrack, Values: []ObjectiveCheckInValue{{Value: 1}}},
		"not a number":       {Status: ObjectiveStatusOnTrack, Values: []ObjectiveCheckInValue{{KeyResultID: "a", Value: math.NaN()}}},
	} {
		t.Run(name, func(t *testing.T) {
			assert.ErrorIs(t, checkIn.Normalize(), ErrObjectiveInvalid)
		})
	}
}

func TestObjectiveFilterNormalize(t *testing.T) {
	filter := ObjectiveFilter{PeriodFrom: "2027-01-01", PeriodTo: "2027-03-31", Status: ObjectiveStatusOffTrack}
	assert.NoError(t, filter.Normalize())

	bad := ObjectiveFilter{PeriodFrom: "2027"}
	assert.ErrorIs(t, bad.Normalize(), ErrObjectiveInvalid)
	bad = ObjectiveFilter{Status: "late"}
	assert.ErrorIs(t, bad.Normalize(), ErrObjectiveInvalid)
}

func TestKeyResultProgress(t *testing.T) {
	tests := []struct {
		name                   string
		start, target, current float64
		want                   float64
	}{
		{"halfway", 0, 100, 50, 0.5},
		{"from a start", 10, 20, 15, 0.5},
		{"before the start", 10, 20, 5, 0},
		{"past the target", 0, 100, 150, 1},
		{"counting down", 100, 0, 25, 0.75},
		{"counting down past", 100, 0, -5, 1},
		{"no distance and not there", 5, 5, 4, 0},
		{"no distance and there", 5, 5, 5, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.InDelta(t, tt.want, KeyResultProgress(tt.start, tt.target, tt.current), 1e-9)
		})
	}
}

func TestObjectiveProgress(t *testing.T) {
	assert.Equal(t, 0.0, ObjectiveProgress(nil, nil))
	assert.InDelta(t, 0.5, ObjectiveProgress([]float64{1, 0}, nil), 1e-9)
	assert.InDelta(t, 0.5, ObjectiveProgress(nil, []float64{0.25, 0.75}), 1e-9)
	// a key result and a child objective count the same
	assert.InDelta(t, 0.6, ObjectiveProgress([]float64{1, 0.5}, []float64{0.3}), 1e-9)
}
