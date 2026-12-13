package jira

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// importedFieldsMax is the most other fields of a site that are read, so that the request for the issues stays short
const importedFieldsMax = 40

// internalFieldTypes are the parts of the custom field types the site keeps for its own boards and ranking, which
// hold nothing to import
var internalFieldTypes = []string{"gh-", "greenhopper", "lexo", "rank", "epic", "sprint", "xproduct", "jpo"}

// importableSchemas are the kinds of value that can be told as text
var importableSchemas = map[string]bool{
	"string": true, "number": true, "date": true, "datetime": true, "option": true, "array": true, "user": true,
}

// otherFields are the custom fields of the site that nothing above reads, whose values a mapping can put in a
// custom field of the project
func otherFields(all []jiraField, used map[string]bool) []jiraField {
	other := make([]jiraField, 0)
	for _, field := range all {
		if !customField.MatchString(field.ID) || used[field.ID] || !importableSchemas[field.Schema.Type] {
			continue
		}
		internal := false
		for _, part := range internalFieldTypes {
			if strings.Contains(strings.ToLower(field.Schema.Custom), part) {
				internal = true
			}
		}
		name := strings.ToLower(strings.TrimSpace(field.Name))
		// a second field for points is the one the site's boards don't use, which nothing reads
		if internal || name == "" || name == "story points" || name == "story point estimate" {
			continue
		}
		other = append(other, field)
		if len(other) == importedFieldsMax {
			break
		}
	}

	return other
}

// fieldText tells the value of a field as text, empty for one that has none or can't be told that way, such as the
// rich text of Jira Cloud
func fieldText(raw json.RawMessage) string {
	var value any
	if len(raw) == 0 || json.Unmarshal(raw, &value) != nil {
		return ""
	}

	return textOf(value)
}

func textOf(value any) string {
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	case []any:
		parts := make([]string, 0, len(v))
		for _, part := range v {
			if text := textOf(part); text != "" {
				parts = append(parts, text)
			}
		}

		return strings.Join(parts, ", ")
	case map[string]any:
		if _, rich := v["content"]; rich {
			return ""
		}
		for _, key := range []string{"value", "displayName", "name"} {
			if text, ok := v[key].(string); ok {
				return strings.TrimSpace(text)
			}
		}
	}

	return ""
}

// importedFields reads an issue's values for the other fields
func importedFields(issue jiraIssue, other []jiraField) []thunderdome.ImportField {
	var fields []thunderdome.ImportField
	for _, field := range other {
		text := fieldText(issue.Fields[field.ID])
		if text == "" {
			continue
		}
		name := []rune(strings.TrimSpace(field.Name))
		value := []rune(text)
		fields = append(fields, thunderdome.ImportField{
			Name:  string(name[:min(len(name), thunderdome.CustomFieldNameMaxLength)]),
			Value: string(value[:min(len(value), thunderdome.CustomFieldTextMaxLength)]),
		})
	}

	return fields
}
