package importfile

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TrelloCustomField is one of the fields a board's Custom Fields add to its cards
type TrelloCustomField struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Type    string  `json:"type"`
	Pos     float64 `json:"pos"`
	Options []struct {
		ID    string            `json:"id"`
		Value TrelloCustomValue `json:"value"`
	} `json:"options"`
}

// TrelloCustomValue is what a field holds, which Trello writes as text whatever the field's type is
type TrelloCustomValue struct {
	Text    string `json:"text"`
	Number  string `json:"number"`
	Date    string `json:"date"`
	Checked string `json:"checked"`
}

// TrelloCustomFieldItem is a card's value for a field, which for a list is the ID of the option chosen
type TrelloCustomFieldItem struct {
	IDCustomField string             `json:"idCustomField"`
	IDValue       string             `json:"idValue"`
	Value         *TrelloCustomValue `json:"value"`
}

// trelloFields are a card's values as text, in the order the board has its fields, for a mapping to put in the custom
// fields of a project. A field the card has nothing for, such as a box that isn't checked, is left out.
func trelloFields(items []TrelloCustomFieldItem, fields []TrelloCustomField) []thunderdome.ImportField {
	held := make(map[string]TrelloCustomFieldItem, len(items))
	for _, item := range items {
		held[item.IDCustomField] = item
	}
	ordered := slices.Clone(fields)
	slices.SortStableFunc(ordered, func(a, b TrelloCustomField) int { return cmp.Compare(a.Pos, b.Pos) })

	var values []thunderdome.ImportField
	for _, field := range ordered {
		item, ok := held[field.ID]
		if !ok {
			continue
		}
		values = appendField(values, field.Name, trelloFieldText(field, item))
	}

	return values
}

// trelloFieldText is a card's value for a field as Trello shows it, empty for none
func trelloFieldText(field TrelloCustomField, item TrelloCustomFieldItem) string {
	if field.Type == "list" {
		for _, option := range field.Options {
			if option.ID == item.IDValue {
				return option.Value.Text
			}
		}

		return ""
	}

	value := item.Value
	switch {
	case value == nil:
		return ""
	case field.Type == "checkbox":
		if strings.EqualFold(value.Checked, "true") {
			return "true"
		}

		return ""
	case field.Type == "date":
		// a date field has a day, which Trello keeps with a time
		return value.Date[:min(len(value.Date), len(time.DateOnly))]
	}

	return cmp.Or(value.Text, value.Number)
}
