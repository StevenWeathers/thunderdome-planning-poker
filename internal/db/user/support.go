package user

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (d *Service) CreateSupportTicket(ctx context.Context, userId, fullName, email, inquiry string) (thunderdome.SupportTicket, error) {
	// make sure user isn't already at the open ticket limit
	var existingCount int
	err := d.DB.QueryRowContext(ctx, `
		SELECT COUNT(id) FROM thunderdome.support_ticket
		WHERE user_id = $1 AND resolved_at IS NULL
	`, userId).Scan(&existingCount)
	if err != nil {
		return thunderdome.SupportTicket{}, err
	}

	if existingCount >= thunderdome.SupportTicketOpenLimit {
		return thunderdome.SupportTicket{}, thunderdome.ErrSupportTicketLimit
	}

	// Create the support ticket
	ticket := thunderdome.SupportTicket{
		UserID:   &userId,
		FullName: fullName,
		Email:    email,
		Inquiry:  inquiry,
	}
	err = d.DB.QueryRowContext(ctx, `
	INSERT INTO thunderdome.support_ticket (user_id, full_name, email, inquiry)
	 VALUES ($1, $2, $3, $4)
	 RETURNING id, created_at, updated_at
	`, userId, fullName, email, inquiry).Scan(&ticket.ID, &ticket.CreatedAt, &ticket.UpdatedAt)
	if err != nil {
		return thunderdome.SupportTicket{}, err
	}

	return thunderdome.SupportTicket{
		ID:       ticket.ID,
		UserID:   ticket.UserID,
		FullName: fullName,
		Email:    email,
		Inquiry:  inquiry,
	}, nil
}
