package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWikiDecisionInputNormalize(t *testing.T) {
	tests := []struct {
		name    string
		input   WikiDecisionInput
		status  string
		wantErr error
	}{
		{"empty is proposed", WikiDecisionInput{}, WikiDecisionProposed, nil},
		{"case and space tidied", WikiDecisionInput{Status: " Accepted "}, WikiDecisionAccepted, nil},
		{"date kept", WikiDecisionInput{Status: "rejected", DecidedOn: "2026-12-01"}, WikiDecisionRejected, nil},
		{"unknown status", WikiDecisionInput{Status: "maybe"}, "", ErrWikiDecisionInvalid},
		{"bad date", WikiDecisionInput{Status: "accepted", DecidedOn: "12/01/2026"}, "", ErrWikiDecisionInvalid},
		{"impossible date", WikiDecisionInput{DecidedOn: "2026-02-30"}, "", ErrWikiDecisionInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()
			assert.ErrorIs(t, err, tt.wantErr)
			if tt.wantErr == nil {
				assert.Equal(t, tt.status, tt.input.Status)
			}
		})
	}
}
