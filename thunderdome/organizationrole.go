package thunderdome

import (
	"errors"
	"time"
)

const (
	// OrganizationRoleNameMaxLength is the longest role name
	OrganizationRoleNameMaxLength = 128
	// OrganizationRoleGroupMaxLength is the longest name of a group of roles
	OrganizationRoleGroupMaxLength = 64
	// OrganizationRoleMaxPerOrganization is the most roles an organization has
	OrganizationRoleMaxPerOrganization = 200
)

// What a role is in the organization's structure
const (
	// OrganizationRoleKindReporting forms the organization tree
	OrganizationRoleKindReporting = "reporting"
	// OrganizationRoleKindSupport is a relationship outside the tree, such as a mentor
	OrganizationRoleKindSupport = "support"
)

// Whose released reviews someone holding a role may see
const (
	OrganizationRoleReviewAccessNone   = "none"
	OrganizationRoleReviewAccessDirect = "direct"
	OrganizationRoleReviewAccessAll    = "all"
)

var (
	ErrDuplicateOrganizationRole  = errors.New("DUPLICATE_ORGANIZATION_ROLE")
	ErrOrganizationRoleNotFound   = errors.New("ORGANIZATION_ROLE_NOT_FOUND")
	ErrOrganizationRoleInvalid    = errors.New("ORGANIZATION_ROLE_INVALID")
	ErrOrganizationRoleLimit      = errors.New("ORGANIZATION_ROLE_LIMIT")
	ErrOrganizationMemberNotFound = errors.New("ORGANIZATION_MEMBER_NOT_FOUND")
)

// OrganizationRole is a position an organization describes its members with, unrelated to their access control role
type OrganizationRole struct {
	ID                 string    `json:"id"`
	OrganizationID     string    `json:"organizationId"`
	Name               string    `json:"name"`
	Group              string    `json:"group"`
	Kind               string    `json:"kind"`
	Position           int       `json:"position"`
	CanRequestFeedback bool      `json:"canRequestFeedback"`
	CanWriteReviews    bool      `json:"canWriteReviews"`
	ReviewAccess       string    `json:"reviewAccess"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
	// MemberCount is how many members hold the role, filled in when roles are listed
	MemberCount int `json:"memberCount"`
}

// OrganizationUserRole is a role held by a member of an organization
type OrganizationUserRole struct {
	UserID    string `json:"userId"`
	RoleID    string `json:"roleId"`
	Name      string `json:"name"`
	IsPrimary bool   `json:"isPrimary"`
}

// Validate checks the kind and review access, a support role never reaches everyone below
func (r *OrganizationRole) Validate() error {
	switch r.Kind {
	case OrganizationRoleKindReporting, OrganizationRoleKindSupport:
	default:
		return ErrOrganizationRoleInvalid
	}
	switch r.ReviewAccess {
	case OrganizationRoleReviewAccessNone, OrganizationRoleReviewAccessDirect:
	case OrganizationRoleReviewAccessAll:
		if r.Kind == OrganizationRoleKindSupport {
			return ErrOrganizationRoleInvalid
		}
	default:
		return ErrOrganizationRoleInvalid
	}

	return nil
}
