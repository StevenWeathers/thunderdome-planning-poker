package thunderdome

import (
	"errors"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// CustomFieldType is the kind of value a custom field holds
type CustomFieldType string

const (
	CustomFieldText     CustomFieldType = "text"
	CustomFieldNumber   CustomFieldType = "number"
	CustomFieldDate     CustomFieldType = "date"
	CustomFieldSelect   CustomFieldType = "select"
	CustomFieldCheckbox CustomFieldType = "checkbox"
)

const (
	// CustomFieldsMaxPerOwner is how many custom fields an organization, or a team outside one, may define
	CustomFieldsMaxPerOwner = 50
	// CustomFieldNameMaxLength is the longest name of a field or a choice, in characters
	CustomFieldNameMaxLength = 100
	// CustomFieldOptionsMax is how many choices a select field may offer
	CustomFieldOptionsMax = 50
	// CustomFieldTextMaxLength is the longest text a field holds, in characters
	CustomFieldTextMaxLength = 1000
	// CustomFieldNumberLimit is the largest number, either way, a field holds
	CustomFieldNumberLimit = 1e12
)

var (
	// ErrCustomFieldNotFound is returned when the custom field isn't one the organization or team has
	ErrCustomFieldNotFound = errors.New("CUSTOM_FIELD_NOT_FOUND")
	// ErrCustomFieldInvalid is returned when a custom field's name, type or choices are not acceptable
	ErrCustomFieldInvalid = errors.New("CUSTOM_FIELD_INVALID")
	// ErrCustomFieldTeamInOrganization is returned when a team of an organization is given fields, which it takes from
	// the organization
	ErrCustomFieldTeamInOrganization = errors.New("CUSTOM_FIELD_TEAM_IN_ORGANIZATION")
	// ErrCustomFieldExists is returned when the organization has a field of the name
	ErrCustomFieldExists = errors.New("CUSTOM_FIELD_EXISTS")
	// ErrCustomFieldLimitReached is returned when an organization is at the most fields it may define
	ErrCustomFieldLimitReached = errors.New("CUSTOM_FIELD_LIMIT_REACHED")
	// ErrCustomFieldValueInvalid is returned when a value doesn't suit its field, or the field isn't the project's
	ErrCustomFieldValueInvalid = errors.New("CUSTOM_FIELD_VALUE_INVALID")
)

// CustomField is a field an organization adds to the work items of its projects
type CustomField struct {
	ID   string          `json:"id"`
	Name string          `json:"name"`
	Type CustomFieldType `json:"type"`
	// Options are the choices of a select field, empty for the other types
	Options   []string  `json:"options"`
	SortOrder int       `json:"sortOrder"`
	CreatedAt time.Time `json:"createdAt"`
}

// CustomFieldInput is what a custom field is created or updated with. The type of a field is kept once created, as
// the values already given would no longer suit it.
type CustomFieldInput struct {
	Name      string          `json:"name"`
	Type      CustomFieldType `json:"type"`
	Options   []string        `json:"options"`
	SortOrder int             `json:"sortOrder"`
}

// CustomFieldValuesInput is what the values of an item's custom fields are changed with, by field ID. A null value
// clears the field, and fields left out are kept.
type CustomFieldValuesInput struct {
	Values map[string]any `json:"values"`
}

// IsValid says whether the type is one of those offered
func (t CustomFieldType) IsValid() bool {
	return slices.Contains([]CustomFieldType{
		CustomFieldText, CustomFieldNumber, CustomFieldDate, CustomFieldSelect, CustomFieldCheckbox,
	}, t)
}

// Normalize tidies a field's input and returns ErrCustomFieldInvalid when it can't be used
func (in *CustomFieldInput) Normalize() error {
	in.Name = strings.TrimSpace(strings.ToValidUTF8(in.Name, ""))
	if in.Name == "" || utf8.RuneCountInString(in.Name) > CustomFieldNameMaxLength || !in.Type.IsValid() ||
		in.SortOrder < 0 || in.SortOrder > 100000 {
		return ErrCustomFieldInvalid
	}

	options := make([]string, 0, len(in.Options))
	for _, option := range in.Options {
		option = strings.TrimSpace(strings.ToValidUTF8(option, ""))
		if option == "" || utf8.RuneCountInString(option) > CustomFieldNameMaxLength {
			return ErrCustomFieldInvalid
		}
		if slices.ContainsFunc(options, func(have string) bool { return strings.EqualFold(have, option) }) {
			return ErrCustomFieldInvalid
		}
		options = append(options, option)
	}
	if in.Type == CustomFieldSelect {
		if len(options) == 0 || len(options) > CustomFieldOptionsMax {
			return ErrCustomFieldInvalid
		}
	} else {
		options = options[:0]
	}
	in.Options = options

	return nil
}

// NormalizeValue checks a value against its field and returns it as it is kept. A nil value, an empty text or a
// checkbox that is off clears the field, which is returned as nil.
func (f *CustomField) NormalizeValue(value any) (any, error) {
	if value == nil {
		return nil, nil
	}

	switch f.Type {
	case CustomFieldText:
		text, ok := value.(string)
		if !ok {
			return nil, ErrCustomFieldValueInvalid
		}
		text = strings.TrimSpace(strings.ToValidUTF8(text, ""))
		if utf8.RuneCountInString(text) > CustomFieldTextMaxLength {
			return nil, ErrCustomFieldValueInvalid
		}
		if text == "" {
			return nil, nil
		}

		return text, nil
	case CustomFieldNumber:
		number, ok := value.(float64)
		if !ok || math.IsNaN(number) || math.Abs(number) > CustomFieldNumberLimit {
			return nil, ErrCustomFieldValueInvalid
		}

		return number, nil
	case CustomFieldDate:
		text, ok := value.(string)
		if !ok {
			return nil, ErrCustomFieldValueInvalid
		}
		if text == "" {
			return nil, nil
		}
		if _, err := time.Parse(time.DateOnly, text); err != nil {
			return nil, ErrCustomFieldValueInvalid
		}

		return text, nil
	case CustomFieldSelect:
		text, ok := value.(string)
		if !ok {
			return nil, ErrCustomFieldValueInvalid
		}
		if text == "" {
			return nil, nil
		}
		if !slices.Contains(f.Options, text) {
			return nil, ErrCustomFieldValueInvalid
		}

		return text, nil
	case CustomFieldCheckbox:
		checked, ok := value.(bool)
		if !ok {
			return nil, ErrCustomFieldValueInvalid
		}
		if !checked {
			return nil, nil
		}

		return true, nil
	}

	return nil, ErrCustomFieldValueInvalid
}
