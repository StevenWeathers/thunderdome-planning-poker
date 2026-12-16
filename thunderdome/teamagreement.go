package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// the categories of an agreement
const (
	AgreementCategoryMeetings      = "meetings"
	AgreementCategoryCommunication = "communication"
	AgreementCategoryWork          = "work"
	AgreementCategoryQuality       = "quality"
	AgreementCategoryDecisions     = "decisions"
	AgreementCategoryOther         = "other"
)

// AgreementCategories are the categories of an agreement, in the order they are shown
var AgreementCategories = []string{
	AgreementCategoryMeetings, AgreementCategoryCommunication, AgreementCategoryWork, AgreementCategoryQuality,
	AgreementCategoryDecisions, AgreementCategoryOther,
}

// limits of a team's working agreement, whose text is all plain
const (
	AgreementMaxItems = 50
	AgreementTitleMax = 200
	AgreementTextMax  = 2000
	AgreementNoteMax  = 500
	// AgreementMaxVersionsPage is the most versions of its history given at once
	AgreementMaxVersionsPage = 50
)

// AgreementReviewMonths are the months there can be between reviews, 0 for no reviews
var AgreementReviewMonths = []int{0, 1, 3, 6, 12}

var (
	// ErrAgreementInvalid is returned for an agreement or settings that aren't allowed
	ErrAgreementInvalid = errors.New("TEAM_AGREEMENT_INVALID")
	// ErrAgreementConflict is returned when the version changed or acknowledged is no longer the one in force
	ErrAgreementConflict = errors.New("TEAM_AGREEMENT_CONFLICT")
	// ErrAgreementNotFound is returned when the team has no agreement yet
	ErrAgreementNotFound = errors.New("TEAM_AGREEMENT_NOT_FOUND")
	// ErrAgreementNotMember is returned when someone who isn't a member of the team acknowledges its agreement
	ErrAgreementNotMember = errors.New("REQUIRES_TEAM_USER")
)

// AgreementItem is one thing a team agreed on
type AgreementItem struct {
	// ID stays the same from version to version, which tells what changed
	ID       string `json:"id"`
	Title    string `json:"title"`
	Text     string `json:"text"`
	Category string `json:"category"`
}

// AgreementPerson is someone named by a working agreement
type AgreementPerson struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	GravatarHash string `json:"gravatarHash"`
	PictureURL   string `json:"pictureUrl"`
}

// AgreementMember is a member who is asked to acknowledge the agreement, and whether they have
type AgreementMember struct {
	AgreementPerson
	// Acknowledged is whether they acknowledged the version in force, AcknowledgedAt when they last did any
	Acknowledged   bool       `json:"acknowledged"`
	AcknowledgedAt *time.Time `json:"acknowledgedAt"`
}

// TeamAgreement is how a team agreed to work together, as it is now
type TeamAgreement struct {
	TeamID string `json:"teamId"`
	// Version is 0 until the team has an agreement
	Version int              `json:"version"`
	Items   []*AgreementItem `json:"items"`
	// UpdatedBy made this version. It is empty when their account is gone.
	UpdatedBy *AgreementPerson `json:"updatedBy"`
	UpdatedAt *time.Time       `json:"updatedAt"`
	// Members are those asked to acknowledge it, which viewers aren't
	Members []*AgreementMember `json:"members"`

	AgreementSettings
	// NextReviewOn is the day the next review is due, YYYY-MM-DD and empty when none is
	NextReviewOn   string           `json:"nextReviewOn"`
	ReviewDue      bool             `json:"reviewDue"`
	LastReviewedBy *AgreementPerson `json:"lastReviewedBy"`
	LastReviewedAt *time.Time       `json:"lastReviewedAt"`
}

// AgreementSettings are how often an agreement is reviewed and whether retros ask for it
type AgreementSettings struct {
	// ReviewMonths is how many months there are between reviews, 0 for none
	ReviewMonths int `json:"reviewMonths"`
	// RetroPrompt is whether the team's retros open with a prompt to review the agreement
	RetroPrompt bool `json:"retroPrompt"`
}

// Validate is whether the settings are allowed
func (s AgreementSettings) Validate() error {
	if !slices.Contains(AgreementReviewMonths, s.ReviewMonths) {
		return ErrAgreementInvalid
	}

	return nil
}

// AgreementInput is a new version of an agreement
type AgreementInput struct {
	// Version is the one it was made from, 0 for a team's first
	Version int
	Items   []*AgreementItem
	// Note says why it was changed, which can be left out
	Note string
}

// Normalize trims what is said and checks it. An agreement without a category has the last, other.
func (in *AgreementInput) Normalize() error {
	in.Note = strings.TrimSpace(in.Note)
	if in.Version < 0 || len(in.Items) > AgreementMaxItems || utf8.RuneCountInString(in.Note) > AgreementNoteMax {
		return ErrAgreementInvalid
	}
	for _, item := range in.Items {
		if item == nil {
			return ErrAgreementInvalid
		}
		item.Title = strings.TrimSpace(item.Title)
		item.Text = strings.TrimSpace(item.Text)
		if item.Category == "" {
			item.Category = AgreementCategoryOther
		}
		if item.Title == "" || utf8.RuneCountInString(item.Title) > AgreementTitleMax ||
			utf8.RuneCountInString(item.Text) > AgreementTextMax || !slices.Contains(AgreementCategories, item.Category) {
			return ErrAgreementInvalid
		}
	}

	return nil
}

// what became of an agreement in a version
const (
	AgreementChangeAdded   = "added"
	AgreementChangeChanged = "changed"
	AgreementChangeRemoved = "removed"
)

// AgreementChange is what a version did to one agreement
type AgreementChange struct {
	Kind string `json:"kind"`
	// Item is the agreement as the version has it, or as it was when it was removed
	Item AgreementItem `json:"item"`
	// Before is what it was, when it changed
	Before *AgreementItem `json:"before,omitempty"`
}

// AgreementVersion is a version of an agreement in its history, and what it changed from the one before. One without
// changes put the agreements in another order.
type AgreementVersion struct {
	Version   int                `json:"version"`
	Note      string             `json:"note"`
	CreatedBy *AgreementPerson   `json:"createdBy"`
	CreatedAt time.Time          `json:"createdAt"`
	Changes   []*AgreementChange `json:"changes"`
}

// AgreementChanges tells what was added, changed and removed between two versions, in the order of the newer and with
// what was removed last
func AgreementChanges(before []*AgreementItem, after []*AgreementItem) []*AgreementChange {
	changes := make([]*AgreementChange, 0)
	old := make(map[string]*AgreementItem, len(before))
	for _, item := range before {
		old[item.ID] = item
	}
	for _, item := range after {
		was, ok := old[item.ID]
		delete(old, item.ID)
		switch {
		case !ok:
			changes = append(changes, &AgreementChange{Kind: AgreementChangeAdded, Item: *item})
		case *was != *item:
			changes = append(changes, &AgreementChange{Kind: AgreementChangeChanged, Item: *item, Before: was})
		}
	}
	for _, item := range before {
		if _, gone := old[item.ID]; gone {
			changes = append(changes, &AgreementChange{Kind: AgreementChangeRemoved, Item: *item})
		}
	}

	return changes
}
