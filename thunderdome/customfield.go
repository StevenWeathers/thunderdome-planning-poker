package thunderdome

import (
	"errors"
	"math"
	"net/url"
	"slices"
	"strconv"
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
	// CustomFieldPerson holds a user who may be assigned to the project's items, kept by ID
	CustomFieldPerson CustomFieldType = "person"
	// CustomFieldMultiSelect holds any of the field's choices, kept as a list
	CustomFieldMultiSelect CustomFieldType = "multiselect"
	// CustomFieldURL holds a web address
	CustomFieldURL CustomFieldType = "url"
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
	// CustomFieldURLMaxLength is the longest web address a field holds, in characters
	CustomFieldURLMaxLength = 2048
	// CustomFieldTypesMax is the most item types a field is limited to
	CustomFieldTypesMax = 50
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
	Options   []string `json:"options"`
	SortOrder int      `json:"sortOrder"`
	// TypeIDs are the item types the field is limited to, empty for all of them
	TypeIDs []string `json:"typeIds"`
	// ProjectID is the project that defined the field, empty for those of an organization or team
	ProjectID string    `json:"projectId,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// AppliesTo says whether the field is one items of the type have
func (f *CustomField) AppliesTo(typeID string) bool {
	return len(f.TypeIDs) == 0 || slices.Contains(f.TypeIDs, typeID)
}

// CustomFieldInput is what a custom field is created or updated with. The type of a field is kept once created, as
// the values already given would no longer suit it.
type CustomFieldInput struct {
	Name      string          `json:"name"`
	Type      CustomFieldType `json:"type"`
	Options   []string        `json:"options"`
	SortOrder int             `json:"sortOrder"`
	// TypeIDs limits the field to items of these types, none for all of them
	TypeIDs []string `json:"typeIds"`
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
		CustomFieldPerson, CustomFieldMultiSelect, CustomFieldURL,
	}, t)
}

// HasOptions says whether the type is one with choices the field offers
func (t CustomFieldType) HasOptions() bool {
	return t == CustomFieldSelect || t == CustomFieldMultiSelect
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
	if in.Type.HasOptions() {
		if len(options) == 0 || len(options) > CustomFieldOptionsMax {
			return ErrCustomFieldInvalid
		}
	} else {
		options = options[:0]
	}
	in.Options = options

	typeIDs := make([]string, 0, len(in.TypeIDs))
	for _, id := range in.TypeIDs {
		id = strings.ToLower(strings.TrimSpace(id))
		if !itemIDPattern.MatchString(id) {
			return ErrCustomFieldInvalid
		}
		if !slices.Contains(typeIDs, id) {
			typeIDs = append(typeIDs, id)
		}
	}
	if len(typeIDs) > CustomFieldTypesMax {
		return ErrCustomFieldInvalid
	}
	in.TypeIDs = typeIDs

	return nil
}

// ImportValue reads text from another tool as a value of the field, false when it doesn't suit it. Text is what
// another tool shows, so a number may be written with a comma, a day with a time after it, and several choices are
// separated by commas or semicolons. A person can't be told from text.
func (f *CustomField) ImportValue(text string) (any, bool) {
	text = strings.TrimSpace(strings.ToValidUTF8(text, ""))
	if text == "" {
		return nil, false
	}

	var value any
	switch f.Type {
	case CustomFieldText, CustomFieldURL:
		value = text
	case CustomFieldNumber:
		number, err := strconv.ParseFloat(strings.ReplaceAll(text, ",", ""), 64)
		if err != nil {
			return nil, false
		}
		value = number
	case CustomFieldDate:
		// the day is what a date or a date and time begins with
		if len(text) < len(time.DateOnly) {
			return nil, false
		}
		value = text[:len(time.DateOnly)]
	case CustomFieldSelect:
		for _, option := range f.Options {
			if strings.EqualFold(option, text) {
				value = option
			}
		}
	case CustomFieldMultiSelect:
		chosen := make([]string, 0)
		for _, part := range strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ';' }) {
			part = strings.TrimSpace(part)
			for _, option := range f.Options {
				if strings.EqualFold(option, part) {
					chosen = append(chosen, option)
				}
			}
		}
		value = chosen
	case CustomFieldCheckbox:
		switch strings.ToLower(text) {
		case "true", "yes", "y", "1", "x", "checked":
			value = true
		default:
			return nil, false
		}
	default:
		return nil, false
	}

	normal, err := f.NormalizeValue(value)
	if err != nil || normal == nil {
		return nil, false
	}

	return normal, true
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
	case CustomFieldMultiSelect:
		var chosen []string
		switch list := value.(type) {
		case []string:
			chosen = list
		case []any:
			for _, item := range list {
				text, ok := item.(string)
				if !ok {
					return nil, ErrCustomFieldValueInvalid
				}
				chosen = append(chosen, text)
			}
		default:
			return nil, ErrCustomFieldValueInvalid
		}
		if len(chosen) > CustomFieldOptionsMax {
			return nil, ErrCustomFieldValueInvalid
		}
		kept := make([]string, 0, len(chosen))
		for _, text := range chosen {
			if !slices.Contains(f.Options, text) {
				return nil, ErrCustomFieldValueInvalid
			}
			if !slices.Contains(kept, text) {
				kept = append(kept, text)
			}
		}
		if len(kept) == 0 {
			return nil, nil
		}
		// keep the order the field offers, so equal choices are stored alike
		slices.SortFunc(kept, func(a, b string) int {
			return slices.Index(f.Options, a) - slices.Index(f.Options, b)
		})

		return kept, nil
	case CustomFieldURL:
		text, ok := value.(string)
		if !ok {
			return nil, ErrCustomFieldValueInvalid
		}
		text = strings.TrimSpace(strings.ToValidUTF8(text, ""))
		if text == "" {
			return nil, nil
		}
		if utf8.RuneCountInString(text) > CustomFieldURLMaxLength {
			return nil, ErrCustomFieldValueInvalid
		}
		u, err := url.Parse(text)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return nil, ErrCustomFieldValueInvalid
		}

		return text, nil
	case CustomFieldPerson:
		text, ok := value.(string)
		if !ok {
			return nil, ErrCustomFieldValueInvalid
		}
		text = strings.ToLower(strings.TrimSpace(text))
		if text == "" {
			return nil, nil
		}
		// whether the user may be assigned to the project is checked where the project is known
		if !itemIDPattern.MatchString(text) {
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
