package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProjectAutomationNormalize(t *testing.T) {
	days := func(n int) *int { return &n }

	tests := []struct {
		name  string
		input ProjectAutomation
		want  error
	}{
		{"everything off", ProjectAutomation{}, nil},
		{"one day", ProjectAutomation{ArchiveDoneAfterDays: days(1)}, nil},
		{"a year", ProjectAutomation{ArchiveDoneAfterDays: days(365)}, nil},
		{"no days", ProjectAutomation{ArchiveDoneAfterDays: days(0)}, ErrAutomationInvalid},
		{"negative days", ProjectAutomation{ArchiveDoneAfterDays: days(-1)}, ErrAutomationInvalid},
		{"more than a year", ProjectAutomation{ArchiveDoneAfterDays: days(366)}, ErrAutomationInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := tt.input
			assert.ErrorIs(t, input.Normalize(), tt.want)
		})
	}
}
