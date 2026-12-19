package thunderdome

import (
	"errors"
	"time"
)

var (
	// ErrReviewNotReleased is returned for sharing results before the cycle owner has opened release
	ErrReviewNotReleased = errors.New("REVIEW_NOT_RELEASED")
	// ErrReviewAcknowledged is returned for acknowledging results a second time
	ErrReviewAcknowledged = errors.New("REVIEW_ALREADY_ACKNOWLEDGED")
)

// ReviewAnonymousMinimum is how many responses are needed before they are shown combined without names
const ReviewAnonymousMinimum = 3

// ReviewResultRow is someone whose results one can open
type ReviewResultRow struct {
	ReviewPerson
	// Own is one's own results
	Own          bool `json:"own"`
	Shared       bool `json:"shared"`
	Acknowledged bool `json:"acknowledged"`
	// CanShare is set where one is the reporting lead who has yet to share them
	CanShare bool `json:"canShare"`
}

// ReviewResultCycle lists whose results of a cycle one can open
type ReviewResultCycle struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	OrganizationName string `json:"organizationName"`
	// PeriodStart and PeriodEnd are the days, YYYY-MM-DD, the cycle looks back over
	PeriodStart string `json:"periodStart"`
	PeriodEnd   string `json:"periodEnd"`
	// CanReport is set where one is its HR reviewer, who can see how its ratings spread
	CanReport bool               `json:"canReport"`
	People    []*ReviewResultRow `json:"people"`
}

// ReviewExport is one's own results of a cycle, to keep a copy of
type ReviewExport struct {
	OrganizationName string `json:"organizationName"`
	PeriodStart      string `json:"periodStart"`
	PeriodEnd        string `json:"periodEnd"`
	*ReviewResults
}

// ReviewWritten is one review as a reader sees it
type ReviewWritten struct {
	Type string `json:"type" enums:"self,reporting,peer"`
	// Reviewer has no ID or name once their account is deleted
	Reviewer ReviewPerson  `json:"reviewer"`
	Answers  ReviewAnswers `json:"answers"`
}

// ReviewCombined is the peer or upward reviews put together without names
type ReviewCombined struct {
	Type string `json:"type" enums:"peer,upward"`
	// Withheld is set where there are too few to show without telling whose they are
	Withheld bool `json:"withheld"`
	Count    int  `json:"count"`
	// Answers lists what was answered to each question, in no order that joins one question's to another's
	Answers map[string][]ReviewAnswer `json:"answers"`
}

// ReviewResults is what was written about someone in a cycle, as one reader may see it
type ReviewResults struct {
	CycleName string       `json:"cycleName"`
	Subject   ReviewPerson `json:"subject"`
	Own       bool         `json:"own"`
	Released  bool         `json:"released"`
	// Shared is set once the subject has been given the results
	Shared           bool       `json:"shared"`
	AcknowledgedDate *time.Time `json:"acknowledgedDate"`
	// Response is what the subject attached on acknowledging
	Response string `json:"response"`
	// Minimum is how many responses are needed before they are shown without names
	Minimum int `json:"minimum"`
	// CanShare and CanAcknowledge say what the reader may do
	CanShare       bool `json:"canShare"`
	CanAcknowledge bool `json:"canAcknowledge"`
	// CanRead is false for a lead whose role only lets them share
	CanRead     bool              `json:"canRead"`
	RatingScale []string          `json:"ratingScale"`
	Questions   []*ReviewQuestion `json:"questions"`
	Reviews     []*ReviewWritten  `json:"reviews"`
	Combined    []*ReviewCombined `json:"combined"`
}

// ReviewSharing is how far the sharing of someone's results has got, as the cycle owner sees it
type ReviewSharing struct {
	Subject ReviewPerson `json:"subject"`
	// Leads are who can share them
	Leads        []*ReviewPerson `json:"leads"`
	Shared       bool            `json:"shared"`
	Acknowledged bool            `json:"acknowledged"`
}
