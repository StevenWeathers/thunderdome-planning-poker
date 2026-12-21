// Package delivery provides the data service for the queued email that has not been sent
package delivery

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the delivery data service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
	// InviteMaxAttempts and InviteKinds are what the invite sender follows
	InviteMaxAttempts int
	InviteKinds       []string
}

// queue is how one queue of email is read and changed
type queue struct {
	maxAttempts int
	// unsent selects what has not been sent nor discarded, with whether the sender would still send it were it to have
	// attempts left. Its arguments are args, numbered from $2.
	unsent string
	args   []any
	// retry and discard change the one with the ID $1
	retry   string
	discard string
}

func (s *Service) queue(name string) (queue, error) {
	switch name {
	case thunderdome.DeliveryQueueInvite:
		return queue{
			maxAttempts: s.InviteMaxAttempts,
			// invites accepted, withdrawn or expired have nobody left to send to
			unsent: `SELECT q.invite_id AS id, i.email AS recipient, q.kind AS type, q.attempts,
					q.last_attempt_date AS last_attempt, q.last_error AS error, q.created_date, TRUE AS sendable
				FROM thunderdome.invite_send q
				JOIN (
					SELECT 'TEAM' AS kind, invite_id, email, expire_date FROM thunderdome.team_user_invite
					UNION ALL
					SELECT 'ORGANIZATION', invite_id, email, expire_date FROM thunderdome.organization_user_invite
					UNION ALL
					SELECT 'DEPARTMENT', invite_id, email, expire_date FROM thunderdome.department_user_invite
					UNION ALL
					SELECT 'PROJECT', invite_id, email, expire_date FROM thunderdome.project_user_invite
				) i ON i.kind = q.kind AND i.invite_id = q.invite_id AND i.expire_date > NOW()
				WHERE q.sent_date IS NULL AND q.kind = ANY($2::text[])`,
			args:    []any{s.InviteKinds},
			retry:   `UPDATE thunderdome.invite_send SET attempts = 0 WHERE invite_id = $1 AND sent_date IS NULL`,
			discard: `DELETE FROM thunderdome.invite_send WHERE invite_id = $1 AND sent_date IS NULL`,
		}, nil
	case thunderdome.DeliveryQueueNotification:
		return queue{
			maxAttempts: thunderdome.ItemEmailMaxAttempts,
			// the sender lets go of what was read or dismissed, is old news, or has nobody to send to
			unsent: `SELECT n.id, u.email AS recipient, n.type, n.email_attempts AS attempts,
					n.email_last_attempt_date AS last_attempt, n.email_last_error AS error, n.created_date,
					GREATEST(n.created_date, n.email_retry_date) > NOW() - $2::interval AS sendable
				FROM thunderdome.notification n
				JOIN thunderdome.users u ON u.id = n.user_id
				WHERE n.email_pending AND n.read_date IS NULL AND n.dismissed_date IS NULL
					AND u.disabled IS NOT TRUE AND COALESCE(u.email, '') <> ''`,
			args: []any{notification.ItemEmailMaxAge},
			retry: `UPDATE thunderdome.notification SET email_attempts = 0, email_retry_date = NOW()
				WHERE id = $1 AND email_pending`,
			discard: `UPDATE thunderdome.notification SET email_pending = FALSE WHERE id = $1 AND email_pending`,
		}, nil
	case thunderdome.DeliveryQueueFeedback:
		return queue{
			maxAttempts: thunderdome.FeedbackEmailMaxAttempts,
			unsent: `SELECT id, email AS recipient, status AS type, attempts, last_attempt_at AS last_attempt,
					COALESCE(last_error, '') AS error, created_at AS created_date, TRUE AS sendable
				FROM thunderdome.feedback_notification
				WHERE sent_at IS NULL AND discarded_at IS NULL`,
			retry: `UPDATE thunderdome.feedback_notification SET attempts = 0
				WHERE id = $1 AND sent_at IS NULL AND discarded_at IS NULL`,
			discard: `UPDATE thunderdome.feedback_notification SET discarded_at = NOW()
				WHERE id = $1 AND sent_at IS NULL AND discarded_at IS NULL`,
		}, nil
	case thunderdome.DeliveryQueueEmail:
		return queue{
			maxAttempts: thunderdome.EmailRetryMaxAttempts,
			// sent ones are dropped, so all that is left waits to be sent
			unsent: `SELECT id, recipient, type, attempts, last_attempt_date AS last_attempt, last_error AS error,
					created_date, TRUE AS sendable
				FROM thunderdome.email_retry`,
			retry:   `UPDATE thunderdome.email_retry SET attempts = 0 WHERE id = $1`,
			discard: `DELETE FROM thunderdome.email_retry WHERE id = $1`,
		}, nil
	}

	return queue{}, thunderdome.ErrDeliveryNotFound
}

// listed selects what has failed, having used its attempts, and what is pending. $1 is the maximum attempts.
func (q queue) listed() string {
	return `SELECT *, attempts >= $1 AS failed FROM (` + q.unsent + `) unsent WHERE attempts >= $1 OR sendable`
}

// DeliverySummary counts what is pending and failed in each of the queues
func (s *Service) DeliverySummary(ctx context.Context, queues []string) ([]thunderdome.DeliveryQueueSummary, error) {
	summaries := make([]thunderdome.DeliveryQueueSummary, 0, len(queues))
	for _, name := range queues {
		q, err := s.queue(name)
		if err != nil {
			return nil, err
		}

		summary := thunderdome.DeliveryQueueSummary{Queue: name}
		if err := s.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FILTER (WHERE NOT failed), COUNT(*) FILTER (WHERE failed) FROM (`+q.listed()+`) listed`,
			append([]any{q.maxAttempts}, q.args...)...,
		).Scan(&summary.Pending, &summary.Failed); err != nil {
			return nil, fmt.Errorf("delivery summary %s error: %w", name, err)
		}
		summaries = append(summaries, summary)
	}

	return summaries, nil
}

// DeliveryList gets a page of a queue's unsent email, the failed first then the newest, and how many there are in all
func (s *Service) DeliveryList(
	ctx context.Context, queueName string, limit int, offset int,
) ([]*thunderdome.DeliveryItem, int, error) {
	q, err := s.queue(queueName)
	if err != nil {
		return nil, 0, err
	}
	args := append([]any{q.maxAttempts}, q.args...)

	var count int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM (`+q.listed()+`) listed`, args...).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("delivery list count error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		fmt.Sprintf(`SELECT id, recipient, type, attempts, failed, last_attempt, error, created_date
			FROM (%s) listed ORDER BY failed DESC, created_date DESC, id LIMIT $%d OFFSET $%d`,
			q.listed(), len(args)+1, len(args)+2),
		append(args, limit, offset)...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("delivery list query error: %w", err)
	}
	defer rows.Close()

	items := make([]*thunderdome.DeliveryItem, 0)
	for rows.Next() {
		var item thunderdome.DeliveryItem
		if err := rows.Scan(&item.ID, &item.Recipient, &item.Type, &item.Attempts, &item.Failed, &item.LastAttemptDate,
			&item.Error, &item.CreatedDate); err != nil {
			return nil, 0, fmt.Errorf("delivery list scan error: %w", err)
		}
		items = append(items, &item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("delivery list rows error: %w", err)
	}

	return items, count, nil
}

// DeliveryRetry starts over the attempts at an unsent email. The sender waits from the last attempt as it would after
// one, which gives a send already under way time to finish.
func (s *Service) DeliveryRetry(ctx context.Context, queueName string, id string) error {
	q, err := s.queue(queueName)
	if err != nil {
		return err
	}

	return s.change(ctx, "retry", q.retry, id)
}

// DeliveryDiscard stops trying to send an email, keeping the invite or notification it is about
func (s *Service) DeliveryDiscard(ctx context.Context, queueName string, id string) error {
	q, err := s.queue(queueName)
	if err != nil {
		return err
	}

	return s.change(ctx, "discard", q.discard, id)
}

func (s *Service) change(ctx context.Context, action string, query string, id string) error {
	result, err := s.DB.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delivery %s query error: %w", action, err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delivery %s rows affected error: %w", action, err)
	}
	if changed == 0 {
		return thunderdome.ErrDeliveryNotFound
	}

	return nil
}
