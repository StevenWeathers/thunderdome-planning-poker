package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeStoryboardLabel(t *testing.T) {
	tests := []struct {
		name  string
		label string
		color string
		want  string
		err   error
	}{
		{"trims", "  Backend ", " blue ", "Backend", nil},
		{"no name", "  ", "blue", "", ErrStoryboardLabelInvalid},
		{"no color", "Backend", " ", "", ErrStoryboardLabelInvalid},
		{"name too long", strings.Repeat("a", StoryboardLabelNameMaxLength+1), "blue", "", ErrStoryboardLabelInvalid},
		{"name at the limit", strings.Repeat("é", StoryboardLabelNameMaxLength), "blue", strings.Repeat("é", StoryboardLabelNameMaxLength), nil},
		{"color too long", "Backend", strings.Repeat("a", StoryboardLabelColorMaxLength+1), "", ErrStoryboardLabelInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, _, err := NormalizeStoryboardLabel(tt.label, tt.color)

			assert.ErrorIs(t, err, tt.err)
			assert.Equal(t, tt.want, name)
		})
	}
}

func TestNormalizeStoryboardCriterion(t *testing.T) {
	text, err := NormalizeStoryboardCriterion("  Sends an email ")
	assert.NoError(t, err)
	assert.Equal(t, "Sends an email", text)

	_, err = NormalizeStoryboardCriterion("   ")
	assert.ErrorIs(t, err, ErrStoryboardCriterionInvalid)
	_, err = NormalizeStoryboardCriterion(strings.Repeat("a", StoryboardCriterionMaxLength+1))
	assert.ErrorIs(t, err, ErrStoryboardCriterionInvalid)
	_, err = NormalizeStoryboardCriterion(strings.Repeat("a", StoryboardCriterionMaxLength))
	assert.NoError(t, err)
}

func TestNormalizeStoryboardNote(t *testing.T) {
	tests := []struct {
		name string
		kind string
		text string
		err  error
	}{
		{"a risk", StoryboardStoryNoteKindRisk, " might slip ", nil},
		{"a question", StoryboardStoryNoteKindQuestion, "who?", nil},
		{"an unknown kind", "opinion", "text", ErrStoryboardNoteInvalid},
		{"no text", StoryboardStoryNoteKindRisk, "  ", ErrStoryboardNoteInvalid},
		{"too long", StoryboardStoryNoteKindRisk, strings.Repeat("a", StoryboardNoteMaxLength+1), ErrStoryboardNoteInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := NormalizeStoryboardNote(tt.kind, tt.text)

			assert.ErrorIs(t, err, tt.err)
		})
	}
}

func TestNormalizeStoryboardDueDate(t *testing.T) {
	for _, date := range []string{"", "  ", "2027-03-01", " 2027-12-31 "} {
		_, err := NormalizeStoryboardDueDate(date)
		assert.NoError(t, err, date)
	}
	for _, date := range []string{"next week", "2027-13-01", "2027-02-30", "03/01/2027", "2027-03-01T10:00:00Z"} {
		_, err := NormalizeStoryboardDueDate(date)
		assert.ErrorIs(t, err, ErrStoryboardDueDateInvalid, date)
	}
}
