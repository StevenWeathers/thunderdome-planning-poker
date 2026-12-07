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
