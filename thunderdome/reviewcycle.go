package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
)

var (
	// ErrReviewCycleInvalid is returned when a cycle's name, period, review types or due dates aren't acceptable
	ErrReviewCycleInvalid = errors.New("REVIEW_CYCLE_INVALID")
	// ErrReviewCycleNotFound is returned when a cycle doesn't exist or isn't the requester's to manage
	ErrReviewCycleNotFound = errors.New("REVIEW_CYCLE_NOT_FOUND")
	// ErrReviewCycleNoOrganization is returned for a team outside an organization, which can't run reviews
	ErrReviewCycleNoOrganization = errors.New("REVIEW_CYCLE_REQUIRES_ORGANIZATION")
	// ErrReviewCycleOff is returned when reviews are turned off where the cycle would run
	ErrReviewCycleOff = errors.New("REVIEW_CYCLES_TURNED_OFF")
	// ErrReviewCyclePairingInvalid is returned for a pairing the reporting lines don't allow
	ErrReviewCyclePairingInvalid = errors.New("REVIEW_CYCLE_PAIRING_INVALID")
	// ErrReviewCycleHRLate is returned for naming another HR reviewer once reviews have been submitted
	ErrReviewCycleHRLate = errors.New("REVIEW_CYCLE_HR_REVIEWER_TOO_LATE")
	// ErrReviewCycleHasReviews is returned for deleting a cycle that has submitted reviews
	ErrReviewCycleHasReviews = errors.New("REVIEW_CYCLE_HAS_SUBMITTED_REVIEWS")
	// ErrReviewCycleOwnReview is returned for a change to who reviews the person making it
	ErrReviewCycleOwnReview = errors.New("REVIEW_CYCLE_OWN_REVIEW")
	// ErrReviewCycleHRInvalid is returned when an HR reviewer isn't a member of the organization
	ErrReviewCycleHRInvalid = errors.New("REVIEW_CYCLE_HR_REVIEWER_INVALID")
)

// ReviewUpwardMinimum is how many direct reports someone needs to be reviewed by them
const ReviewUpwardMinimum = 3

// The periods a cycle reviews
const (
	ReviewPeriodQuarter = "quarter"
	ReviewPeriodMidYear = "midYear"
	ReviewPeriodAnnual  = "annual"
	ReviewPeriodCustom  = "custom"
)

var reviewPeriods = []string{ReviewPeriodQuarter, ReviewPeriodMidYear, ReviewPeriodAnnual, ReviewPeriodCustom}

// ReviewCycleTypes are the kinds of review a periodic cycle can run
var ReviewCycleTypes = []string{ReviewTypeSelf, ReviewTypeReporting, ReviewTypePeer, ReviewTypeUpward}

// ReviewCycleSettings is what a cycle is set up with. Dates are written YYYY-MM-DD.
type ReviewCycleSettings struct {
	Name       string `json:"name"`
	PeriodKind string `json:"periodKind" enums:"quarter,midYear,annual,custom"`
	StartDate  string `json:"startDate"`
	EndDate    string `json:"endDate"`
	// DueDates is when each kind of review the cycle runs is due, by kind
	DueDates map[string]string `json:"dueDates"`
}

// ReviewTypes are the kinds of review the cycle runs, in the order they are listed
func (s ReviewCycleSettings) ReviewTypes() []string {
	types := make([]string, 0, len(s.DueDates))
	for _, kind := range ReviewCycleTypes {
		if _, ok := s.DueDates[kind]; ok {
			types = append(types, kind)
		}
	}

	return types
}

// Normalize trims the name and checks the settings
func (s *ReviewCycleSettings) Normalize() error {
	if !reviewText(&s.Name, ReviewTemplateNameMax, true) || !slices.Contains(reviewPeriods, s.PeriodKind) {
		return ErrReviewCycleInvalid
	}
	start, startErr := time.Parse(time.DateOnly, strings.TrimSpace(s.StartDate))
	end, endErr := time.Parse(time.DateOnly, strings.TrimSpace(s.EndDate))
	if startErr != nil || endErr != nil || start.Year() < 1 || end.Before(start) {
		return ErrReviewCycleInvalid
	}
	// every entry is one of the kinds, and there is at least one
	if len(s.DueDates) == 0 || len(s.ReviewTypes()) != len(s.DueDates) {
		return ErrReviewCycleInvalid
	}
	for _, due := range s.DueDates {
		date, err := time.Parse(time.DateOnly, due)
		if err != nil || date.Before(start) {
			return ErrReviewCycleInvalid
		}
	}

	return nil
}

// ReviewPerson is someone taking part in a review cycle
type ReviewPerson struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ReviewPairing is one review to be written
type ReviewPairing struct {
	// ID is empty for a pairing that could be added
	ID   string `json:"id,omitempty"`
	Type string `json:"type" enums:"self,reporting,upward"`
	// Reviewer has no ID or name once their account is deleted
	Reviewer ReviewPerson `json:"reviewer"`
	Subject  ReviewPerson `json:"subject"`
	// Status is not told for upward reviews, whose authors aren't to be picked out
	Status  string `json:"status,omitempty" enums:"notStarted,draft,submitted"`
	Overdue bool   `json:"overdue,omitempty"`
}

// ReviewPairingKey names a pairing to add
type ReviewPairingKey struct {
	Type       string `json:"type" validate:"required,oneof=self reporting upward"`
	ReviewerID string `json:"reviewerId" validate:"required,uuid"`
	SubjectID  string `json:"subjectId" validate:"required,uuid"`
}

// ReviewCycle is a periodic review
type ReviewCycle struct {
	ID string `json:"id"`
	// Scope is the kind of what runs it. A cycle of a department or team since deleted is the organization's.
	Scope     ScopeFeatureKind `json:"scope" enums:"organization,department,team"`
	ScopeName string           `json:"scopeName"`
	ReviewCycleSettings
	// TemplateName is the name of the questions the cycle copied when it was set up
	TemplateName string          `json:"templateName"`
	HRReviewers  []*ReviewPerson `json:"hrReviewers"`
	PairingCount int             `json:"pairingCount"`
	// SubmittedCount is how many of them have been submitted
	SubmittedCount int        `json:"submittedCount"`
	ClosedDate     *time.Time `json:"closedDate"`
	CreatedDate    time.Time  `json:"createdDate"`
}

// ReviewParticipation is a cycle as someone taking part in it sees it, without who reviews them
type ReviewParticipation struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	OrganizationName string `json:"organizationName"`
	StartDate        string `json:"startDate"`
	EndDate          string `json:"endDate"`
	Closed           bool   `json:"closed"`
	// Reviews are those they write
	Reviews []*ReviewTask `json:"reviews"`
	// HRReviewers can read what is written in the cycle
	HRReviewers []*ReviewPerson `json:"hrReviewers"`
}

// ReviewCycleDetail is a cycle with who reviews whom
type ReviewCycleDetail struct {
	ReviewCycle
	Pairings []*ReviewPairing `json:"pairings"`
	// Available are the pairings the reporting lines allow that the cycle doesn't have
	Available []*ReviewPairing `json:"available"`
}
