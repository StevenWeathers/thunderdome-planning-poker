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
	// ErrOrganizationStructureDisabled is returned while an organization has roles and reporting lines switched off
	ErrOrganizationStructureDisabled = errors.New("ORGANIZATION_STRUCTURE_DISABLED")
	// ErrOrganizationRoleUsedByDepartment is returned when an organization role would take a department role's name
	ErrOrganizationRoleUsedByDepartment = errors.New("ORGANIZATION_ROLE_USED_BY_DEPARTMENT")
	// ErrOrganizationNotInDepartment is returned when a department role would reach someone outside the department
	ErrOrganizationNotInDepartment = errors.New("ORGANIZATION_NOT_IN_DEPARTMENT")
	// ErrOrganizationPrimaryOutsideDepartment is returned when a department would replace a primary lead it didn't set
	ErrOrganizationPrimaryOutsideDepartment = errors.New("ORGANIZATION_PRIMARY_OUTSIDE_DEPARTMENT")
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
	// DepartmentID is set for a role only its department uses
	DepartmentID   string `json:"departmentId"`
	DepartmentName string `json:"departmentName"`
	// KeepReviewSettings leaves what only an organization admin may set: a new role gets none, a changed one keeps its own
	KeepReviewSettings bool `json:"-"`
}

// OrganizationRoleFilter narrows a list of roles to the organization's and those of some departments
type OrganizationRoleFilter struct {
	// DepartmentID keeps only this department's roles besides the organization's
	DepartmentID string
	// UserID keeps only the roles of departments this person is in besides the organization's
	UserID string
}

// OrganizationRoleGain is someone who would get more review access if a department role became an organization one
type OrganizationRoleGain struct {
	UserName       string `json:"userName"`
	DepartmentName string `json:"departmentName"`
	WriteReviews   bool   `json:"writeReviews"`
	ReviewAccess   string `json:"reviewAccess"`
}

// OrganizationRoleMergeResult is what merging department roles into an organization role changes
type OrganizationRoleMergeResult struct {
	Departments []string               `json:"departments"`
	Members     int                    `json:"members"`
	Gains       []OrganizationRoleGain `json:"gains"`
}

// OrganizationUserRole is a role held by a member of an organization
type OrganizationUserRole struct {
	UserID    string `json:"userId"`
	RoleID    string `json:"roleId"`
	Name      string `json:"name"`
	IsPrimary bool   `json:"isPrimary"`
	// DepartmentID is set when the role is a department's own
	DepartmentID string `json:"departmentId"`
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
