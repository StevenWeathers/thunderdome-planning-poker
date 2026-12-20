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

// SupportTicketMessageMaxLength is the most characters a reply on a support ticket can have
const SupportTicketMessageMaxLength = 2500

// ErrSupportTicketNoSubmitter is returned when replying to a ticket that nobody can read the reply on
var ErrSupportTicketNoSubmitter = errors.New("SUPPORT_TICKET_SUBMITTER_DELETED")

// SupportTicketMessage is a reply on a support ticket, as shown to its submitter
type SupportTicketMessage struct {
	ID        string    `json:"id"`
	FromAdmin bool      `json:"fromAdmin"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}

// AdminSupportTicketMessage is a reply on a support ticket, with who wrote it, which only admins see
type AdminSupportTicketMessage struct {
	SupportTicketMessage
	UserID     *string `json:"userId"`
	AuthorName string  `json:"authorName"`
}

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
	// AwaitingReply is whether an open ticket is waiting on an admin's reply
	AwaitingReply bool `json:"awaitingReply"`
	// Messages are the replies, oldest first, only included when getting one ticket
	Messages []*AdminSupportTicketMessage `json:"messages,omitempty"`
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
	// Messages are the replies, oldest first, only included when getting one ticket
	Messages []*SupportTicketMessage `json:"messages,omitempty"`
}
