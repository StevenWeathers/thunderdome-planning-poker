package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsRetroPhase(t *testing.T) {
	tests := []struct {
		phase string
		want  bool
	}{
		{"intro", true},
		{"brainstorm", true},
		{"group", true},
		{"vote", true},
		{"discuss", true},
		{"action", true},
		{"completed", true},
		{"", false},
		{"Vote", false},
		{"group ", false},
		{"nope", false},
	}

	for _, tt := range tests {
		t.Run(tt.phase, func(t *testing.T) {
			assert.Equal(t, tt.want, IsRetroPhase(tt.phase))
		})
	}
}

func TestPhaseBefore(t *testing.T) {
	tests := []struct {
		name       string
		phase      string
		discussion bool
		want       string
	}{
		{"brainstorm follows the intro", "brainstorm", true, "intro"},
		{"discuss follows the vote", "discuss", true, "vote"},
		{"action follows the discussion", "action", true, "discuss"},
		{"action follows the vote without a discussion", "action", false, "vote"},
		{"completed follows the action items", "completed", false, "action"},
		{"nothing is before the intro", "intro", true, ""},
		{"nor an unknown phase", "nope", true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, PhaseBefore(tt.phase, tt.discussion))
		})
	}
}

func TestRetroPhaseLimitsDiscuss(t *testing.T) {
	limits := RetroPhaseLimits{Discuss: 5}

	assert.Equal(t, 5, limits.ForPhase("discuss"))
	assert.Equal(t, 0, limits.ForPhase("vote"))
	assert.True(t, limits.Valid())
	assert.False(t, RetroPhaseLimits{Discuss: 60}.Valid())
	assert.False(t, RetroPhaseLimits{Discuss: -1}.Valid())
}

func TestRetroFlowSettingsDiscussion(t *testing.T) {
	yes, no := true, false

	assert.True(t, RetroFlowSettings{}.Discussion(), "a retro has a discussion unless it says otherwise")
	assert.True(t, RetroFlowSettings{DiscussionPhase: &yes}.Discussion())
	assert.False(t, RetroFlowSettings{DiscussionPhase: &no}.Discussion())
}

func TestParseRetroActionDueDate(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{"none", "", "", nil},
		{"blank is none", "   ", "", nil},
		{"a date", "2027-03-01", "2027-03-01", nil},
		{"trimmed", " 2027-03-01 ", "2027-03-01", nil},
		{"leap day", "2028-02-29", "2028-02-29", nil},
		{"not a leap year", "2027-02-29", "", ErrRetroActionDueDateInvalid},
		{"wrong order", "01-03-2027", "", ErrRetroActionDueDateInvalid},
		{"has a time", "2027-03-01T10:00:00Z", "", ErrRetroActionDueDateInvalid},
		{"words", "tomorrow", "", ErrRetroActionDueDateInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRetroActionDueDate(tt.input)
			assert.Equal(t, tt.want, got)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
