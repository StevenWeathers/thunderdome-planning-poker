package thunderdome

import (
	"errors"
	"slices"
	"time"
)

// Limits of certifications and training records
const (
	CredentialNameMaxLength          = 128
	CredentialURLMaxLength           = 500
	CredentialMaxSkills              = 20
	CredentialMaxPerMember           = 100
	OrganizationCredentialMaxEntries = 500
)

// CredentialKinds are the kinds of record, training being a course
var CredentialKinds = []string{"certification", "course", "other"}

// Errors of certifications and training records
var (
	ErrCredentialInvalid               = errors.New("CREDENTIAL_INVALID")
	ErrCredentialNotFound              = errors.New("CREDENTIAL_NOT_FOUND")
	ErrCredentialLimit                 = errors.New("CREDENTIAL_LIMIT")
	ErrDuplicateOrganizationCredential = errors.New("DUPLICATE_ORGANIZATION_CREDENTIAL")
)

// OrganizationCredential is a certification the organization knows
type OrganizationCredential struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Issuer string `json:"issuer"`
}

// OrganizationCredentialList is the known list as one person sees it
type OrganizationCredentialList struct {
	Credentials []*OrganizationCredential `json:"credentials"`
	IsAdmin     bool                      `json:"isAdmin"`
}

// CredentialSkill is a catalog skill a record relates to
type CredentialSkill struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// MemberCredential is a certification or training record on a member's profile
type MemberCredential struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Issuer string `json:"issuer"`
	// EarnedDate and ExpiryDate are YYYY-MM-DD, empty when not recorded
	EarnedDate       string            `json:"earnedDate"`
	ExpiryDate       string            `json:"expiryDate"`
	CredentialNumber string            `json:"credentialNumber"`
	URL              string            `json:"url"`
	Skills           []CredentialSkill `json:"skills"`
	Expired          bool              `json:"expired"`
	VerifiedAt       *time.Time        `json:"verifiedAt"`
	AddedByAdmin     bool              `json:"addedByAdmin"`
	// AdminVisible is whether admins see it even while the member hides the section
	AdminVisible bool `json:"adminVisible"`
}

// MemberCredentialInput is what is written on a record
type MemberCredentialInput struct {
	Kind             string   `json:"kind"`
	Name             string   `json:"name"`
	Issuer           string   `json:"issuer"`
	EarnedDate       string   `json:"earnedDate"`
	ExpiryDate       string   `json:"expiryDate"`
	CredentialNumber string   `json:"credentialNumber"`
	URL              string   `json:"url"`
	SkillIDs         []string `json:"skillIds"`
}

// IsCredentialKind is whether kind is one of CredentialKinds
func IsCredentialKind(kind string) bool {
	return slices.Contains(CredentialKinds, kind)
}
