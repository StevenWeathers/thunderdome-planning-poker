package thunderdome

import (
	"errors"
	"time"
)

// Limits of SCIM provisioning
const (
	// SCIMHoldMinimum and SCIMHoldPercent hold the disabling and removing of members for an admin's approval: once it
	// would reach both, in SCIMHoldWindow, at least SCIMHoldMinimum members and more than SCIMHoldPercent of them
	SCIMHoldMinimum = 5
	SCIMHoldPercent = 10
	SCIMHoldWindow  = 24 * time.Hour
	// SCIMDeleteGrace is how long a member the provider deleted stays, disabled, before being removed
	SCIMDeleteGrace = 30 * 24 * time.Hour
	// SCIMTokenPrefix marks the bearer token of an organization's identity provider
	SCIMTokenPrefix = "tdscim_"
	// SCIMMaxPageSize is the most users one list returns
	SCIMMaxPageSize = 200
)

// SCIM audit events
const (
	SCIMEventTokenCreated    = "token_created"
	SCIMEventTokenRotated    = "token_rotated"
	SCIMEventTurnedOff       = "turned_off"
	SCIMEventRoleSet         = "reporting_role_set"
	SCIMEventApplied         = "applied"
	SCIMEventApproved        = "approved"
	SCIMEventUserCreated     = "user_created"
	SCIMEventUserAdded       = "user_added"
	SCIMEventUserLinked      = "user_linked"
	SCIMEventUserInvited     = "user_invited"
	SCIMEventInviteRevoked   = "invite_revoked"
	SCIMEventUserDisabled    = "user_disabled"
	SCIMEventUserEnabled     = "user_enabled"
	SCIMEventDeleteScheduled = "delete_scheduled"
	SCIMEventUserRemoved     = "user_removed"
	SCIMEventHeld            = "held"
	SCIMEventTitle           = "title_set"
	SCIMEventDepartment      = "department_set"
	SCIMEventManager         = "manager_set"
	SCIMEventIssue           = "issue"
)

var (
	ErrSCIMUserNotFound   = errors.New("SCIM_USER_NOT_FOUND")
	ErrSCIMUserExists     = errors.New("SCIM_USER_EXISTS")
	ErrSCIMRequiresSSO    = errors.New("SCIM_REQUIRES_SSO_AND_DOMAIN")
	ErrSCIMNotOn          = errors.New("SCIM_NOT_ON")
	ErrSCIMAlreadyApplied = errors.New("SCIM_ALREADY_APPLIED")
	ErrSCIMRoleInvalid    = errors.New("SCIM_REPORTING_ROLE_INVALID")
	// ErrSCIMManagedField refuses a change to what the organization's identity provider keeps
	ErrSCIMManagedField = errors.New("SCIM_MANAGED_FIELD")
)

// OrgSCIMConfig is an organization's SCIM provisioning. Its token is only kept as a hash.
type OrgSCIMConfig struct {
	OrganizationID string     `json:"organizationId"`
	TokenCreated   time.Time  `json:"tokenCreatedDate"`
	LastUsed       *time.Time `json:"lastUsedDate"`
	// Applied is when an admin approved the first sync, until then changes are only previewed
	Applied *time.Time `json:"appliedDate"`
	// ReportingRoleID is the role given to a manager who holds no reporting role, empty when none is picked
	ReportingRoleID string `json:"reportingRoleId"`
} //	@name	thunderdome.OrgSCIMConfig

// OrgSCIMUser is a user as the identity provider describes it, and what was done with that
type OrgSCIMUser struct {
	ID             string
	OrganizationID string

	UserName    string
	ExternalID  string
	Email       string
	DisplayName string
	GivenName   string
	FamilyName  string
	Title       string
	Department  string
	// ManagerID is the ID of the manager's SCIM user
	ManagerID string
	Active    bool
	Created   time.Time
	Updated   time.Time

	// UserID is the account it was matched to, empty until then
	UserID string
	// CreatedUserID is the account made for it
	CreatedUserID string
	Invited       *time.Time
	// InvitedEmail is the address the invitation went to
	InvitedEmail string
	// Disabled is whether SCIM disabled the member, which is all it may enable again
	Disabled bool
	// Deprovisioned is when SCIM last disabled or removed the member without an admin's approval
	Deprovisioned *time.Time
	// Held waits for an admin to approve disabling or removing the member
	Held               bool
	Deleted            *time.Time
	RemoveAfter        *time.Time
	Removed            *time.Time
	SyncedDepartmentID string
	// Issue is why the last change couldn't be made
	Issue string
}

// SCIMSyncedFields are the fields of a member that the identity provider keeps, and so are read only
type SCIMSyncedFields struct {
	UserID string `json:"userId"`
	// Title is the title the provider keeps, empty when none
	Title string `json:"title"`
	// DepartmentID is the department the provider keeps the member in, empty when none
	DepartmentID string `json:"departmentId"`
	// LeadID is the primary lead the provider keeps, empty when none
	LeadID string `json:"leadId"`
} //	@name	thunderdome.SCIMSyncedFields

// OrgSCIMAuditEvent is one entry of an organization's SCIM audit log
type OrgSCIMAuditEvent struct {
	ID      string    `json:"id"`
	Actor   string    `json:"actor"`
	Event   string    `json:"event"`
	UserID  string    `json:"userId"`
	Email   string    `json:"email"`
	Detail  string    `json:"detail"`
	Created time.Time `json:"createdDate"`
} //	@name	thunderdome.OrgSCIMAuditEvent

// What an admin asked for that no longer holds
var (
	ErrSCIMPreviewChanged = errors.New("SCIM_PREVIEW_CHANGED")
	ErrSCIMNotApplied     = errors.New("SCIM_NOT_APPLIED")
)

// The longest values kept of what an identity provider sends
const (
	SCIMMaxAttribute = 320
	SCIMMaxTitle     = 128
	SCIMMaxName      = 64
)

// What an identity provider sends that can't be used
var (
	ErrSCIMInvalidValue  = errors.New("SCIM_INVALID_VALUE")
	ErrSCIMInvalidFilter = errors.New("SCIM_INVALID_FILTER")
)
