package thunderdome

import (
	"fmt"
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
		{"item types", CustomFieldInput{Name: "a", Type: CustomFieldText, TypeIDs: []string{"AAAAAAAA-0000-0000-0000-000000000001", "aaaaaaaa-0000-0000-0000-000000000001"}}, false, []string{}},
		{"an item type that isn't an ID", CustomFieldInput{Name: "a", Type: CustomFieldText, TypeIDs: []string{"story"}}, true, nil},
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
		{"several choices keep the field's order", CustomFieldMultiSelect, []any{"High", "Low", "High"}, []string{"Low", "High"}, false},
		{"no choices clears", CustomFieldMultiSelect, []any{}, nil, false},
		{"a choice the field lacks", CustomFieldMultiSelect, []any{"Low", "Medium"}, nil, true},
		{"choices must be a list", CustomFieldMultiSelect, "Low", nil, true},
		{"choices must be text", CustomFieldMultiSelect, []any{1.0}, nil, true},
		{"a web address", CustomFieldURL, " https://example.com/a?b=1 ", "https://example.com/a?b=1", false},
		{"a web address must be http", CustomFieldURL, "javascript:alert(1)", nil, true},
		{"a web address needs a host", CustomFieldURL, "https://", nil, true},
		{"no web address clears", CustomFieldURL, "", nil, false},
		{"a web address too long", CustomFieldURL, "https://e.com/" + strings.Repeat("a", CustomFieldURLMaxLength), nil, true},
		{"a person is lowercased", CustomFieldPerson, "AAAAAAAA-AAAA-AAAA-AAAA-AAAAAAAAAAAA", "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", false},
		{"a person must be an ID", CustomFieldPerson, "Ada", nil, true},
		{"no person clears", CustomFieldPerson, "", nil, false},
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

func TestCustomFieldTypes(t *testing.T) {
	input := CustomFieldInput{Name: "a", Type: CustomFieldText, TypeIDs: []string{
		" AAAAAAAA-0000-0000-0000-000000000001 ", "aaaaaaaa-0000-0000-0000-000000000001"}}
	assert.NoError(t, input.Normalize())
	assert.Equal(t, []string{"aaaaaaaa-0000-0000-0000-000000000001"}, input.TypeIDs)

	many := CustomFieldInput{Name: "a", Type: CustomFieldText}
	for n := range CustomFieldTypesMax + 1 {
		many.TypeIDs = append(many.TypeIDs, fmt.Sprintf("aaaaaaaa-0000-0000-0000-%012d", n))
	}
	assert.ErrorIs(t, many.Normalize(), ErrCustomFieldInvalid)

	limited := &CustomField{TypeIDs: []string{"a"}}
	assert.True(t, limited.AppliesTo("a"))
	assert.False(t, limited.AppliesTo("b"))
	assert.True(t, (&CustomField{TypeIDs: []string{}}).AppliesTo("anything"), "no types means all of them")
}

func TestCustomFieldImportValue(t *testing.T) {
	choices := []string{"Low", "High", "Docs"}
	tests := []struct {
		name string
		kind CustomFieldType
		text string
		want any
		ok   bool
	}{
		{"text", CustomFieldText, " Acme ", "Acme", true},
		{"nothing", CustomFieldText, "  ", nil, false},
		{"a number with a thousands comma", CustomFieldNumber, "1,250.5", 1250.5, true},
		{"not a number", CustomFieldNumber, "lots", nil, false},
		{"a day taken from a date and time", CustomFieldDate, "2027-03-01T10:00:00.000+0000", "2027-03-01", true},
		{"not a day", CustomFieldDate, "2027-13-01", nil, false},
		{"a choice whatever its case", CustomFieldSelect, "high", "High", true},
		{"a choice the field lacks", CustomFieldSelect, "Severe", nil, false},
		{"several choices, those the field has", CustomFieldMultiSelect, "docs; Low, Other", []string{"Low", "Docs"}, true},
		{"none of the choices", CustomFieldMultiSelect, "Other", nil, false},
		{"a checkbox that is on", CustomFieldCheckbox, "Yes", true, true},
		{"a checkbox that is off", CustomFieldCheckbox, "No", nil, false},
		{"a web address", CustomFieldURL, "https://example.com", "https://example.com", true},
		{"not a web address", CustomFieldURL, "example.com", nil, false},
		{"a person can't be told from text", CustomFieldPerson, "Ada", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			field := &CustomField{Type: tt.kind, Options: choices}

			got, ok := field.ImportValue(tt.text)

			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}
