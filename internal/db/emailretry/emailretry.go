// Package emailretry provides the data service for the emails queued because sending them failed
package emailretry

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the email retry data service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

// EmailRetryQueue queues an email whose send just failed for reason, to be tried again
func (s *Service) EmailRetryQueue(ctx context.Context, q thunderdome.QueuedEmail, reason string) error {
	data, err := json.Marshal(q.Data)
	if err != nil {
		return fmt.Errorf("email retry queue encode error: %w", err)
	}

	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.email_retry (type, recipient, data, last_error, last_attempt_date)
		VALUES ($1, $2, $3, $4, NOW())`,
		q.Type, q.Recipient, string(data), truncateReason(reason),
	); err != nil {
		return fmt.Errorf("email retry queue query error: %w", err)
	}

	return nil
}

// EmailRetryClaim takes up to limit queued emails that are due a try, waiting retryDelay per try made between them and
// giving up after maxAttempts, counting it as an attempt so that one that crashes the sender can't be tried forever.
// Those of the types in off are left. The ones tried least are taken first, so that a backlog doesn't hold up what has
// just been queued. Instances running together don't take the same ones.
func (s *Service) EmailRetryClaim(
	ctx context.Context, maxAttempts int, retryDelay time.Duration, limit int, off []string,
) ([]thunderdome.QueuedEmail, error) {
	rows, err := s.DB.QueryContext(ctx,
		`UPDATE thunderdome.email_retry SET attempts = attempts + 1, last_attempt_date = NOW()
		WHERE id IN (
			SELECT id FROM thunderdome.email_retry
			WHERE attempts < $1 AND NOT type = ANY(COALESCE($4::text[], '{}'))
				-- one retried by an admin waits as after a first try, as that send may still be under way
				AND (last_attempt_date IS NULL OR last_attempt_date < NOW() - GREATEST(attempts, 1) * $2::interval)
			ORDER BY attempts, created_date LIMIT $3
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, type, recipient, data`,
		maxAttempts, fmt.Sprintf("%d seconds", int(retryDelay.Seconds())), limit, off,
	)
	if err != nil {
		return nil, fmt.Errorf("email retry claim query error: %w", err)
	}
	defer rows.Close()

	claimed := make([]thunderdome.QueuedEmail, 0)
	for rows.Next() {
		var q thunderdome.QueuedEmail
		var data []byte
		if err := rows.Scan(&q.ID, &q.Type, &q.Recipient, &data); err != nil {
			return nil, fmt.Errorf("email retry claim scan error: %w", err)
		}
		if err := json.Unmarshal(data, &q.Data); err != nil {
			return nil, fmt.Errorf("email retry claim decode error: %w", err)
		}
		claimed = append(claimed, q)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("email retry claim rows error: %w", err)
	}

	return claimed, nil
}

// EmailRetrySupersede drops the queued emails about a subscription
func (s *Service) EmailRetrySupersede(ctx context.Context, subscriptionID string) error {
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.email_retry WHERE data->>'subscriptionId' = $1`, subscriptionID,
	); err != nil {
		return fmt.Errorf("email retry supersede query error: %w", err)
	}

	return nil
}

// EmailRetryPurge lets go of the emails kept longer than they may be, as they hold people's addresses
func (s *Service) EmailRetryPurge(ctx context.Context) error {
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.email_retry WHERE created_date < NOW() - $1::interval`,
		fmt.Sprintf("%d seconds", int(thunderdome.EmailRetryKeep.Seconds())),
	); err != nil {
		return fmt.Errorf("email retry purge query error: %w", err)
	}

	return nil
}

// EmailRetryRemove drops a queued email that was sent or is no longer wanted
func (s *Service) EmailRetryRemove(ctx context.Context, id string) error {
	if _, err := s.DB.ExecContext(ctx, `DELETE FROM thunderdome.email_retry WHERE id = $1`, id); err != nil {
		return fmt.Errorf("email retry remove query error: %w", err)
	}

	return nil
}

// EmailRetryFailed keeps why sending a queued email failed, for it to be tried again until it has used its attempts
func (s *Service) EmailRetryFailed(ctx context.Context, id string, reason string) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.email_retry SET last_error = $2 WHERE id = $1`, id, truncateReason(reason),
	); err != nil {
		return fmt.Errorf("email retry failed query error: %w", err)
	}

	return nil
}

// truncateReason cuts why sending failed to what is kept of it, as text the database takes whatever the mail server said
func truncateReason(reason string) string {
	if len(reason) > 500 {
		reason = reason[:500]
	}

	return strings.ReplaceAll(strings.ToValidUTF8(reason, ""), "\x00", "")
}
