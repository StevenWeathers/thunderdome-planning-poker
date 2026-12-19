package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
)

// ReviewScopeProject is what a project's peer review is run by, beside organizations, departments and teams
const ReviewScopeProject ScopeFeatureKind = "project"

// ReviewProjectMaximum is how many people a project peer review takes, as each reviews all the others
const ReviewProjectMaximum = 50

var (
	// ErrReviewProjectSize is returned for a project with more on it than a peer review takes
	ErrReviewProjectSize = errors.New("REVIEW_PROJECT_TOO_LARGE")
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
	// ErrReviewPeerUnavailable is returned for a peer who can't be chosen, being ineligible or at the cap
	ErrReviewPeerUnavailable = errors.New("REVIEW_PEER_UNAVAILABLE")
	// ErrReviewPeerLimit is returned for naming more peers than the cycle allows
	ErrReviewPeerLimit = errors.New("REVIEW_PEER_LIMIT_REACHED")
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

// The peers each person names and the most peer reviews anyone writes, unless the cycle says otherwise, and the
// most that can be asked for
const (
	ReviewPeerCountDefault = 3
	ReviewPeerCapDefault   = 5
	ReviewPeerMax          = 20
)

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
	// PeerCount is how many peers each person names, and PeerCap the most peer reviews anyone writes. They matter only
	// to a cycle that runs peer reviews.
	PeerCount int `json:"peerCount"`
	PeerCap   int `json:"peerCap"`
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

	if s.PeerCount == 0 {
		s.PeerCount = ReviewPeerCountDefault
	}
	if s.PeerCap == 0 {
		s.PeerCap = ReviewPeerCapDefault
	}
	if min(s.PeerCount, s.PeerCap) < 1 || max(s.PeerCount, s.PeerCap) > ReviewPeerMax {
		return ErrReviewCycleInvalid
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
	Type string `json:"type" enums:"self,reporting,peer,upward"`
	// Reviewer has no ID or name once their account is deleted
	Reviewer ReviewPerson `json:"reviewer"`
	Subject  ReviewPerson `json:"subject"`
	// Status is not told for upward reviews, whose authors aren't to be picked out
	Status  string `json:"status,omitempty" enums:"notStarted,draft,submitted"`
	Overdue bool   `json:"overdue,omitempty"`
}

// ReviewPairingKey names a pairing to add
type ReviewPairingKey struct {
	Type       string `json:"type" validate:"required,oneof=self reporting peer upward"`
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
	// ReleasedDate is when results could first be shared
	ReleasedDate *time.Time `json:"releasedDate"`
	// Anonymous keeps the names of peers from the person reviewed
	Anonymous   bool      `json:"anonymous"`
	CreatedDate time.Time `json:"createdDate"`
}

// ReviewParticipation is a cycle as someone taking part in it sees it, without who reviews them
type ReviewParticipation struct {
	// Project marks a project peer review, whose OrganizationName is the project's
	Project          bool   `json:"project"`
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
	// Peers tells that one names peers in the cycle, or approves the peers others named
	Peers bool `json:"peers"`
	// PeersToApprove is how many named peers await one's approval
	PeersToApprove int `json:"peersToApprove"`
}

// ReviewPeer is someone who may review, or has been named to review, another as a peer
type ReviewPeer struct {
	ReviewPerson
	// Load is how many peer reviews they are named or set to write in the cycle
	Load int `json:"load"`
	// Approved is set once the reporting lead has agreed, which makes it a review to write
	Approved bool `json:"approved"`
}

// ReviewPeerList is the peers someone named that await approval
type ReviewPeerList struct {
	Subject ReviewPerson  `json:"subject"`
	Peers   []*ReviewPeer `json:"peers"`
}

// ReviewPeers is the naming and approving of peers in a cycle as one person sees it
type ReviewPeers struct {
	CycleName string `json:"cycleName"`
	Closed    bool   `json:"closed"`
	// Count is how many peers each person names, and Cap the most peer reviews anyone writes
	Count int `json:"count"`
	Cap   int `json:"cap"`
	// CanName tells whether one is reviewed by peers in the cycle
	CanName bool          `json:"canName"`
	Named   []*ReviewPeer `json:"named"`
	// Choices are those one could name, those at the cap included
	Choices   []*ReviewPeer     `json:"choices"`
	ToApprove []*ReviewPeerList `json:"toApprove"`
}

// ReviewCycleDetail is a cycle with who reviews whom
type ReviewCycleDetail struct {
	ReviewCycle
	Pairings []*ReviewPairing `json:"pairings"`
	// Available are the pairings the reporting lines allow that the cycle doesn't have
	Available []*ReviewPairing `json:"available"`
	// PeerSubjects and PeerChoices are who can be given a peer reviewer and who can be one, the cap aside, while a
	// cycle that runs peer reviews takes pairings
	PeerSubjects []*ReviewPerson `json:"peerSubjects"`
	PeerChoices  []*ReviewPeer   `json:"peerChoices"`
	// PeerPending are the named peers awaiting approval, which the owner can add in the lead's place
	PeerPending []*ReviewPairing `json:"peerPending"`
	// Sharing is who has been given their results, once released
	Sharing []*ReviewSharing `json:"sharing"`
	// Completion is how far the reviews have got, null while reviews are off
	Completion *ReviewCompletion `json:"completion"`
}
