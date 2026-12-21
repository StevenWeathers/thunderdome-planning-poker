package customfieldsql

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const fieldID = "8a4f3d52-6f1e-4a3b-9d0c-1b2e5f7a9c11"

func field(kind thunderdome.CustomFieldType, options ...string) *thunderdome.CustomField {
	return &thunderdome.CustomField{ID: fieldID, Type: kind, Options: options}
}

func TestConditions(t *testing.T) {
	personID := "0b6c9e1a-2d4f-4c8a-b7e3-5a1f9d2c8e47"
	tests := []struct {
		name  string
		field *thunderdome.CustomField
		value string
		want  string
		args  []any
	}{
		{"text holds the words", field(thunderdome.CustomFieldText), "api",
			"strpos(lower(COALESCE(i.custom_fields ->> $2::text, '')), lower($3)) > 0", []any{fieldID, "api"}},
		{"multi select holds the choice", field(thunderdome.CustomFieldMultiSelect, "a", "b"), "b",
			"jsonb_exists(i.custom_fields -> $2::text, $3)", []any{fieldID, "b"}},
		{"select is the choice", field(thunderdome.CustomFieldSelect, "a", "b"), "a",
			"i.custom_fields ->> $2::text = $3", []any{fieldID, "a"}},
		{"person is the user", field(thunderdome.CustomFieldPerson), personID,
			"i.custom_fields ->> $2::text = $3", []any{fieldID, personID}},
		{"ticked box", field(thunderdome.CustomFieldCheckbox), "true",
			"i.custom_fields -> $2::text = 'true'::jsonb", []any{fieldID}},
		{"box never ticked", field(thunderdome.CustomFieldCheckbox), "false",
			"i.custom_fields -> $2::text IS DISTINCT FROM 'true'::jsonb", []any{fieldID}},
		{"number range", field(thunderdome.CustomFieldNumber), "5..10",
			"(CASE WHEN jsonb_typeof(i.custom_fields -> $2::text) = 'number' THEN (i.custom_fields ->> $2::text)::numeric END) >= $3::numeric AND " +
				"(CASE WHEN jsonb_typeof(i.custom_fields -> $2::text) = 'number' THEN (i.custom_fields ->> $2::text)::numeric END) <= $4::numeric",
			[]any{fieldID, "5", "10"}},
		{"exact date", field(thunderdome.CustomFieldDate), "2026-12-21",
			"i.custom_fields ->> $2::text = $3", []any{fieldID, "2026-12-21"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ref := thunderdome.CustomFieldRef(fieldID)
			conditions, args, err := Conditions(
				ByRef([]*thunderdome.CustomField{tt.field}), map[string]string{ref: tt.value}, []any{"project"})

			require.NoError(t, err)
			assert.Equal(t, []string{tt.want}, conditions)
			assert.Equal(t, append([]any{"project"}, tt.args...), args)
		})
	}
}

func TestConditionsRefused(t *testing.T) {
	t.Run("field the project doesn't have", func(t *testing.T) {
		_, _, err := Conditions(nil, map[string]string{thunderdome.CustomFieldRef(fieldID): "a"}, nil)
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldInvalid)
	})
	t.Run("too many filters", func(t *testing.T) {
		filters := map[string]string{}
		for i := range thunderdome.CustomFieldFilterMax + 1 {
			filters[string(rune('a'+i))] = "x"
		}
		_, _, err := Conditions(nil, filters, nil)
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldInvalid)
	})
}

func TestOrderTerm(t *testing.T) {
	tests := []struct {
		name  string
		field *thunderdome.CustomField
		want  string
		args  []any
	}{
		{"text ignores case", field(thunderdome.CustomFieldText), "lower(i.custom_fields ->> $1::text)", []any{fieldID}},
		{"date orders as text", field(thunderdome.CustomFieldDate), "i.custom_fields ->> $1::text", []any{fieldID}},
		{"choice orders as listed", field(thunderdome.CustomFieldSelect, "low", "high"),
			"array_position($2::text[], i.custom_fields ->> $1::text)", []any{fieldID, []string{"low", "high"}}},
		{"person orders by name", field(thunderdome.CustomFieldPerson),
			"(SELECT lower(u.name) FROM thunderdome.users u WHERE u.id::text = i.custom_fields ->> $1::text)",
			[]any{fieldID}},
		{"unticked box orders as false", field(thunderdome.CustomFieldCheckbox),
			"COALESCE(i.custom_fields -> $1::text = 'true'::jsonb, false)", []any{fieldID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			term, args := OrderTerm(tt.field, nil)

			assert.Equal(t, tt.want, term)
			assert.Equal(t, tt.args, args)
		})
	}
}

func TestNeeded(t *testing.T) {
	ref := thunderdome.CustomFieldRef(fieldID)
	tests := []struct {
		name   string
		filter thunderdome.ItemFilter
		want   bool
	}{
		{"plain list", thunderdome.ItemFilter{Sort: "title"}, false},
		{"filtered by a field", thunderdome.ItemFilter{CustomFields: map[string]string{ref: "a"}}, true},
		{"sorted by a field", thunderdome.ItemFilter{Sort: ref}, true},
		{"grouped by a field", thunderdome.ItemFilter{GroupBy: ref}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Needed(tt.filter))
		})
	}
}
