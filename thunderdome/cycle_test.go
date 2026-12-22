package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewProjectDisabledFeatures(t *testing.T) {
	tests := []struct {
		name     string
		disabled []string
		enabled  []string
		want     []string
	}{
		{name: "opt in features start off", want: []string{"cycles"}},
		{name: "one asked for starts on", enabled: []string{"cycles"}, want: []string{}},
		{name: "others are kept", disabled: []string{"wiki"}, want: []string{"wiki", "cycles"}},
		{name: "not listed twice", disabled: []string{"cycles"}, want: []string{"cycles"}},
		{name: "asked for but sprints are off", disabled: []string{"sprints"}, enabled: []string{"cycles"},
			want: []string{"sprints", "cycles"}},
		{name: "asked for but the backlog is off", disabled: []string{"backlog"}, enabled: []string{"cycles"},
			want: []string{"backlog", "sprints", "cycles"}},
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
