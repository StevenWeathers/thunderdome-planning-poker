package thunderdome

import (
	"errors"
	"fmt"
	"html"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ItemAcceptanceMaxPerItem is the most acceptance criteria a work item has
	ItemAcceptanceMaxPerItem = 50
	// ItemAcceptanceMaxTextLength is the longest a criterion's text is, in characters
	ItemAcceptanceMaxTextLength = 255
	// ItemAcceptanceMaxStepLength is the longest the Given, When or Then of a criterion is, in characters
	ItemAcceptanceMaxStepLength = 500
	// ItemFieldAcceptanceCriteria is what a workflow requires of an item to enter a status when it holds every
	// acceptance criterion of the item to be met
	ItemFieldAcceptanceCriteria = "acceptanceCriteria"
)

var (
	// ErrAcceptanceCriterionNotFound is returned when the item has no such acceptance criterion
	ErrAcceptanceCriterionNotFound = errors.New("ACCEPTANCE_CRITERION_NOT_FOUND")
	// ErrAcceptanceCriterionInvalid is returned when a criterion has no text, or text or steps that are too long
	ErrAcceptanceCriterionInvalid = errors.New("ACCEPTANCE_CRITERION_INVALID")
	// ErrAcceptanceLimitReached is returned when the item has as many acceptance criteria as it may
	ErrAcceptanceLimitReached = errors.New("ACCEPTANCE_LIMIT_REACHED")
)

// ItemAcceptanceCriterion is one acceptance criterion of a work item: a test of what done means, with the optional Given / When /
// Then form, and whether it is met
type ItemAcceptanceCriterion struct {
	ID     string `json:"id"`
	ItemID string `json:"itemId"`
	Text   string `json:"text"`
	// Given, When and Then are the optional steps of the criterion, empty when it has none
	Given string `json:"given"`
	When  string `json:"when"`
	Then  string `json:"then"`
	Met   bool   `json:"met"`
	// MetBy is the ID of who met it, nil when it isn't met or their account is gone, and MetByName their name
	MetBy     *string    `json:"metBy"`
	MetByName string     `json:"metByName"`
	MetAt     *time.Time `json:"metAt"`
	// Position orders the criteria of an item from 0
	Position  int       `json:"position"`
	CreatedAt time.Time `json:"createdAt"`
}

// ItemAcceptanceCriterionInput is what a criterion is written with
type ItemAcceptanceCriterionInput struct {
	Text  string `json:"text"`
	Given string `json:"given"`
	When  string `json:"when"`
	Then  string `json:"then"`
}

// ItemAcceptanceCriterionPatch changes a criterion, the nil fields stay as they are
type ItemAcceptanceCriterionPatch struct {
	Text  *string
	Given *string
	When  *string
	Then  *string
	Met   *bool
	// Position moves the criterion to this place in the item's criteria, counting from 0
	Position *int
}

// normalizeCriterionStep trims a step, which may run over several lines
func normalizeCriterionStep(step string) (string, error) {
	step = strings.TrimSpace(strings.ToValidUTF8(strings.ReplaceAll(step, "\r\n", "\n"), ""))
	if utf8.RuneCountInString(step) > ItemAcceptanceMaxStepLength {
		return "", ErrAcceptanceCriterionInvalid
	}

	return step, nil
}

// NormalizeItemAcceptanceText trims the text of a criterion, which has to be a single line
func NormalizeItemAcceptanceText(text string) (string, error) {
	text = strings.TrimSpace(strings.ToValidUTF8(text, ""))
	if text == "" || strings.ContainsAny(text, "\r\n") || utf8.RuneCountInString(text) > ItemAcceptanceMaxTextLength {
		return "", ErrAcceptanceCriterionInvalid
	}

	return text, nil
}

// NormalizeItemAcceptanceStep trims a Given, When or Then
func NormalizeItemAcceptanceStep(step string) (string, error) {
	return normalizeCriterionStep(step)
}

// Normalize trims and validates the values of a criterion
func (i *ItemAcceptanceCriterionInput) Normalize() error {
	text, err := NormalizeItemAcceptanceText(i.Text)
	if err != nil {
		return err
	}
	i.Text = text
	for _, step := range []*string{&i.Given, &i.When, &i.Then} {
		if *step, err = normalizeCriterionStep(*step); err != nil {
			return err
		}
	}

	return nil
}

// NormalizeItemAcceptanceCriteria normalizes each of the criteria, dropping blank ones, and fails when there are more than an
// item has room for
func NormalizeItemAcceptanceCriteria(criteria []ItemAcceptanceCriterionInput) ([]ItemAcceptanceCriterionInput, error) {
	kept := make([]ItemAcceptanceCriterionInput, 0, len(criteria))
	for _, c := range criteria {
		if strings.TrimSpace(c.Text) == "" && strings.TrimSpace(c.Given) == "" && strings.TrimSpace(c.When) == "" &&
			strings.TrimSpace(c.Then) == "" {
			continue
		}
		if err := c.Normalize(); err != nil {
			return nil, err
		}
		kept = append(kept, c)
	}
	if len(kept) > ItemAcceptanceMaxPerItem {
		return nil, ErrAcceptanceLimitReached
	}

	return kept, nil
}

// AcceptanceCriteriaHTML writes an item's criteria as the HTML of a poker story's acceptance criteria, each marked as met or not
func AcceptanceCriteriaHTML(criteria []*ItemAcceptanceCriterion) string {
	if len(criteria) == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString("<ul>")
	for _, c := range criteria {
		mark := "☐"
		if c.Met {
			mark = "☑"
		}
		fmt.Fprintf(&b, "<li><p>%s %s</p>", mark, html.EscapeString(c.Text))
		for _, step := range [][2]string{{"Given", c.Given}, {"When", c.When}, {"Then", c.Then}} {
			if step[1] != "" {
				fmt.Fprintf(&b, "<p><strong>%s</strong> %s</p>", step[0],
					strings.ReplaceAll(html.EscapeString(step[1]), "\n", "<br>"))
			}
		}
		b.WriteString("</li>")
	}
	b.WriteString("</ul>")

	return b.String()
}
