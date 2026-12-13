package thunderdome

import (
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// CustomFieldRefPrefix starts the name a custom field goes by wherever a built in field is named: in a list's filters,
// sort and grouping, and in a saved view's columns. The rest is the field's ID.
const CustomFieldRefPrefix = "cf."

// CustomFieldFilterMax is the most custom fields a list is filtered by at once
const CustomFieldFilterMax = 10

// CustomFieldColumnMax is the most custom field columns a table of work items shows
const CustomFieldColumnMax = 10

// CustomFieldRef names a custom field for a list's filters, sort, grouping and columns
func CustomFieldRef(fieldID string) string {
	return CustomFieldRefPrefix + fieldID
}

// ParseCustomFieldRef gives the field ID of a name made by CustomFieldRef
func ParseCustomFieldRef(ref string) (string, bool) {
	id, ok := strings.CutPrefix(ref, CustomFieldRefPrefix)
	if !ok || !itemIDPattern.MatchString(id) {
		return "", false
	}

	return strings.ToLower(id), true
}

// CanSort says whether items can be sorted by fields of the type, which a list of choices can't be
func (t CustomFieldType) CanSort() bool {
	return t != CustomFieldMultiSelect
}

// CanGroupBy says whether items can be grouped by fields of the type, those with a few values to share
func (t CustomFieldType) CanGroupBy() bool {
	return t == CustomFieldSelect || t == CustomFieldCheckbox
}

// CustomFieldFilter is what a list of items is narrowed to by one custom field. What is used depends on the field's
// type: Text for a word in a text field, Equals for a choice or one date or number, From and To for a range of dates or
// numbers, either of which may be empty for no limit, and Checked for a checkbox.
type CustomFieldFilter struct {
	Text    string
	Equals  string
	From    string
	To      string
	Checked *bool
}

// ParseCustomFieldFilter reads the value a list is filtered by for a field. A text field matches the words it holds,
// ignoring case. A choice is one of the field's, and a checkbox is true or false, where false is also an item that
// never had the box ticked. A number or date is exact, or a range written 5..10, 5.. or ..10.
func ParseCustomFieldFilter(field *CustomField, value string) (CustomFieldFilter, error) {
	value = strings.TrimSpace(value)
	if value == "" || utf8.RuneCountInString(value) > ItemViewValueMaxLength {
		return CustomFieldFilter{}, ErrCustomFieldValueInvalid
	}

	switch field.Type {
	case CustomFieldText:
		return CustomFieldFilter{Text: value}, nil
	case CustomFieldPerson:
		if id := strings.ToLower(value); itemIDPattern.MatchString(id) {
			return CustomFieldFilter{Equals: id}, nil
		}
	case CustomFieldURL:
		return CustomFieldFilter{Text: value}, nil
	case CustomFieldSelect, CustomFieldMultiSelect:
		for _, option := range field.Options {
			if option == value {
				return CustomFieldFilter{Equals: value}, nil
			}
		}
	case CustomFieldCheckbox:
		if value == "true" || value == "false" {
			checked := value == "true"
			return CustomFieldFilter{Checked: &checked}, nil
		}
	case CustomFieldNumber, CustomFieldDate:
		valid := validNumberText
		if field.Type == CustomFieldDate {
			valid = validDateText
		}
		from, to, isRange := strings.Cut(value, "..")
		if !isRange {
			if valid(value) {
				return CustomFieldFilter{Equals: value}, nil
			}
			break
		}
		if (from == "" && to == "") || (from != "" && !valid(from)) || (to != "" && !valid(to)) {
			break
		}

		return CustomFieldFilter{From: from, To: to}, nil
	}

	return CustomFieldFilter{}, ErrCustomFieldValueInvalid
}

func validNumberText(text string) bool {
	number, err := strconv.ParseFloat(text, 64)

	return err == nil && !math.IsNaN(number) && math.Abs(number) <= CustomFieldNumberLimit
}

func validDateText(text string) bool {
	_, err := time.Parse(time.DateOnly, text)

	return err == nil
}
