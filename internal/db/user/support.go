package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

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

// ListUserSupportTickets returns the user's own support tickets, newest first, and how many they have
func (d *Service) ListUserSupportTickets(
	ctx context.Context, userID string, limit, offset int,
) ([]*thunderdome.UserSupportTicket, int, error) {
	tickets := make([]*thunderdome.UserSupportTicket, 0)
	count := 0
	if err := d.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.support_ticket WHERE user_id = $1`, userID,
	).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count user support tickets error: %w", err)
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT id, inquiry, resolved_at, created_at, updated_at FROM thunderdome.support_ticket
		WHERE user_id = $1 ORDER BY created_at DESC, id LIMIT $2 OFFSET $3`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list user support tickets error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		t := &thunderdome.UserSupportTicket{}
		if err := rows.Scan(&t.ID, &t.Inquiry, &t.ResolvedAt, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan user support ticket error: %w", err)
		}
		tickets = append(tickets, t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list user support tickets error: %w", err)
	}

	return tickets, count, nil
}

// GetUserSupportTicket returns one of the user's own support tickets
func (d *Service) GetUserSupportTicket(
	ctx context.Context, userID string, ticketID string,
) (*thunderdome.UserSupportTicket, error) {
	t := &thunderdome.UserSupportTicket{}
	err := d.DB.QueryRowContext(ctx,
		`SELECT id, inquiry, resolved_at, created_at, updated_at FROM thunderdome.support_ticket
		WHERE id = $1 AND user_id = $2`,
		ticketID, userID,
	).Scan(&t.ID, &t.Inquiry, &t.ResolvedAt, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSupportTicketNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user support ticket error: %w", err)
	}

	return t, nil
}
