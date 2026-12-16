package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
)

// The ratings of how much a tech debt item hurts and how much work paying it down takes, empty when not rated
const (
	DebtRatingLow    = "low"
	DebtRatingMedium = "medium"
	DebtRatingHigh   = "high"
)

// DebtRatings are the ratings an item's debt impact and effort can have
var DebtRatings = []string{DebtRatingLow, DebtRatingMedium, DebtRatingHigh}

// TechDebtMaxMonths is the most months the tech debt report goes back over
const TechDebtMaxMonths = 12

// TechDebtPeriods are the numbers of months the tech debt report can look back over
var TechDebtPeriods = []int{3, 6, 12}

// ErrTechDebtInvalid is returned when a debt impact or effort isn't one of the ratings
var ErrTechDebtInvalid = errors.New("TECH_DEBT_INVALID")

// NormalizeDebtRating tidies a rating and checks it, empty meaning not rated
func NormalizeDebtRating(rating string) (string, error) {
	rating = strings.ToLower(strings.TrimSpace(rating))
	if rating != "" && !slices.Contains(DebtRatings, rating) {
		return "", ErrTechDebtInvalid
	}

	return rating, nil
}

// normalizeDebt checks the ratings of an item, and drops them from one that isn't tech debt
func (i *ItemInput) normalizeDebt() error {
	var err error
	if i.DebtImpact, err = NormalizeDebtRating(i.DebtImpact); err != nil {
		return err
	}
	if i.DebtEffort, err = NormalizeDebtRating(i.DebtEffort); err != nil {
		return err
	}
	if !i.TechDebt {
		i.DebtImpact, i.DebtEffort = "", ""
	}

	return nil
}

// TechDebtReportFilter is the work the tech debt report covers
type TechDebtReportFilter struct {
	// Months is how many months back the report goes, one of TechDebtPeriods
	Months int
	// OffsetMinutes is how far the viewer's months are ahead of UTC
	OffsetMinutes int
}

// TechDebtShare counts work and how much of it is tech debt
type TechDebtShare struct {
	Total int `json:"total"`
	Debt  int `json:"debt"`
}

// TechDebtSprint is the work a completed sprint finished and how much of it was tech debt
type TechDebtSprint struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	CompletedAt time.Time     `json:"completedAt"`
	Completed   TechDebtShare `json:"completed"`
}

// TechDebtMonth is a month of the work finished, and of the backlog as it stood at the end of it
type TechDebtMonth struct {
	// Month is YYYY-MM in the viewer's time zone
	Month string `json:"month"`
	// Completed is the work delivered in the month
	Completed TechDebtShare `json:"completed"`
	// Backlog is the work open when the month ended, or now for the current month
	Backlog TechDebtShare `json:"backlog"`
}

// TechDebtAgeBucket counts the open debt that is as old as a range of days says, ToDays 0 meaning no upper limit
type TechDebtAgeBucket struct {
	FromDays int `json:"fromDays"`
	ToDays   int `json:"toDays"`
	Items    int `json:"items"`
}

// TechDebtOpenItem is a piece of debt still to pay down
type TechDebtOpenItem struct {
	ID      string `json:"id"`
	ItemKey string `json:"itemKey"`
	Title   string `json:"title"`
	// Impact and Effort are ratings, empty when not rated
	Impact  string `json:"impact"`
	Effort  string `json:"effort"`
	AgeDays int    `json:"ageDays"`
}

// TechDebtReport shows how much of a project's work is tech debt, and whether it grows
type TechDebtReport struct {
	// Completed is all the delivered work, Backlog all the open work
	Completed TechDebtShare `json:"completed"`
	Backlog   TechDebtShare `json:"backlog"`
	// Sprints are the latest completed sprints, oldest first
	Sprints []*TechDebtSprint `json:"sprints"`
	// Months run oldest first up to the current month
	Months []*TechDebtMonth `json:"months"`
	// Ages groups the open debt by how long it has been flagged
	Ages []*TechDebtAgeBucket `json:"ages"`
	// OldestAgeDays is the age of the oldest open debt, 0 when there is none
	OldestAgeDays int `json:"oldestAgeDays"`
	// Open lists the open debt with the oldest first, at most TechDebtOpenListMax
	Open []*TechDebtOpenItem `json:"open"`
}

// TechDebtOpenListMax is the most open debt items the report lists
const TechDebtOpenListMax = 50

// TechDebtAgeRanges are the days the open debt is grouped by, each from the day given until the next
var TechDebtAgeRanges = []int{0, 30, 90, 180, 365}
