package workitem

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// webhookFailureLimit is how long an endpoint can fail without a delivery getting through before it is turned off
const webhookFailureLimit = 3 * 24 * time.Hour

const webhookColumns = `w.id, w.project_id, w.url, array_to_json(w.events), w.active, w.disabled_reason, w.failing_since,
	w.created_at, w.updated_at`

func scanWebhook(row interface{ Scan(dest ...any) error }) (*thunderdome.ProjectWebhook, error) {
	w := &thunderdome.ProjectWebhook{}
	var failing sql.NullTime
	var events string
	if err := row.Scan(&w.ID, &w.ProjectID, &w.URL, &events, &w.Active, &w.DisabledReason, &failing,
		&w.CreatedAt, &w.UpdatedAt); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(events), &w.Events); err != nil {
		return nil, fmt.Errorf("decode webhook events error: %w", err)
	}
	if failing.Valid {
		w.FailingSince = &failing.Time
	}

	return w, nil
}

func newWebhookSecret() (string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate webhook secret error: %w", err)
	}

	return "whsec_" + hex.EncodeToString(raw), nil
}

// ListProjectWebhooks gets the outbound webhooks of a project, oldest first
func (s *Service) ListProjectWebhooks(ctx context.Context, projectID string) ([]*thunderdome.ProjectWebhook, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+webhookColumns+` FROM thunderdome.project_webhook w WHERE w.project_id = $1
		ORDER BY w.created_at, w.id`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list project webhooks error: %w", err)
	}
	defer rows.Close()

	webhooks := make([]*thunderdome.ProjectWebhook, 0)
	for rows.Next() {
		w, err := scanWebhook(rows)
		if err != nil {
			return nil, fmt.Errorf("scan project webhook error: %w", err)
		}
		webhooks = append(webhooks, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list project webhooks error: %w", err)
	}

	return webhooks, nil
}

// CreateProjectWebhook adds an outbound webhook to a project. Its secret is returned here and can't be read again.
func (s *Service) CreateProjectWebhook(ctx context.Context, projectID string, userID string, url string,
	events []string,
) (*thunderdome.ProjectWebhook, error) {
	events, ok := thunderdome.NormalizeWebhookEvents(events)
	if !ok || !thunderdome.ValidWebhookURL(url) {
		return nil, thunderdome.ErrWebhookInvalid
	}
	secret, err := newWebhookSecret()
	if err != nil {
		return nil, err
	}
	sealed, err := integration.SealSecret(thunderdome.ConnectionSecret{Token: secret}, s.AESHashKey)
	if err != nil {
		return nil, fmt.Errorf("seal webhook secret error: %w", err)
	}

	var created *thunderdome.ProjectWebhook
	err = s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.project_webhook WHERE project_id = $1`, projectID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count project webhooks error: %w", err)
		}
		if count >= thunderdome.MaxProjectWebhooks {
			return thunderdome.ErrWebhookLimitReached
		}

		w, err := scanWebhook(tx.QueryRowContext(ctx,
			`WITH w AS (
				INSERT INTO thunderdome.project_webhook (project_id, url, secret, secret_version, events, created_by)
				VALUES ($1, $2, $3, $4, $5::text[], NULLIF($6, '')::uuid)
				RETURNING *
			) SELECT `+webhookColumns+` FROM w`,
			projectID, url, sealed, integration.SecretVersion, events, userID))
		if err != nil {
			return fmt.Errorf("create project webhook error: %w", err)
		}
		created = w

		return nil
	})
	if err != nil {
		return nil, err
	}
	created.Secret = secret

	return created, nil
}

// UpdateProjectWebhook changes where an outbound webhook is sent and what. Turning one on again clears why it was
// turned off.
func (s *Service) UpdateProjectWebhook(ctx context.Context, projectID string, webhookID string, url string,
	events []string, active bool,
) (*thunderdome.ProjectWebhook, error) {
	events, ok := thunderdome.NormalizeWebhookEvents(events)
	if !ok || !thunderdome.ValidWebhookURL(url) {
		return nil, thunderdome.ErrWebhookInvalid
	}

	w, err := scanWebhook(s.DB.QueryRowContext(ctx,
		`WITH w AS (
			UPDATE thunderdome.project_webhook SET url = $3, events = $4::text[], active = $5,
				disabled_reason = CASE WHEN $5 THEN '' ELSE disabled_reason END,
				failing_since = CASE WHEN $5 AND NOT active THEN NULL ELSE failing_since END,
				updated_at = NOW()
			WHERE project_id = $1 AND id = $2
			RETURNING *
		) SELECT `+webhookColumns+` FROM w`,
		projectID, webhookID, url, events, active))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWebhookNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update project webhook error: %w", err)
	}

	return w, nil
}

// DeleteProjectWebhook removes an outbound webhook and what was to be sent to it
func (s *Service) DeleteProjectWebhook(ctx context.Context, projectID string, webhookID string) error {
	res, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.project_webhook WHERE project_id = $1 AND id = $2`, projectID, webhookID)
	if err != nil {
		return fmt.Errorf("delete project webhook error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return thunderdome.ErrWebhookNotFound
	}

	return nil
}

// RotateProjectWebhookSecret replaces the secret of an outbound webhook, so that the old one stops signing. The new
// secret is returned here and can't be read again.
func (s *Service) RotateProjectWebhookSecret(ctx context.Context, projectID string, webhookID string,
) (*thunderdome.ProjectWebhook, error) {
	secret, err := newWebhookSecret()
	if err != nil {
		return nil, err
	}
	sealed, err := integration.SealSecret(thunderdome.ConnectionSecret{Token: secret}, s.AESHashKey)
	if err != nil {
		return nil, fmt.Errorf("seal webhook secret error: %w", err)
	}

	w, err := scanWebhook(s.DB.QueryRowContext(ctx,
		`WITH w AS (
			UPDATE thunderdome.project_webhook SET secret = $3, secret_version = $4, updated_at = NOW()
			WHERE project_id = $1 AND id = $2
			RETURNING *
		) SELECT `+webhookColumns+` FROM w`,
		projectID, webhookID, sealed, integration.SecretVersion))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWebhookNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("rotate project webhook secret error: %w", err)
	}
	w.Secret = secret

	return w, nil
}

// PingProjectWebhook queues a test event for an outbound webhook, whether it is on or not
func (s *Service) PingProjectWebhook(ctx context.Context, projectID string, webhookID string) error {
	res, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.project_webhook_delivery (webhook_id, event, payload)
		SELECT w.id, $3::text, jsonb_build_object('event', $3::text, 'createdAt', NOW(),
			'project', jsonb_build_object('id', p.id, 'key', p.project_key, 'name', p.name))
		FROM thunderdome.project_webhook w JOIN thunderdome.project p ON p.id = w.project_id
		WHERE w.project_id = $1 AND w.id = $2`,
		projectID, webhookID, thunderdome.WebhookEventPing)
	if err != nil {
		return fmt.Errorf("ping project webhook error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return thunderdome.ErrWebhookNotFound
	}

	return nil
}

// ListWebhookDeliveries gets the deliveries of an outbound webhook, newest first, and how many there are
func (s *Service) ListWebhookDeliveries(ctx context.Context, projectID string, webhookID string, limit int,
	offset int,
) ([]*thunderdome.WebhookDelivery, int, error) {
	var count int
	err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(d.id) FROM thunderdome.project_webhook w
		LEFT JOIN thunderdome.project_webhook_delivery d ON d.webhook_id = w.id
		WHERE w.project_id = $1 AND w.id = $2 GROUP BY w.id`,
		projectID, webhookID).Scan(&count)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, 0, thunderdome.ErrWebhookNotFound
	}
	if err != nil {
		return nil, 0, fmt.Errorf("count webhook deliveries error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, webhook_id, event, attempts, last_status, last_error, delivered_at, failed_at, next_attempt_at,
			created_at
		FROM thunderdome.project_webhook_delivery WHERE webhook_id = $1
		ORDER BY created_at DESC, id LIMIT $2 OFFSET $3`,
		webhookID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list webhook deliveries error: %w", err)
	}
	defer rows.Close()

	deliveries := make([]*thunderdome.WebhookDelivery, 0)
	for rows.Next() {
		d := &thunderdome.WebhookDelivery{}
		var delivered, failed sql.NullTime
		if err := rows.Scan(&d.ID, &d.WebhookID, &d.Event, &d.Attempts, &d.LastStatus, &d.LastError, &delivered,
			&failed, &d.NextAttemptAt, &d.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan webhook delivery error: %w", err)
		}
		if delivered.Valid {
			d.DeliveredAt = &delivered.Time
		}
		if failed.Valid {
			d.FailedAt = &failed.Time
		}
		deliveries = append(deliveries, d)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list webhook deliveries error: %w", err)
	}

	return deliveries, count, nil
}

// RedeliverWebhook queues a delivery again, as a new one so that the first stays as it ended
func (s *Service) RedeliverWebhook(ctx context.Context, projectID string, webhookID string, deliveryID string) error {
	res, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.project_webhook_delivery (webhook_id, event, payload)
		SELECT d.webhook_id, d.event, d.payload FROM thunderdome.project_webhook_delivery d
		JOIN thunderdome.project_webhook w ON w.id = d.webhook_id
		WHERE w.project_id = $1 AND w.id = $2 AND d.id = $3`,
		projectID, webhookID, deliveryID)
	if err != nil {
		return fmt.Errorf("redeliver webhook error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return thunderdome.ErrWebhookDeliveryNotFound
	}

	return nil
}

// WebhookDeliveryClaim takes the deliveries that are due, so that no other sender takes them. Each claimed try is
// counted and pushed back by a longer wait the more were made, which is how it is tried again should the sender stop
// before it ends the try.
func (s *Service) WebhookDeliveryClaim(ctx context.Context, retryDelay time.Duration, limit int,
) ([]thunderdome.QueuedWebhookDelivery, error) {
	subscribed := ""
	if s.SubscriptionsEnabled {
		// an owner without a subscription keeps what was queued, which is dropped when it is old
		subscribed = ` AND EXISTS (
			SELECT 1 FROM thunderdome.subscription sub
			LEFT JOIN thunderdome.project p ON p.id = w2.project_id
			LEFT JOIN thunderdome.team t ON t.id = COALESCE(w2.team_id, p.team_id)
			LEFT JOIN thunderdome.organization_department od
				ON od.id = COALESCE(w2.department_id, p.department_id, t.department_id)
			WHERE sub.active = TRUE AND sub.expires > CURRENT_TIMESTAMP
				AND (sub.team_id = COALESCE(w2.team_id, p.team_id) OR sub.organization_id = COALESCE(
					w2.organization_id, w2.people_organization_id, p.organization_id, t.organization_id,
					od.organization_id)))`
	}

	rows, err := s.DB.QueryContext(ctx,
		`WITH claimed AS (
			UPDATE thunderdome.project_webhook_delivery d SET attempts = d.attempts + 1, last_attempt_at = NOW(),
				next_attempt_at = NOW() + (d.attempts + 1) * (d.attempts + 1) * $1::double precision * INTERVAL '1 second'
			WHERE d.id IN (
				SELECT d2.id FROM thunderdome.project_webhook_delivery d2
				JOIN thunderdome.project_webhook w2 ON w2.id = d2.webhook_id
				WHERE d2.delivered_at IS NULL AND d2.failed_at IS NULL AND d2.next_attempt_at <= NOW() AND w2.active
					-- an archived project's webhooks wait, and go on when it is restored
					AND NOT EXISTS (SELECT 1 FROM thunderdome.project pa
						WHERE pa.id = w2.project_id AND pa.archived_at IS NOT NULL)`+
			subscribed+`
				ORDER BY d2.next_attempt_at LIMIT $2 FOR UPDATE OF d2 SKIP LOCKED)
			RETURNING d.id, d.webhook_id, d.event, d.payload, d.attempts
		)
		SELECT c.id, c.webhook_id, w.url, w.secret, w.secret_version, c.event, c.payload, c.attempts
		FROM claimed c JOIN thunderdome.project_webhook w ON w.id = c.webhook_id ORDER BY c.id`,
		retryDelay.Seconds(), limit)
	if err != nil {
		return nil, fmt.Errorf("claim webhook deliveries error: %w", err)
	}
	defer rows.Close()

	queued := make([]thunderdome.QueuedWebhookDelivery, 0)
	var broken []string
	for rows.Next() {
		var q thunderdome.QueuedWebhookDelivery
		var stored string
		var version int
		if err := rows.Scan(&q.ID, &q.WebhookID, &q.URL, &stored, &version, &q.Event, &q.Payload, &q.Attempts); err != nil {
			return nil, fmt.Errorf("scan webhook delivery error: %w", err)
		}
		secret, err := integration.OpenSecret(stored, version, s.AESHashKey)
		if err != nil {
			// the delivery can't be signed, so it is ended instead of being tried until it runs out
			s.Logger.Ctx(ctx).Warn("project webhook secret can't be decrypted, was config.aes_hashkey changed? " + err.Error())
			broken = append(broken, q.ID)
			continue
		}
		q.Secret = secret.Token
		queued = append(queued, q)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("claim webhook deliveries error: %w", err)
	}
	rows.Close()

	for _, id := range broken {
		result := thunderdome.WebhookResult{Error: "secret can't be decrypted", Final: true}
		if err := s.WebhookDeliveryFailed(ctx, id, result); err != nil {
			return nil, err
		}
	}

	return queued, nil
}

// WebhookDeliverySent records that an endpoint took a delivery, which ends its failing
func (s *Service) WebhookDeliverySent(ctx context.Context, deliveryID string, status int) error {
	_, err := s.DB.ExecContext(ctx,
		`WITH d AS (
			UPDATE thunderdome.project_webhook_delivery SET delivered_at = NOW(), last_status = $2, last_error = ''
			WHERE id = $1 RETURNING webhook_id
		) UPDATE thunderdome.project_webhook SET failing_since = NULL
		WHERE id IN (SELECT webhook_id FROM d) AND failing_since IS NOT NULL`,
		deliveryID, status)
	if err != nil {
		return fmt.Errorf("record webhook delivery error: %w", err)
	}

	return nil
}

// WebhookDeliveryFailed records that a try failed. A 410 turns the endpoint off at once, and failing for too long
// does, so that nothing keeps being sent where nobody listens.
func (s *Service) WebhookDeliveryFailed(ctx context.Context, deliveryID string, result thunderdome.WebhookResult,
) error {
	if len(result.Error) > 255 {
		result.Error = result.Error[:255]
	}

	_, err := s.DB.ExecContext(ctx,
		`WITH d AS (
			UPDATE thunderdome.project_webhook_delivery SET last_status = $2, last_error = $3,
				failed_at = CASE WHEN $4 OR $5 THEN NOW() ELSE failed_at END
			WHERE id = $1 RETURNING webhook_id
		)
		UPDATE thunderdome.project_webhook w SET failing_since = COALESCE(w.failing_since, NOW()),
			active = CASE WHEN $5 OR COALESCE(w.failing_since, NOW()) < NOW() - $6::double precision * INTERVAL '1 second'
				THEN FALSE ELSE w.active END,
			disabled_reason = CASE WHEN NOT w.active THEN w.disabled_reason WHEN $5 THEN $7
				WHEN COALESCE(w.failing_since, NOW()) < NOW() - $6::double precision * INTERVAL '1 second' THEN $8
				ELSE w.disabled_reason END
		WHERE w.id IN (SELECT webhook_id FROM d)`,
		deliveryID, result.Status, result.Error, result.Final, result.Status == 410,
		webhookFailureLimit.Seconds(), thunderdome.WebhookDisabledGone, thunderdome.WebhookDisabledFailing)
	if err != nil {
		return fmt.Errorf("record webhook delivery failure error: %w", err)
	}

	return nil
}

// WebhookDeliveryPrune removes the deliveries older than the time they are kept
func (s *Service) WebhookDeliveryPrune(ctx context.Context, keep time.Duration) error {
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.project_webhook_delivery WHERE created_at < NOW() - $1::double precision * INTERVAL '1 second'`,
		keep.Seconds()); err != nil {
		return fmt.Errorf("prune webhook deliveries error: %w", err)
	}

	return nil
}
