package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseCustomFieldRef(t *testing.T) {
	id := "0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d"
	got, ok := ParseCustomFieldRef("cf." + id)
	assert.True(t, ok)
	assert.Equal(t, id, got)

	got, ok = ParseCustomFieldRef("cf.0A1B2C3D-4E5F-4A6B-8C7D-9E0F1A2B3C4D")
	assert.True(t, ok)
	assert.Equal(t, id, got, "the ID is lower case")

	for _, ref := range []string{"", "title", "cf.", "cf.nope", "cf." + id + "x", "xcf." + id, id} {
		_, ok := ParseCustomFieldRef(ref)
		assert.False(t, ok, ref)
	}
}

func TestParseCustomFieldFilter(t *testing.T) {
	yes, no := true, false
	risk := &CustomField{Type: CustomFieldSelect, Options: []string{"Low", "High"}}
	tests := []struct {
		name    string
		field   *CustomField
		value   string
		want    CustomFieldFilter
		wantErr bool
	}{
		{"words in a text", &CustomField{Type: CustomFieldText}, " acme ", CustomFieldFilter{Text: "acme"}, false},
		{"a choice", risk, "High", CustomFieldFilter{Equals: "High"}, false},
		{"a choice that isn't offered", risk, "high", CustomFieldFilter{}, true},
		{"a checkbox that is on", &CustomField{Type: CustomFieldCheckbox}, "true", CustomFieldFilter{Checked: &yes}, false},
		{"a checkbox that is off", &CustomField{Type: CustomFieldCheckbox}, "false", CustomFieldFilter{Checked: &no}, false},
		{"a checkbox that is neither", &CustomField{Type: CustomFieldCheckbox}, "yes", CustomFieldFilter{}, true},
		{"one number", &CustomField{Type: CustomFieldNumber}, "-2.5", CustomFieldFilter{Equals: "-2.5"}, false},
		{"a range of numbers", &CustomField{Type: CustomFieldNumber}, "1..10", CustomFieldFilter{From: "1", To: "10"}, false},
		{"numbers from", &CustomField{Type: CustomFieldNumber}, "1..", CustomFieldFilter{From: "1"}, false},
		{"numbers up to", &CustomField{Type: CustomFieldNumber}, "..10", CustomFieldFilter{To: "10"}, false},
		{"not a number", &CustomField{Type: CustomFieldNumber}, "lots", CustomFieldFilter{}, true},
		{"a number too large", &CustomField{Type: CustomFieldNumber}, "1e13", CustomFieldFilter{}, true},
		{"a range of nothing", &CustomField{Type: CustomFieldNumber}, "..", CustomFieldFilter{}, true},
		{"one day", &CustomField{Type: CustomFieldDate}, "2027-01-02", CustomFieldFilter{Equals: "2027-01-02"}, false},
		{"days from", &CustomField{Type: CustomFieldDate}, "2027-01-02..", CustomFieldFilter{From: "2027-01-02"}, false},
		{"not a day", &CustomField{Type: CustomFieldDate}, "2027-13-02", CustomFieldFilter{}, true},
		{"nothing", &CustomField{Type: CustomFieldText}, "  ", CustomFieldFilter{}, true},
		{"words in a web address", &CustomField{Type: CustomFieldURL}, "example.com", CustomFieldFilter{Text: "example.com"}, false},
		{"a person", &CustomField{Type: CustomFieldPerson}, "AAAAAAAA-AAAA-AAAA-AAAA-AAAAAAAAAAAA", CustomFieldFilter{Equals: "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"}, false},
		{"not a person", &CustomField{Type: CustomFieldPerson}, "Ada", CustomFieldFilter{}, true},
		{"one of several choices", &CustomField{Type: CustomFieldMultiSelect, Options: []string{"Low", "High"}}, "Low", CustomFieldFilter{Equals: "Low"}, false},
		{"a choice that isn't among several", &CustomField{Type: CustomFieldMultiSelect, Options: []string{"Low"}}, "High", CustomFieldFilter{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCustomFieldFilter(tt.field, tt.value)
			if tt.wantErr {
				assert.ErrorIs(t, err, ErrCustomFieldValueInvalid)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
