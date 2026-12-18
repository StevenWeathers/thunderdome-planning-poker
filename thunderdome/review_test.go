package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReviewFormNormalizeAnswers(t *testing.T) {
	question := func(id string, answerType string, required bool) *ReviewQuestion {
		return &ReviewQuestion{ID: id, AnswerType: answerType, Required: required, Choices: []string{"A", "B"}}
	}
	form := &ReviewForm{RatingScale: []string{"Low", "Mid", "High"}, Questions: []*ReviewQuestion{
		question("text", ReviewAnswerText, true),
		question("both", ReviewAnswerRatingText, false),
		question("one", ReviewAnswerSingleChoice, false),
		question("many", ReviewAnswerMultipleChoice, false),
	}}
	clean := func(s string) string { return s }
	words := ReviewAnswer{Text: "<p>Good</p>"}

	tests := []struct {
		name    string
		answers ReviewAnswers
		submit  bool
		err     error
		kept    int
	}{
		{name: "an empty draft", answers: ReviewAnswers{}},
		{name: "empty answers are dropped", answers: ReviewAnswers{"text": {Text: "<p> &nbsp; </p>"}}},
		{name: "submitted", answers: ReviewAnswers{"text": words, "both": {Rating: 3}, "many": {Choices: []string{"A", "B"}}},
			submit: true, kept: 3},
		{name: "required missing", answers: ReviewAnswers{"text": {Text: "<p></p>"}}, submit: true, err: ErrReviewIncomplete},
		{name: "unknown question", answers: ReviewAnswers{"nope": words}, err: ErrReviewAnswersInvalid},
		{name: "off the scale", answers: ReviewAnswers{"both": {Rating: 4}}, err: ErrReviewAnswersInvalid},
		{name: "a rating where none is asked", answers: ReviewAnswers{"text": {Rating: 1}}, err: ErrReviewAnswersInvalid},
		{name: "text where none is asked", answers: ReviewAnswers{"one": words}, err: ErrReviewAnswersInvalid},
		{name: "two of one", answers: ReviewAnswers{"one": {Choices: []string{"A", "B"}}}, err: ErrReviewAnswersInvalid},
		{name: "not a choice", answers: ReviewAnswers{"one": {Choices: []string{"C"}}}, err: ErrReviewAnswersInvalid},
		{name: "the same twice", answers: ReviewAnswers{"many": {Choices: []string{"A", "A"}}}, err: ErrReviewAnswersInvalid},
		{name: "a NUL", answers: ReviewAnswers{"text": {Text: "a\x00"}}, err: ErrReviewAnswersInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kept, err := form.NormalizeAnswers(tt.answers, tt.submit, clean)

			assert.ErrorIs(t, err, tt.err)
			assert.Len(t, kept, tt.kept)
		})
	}
}

func TestCompetencyQuestion(t *testing.T) {
	question := &ReviewQuestion{Heading: "Delivery", AnswerType: ReviewAnswerCompetency, Required: true,
		CompetencyID: "5b0e1d6a-9f0e-4f4e-9d3a-1d8d4a2f6c11", Choices: []string{"With help", "Alone"},
		ReviewTypes: []string{ReviewTypeSelf}}
	content := ReviewTemplateContent{Name: "t", ReviewTypes: []string{ReviewTypeSelf},
		RatingScale: []string{"1", "2", "3", "4", "5"}, Questions: []*ReviewQuestion{question}}
	require.NoError(t, content.Normalize())
	assert.Len(t, question.Choices, 2)

	form := ReviewForm{RatingScale: content.RatingScale, Questions: content.Questions}
	keep := func(s string) string { return s }
	tests := []struct {
		name   string
		answer ReviewAnswer
		err    error
	}{
		{"a level is chosen", ReviewAnswer{Rating: 2}, nil},
		{"with why", ReviewAnswer{Rating: 1, Text: "<p>early days</p>"}, nil},
		{"the levels are the scale", ReviewAnswer{Rating: 3}, ErrReviewAnswersInvalid},
		{"a level is needed", ReviewAnswer{Text: "<p>unsure</p>"}, ErrReviewIncomplete},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := form.NormalizeAnswers(ReviewAnswers{question.ID: tt.answer}, true, keep)
			assert.ErrorIs(t, err, tt.err)
		})
	}

	question.CompetencyID = ""
	assert.ErrorIs(t, content.Normalize(), ErrReviewTemplateInvalid)
}
