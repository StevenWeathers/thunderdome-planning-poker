// Package webhook manages the outbound webhooks that belong to something other than a project: the wiki of a team,
// department or organization, or the people of an organization. They are kept with a project's, so that they are
// signed, sent and tried again the same way.
package webhook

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

// Owned are the webhooks of one owner. Column is the owner's column, which must never come from a request, and every
// read and write is scoped by it.
type Owned struct {
	DB         *sql.DB
	AESHashKey string
	Column     string
	ID         string
}

// Changed runs in the transaction of a change to the webhooks of an owner, so that what depends on which there are
// stands or falls with it
type Changed func(ctx context.Context, tx *sql.Tx) error

const columns = `w.id, COALESCE(w.project_id::text, ''), COALESCE(w.team_id::text, ''),
	COALESCE(w.department_id::text, ''), COALESCE(w.organization_id::text, w.people_organization_id::text, ''),
	w.url, array_to_json(w.events), w.active, w.disabled_reason, w.failing_since, w.created_at, w.updated_at`

func scan(row interface{ Scan(dest ...any) error }) (*thunderdome.ProjectWebhook, error) {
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

// seal makes a secret and what is stored of it
func (o Owned) seal() (string, string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", "", fmt.Errorf("generate webhook secret error: %w", err)
	}
	secret := "whsec_" + hex.EncodeToString(raw)
	sealed, err := integration.SealSecret(thunderdome.ConnectionSecret{Token: secret}, o.AESHashKey)
	if err != nil {
		return "", "", fmt.Errorf("seal webhook secret error: %w", err)
	}

	return secret, sealed, nil
}

// LockName is what the advisory lock that changes to the owner's webhooks take is named by
func (o Owned) LockName() string {
	return "webhook:" + o.Column + ":" + o.ID
}

// inTx runs a change and what goes with it, one at a time per owner so that the limit and what depends on the
// webhooks hold
func (o Owned) inTx(ctx context.Context, changed Changed, change func(tx *sql.Tx) error) error {
	tx, err := o.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, o.LockName()); err != nil {
		return err
	}
	if err := change(tx); err != nil {
		return err
	}
	if changed != nil {
		if err := changed(ctx, tx); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// List gets the webhooks of the owner, oldest first
func (o Owned) List(ctx context.Context) ([]*thunderdome.ProjectWebhook, error) {
	rows, err := o.DB.QueryContext(ctx,
		`SELECT `+columns+` FROM thunderdome.project_webhook w WHERE w.`+o.Column+` = $1
		ORDER BY w.created_at, w.id`, o.ID)
	if err != nil {
		return nil, fmt.Errorf("list webhooks error: %w", err)
	}
	defer rows.Close()

	webhooks := make([]*thunderdome.ProjectWebhook, 0)
	for rows.Next() {
		w, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("scan webhook error: %w", err)
		}
		webhooks = append(webhooks, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list webhooks error: %w", err)
	}

	return webhooks, nil
}

// Create adds a webhook with events and an address already checked. Its secret is returned here and can't be read
// again.
func (o Owned) Create(ctx context.Context, userID string, url string, events []string, changed Changed,
) (*thunderdome.ProjectWebhook, error) {
	secret, sealed, err := o.seal()
	if err != nil {
		return nil, err
	}

	var created *thunderdome.ProjectWebhook
	err = o.inTx(ctx, changed, func(tx *sql.Tx) error {
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.project_webhook WHERE `+o.Column+` = $1`, o.ID).Scan(&count); err != nil {
			return fmt.Errorf("count webhooks error: %w", err)
		}
		if count >= thunderdome.MaxProjectWebhooks {
			return thunderdome.ErrWebhookLimitReached
		}
		created, err = scan(tx.QueryRowContext(ctx,
			`WITH w AS (
				INSERT INTO thunderdome.project_webhook (`+o.Column+`, url, secret, secret_version, events, created_by)
				VALUES ($1, $2, $3, $4, $5::text[], NULLIF($6, '')::uuid)
				RETURNING *
			) SELECT `+columns+` FROM w`,
			o.ID, url, sealed, integration.SecretVersion, events, userID))

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("create webhook error: %w", err)
	}
	created.Secret = secret

	return created, nil
}

// Update changes where a webhook is sent and what, with events and an address already checked. Turning one on again
// clears why it was turned off.
func (o Owned) Update(ctx context.Context, webhookID string, url string, events []string, active bool,
	changed Changed,
) (*thunderdome.ProjectWebhook, error) {
	var updated *thunderdome.ProjectWebhook
	err := o.inTx(ctx, changed, func(tx *sql.Tx) error {
		var err error
		updated, err = scan(tx.QueryRowContext(ctx,
			`WITH w AS (
				UPDATE thunderdome.project_webhook SET url = $3, events = $4::text[], active = $5,
					disabled_reason = CASE WHEN $5 THEN '' ELSE disabled_reason END,
					failing_since = CASE WHEN $5 AND NOT active THEN NULL ELSE failing_since END,
					updated_at = NOW()
				WHERE `+o.Column+` = $1 AND id = $2
				RETURNING *
			) SELECT `+columns+` FROM w`,
			o.ID, webhookID, url, events, active))
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrWebhookNotFound
		}

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("update webhook error: %w", err)
	}

	return updated, nil
}

// affected gives notFound when a write matched nothing
func affected(res sql.Result, err error, action string, notFound error) error {
	if err != nil {
		return fmt.Errorf("%s error: %w", action, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return notFound
	}

	return nil
}

// Delete removes a webhook and what was to be sent to it
func (o Owned) Delete(ctx context.Context, webhookID string, changed Changed) error {
	err := o.inTx(ctx, changed, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_webhook WHERE `+o.Column+` = $1 AND id = $2`, o.ID, webhookID)

		return affected(res, err, "delete webhook", thunderdome.ErrWebhookNotFound)
	})
	if err != nil {
		return fmt.Errorf("delete webhook error: %w", err)
	}

	return nil
}

// Rotate replaces the secret of a webhook, so that the old one stops signing. The new secret is returned here and
// can't be read again.
func (o Owned) Rotate(ctx context.Context, webhookID string) (*thunderdome.ProjectWebhook, error) {
	secret, sealed, err := o.seal()
	if err != nil {
		return nil, err
	}

	w, err := scan(o.DB.QueryRowContext(ctx,
		`WITH w AS (
			UPDATE thunderdome.project_webhook SET secret = $3, secret_version = $4, updated_at = NOW()
			WHERE `+o.Column+` = $1 AND id = $2
			RETURNING *
		) SELECT `+columns+` FROM w`,
		o.ID, webhookID, sealed, integration.SecretVersion))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWebhookNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("rotate webhook secret error: %w", err)
	}
	w.Secret = secret

	return w, nil
}

// Ping queues a test event for a webhook, whether it is on or not, with what payload says of the owner
func (o Owned) Ping(ctx context.Context, webhookID string, payload map[string]any) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("ping webhook error: %w", err)
	}
	res, err := o.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.project_webhook_delivery (webhook_id, event, payload)
		SELECT w.id, $3::text, $4::jsonb || jsonb_build_object('event', $3::text, 'createdAt', NOW())
		FROM thunderdome.project_webhook w WHERE w.`+o.Column+` = $1 AND w.id = $2`,
		o.ID, webhookID, thunderdome.WebhookEventPing, string(encoded))

	return affected(res, err, "ping webhook", thunderdome.ErrWebhookNotFound)
}

// Deliveries gets the deliveries of a webhook, newest first, and how many there are
func (o Owned) Deliveries(ctx context.Context, webhookID string, limit int, offset int,
) ([]*thunderdome.WebhookDelivery, int, error) {
	var count int
	err := o.DB.QueryRowContext(ctx,
		`SELECT COUNT(d.id) FROM thunderdome.project_webhook w
		LEFT JOIN thunderdome.project_webhook_delivery d ON d.webhook_id = w.id
		WHERE w.`+o.Column+` = $1 AND w.id = $2 GROUP BY w.id`,
		o.ID, webhookID).Scan(&count)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, 0, thunderdome.ErrWebhookNotFound
	}
	if err != nil {
		return nil, 0, fmt.Errorf("count webhook deliveries error: %w", err)
	}

	rows, err := o.DB.QueryContext(ctx,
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

// Redeliver queues a delivery again, as a new one so that the first stays as it ended
func (o Owned) Redeliver(ctx context.Context, webhookID string, deliveryID string) error {
	res, err := o.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.project_webhook_delivery (webhook_id, event, payload)
		SELECT d.webhook_id, d.event, d.payload FROM thunderdome.project_webhook_delivery d
		JOIN thunderdome.project_webhook w ON w.id = d.webhook_id
		WHERE w.`+o.Column+` = $1 AND w.id = $2 AND d.id = $3`,
		o.ID, webhookID, deliveryID)

	return affected(res, err, "redeliver webhook", thunderdome.ErrWebhookDeliveryNotFound)
}
