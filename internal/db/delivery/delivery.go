// Package delivery provides the data service for the queued email, webhook deliveries and integration jobs that have
// not been sent
package delivery

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"slices"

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
	// EmailTypesOff are the types of queued email of the features that are turned off, which aren't listed
	EmailTypesOff []string
}

// queue is how one queue is read and changed
type queue struct {
	// unsent selects what has not been sent nor discarded, with whether the sender would still send it were it not to
	// have failed. Its arguments are args.
	unsent string
	args   []any
	// failed is the condition on unsent for what the sender gave up on
	failed string
	// retry and discard change the one with the ID $1
	retry   string
	discard string
	// running reports whether the one with the ID $1 is being sent and so was left as it is, empty where that can't be
	// told
	running string
}

// emailFailed is the failed condition of the queues of email, $1 being the maximum attempts
const emailFailed = `attempts >= $1`

// noDetails are the columns that only webhook deliveries and integration jobs have
const noDetails = `'' AS owner, '' AS owner_type, '' AS provider, 0 AS status, '' AS reason, '' AS state,
	NULL::timestamptz AS next_attempt, '' AS url`

// inFlight is how long after a webhook delivery is taken its try may still be under way, a batch of them taking a
// little over a minute at most
const inFlight = `INTERVAL '2 minutes'`

func (s *Service) queue(name string) (queue, error) {
	switch name {
	case thunderdome.DeliveryQueueInvite:
		return queue{
			failed: emailFailed,
			// invites accepted, withdrawn or expired have nobody left to send to
			unsent: `SELECT q.invite_id AS id, i.email AS recipient, q.kind AS type, q.attempts,
					q.last_attempt_date AS last_attempt, q.last_error AS error, q.created_date, TRUE AS sendable,
					` + noDetails + `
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
			args:    []any{s.InviteMaxAttempts, s.InviteKinds},
			retry:   `UPDATE thunderdome.invite_send SET attempts = 0 WHERE invite_id = $1 AND sent_date IS NULL`,
			discard: `DELETE FROM thunderdome.invite_send WHERE invite_id = $1 AND sent_date IS NULL`,
		}, nil
	case thunderdome.DeliveryQueueEmail:
		return queue{
			failed: emailFailed,
			args:   []any{thunderdome.EmailRetryMaxAttempts, s.EmailTypesOff},
			// sent ones are dropped, so all that is left waits to be sent
			unsent: `SELECT id, recipient, type, attempts, last_attempt_date AS last_attempt, last_error AS error,
					created_date, TRUE AS sendable,
					` + noDetails + `
				FROM thunderdome.email_retry
				WHERE NOT type = ANY(COALESCE($2::text[], '{}'))`,
			retry:   `UPDATE thunderdome.email_retry SET attempts = 0 WHERE id = $1`,
			discard: `DELETE FROM thunderdome.email_retry WHERE id = $1`,
		}, nil
	case thunderdome.DeliveryQueueNotification:
		return queue{
			failed: emailFailed,
			// the sender lets go of what was read or dismissed, is old news, or has nobody to send to
			unsent: `SELECT n.id, u.email AS recipient, n.type, n.email_attempts AS attempts,
					n.email_last_attempt_date AS last_attempt, n.email_last_error AS error, n.created_date,
					GREATEST(n.created_date, n.email_retry_date) > NOW() - $2::interval AS sendable,
					` + noDetails + `
				FROM thunderdome.notification n
				JOIN thunderdome.users u ON u.id = n.user_id
				WHERE n.email_pending AND n.read_date IS NULL AND n.dismissed_date IS NULL
					AND u.disabled IS NOT TRUE AND COALESCE(u.email, '') <> ''`,
			args: []any{thunderdome.ItemEmailMaxAttempts, notification.ItemEmailMaxAge},
			retry: `UPDATE thunderdome.notification SET email_attempts = 0, email_retry_date = NOW()
				WHERE id = $1 AND email_pending`,
			discard: `UPDATE thunderdome.notification SET email_pending = FALSE WHERE id = $1 AND email_pending`,
		}, nil
	case thunderdome.DeliveryQueueFeedback:
		return queue{
			failed: emailFailed,
			args:   []any{thunderdome.FeedbackEmailMaxAttempts},
			unsent: `SELECT id, email AS recipient, status AS type, attempts, last_attempt_at AS last_attempt,
					COALESCE(last_error, '') AS error, created_at AS created_date, TRUE AS sendable,
					` + noDetails + `
				FROM thunderdome.feedback_notification
				WHERE sent_at IS NULL AND discarded_at IS NULL`,
			retry: `UPDATE thunderdome.feedback_notification SET attempts = 0
				WHERE id = $1 AND sent_at IS NULL AND discarded_at IS NULL`,
			discard: `UPDATE thunderdome.feedback_notification SET discarded_at = NOW()
				WHERE id = $1 AND sent_at IS NULL AND discarded_at IS NULL`,
		}, nil
	case thunderdome.DeliveryQueueWebhook:
		return queue{
			failed: `gave_up`,
			unsent: `SELECT d.id, '' AS recipient, d.event AS type, d.attempts, d.last_attempt_at AS last_attempt,
					d.last_error AS error, d.created_at AS created_date, TRUE AS sendable,
					d.failed_at IS NOT NULL AS gave_up,
					COALESCE(p.name, o.name, od.name, t.name, '') AS owner,
					CASE WHEN w.project_id IS NOT NULL THEN 'project' WHEN w.department_id IS NOT NULL THEN 'department'
						WHEN w.team_id IS NOT NULL THEN 'team' ELSE 'organization' END AS owner_type,
					'' AS provider, d.last_status AS status, '' AS reason,
					CASE WHEN d.failed_at IS NULL AND (NOT w.active OR p.archived_at IS NOT NULL) THEN 'held'
						ELSE '' END AS state,
					CASE WHEN d.failed_at IS NULL THEN d.next_attempt_at END AS next_attempt, w.url
				FROM thunderdome.project_webhook_delivery d
				JOIN thunderdome.project_webhook w ON w.id = d.webhook_id
				LEFT JOIN thunderdome.project p ON p.id = w.project_id
				LEFT JOIN thunderdome.organization o
					ON o.id = COALESCE(w.organization_id, w.people_organization_id)
				LEFT JOIN thunderdome.organization_department od ON od.id = w.department_id
				LEFT JOIN thunderdome.team t ON t.id = w.team_id
				WHERE d.delivered_at IS NULL AND d.discarded_at IS NULL`,
			// a try already under way is given time to end before there is another
			retry: `UPDATE thunderdome.project_webhook_delivery SET attempts = 0, failed_at = NULL,
					next_attempt_at = GREATEST(NOW(), last_attempt_at + ` + inFlight + `)
				WHERE id = $1 AND delivered_at IS NULL AND discarded_at IS NULL`,
			discard: `UPDATE thunderdome.project_webhook_delivery SET discarded_at = NOW(),
					failed_at = COALESCE(failed_at, NOW())
				WHERE id = $1 AND delivered_at IS NULL AND discarded_at IS NULL`,
		}, nil
	case thunderdome.DeliveryQueueIntegration:
		return queue{
			failed: `gave_up`,
			// a story's game can be in several projects, and in none, when the game is named instead
			unsent: `SELECT j.id, '' AS recipient, j.kind AS type, j.attempts,
					CASE WHEN j.attempts > 0 THEN j.updated_at END AS last_attempt, j.detail AS error,
					j.created_at AS created_date, TRUE AS sendable, j.state = 'failed' AS gave_up,
					COALESCE(pr.names, g.name, '') AS owner,
					CASE WHEN pr.names IS NOT NULL THEN 'project' WHEN g.id IS NOT NULL THEN 'game' ELSE '' END
						AS owner_type,
					COALESCE(c.provider, l.provider, '') AS provider, 0 AS status, j.reason,
					CASE WHEN j.state = 'running' AND j.lease_until >= NOW() THEN 'running' ELSE '' END AS state,
					CASE WHEN j.state = 'pending' THEN j.run_after END AS next_attempt,
					COALESCE(c.base_url, l.base_url, '') AS url
				FROM thunderdome.integration_job j
				LEFT JOIN thunderdome.integration_connection c ON c.id = j.connection_id
				LEFT JOIN thunderdome.external_link l ON l.poker_story_id = j.poker_story_id
				LEFT JOIN thunderdome.poker_story ps ON ps.id = j.poker_story_id
				LEFT JOIN thunderdome.poker g ON g.id = ps.poker_id
				LEFT JOIN LATERAL (
					SELECT string_agg(p.name, ', ' ORDER BY p.name) AS names
					FROM thunderdome.project_poker pp
					JOIN thunderdome.project p ON p.id = pp.project_id
					WHERE pp.poker_id = g.id
				) pr ON TRUE
				WHERE j.state IN ('pending', 'running', 'failed')`,
			// a job being run is left alone so that it isn't run twice. The generation is moved on so that a run which
			// outlived its lease doesn't record over what is asked for here.
			retry: `UPDATE thunderdome.integration_job SET state = 'pending', attempts = 0, reason = '', detail = '',
					run_after = NOW(), lease_until = NULL, generation = generation + 1, updated_at = NOW()
				WHERE id = $1 AND (state IN ('pending', 'failed') OR (state = 'running' AND lease_until < NOW()))`,
			discard: `UPDATE thunderdome.integration_job SET state = 'skipped', reason = 'discarded', detail = '',
					lease_until = NULL, generation = generation + 1, updated_at = NOW()
				WHERE id = $1 AND (state IN ('pending', 'failed') OR (state = 'running' AND lease_until < NOW()))`,
			running: `SELECT EXISTS (SELECT 1 FROM thunderdome.integration_job
				WHERE id = $1 AND state = 'running' AND lease_until >= NOW())`,
		}, nil
	}

	return queue{}, thunderdome.ErrDeliveryNotFound
}

// listed selects what has failed and what is pending
func (q queue) listed() string {
	return `SELECT *, ` + q.failed + ` AS failed FROM (` + q.unsent + `) unsent WHERE ` + q.failed + ` OR sendable`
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
			q.args...,
		).Scan(&summary.Pending, &summary.Failed); err != nil {
			return nil, fmt.Errorf("delivery summary %s error: %w", name, err)
		}
		summaries = append(summaries, summary)
	}

	return summaries, nil
}

// DeliveryList gets a page of what is unsent in a queue, the failed first then the newest, and how many there are in all
func (s *Service) DeliveryList(
	ctx context.Context, queueName string, limit int, offset int,
) ([]*thunderdome.DeliveryItem, int, error) {
	q, err := s.queue(queueName)
	if err != nil {
		return nil, 0, err
	}
	args := slices.Clip(q.args)

	var count int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM (`+q.listed()+`) listed`, args...).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("delivery list count error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		fmt.Sprintf(`SELECT id, recipient, type, attempts, failed, last_attempt, error, created_date, owner,
				owner_type, provider, status, reason, state, next_attempt, url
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
			&item.Error, &item.CreatedDate, &item.Owner, &item.OwnerType, &item.Provider, &item.Status, &item.Reason,
			&item.State, &item.NextAttemptDate, &item.URL); err != nil {
			return nil, 0, fmt.Errorf("delivery list scan error: %w", err)
		}
		// only the host of where it is sent is told of
		if u, err := url.Parse(item.URL); err == nil && item.URL != "" {
			item.Recipient = u.Host
		}
		items = append(items, &item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("delivery list rows error: %w", err)
	}

	return items, count, nil
}

// DeliveryRetry starts over the attempts at what is unsent. The senders of email and webhooks wait from the last
// attempt as they would after one, which gives a send already under way time to finish.
func (s *Service) DeliveryRetry(ctx context.Context, queueName string, id string) error {
	q, err := s.queue(queueName)
	if err != nil {
		return err
	}

	return s.change(ctx, "retry", q.retry, q.running, id)
}

// DeliveryDiscard stops trying to send something, keeping the invite, notification or webhook it is about
func (s *Service) DeliveryDiscard(ctx context.Context, queueName string, id string) error {
	q, err := s.queue(queueName)
	if err != nil {
		return err
	}

	return s.change(ctx, "discard", q.discard, q.running, id)
}

func (s *Service) change(ctx context.Context, action string, query string, running string, id string) error {
	result, err := s.DB.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delivery %s query error: %w", action, err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delivery %s rows affected error: %w", action, err)
	}
	if changed > 0 {
		return nil
	}
	if running != "" {
		var is bool
		if err := s.DB.QueryRowContext(ctx, running, id).Scan(&is); err != nil {
			return fmt.Errorf("delivery %s running query error: %w", action, err)
		}
		if is {
			return thunderdome.ErrDeliveryRunning
		}
	}

	return thunderdome.ErrDeliveryNotFound
}
