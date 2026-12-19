package thunderdome

import (
	"errors"
	"time"
)

// Limits of reporting lines
const (
	// OrganizationReportingMaxBatch is the most members given a lead at once
	OrganizationReportingMaxBatch = 200
	// OrganizationStructureLogMax is the most entries of the change log that are listed
	OrganizationStructureLogMax = 200
)

// What an entry in the change log records
const (
	StructureRoleAdded          = "ROLE_ADDED"
	StructureRoleChanged        = "ROLE_CHANGED"
	StructureRoleRemoved        = "ROLE_REMOVED"
	StructureRolesReordered     = "ROLES_REORDERED"
	StructureMemberRolesChanged = "MEMBER_ROLES_CHANGED"
	StructureMemberDisabled     = "MEMBER_DISABLED"
	StructureMemberEnabled      = "MEMBER_ENABLED"
	StructureLinkAdded          = "LINK_ADDED"
	StructureLinkEnded          = "LINK_ENDED"
	StructureLinkPrimary        = "LINK_PRIMARY"
	StructureHistoryGranted     = "REVIEW_HISTORY_GRANTED"
	StructureHistoryRevoked     = "REVIEW_HISTORY_REVOKED"
	StructureEnabled            = "STRUCTURE_ENABLED"
	StructureDisabled           = "STRUCTURE_DISABLED"
)

var (
	ErrOrganizationReportingSelf = errors.New("ORGANIZATION_REPORTING_SELF")
	// ErrOrganizationReviewHistorySelf is returned when a lead would give themselves the earlier reviews
	ErrOrganizationReviewHistorySelf = errors.New("ORGANIZATION_REVIEW_HISTORY_SELF")
	ErrOrganizationReportingLoop     = errors.New("ORGANIZATION_REPORTING_LOOP")
	ErrOrganizationReportingExists   = errors.New("ORGANIZATION_REPORTING_EXISTS")
	ErrOrganizationReportingNotFound = errors.New("ORGANIZATION_REPORTING_NOT_FOUND")
	ErrOrganizationLeadWithoutRole   = errors.New("ORGANIZATION_LEAD_WITHOUT_ROLE")
	// ErrOrganizationRoleInUse is returned when the kind of a role that links are under would change
	ErrOrganizationRoleInUse = errors.New("ORGANIZATION_ROLE_IN_USE")
)

// OrganizationReportingLink says that a member reports to, or is supported by, a lead under a role the lead holds
type OrganizationReportingLink struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	UserName  string    `json:"userName"`
	LeadID    string    `json:"leadId"`
	LeadName  string    `json:"leadName"`
	RoleID    string    `json:"roleId"`
	RoleName  string    `json:"roleName"`
	RoleKind  string    `json:"roleKind"`
	IsPrimary bool      `json:"isPrimary"`
	StartedAt time.Time `json:"startedAt"`
	// ReviewHistory lets the lead read the reviews of cycles set up before the link
	ReviewHistory bool `json:"reviewHistory"`
	// UserDisabled and LeadDisabled are set while that end is disabled, and the link grants nothing. Only those who
	// manage members are given such links.
	UserDisabled bool `json:"userDisabled"`
	LeadDisabled bool `json:"leadDisabled"`
}

// OrganizationStructureLogEntry is a change to an organization's roles or reporting lines
type OrganizationStructureLogEntry struct {
	ID        string    `json:"id"`
	Action    string    `json:"action"`
	ActorName string    `json:"actorName"`
	UserName  string    `json:"userName"`
	LeadName  string    `json:"leadName"`
	RoleName  string    `json:"roleName"`
	CreatedAt time.Time `json:"createdAt"`
}
