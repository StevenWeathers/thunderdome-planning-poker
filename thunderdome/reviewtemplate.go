package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	// ErrReviewTemplateInvalid is returned when a template's content breaks the limits below
	ErrReviewTemplateInvalid = errors.New("REVIEW_TEMPLATE_INVALID")
	// ErrReviewTemplateNotFound is returned when a template doesn't exist or isn't the requester's to see or change
	ErrReviewTemplateNotFound = errors.New("REVIEW_TEMPLATE_NOT_FOUND")
)

// The limits of a review template
const (
	ReviewTemplateNameMax      = 100
	ReviewTemplateTextMax      = 2000
	ReviewTemplateQuestionsMax = 50
	ReviewQuestionHeadingMax   = 200
	ReviewQuestionChoicesMin   = 2
	ReviewQuestionChoicesMax   = 20
	ReviewRatingPointsMin      = 3
	ReviewRatingPointsMax      = 5
)

// The kinds of review a template and its questions are for
const (
	ReviewTypeSelf      = "self"
	ReviewTypeReporting = "reporting"
	ReviewTypePeer      = "peer"
	ReviewTypeUpward    = "upward"
	ReviewTypeProject   = "project"
)

// ReviewTypes are all the kinds of review, in the order they are listed
var ReviewTypes = []string{ReviewTypeSelf, ReviewTypeReporting, ReviewTypePeer, ReviewTypeUpward, ReviewTypeProject}

// How a question is answered
const (
	ReviewAnswerText           = "text"
	ReviewAnswerRating         = "rating"
	ReviewAnswerRatingText     = "ratingText"
	ReviewAnswerSingleChoice   = "singleChoice"
	ReviewAnswerMultipleChoice = "multipleChoice"
	// ReviewAnswerCompetency rates a competency, its levels being the choices, with room to say why
	ReviewAnswerCompetency = "competency"
)

var reviewAnswerTypes = []string{
	ReviewAnswerText, ReviewAnswerRating, ReviewAnswerRatingText, ReviewAnswerSingleChoice, ReviewAnswerMultipleChoice,
	ReviewAnswerCompetency,
}

// ReviewQuestion is one question of a review template
type ReviewQuestion struct {
	// ID stays the same across versions of the template
	ID      string `json:"id"`
	Heading string `json:"heading"`
	// Statement is shown above the answer
	Statement  string `json:"statement"`
	Example    string `json:"example"`
	AnswerType string `json:"answerType" enums:"text,rating,ratingText,singleChoice,multipleChoice,competency"`
	// Choices are offered by the single and multiple choice answer types, and are the levels of a competency
	Choices  []string `json:"choices"`
	Required bool     `json:"required"`
	// CompetencyID is the competency a competency question was made from
	CompetencyID string `json:"competencyId,omitempty"`
	// HiddenFromSubject keeps the answer from the person reviewed
	HiddenFromSubject bool     `json:"hiddenFromSubject"`
	ReviewTypes       []string `json:"reviewTypes"`
}

// ReviewTemplateContent is what a version of a review template holds. All of its text is plain text.
type ReviewTemplateContent struct {
	Name string `json:"name"`
	// Description is for the admins choosing a template
	Description string `json:"description"`
	// Instructions are for those writing a review
	Instructions string   `json:"instructions"`
	ReviewTypes  []string `json:"reviewTypes"`
	// RatingScale labels each point of the scale, lowest first
	RatingScale []string          `json:"ratingScale"`
	Questions   []*ReviewQuestion `json:"questions"`
}

// ReviewTemplate is the latest version of a template owned by an organization, department or team
type ReviewTemplate struct {
	ID string `json:"id"`
	// Scope is the kind of what owns it, whose admins alone change it
	Scope ScopeFeatureKind `json:"scope" enums:"organization,department,team"`
	// Own is whether it belongs to where it was listed, rather than to the organization or department above
	Own         bool      `json:"own"`
	Version     int       `json:"version"`
	CreatedDate time.Time `json:"createdDate"`
	UpdatedDate time.Time `json:"updatedDate"`
	ReviewTemplateContent
}

// reviewText trims a text and checks it against the length it may have
func reviewText(text *string, max int, required bool) bool {
	*text = strings.TrimSpace(*text)

	// Postgres can't store a NUL in JSON
	return utf8.RuneCountInString(*text) <= max && (!required || *text != "") && !strings.ContainsRune(*text, 0)
}

// reviewTypes puts the kinds of review in the order they are listed, without repeats, and checks each is allowed
func reviewTypes(chosen []string, allowed []string) ([]string, bool) {
	for _, kind := range chosen {
		if !slices.Contains(allowed, kind) {
			return nil, false
		}
	}
	ordered := make([]string, 0, len(chosen))
	for _, kind := range ReviewTypes {
		if slices.Contains(chosen, kind) {
			ordered = append(ordered, kind)
		}
	}

	return ordered, len(ordered) > 0
}

// Normalize trims the content, gives questions that have none an ID, and checks it against the limits
func (c *ReviewTemplateContent) Normalize() error {
	ok := reviewText(&c.Name, ReviewTemplateNameMax, true) &&
		reviewText(&c.Description, ReviewTemplateTextMax, false) &&
		reviewText(&c.Instructions, ReviewTemplateTextMax, false) &&
		len(c.RatingScale) >= ReviewRatingPointsMin && len(c.RatingScale) <= ReviewRatingPointsMax &&
		len(c.Questions) >= 1 && len(c.Questions) <= ReviewTemplateQuestionsMax
	if !ok {
		return ErrReviewTemplateInvalid
	}
	for i := range c.RatingScale {
		if !reviewText(&c.RatingScale[i], ReviewTemplateNameMax, true) {
			return ErrReviewTemplateInvalid
		}
	}
	if c.ReviewTypes, ok = reviewTypes(c.ReviewTypes, ReviewTypes); !ok {
		return ErrReviewTemplateInvalid
	}

	ids := make(map[string]bool, len(c.Questions))
	for _, q := range c.Questions {
		if q == nil || !q.normalize(c.ReviewTypes) {
			return ErrReviewTemplateInvalid
		}
		if _, err := uuid.Parse(q.ID); err != nil || ids[q.ID] {
			q.ID = uuid.NewString()
		}
		ids[q.ID] = true
	}

	return nil
}

func (q *ReviewQuestion) normalize(templateTypes []string) bool {
	ok := reviewText(&q.Heading, ReviewQuestionHeadingMax, true) &&
		reviewText(&q.Statement, ReviewTemplateTextMax, false) &&
		reviewText(&q.Example, ReviewTemplateTextMax, false) &&
		slices.Contains(reviewAnswerTypes, q.AnswerType)
	if !ok {
		return false
	}
	if q.ReviewTypes, ok = reviewTypes(q.ReviewTypes, templateTypes); !ok {
		return false
	}
	if q.AnswerType == ReviewAnswerCompetency {
		if _, err := uuid.Parse(q.CompetencyID); err != nil || len(q.Choices) == 0 || len(q.Choices) > CompetencyMaxLevels {
			return false
		}
		for i := range q.Choices {
			if !reviewText(&q.Choices[i], CompetencyTextMaxLength, true) {
				return false
			}
		}

		return true
	}
	q.CompetencyID = ""
	if q.AnswerType != ReviewAnswerSingleChoice && q.AnswerType != ReviewAnswerMultipleChoice {
		q.Choices = make([]string, 0)
		return true
	}
	if len(q.Choices) < ReviewQuestionChoicesMin || len(q.Choices) > ReviewQuestionChoicesMax {
		return false
	}
	seen := make(map[string]bool, len(q.Choices))
	for i := range q.Choices {
		if !reviewText(&q.Choices[i], ReviewQuestionHeadingMax, true) || seen[q.Choices[i]] {
			return false
		}
		seen[q.Choices[i]] = true
	}

	return true
}
