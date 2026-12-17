package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidContactValue(t *testing.T) {
	for _, tt := range []struct {
		fieldType, value string
		valid            bool
	}{
		{ContactFieldText, "", true},
		{ContactFieldText, "9 to 5", true},
		{ContactFieldText, "two\nlines", false},
		{ContactFieldEmail, "ann@x.io", true},
		{ContactFieldEmail, "Ann <ann@x.io>", false},
		{ContactFieldPhone, "+1 (555) 010-2000 ext. 12", true},
		{ContactFieldPhone, "call me", false},
		{ContactFieldLink, "https://x.io/ann", true},
		{ContactFieldLink, "javascript:alert(1)", false},
	} {
		assert.Equal(t, tt.valid, ValidContactValue(tt.fieldType, tt.value), "%s %q", tt.fieldType, tt.value)
	}
	assert.True(t, ReservedContactFieldName("External ID"))
	assert.False(t, ReservedContactFieldName("Work email"))
}
