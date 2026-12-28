package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidCooldownWeeks(t *testing.T) {
	assert.False(t, ValidCooldownWeeks(0))
	assert.True(t, ValidCooldownWeeks(26))
	assert.False(t, ValidCooldownWeeks(27))
}

func TestNewProjectDisabledFeatures(t *testing.T) {
	tests := []struct {
		name     string
		disabled []string
		enabled  []string
		want     []string
	}{
		{name: "opt in features start off", want: []string{"cycles", "cooldown", "pitches", "hillCharts", "tests"}},
		{name: "one asked for starts on", enabled: []string{"cycles"}, want: []string{"cooldown", "pitches", "hillCharts", "tests"}},
		{name: "others are kept", disabled: []string{"wiki"}, want: []string{"wiki", "cycles", "cooldown", "pitches", "hillCharts", "tests"}},
		{name: "not listed twice", disabled: []string{"cycles"}, want: []string{"cycles", "cooldown", "pitches", "hillCharts", "tests"}},
		{name: "asked for but sprints are off", disabled: []string{"sprints"}, enabled: []string{"cycles"},
			want: []string{"sprints", "cycles", "cooldown", "pitches", "hillCharts", "tests"}},
		{name: "asked for but the backlog is off", disabled: []string{"backlog"}, enabled: []string{"cycles"},
			want: []string{"backlog", "cooldown", "pitches", "hillCharts", "tests"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, NewProjectDisabledFeatures(tt.disabled, tt.enabled))
		})
	}
}

func TestValidCycleWeeks(t *testing.T) {
	assert.False(t, ValidCycleWeeks(0))
	assert.True(t, ValidCycleWeeks(1))
	assert.True(t, ValidCycleWeeks(26))
	assert.False(t, ValidCycleWeeks(27))
}
