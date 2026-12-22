package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHillMoveInputNormalize(t *testing.T) {
	at := func(position int) *int { return &position }
	tests := []struct {
		name  string
		input HillMoveInput
		err   error
	}{
		{name: "the near end", input: HillMoveInput{Position: at(0)}},
		{name: "the far end", input: HillMoveInput{Position: at(100), Note: " nearly "}},
		{name: "nowhere said", err: ErrHillMoveInvalid},
		{name: "off the hill", input: HillMoveInput{Position: at(101)}, err: ErrHillMoveInvalid},
		{name: "long note", input: HillMoveInput{Position: at(1), Note: strings.Repeat("é", MaxHillNoteLength+1)},
			err: ErrHillMoveInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ErrorIs(t, tt.input.Normalize(), tt.err)
			assert.Equal(t, strings.TrimSpace(tt.input.Note), tt.input.Note)
		})
	}
}
