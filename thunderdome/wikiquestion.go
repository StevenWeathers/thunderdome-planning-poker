package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// WikiQuestionTitleMaxLength is the longest title of a question, in characters
	WikiQuestionTitleMaxLength = 200
	// WikiQuestionBodyMaxLength is the longest question or answer, in characters of HTML
	WikiQuestionBodyMaxLength = 50000
	// WikiQuestionLabelsMax is the most labels a question can have
	WikiQuestionLabelsMax = 10
	// WikiQuestionsMax is the most questions a wiki holds
	WikiQuestionsMax = 5000
	// WikiAnswersMax is the most answers a question holds
	WikiAnswersMax = 200
)

// The questions of a wiki that a list can be narrowed to
const (
	WikiQuestionFilterAll        = "all"
	WikiQuestionFilterUnanswered = "unanswered"
	WikiQuestionFilterAnswered   = "answered"
	WikiQuestionFilterMine       = "mine"
)

// WikiQuestionFilters are the ways to narrow a list of questions
var WikiQuestionFilters = []string{
	WikiQuestionFilterAll, WikiQuestionFilterUnanswered, WikiQuestionFilterAnswered, WikiQuestionFilterMine,
}

var (
	// ErrWikiQuestionNotFound is returned when a wiki has no such question, or the person can't read it
	ErrWikiQuestionNotFound = errors.New("WIKI_QUESTION_NOT_FOUND")
	// ErrWikiQuestionInvalid is returned for a question or answer that is empty or too long, or a page or label that
	// can't be used with it
	ErrWikiQuestionInvalid = errors.New("WIKI_QUESTION_INVALID")
	// ErrWikiQuestionClosed is returned for an answer to a question that was closed
	ErrWikiQuestionClosed = errors.New("WIKI_QUESTION_CLOSED")
	// ErrWikiQuestionFull is returned for a question or answer that would be more than the wiki or question holds
	ErrWikiQuestionFull = errors.New("WIKI_QUESTION_FULL")
	// ErrWikiAnswerNotFound is returned when a question has no such answer
	ErrWikiAnswerNotFound = errors.New("WIKI_ANSWER_NOT_FOUND")
	// ErrWikiQuestionForbidden is returned for a change to someone else's question or answer by one who may not
	ErrWikiQuestionForbidden = errors.New("REQUIRES_QUESTION_OWNER")
	// ErrWikiAnswerOwnVote is returned for a vote for one's own answer
	ErrWikiAnswerOwnVote = errors.New("WIKI_ANSWER_OWN_VOTE")
)

// WikiQuestionInput is what asking or editing a question holds
type WikiQuestionInput struct {
	Title string
	// BodyHTML is rich text, sanitized where it is stored
	BodyHTML string
	// PageID is the page the question is about, empty for none
	PageID string
	// LabelIDs are the labels of the wiki the question has
	LabelIDs []string
}

// Normalize tidies and validates the input
func (q *WikiQuestionInput) Normalize() error {
	q.Title = strings.TrimSpace(strings.ToValidUTF8(q.Title, ""))
	q.BodyHTML = strings.ToValidUTF8(q.BodyHTML, "")
	if q.Title == "" || utf8.RuneCountInString(q.Title) > WikiQuestionTitleMaxLength ||
		utf8.RuneCountInString(q.BodyHTML) > WikiQuestionBodyMaxLength || len(q.LabelIDs) > WikiQuestionLabelsMax {
		return ErrWikiQuestionInvalid
	}
	q.LabelIDs = slices.Compact(slices.Sorted(slices.Values(q.LabelIDs)))

	return nil
}

// NormalizeWikiAnswer tidies the HTML of an answer, which can't be empty
func NormalizeWikiAnswer(html string) (string, error) {
	html = strings.ToValidUTF8(html, "")
	if strings.TrimSpace(html) == "" || utf8.RuneCountInString(html) > WikiQuestionBodyMaxLength {
		return "", ErrWikiQuestionInvalid
	}

	return html, nil
}

// WikiQuestionSummary is a question as a list of them shows it
type WikiQuestionSummary struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// AskerID and AskerName are empty when their account is gone
	AskerID   string `json:"askerId"`
	AskerName string `json:"askerName"`
	// PageID and PageTitle are of the page it is about, which are empty for none, and when the person can't read it
	// the question isn't listed either
	PageID    string   `json:"pageId"`
	PageTitle string   `json:"pageTitle"`
	LabelIDs  []string `json:"labelIds"`
	// AnswerCount is how many answers there are, and Accepted whether one was chosen as the answer
	AnswerCount int  `json:"answerCount"`
	Accepted    bool `json:"accepted"`
	Closed      bool `json:"closed"`
	// Watching is whether the person is told of the answers
	Watching    bool      `json:"watching"`
	CreatedDate time.Time `json:"createdDate"`
	UpdatedDate time.Time `json:"updatedDate"`
}

// WikiQuestion is a question, with what it says and its answers
type WikiQuestion struct {
	WikiQuestionSummary
	// BodyHTML is sanitized HTML
	BodyHTML string `json:"bodyHtml"`
	// AcceptedAnswerID is the answer chosen, empty for none
	AcceptedAnswerID string `json:"acceptedAnswerId"`
	// ClosedByName is who closed it, empty when no one did or their account is gone
	ClosedByName string `json:"closedByName"`
	// Answers are those chosen first, then the most voted, then the oldest
	Answers []*WikiAnswer `json:"answers"`
}

// WikiAnswer is what someone said in answer to a question
type WikiAnswer struct {
	ID     string `json:"id"`
	UserID string `json:"userId"`
	// UserName is empty when the account is gone
	UserName string `json:"userName"`
	Avatar   string `json:"avatar"`
	// GravatarHash stands in for the email, which isn't shared
	GravatarHash string `json:"gravatarHash"`
	PictureURL   string `json:"pictureUrl"`
	// BodyHTML is sanitized HTML
	BodyHTML string `json:"bodyHtml"`
	// Votes is how many people voted it up, and Voted whether the person did
	Votes    int  `json:"votes"`
	Voted    bool `json:"voted"`
	Accepted bool `json:"accepted"`
	// PromotedPageID and PromotedPageTitle are of the wiki page it was made into or added to, empty for none
	PromotedPageID    string    `json:"promotedPageId"`
	PromotedPageTitle string    `json:"promotedPageTitle"`
	CreatedDate       time.Time `json:"createdDate"`
	UpdatedDate       time.Time `json:"updatedDate"`
}

// WikiQuestionParams is what a list or search of a wiki's questions asks for
type WikiQuestionParams struct {
	// Filter is one of WikiQuestionFilters, all when empty
	Filter string
	// Search is words the title and text hold, and each word that starts with # is a label
	Search string
	// PageID narrows it to the questions about a page
	PageID string
	Limit  int
	Offset int
}

// WikiPromoteTarget is where an answer goes in the wiki: the page named, or a new one under the parent
type WikiPromoteTarget struct {
	// PageID is a page to add the answer to the end of, empty to make a new page
	PageID string
	// ParentID is the page a new page goes under, empty for the top
	ParentID string
	// Title is a new page's, the question's when empty
	Title string
}
