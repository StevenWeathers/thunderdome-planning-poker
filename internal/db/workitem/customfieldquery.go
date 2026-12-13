package workitem

import (
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// customFieldsByRef gives the fields a list may filter, sort and group by, as the fields of the project are
func (s *Service) customFieldsByRef(fields []*thunderdome.CustomField) map[string]*thunderdome.CustomField {
	byRef := make(map[string]*thunderdome.CustomField, len(fields))
	for _, field := range fields {
		byRef[thunderdome.CustomFieldRef(field.ID)] = field
	}

	return byRef
}

// needsCustomFields says whether a list asks about custom fields, which are then looked up
func needsCustomFields(filter thunderdome.ItemFilter) bool {
	_, sorted := thunderdome.ParseCustomFieldRef(filter.Sort)
	_, grouped := thunderdome.ParseCustomFieldRef(filter.GroupBy)

	return len(filter.CustomFields) > 0 || sorted || grouped
}

// customFieldValue is the JSON value of a field on an item, the field's ID being the parameter at index id
func customFieldValue(id int) string {
	return fmt.Sprintf("i.custom_fields -> $%d::text", id)
}

// customFieldText is the value of a field on an item as text
func customFieldText(id int) string {
	return fmt.Sprintf("i.custom_fields ->> $%d::text", id)
}

// customFieldNumber is the value of a number field on an item, empty for an item without one
func customFieldNumber(id int) string {
	return fmt.Sprintf("(CASE WHEN jsonb_typeof(%s) = 'number' THEN (%s)::numeric END)",
		customFieldValue(id), customFieldText(id))
}

// customFieldConditions are the conditions that narrow a list to the custom field values asked for. Field IDs and
// values only ever reach the query as parameters.
func customFieldConditions(fields map[string]*thunderdome.CustomField, filters map[string]string, args []any,
) ([]string, []any, error) {
	if len(filters) > thunderdome.CustomFieldFilterMax {
		return nil, nil, thunderdome.ErrCustomFieldInvalid
	}

	conditions := make([]string, 0, len(filters))
	for ref, value := range filters {
		field, ok := fields[ref]
		if !ok {
			return nil, nil, thunderdome.ErrCustomFieldInvalid
		}
		filter, err := thunderdome.ParseCustomFieldFilter(field, value)
		if err != nil {
			return nil, nil, err
		}

		args = append(args, field.ID)
		id := len(args)
		param := func(value string) string {
			args = append(args, value)
			return fmt.Sprintf("$%d", len(args))
		}

		switch field.Type {
		case thunderdome.CustomFieldText, thunderdome.CustomFieldURL:
			// strpos has no wildcards for the text to trip over
			conditions = append(conditions,
				fmt.Sprintf("strpos(lower(COALESCE(%s, '')), lower(%s)) > 0", customFieldText(id), param(filter.Text)))
		case thunderdome.CustomFieldMultiSelect:
			conditions = append(conditions, fmt.Sprintf("jsonb_exists(%s, %s)", customFieldValue(id), param(filter.Equals)))
		case thunderdome.CustomFieldSelect, thunderdome.CustomFieldPerson:
			conditions = append(conditions, fmt.Sprintf("%s = %s", customFieldText(id), param(filter.Equals)))
		case thunderdome.CustomFieldCheckbox:
			if *filter.Checked {
				conditions = append(conditions, customFieldValue(id)+" = 'true'::jsonb")
			} else {
				conditions = append(conditions, customFieldValue(id)+" IS DISTINCT FROM 'true'::jsonb")
			}
		case thunderdome.CustomFieldNumber:
			expression, cast := customFieldNumber(id), "::numeric"
			conditions = append(conditions, rangeCondition(expression, cast, filter, param))
		case thunderdome.CustomFieldDate:
			// dates are kept as YYYY-MM-DD, which order as text
			conditions = append(conditions, rangeCondition(customFieldText(id), "", filter, param))
		}
	}

	return conditions, args, nil
}

// rangeCondition compares an expression with an exact value, or the ends of a range
func rangeCondition(expression string, cast string, filter thunderdome.CustomFieldFilter, param func(string) string,
) string {
	var parts []string
	if filter.Equals != "" {
		parts = append(parts, fmt.Sprintf("%s = %s%s", expression, param(filter.Equals), cast))
	}
	if filter.From != "" {
		parts = append(parts, fmt.Sprintf("%s >= %s%s", expression, param(filter.From), cast))
	}
	if filter.To != "" {
		parts = append(parts, fmt.Sprintf("%s <= %s%s", expression, param(filter.To), cast))
	}

	return strings.Join(parts, " AND ")
}

// customFieldOrderTerm is the ORDER BY expression of a field. A choice orders as the field lists its choices.
func customFieldOrderTerm(field *thunderdome.CustomField, args []any) (string, []any) {
	args = append(args, field.ID)
	id := len(args)

	switch field.Type {
	case thunderdome.CustomFieldNumber:
		return customFieldNumber(id), args
	case thunderdome.CustomFieldDate:
		return customFieldText(id), args
	case thunderdome.CustomFieldSelect:
		args = append(args, field.Options)
		return fmt.Sprintf("array_position($%d::text[], %s)", len(args), customFieldText(id)), args
	case thunderdome.CustomFieldPerson:
		return fmt.Sprintf("(SELECT lower(u.name) FROM thunderdome.users u WHERE u.id::text = %s)", customFieldText(id)), args
	case thunderdome.CustomFieldCheckbox:
		return fmt.Sprintf("COALESCE(%s = 'true'::jsonb, false)", customFieldValue(id)), args
	}

	return "lower(" + customFieldText(id) + ")", args
}
