package admin

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetSupportTicketByID retrieves a support ticket by its ID
func (d *Service) GetSupportTicketByID(ctx context.Context, ticketID string) (*thunderdome.SupportTicket, error) {
	ticket := &thunderdome.SupportTicket{}
	query := `SELECT id, user_id, full_name, email, inquiry, assigned_to, notes, resolved_at, resolved_by, created_at, updated_at,
		resolved_at IS NULL AND NOT COALESCE((SELECT m.from_admin FROM thunderdome.support_ticket_message m
		WHERE m.ticket_id = support_ticket.id ORDER BY m.created_at DESC, m.id DESC LIMIT 1), FALSE),
		(SELECT m.body FROM thunderdome.support_ticket_message m WHERE m.id = support_ticket.resolution_message_id)
		FROM thunderdome.support_ticket WHERE id = $1`
	err := d.DB.QueryRowContext(ctx, query, ticketID).Scan(
		&ticket.ID,
		&ticket.UserID,
		&ticket.FullName,
		&ticket.Email,
		&ticket.Inquiry,
		&ticket.AssignedTo,
		&ticket.Notes,
		&ticket.ResolvedAt,
		&ticket.ResolvedBy,
		&ticket.CreatedAt,
		&ticket.UpdatedAt,
		&ticket.AwaitingReply,
		&ticket.Resolution,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get support ticket by id error: %w", err)
	}
	ticket.Messages, err = d.listSupportTicketMessages(ctx, ticket.ID)
	if err != nil {
		return nil, err
	}

	return ticket, nil
}

func (d *Service) listSupportTicketMessages(
	ctx context.Context, ticketID string,
) ([]*thunderdome.AdminSupportTicketMessage, error) {
	messages := make([]*thunderdome.AdminSupportTicketMessage, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT m.id, m.from_admin, m.body, m.created_at, m.is_resolution, m.user_id, COALESCE(u.name, '')
		FROM thunderdome.support_ticket_message m
		LEFT JOIN thunderdome.users u ON u.id = m.user_id
		WHERE m.ticket_id = $1 ORDER BY m.created_at, m.id`,
		ticketID,
	)
	if err != nil {
		return nil, fmt.Errorf("list support ticket messages error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		m := &thunderdome.AdminSupportTicketMessage{}
		if err := rows.Scan(&m.ID, &m.FromAdmin, &m.Body, &m.CreatedAt, &m.IsResolution, &m.UserID, &m.AuthorName); err != nil {
			return nil, fmt.Errorf("scan support ticket message error: %w", err)
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list support ticket messages error: %w", err)
	}

	return messages, nil
}

// ReplyToSupportTicket adds an admin's reply to a ticket, leaving whether it is resolved as it is
func (d *Service) ReplyToSupportTicket(
	ctx context.Context, ticketID string, adminID string, body string,
) (*thunderdome.AdminSupportTicketMessage, error) {
	m := &thunderdome.AdminSupportTicketMessage{
		SupportTicketMessage: thunderdome.SupportTicketMessage{FromAdmin: true, Body: body},
		UserID:               &adminID,
	}
	err := d.DB.QueryRowContext(ctx,
		`WITH t AS (
			UPDATE thunderdome.support_ticket SET updated_at = NOW()
			WHERE id = $1 AND user_id IS NOT NULL RETURNING id
		), m AS (
			INSERT INTO thunderdome.support_ticket_message (ticket_id, user_id, from_admin, body)
			SELECT t.id, $2, TRUE, $3 FROM t
			RETURNING id, created_at
		)
		SELECT m.id, m.created_at, COALESCE((SELECT name FROM thunderdome.users WHERE id = $2), '') FROM m`,
		ticketID, adminID, body,
	).Scan(&m.ID, &m.CreatedAt, &m.AuthorName)
	if errors.Is(err, sql.ErrNoRows) {
		var exists bool
		if err := d.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.support_ticket WHERE id = $1)`, ticketID,
		).Scan(&exists); err != nil {
			return nil, fmt.Errorf("reply to support ticket error: %w", err)
		}
		if exists {
			return nil, thunderdome.ErrSupportTicketNoSubmitter
		}

		return nil, thunderdome.ErrSupportTicketNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("reply to support ticket error: %w", err)
	}

	return m, nil
}

// UpdateSupportTicket updates an existing support ticket. One that is already resolved and stays so keeps when it
// was resolved and by whom. A Resolution is given to the submitter by ResolvedBy, or replaces the current one, which
// is left as it is without one. Reopening the ticket keeps it in the thread only.
// It reports whether there is news for the submitter: the ticket was resolved, or first given its resolution.
func (d *Service) UpdateSupportTicket(ctx context.Context, ticket *thunderdome.SupportTicket) (bool, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("update support ticket error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var wasResolved bool
	err = tx.QueryRowContext(ctx,
		`SELECT resolved_at IS NOT NULL FROM thunderdome.support_ticket WHERE id = $1 FOR UPDATE`, ticket.ID,
	).Scan(&wasResolved)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("update support ticket error: %w", err)
	}
	news := ticket.ResolvedAt != nil && !wasResolved

	var resolutionID *string
	err = tx.QueryRowContext(ctx,
		`UPDATE thunderdome.support_ticket SET full_name = $1, email = $2, inquiry = $3, assigned_to = $4, notes = $5,
		resolved_at = CASE WHEN $6::timestamptz IS NULL THEN NULL ELSE COALESCE(resolved_at, $6) END,
		resolved_by = CASE WHEN $6::timestamptz IS NULL THEN NULL WHEN resolved_at IS NULL THEN $7::uuid ELSE resolved_by END,
		resolution_message_id = CASE WHEN $6::timestamptz IS NULL THEN NULL ELSE resolution_message_id END,
		updated_at = NOW() WHERE id = $8 RETURNING resolution_message_id`,
		ticket.FullName,
		ticket.Email,
		ticket.Inquiry,
		ticket.AssignedTo,
		ticket.Notes,
		ticket.ResolvedAt,
		ticket.ResolvedBy,
		ticket.ID,
	).Scan(&resolutionID)
	if err != nil {
		return false, fmt.Errorf("update support ticket error: %w", err)
	}

	// checked after the update, which keeps a reply from arriving until this is saved
	if ticket.ResolvedAt != nil && ticket.SeenAt != nil {
		var repliedSince bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.support_ticket_message
			WHERE ticket_id = $1 AND NOT from_admin AND created_at > $2)`, ticket.ID, ticket.SeenAt,
		).Scan(&repliedSince); err != nil {
			return false, fmt.Errorf("update support ticket error: %w", err)
		}
		if repliedSince {
			return false, thunderdome.ErrSupportTicketChanged
		}
	}

	if ticket.ResolvedAt != nil && ticket.Resolution != nil && *ticket.Resolution != "" {
		if resolutionID != nil {
			_, err = tx.ExecContext(ctx,
				`UPDATE thunderdome.support_ticket_message SET body = $2 WHERE id = $1`,
				resolutionID, *ticket.Resolution)
		} else {
			news = true
			_, err = tx.ExecContext(ctx,
				`WITH m AS (
					INSERT INTO thunderdome.support_ticket_message (ticket_id, user_id, from_admin, body, is_resolution)
					VALUES ($1, $2, TRUE, $3, TRUE) RETURNING id
				)
				UPDATE thunderdome.support_ticket SET resolution_message_id = m.id FROM m WHERE support_ticket.id = $1`,
				ticket.ID, ticket.ResolvedBy, *ticket.Resolution)
		}
		if err != nil {
			return false, fmt.Errorf("update support ticket resolution error: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("update support ticket error: %w", err)
	}

	return news, nil
}

// DeleteSupportTicket deletes a support ticket by its ID
func (d *Service) DeleteSupportTicket(ctx context.Context, ticketID string) error {
	query := `DELETE FROM thunderdome.support_ticket WHERE id = $1`
	_, err := d.DB.ExecContext(ctx, query, ticketID)
	if err != nil {
		return fmt.Errorf("delete support ticket error: %w", err)
	}
	return nil
}

// ListSupportTickets returns a list of support tickets with pagination
func (d *Service) ListSupportTickets(ctx context.Context, limit, offset int) ([]*thunderdome.SupportTicket, int, error) {
	tickets := make([]*thunderdome.SupportTicket, 0)
	count := 0
	countQuery := `SELECT COUNT(*) FROM thunderdome.support_ticket`
	err := d.DB.QueryRowContext(ctx, countQuery).Scan(&count)
	if err != nil {
		return nil, 0, fmt.Errorf("list support tickets count error: %w", err)
	}

	query := `SELECT id, user_id, full_name, email, inquiry, assigned_to, notes, resolved_at, resolved_by, created_at, updated_at,
		resolved_at IS NULL AND NOT COALESCE((SELECT m.from_admin FROM thunderdome.support_ticket_message m
		WHERE m.ticket_id = support_ticket.id ORDER BY m.created_at DESC, m.id DESC LIMIT 1), FALSE),
		(SELECT m.body FROM thunderdome.support_ticket_message m WHERE m.id = support_ticket.resolution_message_id)
		FROM thunderdome.support_ticket ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := d.DB.QueryContext(ctx, query, limit, offset)
	if err != nil {
		if err == sql.ErrNoRows {
			return tickets, count, nil
		}
		return nil, 0, fmt.Errorf("list support tickets error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		ticket := &thunderdome.SupportTicket{}
		err := rows.Scan(
			&ticket.ID,
			&ticket.UserID,
			&ticket.FullName,
			&ticket.Email,
			&ticket.Inquiry,
			&ticket.AssignedTo,
			&ticket.Notes,
			&ticket.ResolvedAt,
			&ticket.ResolvedBy,
			&ticket.CreatedAt,
			&ticket.UpdatedAt,
			&ticket.AwaitingReply,
			&ticket.Resolution,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("list support tickets scan error: %w", err)
		}
		tickets = append(tickets, ticket)
	}
	return tickets, count, nil
}
