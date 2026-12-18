package thunderdome

import (
	"errors"
	"html"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

var (
	// ErrReviewNotFound is returned when a review doesn't exist or isn't the requester's to write
	ErrReviewNotFound = errors.New("REVIEW_NOT_FOUND")
	// ErrReviewSubmitted is returned for a change that a submitted review is locked against
	ErrReviewSubmitted = errors.New("REVIEW_ALREADY_SUBMITTED")
	// ErrReviewCycleClosed is returned for writing in a cycle that has been closed
	ErrReviewCycleClosed = errors.New("REVIEW_CYCLE_CLOSED")
	// ErrReviewAnswersInvalid is returned for answers that don't fit the questions
	ErrReviewAnswersInvalid = errors.New("REVIEW_ANSWERS_INVALID")
	// ErrReviewChanged is returned for saving over a newer copy of a review
	ErrReviewChanged = errors.New("REVIEW_CHANGED_ELSEWHERE")
	// ErrReviewIncomplete is returned for submitting with a required question unanswered
	ErrReviewIncomplete = errors.New("REVIEW_INCOMPLETE")
)

// ReviewDueSoonDays is how long before a review is due its author is reminded
const ReviewDueSoonDays = 3

// ReviewAnswerTextMax is how long one written answer may be, its formatting included
const ReviewAnswerTextMax = 20000

// How far along a review is
const (
	ReviewStatusNotStarted = "notStarted"
	ReviewStatusDraft      = "draft"
	ReviewStatusSubmitted  = "submitted"
)

// ReviewAnswer is what was answered to one question
type ReviewAnswer struct {
	// Rating is the point of the scale chosen, the lowest being 1
	Rating  int      `json:"rating,omitempty"`
	Text    string   `json:"text,omitempty"`
	Choices []string `json:"choices,omitempty"`
}

// ReviewAnswers are a review's answers by question ID
type ReviewAnswers map[string]ReviewAnswer

// ReviewTask is a review someone is to write
type ReviewTask struct {
	ID      string       `json:"id"`
	Type    string       `json:"type" enums:"self,reporting,peer,upward"`
	Subject ReviewPerson `json:"subject"`
	DueDate string       `json:"dueDate"`
	Status  string       `json:"status" enums:"notStarted,draft,submitted"`
	// Overdue is past its due date, unsubmitted, with the cycle still open
	Overdue bool `json:"overdue"`
}

// ReviewForm is a review as its author writes it
type ReviewForm struct {
	// Project marks a project peer review, and Anonymous one whose subject is not told who their peers were
	Project   bool `json:"project"`
	Anonymous bool `json:"anonymous"`
	ReviewTask
	CycleName        string            `json:"cycleName"`
	OrganizationName string            `json:"organizationName"`
	Instructions     string            `json:"instructions"`
	RatingScale      []string          `json:"ratingScale"`
	Questions        []*ReviewQuestion `json:"questions"`
	Answers          ReviewAnswers     `json:"answers"`
	// HRReviewers can read what is written
	HRReviewers []*ReviewPerson `json:"hrReviewers"`
	// Closed takes no more changes
	Closed bool `json:"closed"`
	// Revision counts saves, and is sent back with the next
	Revision int `json:"revision"`
}

var reviewMarkup = regexp.MustCompile(`<[^>]*>`)

// hasWords tells whether formatted text says anything
func hasWords(text string) bool {
	return strings.TrimSpace(html.UnescapeString(reviewMarkup.ReplaceAllString(text, ""))) != ""
}

// NormalizeAnswers checks answers against the form's questions, cleaning their text with clean, and drops those left
// empty. Submitting needs every required question answered.
func (f *ReviewForm) NormalizeAnswers(answers ReviewAnswers, submit bool, clean func(string) string,
) (ReviewAnswers, error) {
	kept := make(ReviewAnswers, len(answers))
	questions := make(map[string]*ReviewQuestion, len(f.Questions))
	for _, q := range f.Questions {
		questions[q.ID] = q
	}

	for id, a := range answers {
		q, ok := questions[id]
		if !ok || strings.ContainsRune(a.Text, 0) || utf8.RuneCountInString(a.Text) > ReviewAnswerTextMax {
			return nil, ErrReviewAnswersInvalid
		}
		measured := q.AnswerType == ReviewAnswerCompetency
		rated := measured || q.AnswerType == ReviewAnswerRating || q.AnswerType == ReviewAnswerRatingText
		written := measured || q.AnswerType == ReviewAnswerText || q.AnswerType == ReviewAnswerRatingText
		chosen := q.AnswerType == ReviewAnswerSingleChoice || q.AnswerType == ReviewAnswerMultipleChoice

		scale := len(f.RatingScale)
		if measured {
			scale = len(q.Choices)
		}
		if a.Rating != 0 && (!rated || a.Rating < 1 || a.Rating > scale) {
			return nil, ErrReviewAnswersInvalid
		}
		if a.Text != "" && !written {
			return nil, ErrReviewAnswersInvalid
		}
		if len(a.Choices) > 0 && (!chosen ||
			q.AnswerType == ReviewAnswerSingleChoice && len(a.Choices) > 1) {
			return nil, ErrReviewAnswersInvalid
		}
		for i, choice := range a.Choices {
			if !slices.Contains(q.Choices, choice) || slices.Contains(a.Choices[:i], choice) {
				return nil, ErrReviewAnswersInvalid
			}
		}

		a.Text = clean(a.Text)
		if !hasWords(a.Text) {
			a.Text = ""
		}
		if a.Rating != 0 || a.Text != "" || len(a.Choices) > 0 {
			kept[id] = a
		}
	}

	if submit {
		for _, q := range f.Questions {
			if !q.Required {
				continue
			}
			a := kept[q.ID]
			missing := false
			switch q.AnswerType {
			case ReviewAnswerText:
				missing = a.Text == ""
			case ReviewAnswerRating, ReviewAnswerCompetency:
				missing = a.Rating == 0
			case ReviewAnswerRatingText:
				missing = a.Rating == 0 || a.Text == ""
			default:
				missing = len(a.Choices) == 0
			}
			if missing {
				return nil, ErrReviewIncomplete
			}
		}
	}

	return kept, nil
}
