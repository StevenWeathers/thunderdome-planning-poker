package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCustomFieldInputNormalize(t *testing.T) {
	tests := []struct {
		name    string
		input   CustomFieldInput
		wantErr bool
		options []string
	}{
		{"a text field", CustomFieldInput{Name: " Customer ", Type: CustomFieldText}, false, []string{}},
		{"a text field drops choices", CustomFieldInput{Name: "a", Type: CustomFieldText, Options: []string{"x"}}, false, []string{}},
		{"a select field with choices", CustomFieldInput{Name: "a", Type: CustomFieldSelect, Options: []string{" Low ", "High"}}, false, []string{"Low", "High"}},
		{"a select field needs choices", CustomFieldInput{Name: "a", Type: CustomFieldSelect}, true, nil},
		{"choices differ by more than case", CustomFieldInput{Name: "a", Type: CustomFieldSelect, Options: []string{"Low", "low"}}, true, nil},
		{"a blank choice", CustomFieldInput{Name: "a", Type: CustomFieldSelect, Options: []string{" "}}, true, nil},
		{"too many choices", CustomFieldInput{Name: "a", Type: CustomFieldSelect, Options: manyOptions(CustomFieldOptionsMax + 1)}, true, nil},
		{"a blank name", CustomFieldInput{Name: "  ", Type: CustomFieldText}, true, nil},
		{"a long name", CustomFieldInput{Name: strings.Repeat("a", CustomFieldNameMaxLength+1), Type: CustomFieldText}, true, nil},
		{"an unknown type", CustomFieldInput{Name: "a", Type: "link"}, true, nil},
		{"a negative place", CustomFieldInput{Name: "a", Type: CustomFieldText, SortOrder: -1}, true, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()
			if tt.wantErr {
				assert.ErrorIs(t, err, ErrCustomFieldInvalid)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.options, tt.input.Options)
		})
	}
}

func manyOptions(n int) []string {
	options := make([]string, n)
	for i := range options {
		options[i] = strings.Repeat("o", i+1)
	}

	return options
}

func TestCustomFieldNormalizeValue(t *testing.T) {
	field := func(kind CustomFieldType) *CustomField {
		return &CustomField{Type: kind, Options: []string{"Low", "High"}}
	}
	tests := []struct {
		name    string
		kind    CustomFieldType
		value   any
		want    any
		wantErr bool
	}{
		{"text is trimmed", CustomFieldText, "  hello ", "hello", false},
		{"blank text clears", CustomFieldText, "  ", nil, false},
		{"text too long", CustomFieldText, strings.Repeat("a", CustomFieldTextMaxLength+1), nil, true},
		{"text must be text", CustomFieldText, 4.0, nil, true},
		{"null clears", CustomFieldNumber, nil, nil, false},
		{"a number", CustomFieldNumber, 4.5, 4.5, false},
		{"zero is a number", CustomFieldNumber, 0.0, 0.0, false},
		{"a number too large", CustomFieldNumber, 1e13, nil, true},
		{"a number must be a number", CustomFieldNumber, "4", nil, true},
		{"a date", CustomFieldDate, "2026-12-01", "2026-12-01", false},
		{"no date clears", CustomFieldDate, "", nil, false},
		{"not a date", CustomFieldDate, "2026-13-01", nil, true},
		{"a choice", CustomFieldSelect, "High", "High", false},
		{"not a choice", CustomFieldSelect, "Medium", nil, true},
		{"no choice clears", CustomFieldSelect, "", nil, false},
		{"checked", CustomFieldCheckbox, true, true, false},
		{"unchecked clears", CustomFieldCheckbox, false, nil, false},
		{"a checkbox must be true or false", CustomFieldCheckbox, "yes", nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := field(tt.kind).NormalizeValue(tt.value)
			if tt.wantErr {
				assert.ErrorIs(t, err, ErrCustomFieldValueInvalid)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
