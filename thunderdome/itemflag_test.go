package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeItemFlagReason(t *testing.T) {
	tests := []struct {
		name    string
		reason  string
		want    string
		invalid bool
	}{
		{"a reason", "Waiting on legal", "Waiting on legal", false},
		{"space around it is trimmed", "  Waiting\non legal \n", "Waiting\non legal", false},
		{"a reason is optional", "", "", false},
		{"only space is no reason", " \n\t ", "", false},
		{"at the limit", strings.Repeat("é", ItemFlagReasonMaxLength), strings.Repeat("é", ItemFlagReasonMaxLength), false},
		{"over the limit", strings.Repeat("é", ItemFlagReasonMaxLength+1), "", true},
		{"bytes that aren't text are dropped", "ab\xffc", "abc", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeItemFlagReason(tt.reason)
			if tt.invalid {
				assert.ErrorIs(t, err, ErrItemFlagInvalid)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
