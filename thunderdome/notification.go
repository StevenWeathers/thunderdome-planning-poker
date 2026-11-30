package thunderdome

import (
	"errors"
	"time"
)

// Notification types
const (
	NotificationTypeOrganizationInvite    = "ORGANIZATION_INVITE"
	NotificationTypeDepartmentInvite      = "DEPARTMENT_INVITE"
	NotificationTypeTeamInvite            = "TEAM_INVITE"
	NotificationTypeProjectInvite         = "PROJECT_INVITE"
	NotificationTypeTeamAdded             = "TEAM_ADDED"
	NotificationTypeSupportTicketNew      = "SUPPORT_TICKET_NEW"
	NotificationTypeSupportTicketAssigned = "SUPPORT_TICKET_ASSIGNED"
	NotificationTypeItemAssigned          = "ITEM_ASSIGNED"
	NotificationTypeItemMentioned         = "ITEM_MENTIONED"
	NotificationTypeItemReply             = "ITEM_REPLY"
	NotificationTypeItemComment           = "ITEM_COMMENT"
	NotificationTypeItemStatus            = "ITEM_STATUS"
	NotificationTypeItemArchived          = "ITEM_ARCHIVED"
	NotificationTypeItemRestored          = "ITEM_RESTORED"
)

// ItemNotificationTypes are the notifications about a work item, which their reference ID names
var ItemNotificationTypes = []string{
	NotificationTypeItemAssigned, NotificationTypeItemMentioned, NotificationTypeItemReply,
	NotificationTypeItemComment, NotificationTypeItemStatus, NotificationTypeItemArchived,
	NotificationTypeItemRestored,
}

// NotificationLimit is the most notifications returned to a user, and so the most that can be marked read at once
const NotificationLimit = 100

// ErrInviteNotFound is returned when an invite doesn't exist or has expired
var ErrInviteNotFound = errors.New("INVITE_NOT_FOUND")

// Notification tells a user about something that happened or awaits them
type Notification struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	// ReferenceID identifies what the notification is about, such as the invite or team. Not every type has one.
	ReferenceID *string `json:"referenceId"`
	// Data holds the details to display, which depend on the type
	Data        map[string]string `json:"data"`
	Read        bool              `json:"read"`
	CreatedDate time.Time         `json:"createdDate"`
	ExpireDate  time.Time         `json:"expireDate"`
}

// UserInvite is an invite as shown to the person invited
type UserInvite struct {
	InviteID   string    `json:"inviteId"`
	InviteType string    `json:"inviteType"`
	Name       string    `json:"name"`
	Role       string    `json:"role"`
	ExpireDate time.Time `json:"expireDate"`
}
