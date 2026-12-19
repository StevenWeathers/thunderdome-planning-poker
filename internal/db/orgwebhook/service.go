// Package orgwebhook keeps the outbound webhooks of an organization and queues what they are told of its people.
//
// Members, roles and reporting lines are changed in many places, some by the database itself when an account is
// removed, so rather than each telling of what it did, what there is now is compared with what was there when last
// looked. A change that is undone before the next look isn't told of.
package orgwebhook

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/webhook"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ownerColumn is the column of an endpoint that tells of the people of an organization
const ownerColumn = "people_organization_id"

// Service keeps the outbound webhooks of organizations
type Service struct {
	DB         *sql.DB
	Logger     *otelzap.Logger
	AESHashKey string
}

func (s *Service) owned(organizationID string) webhook.Owned {
	return webhook.Owned{DB: s.DB, AESHashKey: s.AESHashKey, Column: ownerColumn, ID: organizationID}
}

// ListOrganizationWebhooks gets the outbound webhooks of an organization, oldest first
func (s *Service) ListOrganizationWebhooks(ctx context.Context, organizationID string,
) ([]*thunderdome.ProjectWebhook, error) {
	return s.owned(organizationID).List(ctx)
}

// CreateOrganizationWebhook adds an outbound webhook to an organization. Its secret is returned here and can't be
// read again.
func (s *Service) CreateOrganizationWebhook(ctx context.Context, organizationID string, userID string, url string,
	events []string,
) (*thunderdome.ProjectWebhook, error) {
	events, ok := thunderdome.NormalizeOrganizationWebhookEvents(events)
	if !ok || !thunderdome.ValidWebhookURL(url) {
		return nil, thunderdome.ErrWebhookInvalid
	}

	return s.owned(organizationID).Create(ctx, userID, url, events, keepSnapshot(organizationID))
}

// UpdateOrganizationWebhook changes where an outbound webhook is sent, what and whether it is on
func (s *Service) UpdateOrganizationWebhook(ctx context.Context, organizationID string, webhookID string, url string,
	events []string, active bool,
) (*thunderdome.ProjectWebhook, error) {
	events, ok := thunderdome.NormalizeOrganizationWebhookEvents(events)
	if !ok || !thunderdome.ValidWebhookURL(url) {
		return nil, thunderdome.ErrWebhookInvalid
	}

	return s.owned(organizationID).Update(ctx, webhookID, url, events, active, keepSnapshot(organizationID))
}

// DeleteOrganizationWebhook removes an outbound webhook and what was to be sent to it
func (s *Service) DeleteOrganizationWebhook(ctx context.Context, organizationID string, webhookID string) error {
	return s.owned(organizationID).Delete(ctx, webhookID, keepSnapshot(organizationID))
}

// RotateOrganizationWebhookSecret replaces the secret of an outbound webhook
func (s *Service) RotateOrganizationWebhookSecret(ctx context.Context, organizationID string, webhookID string,
) (*thunderdome.ProjectWebhook, error) {
	return s.owned(organizationID).Rotate(ctx, webhookID)
}

// PingOrganizationWebhook queues a test event for an outbound webhook
func (s *Service) PingOrganizationWebhook(ctx context.Context, organizationID string, webhookID string) error {
	return s.owned(organizationID).Ping(ctx, webhookID,
		map[string]any{"organization": map[string]any{"id": organizationID}})
}

// ListOrganizationWebhookDeliveries gets the deliveries of an outbound webhook, newest first, and how many there are
func (s *Service) ListOrganizationWebhookDeliveries(ctx context.Context, organizationID string, webhookID string,
	limit int, offset int,
) ([]*thunderdome.WebhookDelivery, int, error) {
	return s.owned(organizationID).Deliveries(ctx, webhookID, limit, offset)
}

// RedeliverOrganizationWebhook queues a delivery again
func (s *Service) RedeliverOrganizationWebhook(ctx context.Context, organizationID string, webhookID string,
	deliveryID string,
) error {
	return s.owned(organizationID).Redeliver(ctx, webhookID, deliveryID)
}

// keepSnapshot takes the snapshot an organization's changes are compared with when it gets an endpoint that is on,
// and drops it when it has none, so that what happens while there is none is never told of
func keepSnapshot(organizationID string) webhook.Changed {
	return func(ctx context.Context, tx *sql.Tx) error {
		var listening bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.project_webhook WHERE people_organization_id = $1 AND active)`,
			organizationID,
		).Scan(&listening); err != nil {
			return fmt.Errorf("read organization webhooks error: %w", err)
		}
		if !listening {
			_, err := tx.ExecContext(ctx,
				`DELETE FROM thunderdome.organization_webhook_snapshot WHERE organization_id = $1`, organizationID)
			if err != nil {
				return fmt.Errorf("drop organization webhook snapshot error: %w", err)
			}

			return nil
		}
		// one that is there already may hold changes not yet told of
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.organization_webhook_snapshot (organization_id, members)
			SELECT $1::uuid, (`+membersSQL+`) ON CONFLICT (organization_id) DO NOTHING`, organizationID,
		); err != nil {
			return fmt.Errorf("take organization webhook snapshot error: %w", err)
		}

		return nil
	}
}
