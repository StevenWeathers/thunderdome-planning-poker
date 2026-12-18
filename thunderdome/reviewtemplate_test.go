package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validReviewTemplate() ReviewTemplateContent {
	return ReviewTemplateContent{
		Name:        " Quarterly ",
		ReviewTypes: []string{ReviewTypePeer, ReviewTypeSelf, ReviewTypePeer},
		RatingScale: []string{"Low", "Mid", "High"},
		Questions: []*ReviewQuestion{{
			Heading: " Impact ", AnswerType: ReviewAnswerText, ReviewTypes: []string{ReviewTypeSelf},
			Choices: []string{"ignored"},
		}},
	}
}

func TestReviewTemplateContentNormalize(t *testing.T) {
	content := validReviewTemplate()
	require.NoError(t, content.Normalize())
	assert.Equal(t, "Quarterly", content.Name)
	assert.Equal(t, []string{ReviewTypeSelf, ReviewTypePeer}, content.ReviewTypes)
	assert.Equal(t, "Impact", content.Questions[0].Heading)
	assert.Empty(t, content.Questions[0].Choices)
	id := content.Questions[0].ID
	assert.NotEmpty(t, id)
	require.NoError(t, content.Normalize())
	assert.Equal(t, id, content.Questions[0].ID, "kept")

	duplicate := *content.Questions[0]
	content.Questions = append(content.Questions, &duplicate)
	require.NoError(t, content.Normalize())
	assert.NotEqual(t, content.Questions[0].ID, content.Questions[1].ID)

	tests := map[string]func(c *ReviewTemplateContent){
		"a NUL":          func(c *ReviewTemplateContent) { c.Description = "a\x00b" },
		"no name":        func(c *ReviewTemplateContent) { c.Name = "  " },
		"long name":      func(c *ReviewTemplateContent) { c.Name = strings.Repeat("a", 101) },
		"long text":      func(c *ReviewTemplateContent) { c.Instructions = strings.Repeat("a", 2001) },
		"no types":       func(c *ReviewTemplateContent) { c.ReviewTypes = nil },
		"unknown type":   func(c *ReviewTemplateContent) { c.ReviewTypes = []string{"boss"} },
		"short scale":    func(c *ReviewTemplateContent) { c.RatingScale = []string{"a", "b"} },
		"long scale":     func(c *ReviewTemplateContent) { c.RatingScale = []string{"a", "b", "c", "d", "e", "f"} },
		"blank point":    func(c *ReviewTemplateContent) { c.RatingScale[1] = " " },
		"no questions":   func(c *ReviewTemplateContent) { c.Questions = nil },
		"nil question":   func(c *ReviewTemplateContent) { c.Questions = []*ReviewQuestion{nil} },
		"no heading":     func(c *ReviewTemplateContent) { c.Questions[0].Heading = "" },
		"unknown answer": func(c *ReviewTemplateContent) { c.Questions[0].AnswerType = "essay" },
		"asked nowhere":  func(c *ReviewTemplateContent) { c.Questions[0].ReviewTypes = nil },
		"asked outside":  func(c *ReviewTemplateContent) { c.Questions[0].ReviewTypes = []string{ReviewTypeUpward} },
		"one choice":     func(c *ReviewTemplateContent) { c.Questions[0].AnswerType = ReviewAnswerSingleChoice },
		"same choices": func(c *ReviewTemplateContent) {
			c.Questions[0].AnswerType = ReviewAnswerMultipleChoice
			c.Questions[0].Choices = []string{"a", "a "}
		},
	}
	for name, breakIt := range tests {
		t.Run(name, func(t *testing.T) {
			content := validReviewTemplate()
			breakIt(&content)
			assert.ErrorIs(t, content.Normalize(), ErrReviewTemplateInvalid)
		})
	}
}
