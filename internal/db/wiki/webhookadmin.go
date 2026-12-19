package wiki

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/webhook"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// wikiWebhooks are the outbound webhooks of the owner of a wiki, the column of which comes from owner() and never a
// request
func (s *Service) wikiWebhooks(scope thunderdome.WikiScope) webhook.Owned {
	column, id := owner(scope)

	return webhook.Owned{DB: s.DB, AESHashKey: s.AESHashKey, Column: column, ID: id}
}

// ListWikiWebhooks gets the outbound webhooks of the owner of a wiki, oldest first
func (s *Service) ListWikiWebhooks(ctx context.Context, scope thunderdome.WikiScope,
) ([]*thunderdome.ProjectWebhook, error) {
	return s.wikiWebhooks(scope).List(ctx)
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

	return s.wikiWebhooks(scope).Create(ctx, userID, url, events, nil)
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

	return s.wikiWebhooks(scope).Update(ctx, webhookID, url, events, active, nil)
}

// DeleteWikiWebhook removes an outbound webhook and what was to be sent to it
func (s *Service) DeleteWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, webhookID string) error {
	return s.wikiWebhooks(scope).Delete(ctx, webhookID, nil)
}

// RotateWikiWebhookSecret replaces the secret of an outbound webhook, so that the old one stops signing. The new
// secret is returned here and can't be read again.
func (s *Service) RotateWikiWebhookSecret(ctx context.Context, scope thunderdome.WikiScope, webhookID string,
) (*thunderdome.ProjectWebhook, error) {
	return s.wikiWebhooks(scope).Rotate(ctx, webhookID)
}

// PingWikiWebhook queues a test event for an outbound webhook, whether it is on or not
func (s *Service) PingWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, webhookID string) error {
	info, err := s.webhookOwner(ctx, scope)
	if err != nil {
		return fmt.Errorf("ping wiki webhook error: %w", err)
	}

	return s.wikiWebhooks(scope).Ping(ctx, webhookID, map[string]any{info.Kind: info.Details})
}

// ListWikiWebhookDeliveries gets the deliveries of an outbound webhook, newest first, and how many there are
func (s *Service) ListWikiWebhookDeliveries(ctx context.Context, scope thunderdome.WikiScope, webhookID string,
	limit int, offset int,
) ([]*thunderdome.WebhookDelivery, int, error) {
	return s.wikiWebhooks(scope).Deliveries(ctx, webhookID, limit, offset)
}

// RedeliverWikiWebhook queues a delivery again, as a new one so that the first stays as it ended
func (s *Service) RedeliverWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, webhookID string,
	deliveryID string,
) error {
	return s.wikiWebhooks(scope).Redeliver(ctx, webhookID, deliveryID)
}
