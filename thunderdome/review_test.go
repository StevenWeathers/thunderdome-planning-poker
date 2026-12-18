package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
