package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWikiQuestionInputNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input WikiQuestionInput
		err   error
		title string
	}{
		{"a title and text", WikiQuestionInput{Title: "  How do I deploy?  ", BodyHTML: "<p>Help</p>"}, nil, "How do I deploy?"},
		{"text may be left out", WikiQuestionInput{Title: "Why?"}, nil, "Why?"},
		{"a title is needed", WikiQuestionInput{Title: "   "}, ErrWikiQuestionInvalid, ""},
		{"a title can't be too long", WikiQuestionInput{Title: strings.Repeat("a", WikiQuestionTitleMaxLength+1)},
			ErrWikiQuestionInvalid, ""},
		{"text can't be too long", WikiQuestionInput{Title: "Why?", BodyHTML: strings.Repeat("a", WikiQuestionBodyMaxLength+1)},
			ErrWikiQuestionInvalid, ""},
		{"labels can't be too many", WikiQuestionInput{Title: "Why?", LabelIDs: make([]string, WikiQuestionLabelsMax+1)},
			ErrWikiQuestionInvalid, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()
			if tt.err != nil {
				assert.ErrorIs(t, err, tt.err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.title, tt.input.Title)
		})
	}

	t.Run("a label named twice is kept once", func(t *testing.T) {
		input := WikiQuestionInput{Title: "Why?", LabelIDs: []string{"b", "a", "b"}}
		assert.NoError(t, input.Normalize())
		assert.Equal(t, []string{"a", "b"}, input.LabelIDs)
	})
}

func TestNormalizeWikiAnswer(t *testing.T) {
	got, err := NormalizeWikiAnswer("<p>Use the runbook</p>")
	assert.NoError(t, err)
	assert.Equal(t, "<p>Use the runbook</p>", got)

	_, err = NormalizeWikiAnswer("  \n ")
	assert.ErrorIs(t, err, ErrWikiQuestionInvalid)
	_, err = NormalizeWikiAnswer(strings.Repeat("a", WikiQuestionBodyMaxLength+1))
	assert.ErrorIs(t, err, ErrWikiQuestionInvalid)
}

func TestWikiQuestionNotificationGroups(t *testing.T) {
	assert.Equal(t, ItemEmailWiki, ItemEmailGroup(NotificationTypeWikiQuestionAnswered))
	assert.Equal(t, ItemEmailWiki, ItemEmailGroup(NotificationTypeWikiAnswerAccepted))
	assert.Equal(t, ItemEmailMentioned, ItemEmailGroup(NotificationTypeWikiQuestionMentioned))
}
