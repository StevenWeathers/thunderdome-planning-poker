package thunderdome

import (
	"errors"
	"time"
)

// SupportTicketOpenLimit is the most unresolved support tickets a user can have at once.
// The UI's message about it states the number.
const SupportTicketOpenLimit = 3

// ErrSupportTicketLimit is returned when a user already has as many open support tickets as allowed
var ErrSupportTicketLimit = errors.New("EXCEEDED_PENDING_TICKET_LIMIT")

// SupportTicket represents a support ticket in the system
type SupportTicket struct {
	ID         string     `json:"id"`
	UserID     *string    `json:"userId"`
	FullName   string     `json:"fullName"`
	Email      string     `json:"email"`
	Inquiry    string     `json:"inquiry"`
	AssignedTo *string    `json:"assignedTo"`
	Notes      *string    `json:"notes"`
	ResolvedAt *time.Time `json:"resolvedAt"`
	ResolvedBy *string    `json:"resolvedBy"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

// ErrSupportTicketNotFound is returned when the user has no such support ticket
var ErrSupportTicketNotFound = errors.New("SUPPORT_TICKET_NOT_FOUND")

// UserSupportTicket is a support ticket as shown to its submitter, without what only admins may see
type UserSupportTicket struct {
	ID         string     `json:"id"`
	Inquiry    string     `json:"inquiry"`
	ResolvedAt *time.Time `json:"resolvedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}
