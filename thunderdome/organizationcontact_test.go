package thunderdome

import (
	_ "embed"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//go:embed testdata/contact_values.json
var contactValueCases []byte

func TestContactValues(t *testing.T) {
	// each case is the field type, what was entered, and what is stored or null when it is refused
	var cases [][]*string
	require.NoError(t, json.Unmarshal(contactValueCases, &cases))
	for _, c := range cases {
		fieldType, input, want := *c[0], *c[1], c[2]
		value := NormalizeContactValue(fieldType, input)
		if want == nil {
			assert.False(t, ValidContactValue(fieldType, value), "%s %q should be refused", fieldType, input)
			continue
		}
		assert.True(t, ValidContactValue(fieldType, value), "%s %q should be accepted", fieldType, input)
		assert.Equal(t, *want, value, "%s %q", fieldType, input)
	}
}

func TestReservedContactFieldName(t *testing.T) {
	assert.True(t, ReservedContactFieldName("External ID"))
	assert.False(t, ReservedContactFieldName("Work email"))
}
