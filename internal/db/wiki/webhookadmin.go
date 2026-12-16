package wiki

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The outbound webhooks of a team, department or organization are kept with a project's, so that they are signed,
// sent and tried again the same way. Each is scoped by its owner, the column of which comes from owner() and never a
// request.

const wikiWebhookColumns = `w.id, COALESCE(w.project_id::text, ''), COALESCE(w.team_id::text, ''),
	COALESCE(w.department_id::text, ''), COALESCE(w.organization_id::text, ''), w.url, array_to_json(w.events),
	w.active, w.disabled_reason, w.failing_since, w.created_at, w.updated_at`

func scanWikiWebhook(row interface{ Scan(dest ...any) error }) (*thunderdome.ProjectWebhook, error) {
	w := &thunderdome.ProjectWebhook{}
	var failing sql.NullTime
	var events string
	if err := row.Scan(&w.ID, &w.ProjectID, &w.TeamID, &w.DepartmentID, &w.OrganizationID, &w.URL, &events, &w.Active,
		&w.DisabledReason, &failing, &w.CreatedAt, &w.UpdatedAt); err != nil {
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

func newWikiWebhookSecret() (string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate webhook secret error: %w", err)
	}

	return "whsec_" + hex.EncodeToString(raw), nil
}

// ListWikiWebhooks gets the outbound webhooks of the owner of a wiki, oldest first
func (s *Service) ListWikiWebhooks(ctx context.Context, scope thunderdome.WikiScope,
) ([]*thunderdome.ProjectWebhook, error) {
	column, id := owner(scope)
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+wikiWebhookColumns+` FROM thunderdome.project_webhook w WHERE w.`+column+` = $1
		ORDER BY w.created_at, w.id`, id)
	if err != nil {
		return nil, fmt.Errorf("list wiki webhooks error: %w", err)
	}
	defer rows.Close()

	webhooks := make([]*thunderdome.ProjectWebhook, 0)
	for rows.Next() {
		w, err := scanWikiWebhook(rows)
		if err != nil {
			return nil, fmt.Errorf("scan wiki webhook error: %w", err)
		}
		webhooks = append(webhooks, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki webhooks error: %w", err)
	}

	return webhooks, nil
}

// CreateWikiWebhook adds an outbound webhook to the owner of a wiki. Its secret is returned here and can't be read
// again.
func (s *Service) CreateWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, userID string, url string,
	events []string,
) (*thunderdome.ProjectWebhook, error) {
	events, ok := thunderdome.NormalizeWikiWebhookEvents(events)
	if !ok || !thunderdome.ValidWebhookURL(url) {
		return nil, thunderdome.ErrWebhookInvalid
	}
	secret, err := newWikiWebhookSecret()
	if err != nil {
		return nil, err
	}
	sealed, err := integration.SealSecret(thunderdome.ConnectionSecret{Token: secret}, s.AESHashKey)
	if err != nil {
		return nil, fmt.Errorf("seal webhook secret error: %w", err)
	}

	column, id := owner(scope)
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("create wiki webhook error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	// one at a time per owner, so that the limit holds
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, "wiki-webhook:"+id); err != nil {
		return nil, fmt.Errorf("create wiki webhook error: %w", err)
	}
	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.project_webhook WHERE `+column+` = $1`, id).Scan(&count); err != nil {
		return nil, fmt.Errorf("count wiki webhooks error: %w", err)
	}
	if count >= thunderdome.MaxProjectWebhooks {
		return nil, thunderdome.ErrWebhookLimitReached
	}
	created, err := scanWikiWebhook(tx.QueryRowContext(ctx,
		`WITH w AS (
			INSERT INTO thunderdome.project_webhook (`+column+`, url, secret, secret_version, events, created_by)
			VALUES ($1, $2, $3, $4, $5::text[], NULLIF($6, '')::uuid)
			RETURNING *
		) SELECT `+wikiWebhookColumns+` FROM w`,
		id, url, sealed, integration.SecretVersion, events, userID))
	if err != nil {
		return nil, fmt.Errorf("create wiki webhook error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("create wiki webhook error: %w", err)
	}
	created.Secret = secret

	return created, nil
}

// UpdateWikiWebhook changes where an outbound webhook is sent and what. Turning one on again clears why it was turned
// off.
func (s *Service) UpdateWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, webhookID string, url string,
	events []string, active bool,
) (*thunderdome.ProjectWebhook, error) {
	events, ok := thunderdome.NormalizeWikiWebhookEvents(events)
	if !ok || !thunderdome.ValidWebhookURL(url) {
		return nil, thunderdome.ErrWebhookInvalid
	}

	column, id := owner(scope)
	w, err := scanWikiWebhook(s.DB.QueryRowContext(ctx,
		`WITH w AS (
			UPDATE thunderdome.project_webhook SET url = $3, events = $4::text[], active = $5,
				disabled_reason = CASE WHEN $5 THEN '' ELSE disabled_reason END,
				failing_since = CASE WHEN $5 AND NOT active THEN NULL ELSE failing_since END,
				updated_at = NOW()
			WHERE `+column+` = $1 AND id = $2
			RETURNING *
		) SELECT `+wikiWebhookColumns+` FROM w`,
		id, webhookID, url, events, active))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWebhookNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update wiki webhook error: %w", err)
	}

	return w, nil
}

// DeleteWikiWebhook removes an outbound webhook and what was to be sent to it
func (s *Service) DeleteWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, webhookID string) error {
	column, id := owner(scope)
	res, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.project_webhook WHERE `+column+` = $1 AND id = $2`, id, webhookID)
	if err != nil {
		return fmt.Errorf("delete wiki webhook error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return thunderdome.ErrWebhookNotFound
	}

	return nil
}

// RotateWikiWebhookSecret replaces the secret of an outbound webhook, so that the old one stops signing. The new
// secret is returned here and can't be read again.
func (s *Service) RotateWikiWebhookSecret(ctx context.Context, scope thunderdome.WikiScope, webhookID string,
) (*thunderdome.ProjectWebhook, error) {
	secret, err := newWikiWebhookSecret()
	if err != nil {
		return nil, err
	}
	sealed, err := integration.SealSecret(thunderdome.ConnectionSecret{Token: secret}, s.AESHashKey)
	if err != nil {
		return nil, fmt.Errorf("seal webhook secret error: %w", err)
	}

	column, id := owner(scope)
	w, err := scanWikiWebhook(s.DB.QueryRowContext(ctx,
		`WITH w AS (
			UPDATE thunderdome.project_webhook SET secret = $3, secret_version = $4, updated_at = NOW()
			WHERE `+column+` = $1 AND id = $2
			RETURNING *
		) SELECT `+wikiWebhookColumns+` FROM w`,
		id, webhookID, sealed, integration.SecretVersion))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWebhookNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("rotate wiki webhook secret error: %w", err)
	}
	w.Secret = secret

	return w, nil
}

// PingWikiWebhook queues a test event for an outbound webhook, whether it is on or not
func (s *Service) PingWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, webhookID string) error {
	column, id := owner(scope)
	info, err := s.webhookOwner(ctx, scope)
	if err != nil {
		return fmt.Errorf("ping wiki webhook error: %w", err)
	}
	payload, err := json.Marshal(map[string]any{info.Kind: info.Details})
	if err != nil {
		return fmt.Errorf("ping wiki webhook error: %w", err)
	}
	res, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.project_webhook_delivery (webhook_id, event, payload)
		SELECT w.id, $3::text, $4::jsonb || jsonb_build_object('event', $3::text, 'createdAt', NOW())
		FROM thunderdome.project_webhook w WHERE w.`+column+` = $1 AND w.id = $2`,
		id, webhookID, thunderdome.WebhookEventPing, string(payload))
	if err != nil {
		return fmt.Errorf("ping wiki webhook error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return thunderdome.ErrWebhookNotFound
	}

	return nil
}

// ListWikiWebhookDeliveries gets the deliveries of an outbound webhook, newest first, and how many there are
func (s *Service) ListWikiWebhookDeliveries(ctx context.Context, scope thunderdome.WikiScope, webhookID string,
	limit int, offset int,
) ([]*thunderdome.WebhookDelivery, int, error) {
	column, id := owner(scope)
	var count int
	err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(d.id) FROM thunderdome.project_webhook w
		LEFT JOIN thunderdome.project_webhook_delivery d ON d.webhook_id = w.id
		WHERE w.`+column+` = $1 AND w.id = $2 GROUP BY w.id`,
		id, webhookID).Scan(&count)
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

// RedeliverWikiWebhook queues a delivery again, as a new one so that the first stays as it ended
func (s *Service) RedeliverWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, webhookID string,
	deliveryID string,
) error {
	column, id := owner(scope)
	res, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.project_webhook_delivery (webhook_id, event, payload)
		SELECT d.webhook_id, d.event, d.payload FROM thunderdome.project_webhook_delivery d
		JOIN thunderdome.project_webhook w ON w.id = d.webhook_id
		WHERE w.`+column+` = $1 AND w.id = $2 AND d.id = $3`,
		id, webhookID, deliveryID)
	if err != nil {
		return fmt.Errorf("redeliver wiki webhook error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return thunderdome.ErrWebhookDeliveryNotFound
	}

	return nil
}
