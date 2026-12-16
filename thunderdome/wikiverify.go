package thunderdome

import "errors"

const (
	// WikiVerifyMaxDays is the longest a verification can be set to last, in days
	WikiVerifyMaxDays = 3650
	// WikiVerifySoonDays is how many days before a verification ends that it counts as soon to expire, and that the
	// page's owner is told
	WikiVerifySoonDays = 7
	// WikiVerifyMaxClearChars is the most a wiki can allow a verified page to change by, in characters
	WikiVerifyMaxClearChars = 10000
	// WikiMaxVerifyReportPages is the most pages a stale content report lists
	WikiMaxVerifyReportPages = 500
)

var (
	// ErrWikiVerifyInvalid is returned for a length of verification, or a setting, that can't be used
	ErrWikiVerifyInvalid = errors.New("WIKI_VERIFY_INVALID")
	// ErrWikiVerifyNeedsApproval is returned when a page is verified without the sign off its wiki asks for
	ErrWikiVerifyNeedsApproval = errors.New("WIKI_VERIFY_NEEDS_APPROVAL")
)

// The states of a page's verification
const (
	WikiVerificationUnverified = "unverified"
	WikiVerificationVerified   = "verified"
	WikiVerificationExpiring   = "expiring"
	WikiVerificationExpired    = "expired"
)

// WikiVerification is who checked a page and found it right, and until when
type WikiVerification struct {
	// Status is unverified, verified, expiring when it ends within WikiVerifySoonDays, or expired
	Status string `json:"status"`
	// VerifiedByID and VerifiedByName are empty when no one is, or the account is gone
	VerifiedByID   string `json:"verifiedById"`
	VerifiedByName string `json:"verifiedByName"`
	// VerifiedAt is when, empty when unverified
	VerifiedAt string `json:"verifiedAt"`
	// VerifiedUntil is the last day it stands, empty for one that doesn't end
	VerifiedUntil string `json:"verifiedUntil"`
}

// WikiVerifySettings are the settings of a wiki that decide how its verifications work
type WikiVerifySettings struct {
	// ClearChars is how many characters of a verified page may be changed, since the version verified, before it is no
	// longer verified. Nil leaves a page verified whatever is done to it.
	ClearChars *int `json:"clearChars"`
	// RequiresApproval has a page count as verified only while its sign off is approved
	RequiresApproval bool `json:"requiresApproval"`
}

// Normalize checks the settings
func (s *WikiVerifySettings) Normalize() error {
	if s.ClearChars != nil && (*s.ClearChars < 0 || *s.ClearChars > WikiVerifyMaxClearChars) {
		return ErrWikiVerifyInvalid
	}

	return nil
}

// The kinds of page a stale content report can be limited to
const (
	WikiVerifyReportUnverified = "unverified"
	WikiVerifyReportExpired    = "expired"
	WikiVerifyReportExpiring   = "expiring"
)

// WikiVerifyReportRow is a page that is unverified, expired or soon to expire
type WikiVerifyReportRow struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Icon  string `json:"icon"`
	// OwnerName is empty when the page's owner has no account
	OwnerName string `json:"ownerName"`
	// Status is unverified, expiring or expired
	Status         string `json:"status"`
	VerifiedUntil  string `json:"verifiedUntil"`
	VerifiedByName string `json:"verifiedByName"`
	// AgeDays is how long it is since the page was verified, or when never, since it was last changed
	AgeDays int      `json:"ageDays"`
	Labels  []string `json:"labels"`
}
