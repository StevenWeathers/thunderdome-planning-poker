package wiki

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// updateCoalesceWindow is how long a page's update waits to be sent, during which a save of the same page takes its
// place, so that a quick run of saves is told of once
const updateCoalesceWindow = 30 * time.Second

// tellWebhooks queues the event for the outbound webhooks of the project a page's wiki belongs to that chose it. A
// wiki of another owner has none for now, which is the only reason for nothing to be queued. Failing to queue is
// logged and not returned, as what happened to the page has been saved and a missed notification is not a reason to
// say it hasn't. Pages that only some can read are not told of, as the endpoints are outside the app.
func (s *Service) tellWebhooks(ctx context.Context, event string, pageID string, actorID string) {
	s.tellWebhooksOf(ctx, event, pageID, actorID, nil)
}

// tellWebhooksOf is tellWebhooks with what else the event says, under approval
func (s *Service) tellWebhooksOf(ctx context.Context, event string, pageID string, actorID string, approval map[string]any) {
	if err := s.queueWebhooks(context.WithoutCancel(ctx), event, pageID, actorID, approval); err != nil {
		s.Logger.Ctx(ctx).Error("queue wiki webhook error", zap.Error(err), zap.String("event", event),
			zap.String("wiki_page_id", pageID))
	}
}

func (s *Service) queueWebhooks(ctx context.Context, event string, pageID string, actorID string,
	approval map[string]any,
) error {
	var projectID, key, name, title, approvalStatus string
	var parentID sql.NullString
	var version int
	err := s.DB.QueryRowContext(ctx,
		`SELECT pr.id, pr.project_key, pr.name, p.title, p.parent_id, p.version, p.approval_status
		FROM thunderdome.wiki_page p
		JOIN thunderdome.wiki w ON w.id = p.wiki_id
		JOIN thunderdome.project pr ON pr.id = w.project_id
		WHERE p.id = $1
			AND `+publicPage("p"), pageID,
	).Scan(&projectID, &key, &name, &title, &parentID, &version, &approvalStatus)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read wiki webhook page error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, array_to_json(events) FROM thunderdome.project_webhook WHERE project_id = $1 AND active`, projectID)
	if err != nil {
		return fmt.Errorf("list webhook endpoints error: %w", err)
	}
	var endpoints []string
	for rows.Next() {
		var id, events string
		var chosen []string
		if err := rows.Scan(&id, &events); err != nil {
			rows.Close()
			return fmt.Errorf("scan webhook endpoint error: %w", err)
		}
		if err := json.Unmarshal([]byte(events), &chosen); err != nil {
			rows.Close()
			return fmt.Errorf("decode webhook events error: %w", err)
		}
		if slices.Contains(chosen, event) {
			endpoints = append(endpoints, id)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return fmt.Errorf("list webhook endpoints error: %w", err)
	}
	if len(endpoints) == 0 {
		return nil
	}

	payload := map[string]any{
		"event":     event,
		"createdAt": time.Now().UTC().Format(time.RFC3339),
		"project":   map[string]any{"id": projectID, "key": key, "name": name},
		"actor":     nil,
		// the owner of the wiki, which is a project's until the others' are told of too
		"wiki": map[string]any{"owner": "project", "id": projectID, "url": s.AppURL + "/projects/" + projectID + "/wiki"},
		// no body, those who want it can read the page
		"page": map[string]any{
			"id": pageID, "title": title, "parentId": nullable(parentID), "version": version,
			"url": s.AppURL + "/projects/" + projectID + "/wiki/" + pageID,
		},
	}
	if approvalStatus != "" {
		page, _ := payload["page"].(map[string]any)
		page["approvalStatus"] = approvalStatus
		if approval != nil {
			payload["approval"] = approval
		}
	}
	if actorID != "" {
		var actorName string
		err := s.DB.QueryRowContext(ctx, `SELECT name FROM thunderdome.users WHERE id = $1`, actorID).Scan(&actorName)
		if err == nil {
			payload["actor"] = map[string]any{"id": actorID, "name": actorName}
		}
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode webhook payload error: %w", err)
	}

	for _, endpoint := range endpoints {
		if event == thunderdome.WebhookEventWikiPageUpdated {
			// a save of a page still waiting to be told of takes the place of it
			result, err := s.DB.ExecContext(ctx,
				`UPDATE thunderdome.project_webhook_delivery SET payload = $3::jsonb
				WHERE webhook_id = $1 AND event = $4 AND attempts = 0 AND delivered_at IS NULL AND failed_at IS NULL
					AND payload->'page'->>'id' = $2`,
				endpoint, pageID, string(encoded), event)
			if err != nil {
				return fmt.Errorf("coalesce webhook delivery error: %w", err)
			}
			if n, err := result.RowsAffected(); err == nil && n > 0 {
				continue
			}
		}
		wait := 0.0
		if event == thunderdome.WebhookEventWikiPageUpdated {
			wait = updateCoalesceWindow.Seconds()
		}
		if _, err := s.DB.ExecContext(ctx,
			`INSERT INTO thunderdome.project_webhook_delivery (webhook_id, event, payload, next_attempt_at)
			VALUES ($1, $2, $3::jsonb, NOW() + $4::double precision * INTERVAL '1 second')`,
			endpoint, event, string(encoded), wait,
		); err != nil {
			return fmt.Errorf("queue webhook delivery error: %w", err)
		}
	}

	return nil
}

func nullable(value sql.NullString) any {
	if value.Valid {
		return value.String
	}

	return nil
}
