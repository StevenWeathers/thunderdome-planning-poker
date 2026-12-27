package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// webhookEndpoint is an outbound webhook that is on, and the events it was set up to get
type webhookEndpoint struct {
	id     string
	events []string
}

// webhookChange is a field an item's save changed, with the values it had before and after. People are told by ID.
type webhookChange struct {
	Field string `json:"field"`
	// Name is the name of a custom field
	Name string                         `json:"name,omitempty"`
	From []thunderdome.ItemHistoryValue `json:"from"`
	To   []thunderdome.ItemHistoryValue `json:"to"`
}

func endpointsOf(rows *sql.Rows) ([]webhookEndpoint, error) {
	defer rows.Close()

	var endpoints []webhookEndpoint
	for rows.Next() {
		var e webhookEndpoint
		var events string
		if err := rows.Scan(&e.id, &events); err != nil {
			return nil, fmt.Errorf("scan webhook endpoint error: %w", err)
		}
		if err := json.Unmarshal([]byte(events), &e.events); err != nil {
			return nil, fmt.Errorf("decode webhook events error: %w", err)
		}
		endpoints = append(endpoints, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list webhook endpoints error: %w", err)
	}

	return endpoints, nil
}

// queueWebhook queues an event for each endpoint that wants it, in the transaction of what caused it so that the two
// stand or fall together. pick gives the event an endpoint is to get from the events it chose, or none.
func queueWebhook(ctx context.Context, tx *sql.Tx, endpoints []webhookEndpoint, pick func(events []string) string,
	payload map[string]any,
) error {
	payload["createdAt"] = time.Now().UTC().Format(time.RFC3339)
	for _, endpoint := range endpoints {
		event := pick(endpoint.events)
		if event == "" {
			continue
		}
		payload["event"] = event
		encoded, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("encode webhook payload error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_webhook_delivery (webhook_id, event, payload) VALUES ($1, $2, $3::jsonb)`,
			endpoint.id, event, string(encoded),
		); err != nil {
			return fmt.Errorf("queue webhook delivery error: %w", err)
		}
	}

	return nil
}

func exactly(event string) func([]string) string {
	return func(events []string) string {
		if slices.Contains(events, event) {
			return event
		}

		return ""
	}
}

// projectPayload is how events tell of the project and who did it
func projectPayload(ctx context.Context, tx *sql.Tx, projectID string, actorID string) (map[string]any, error) {
	var id, key, name string
	var actor, actorName sql.NullString
	err := tx.QueryRowContext(ctx,
		`SELECT p.id, p.project_key, p.name, u.id, u.name FROM thunderdome.project p
		LEFT JOIN thunderdome.users u ON u.id = NULLIF($2, '')::uuid
		WHERE p.id = $1`, projectID, actorID,
	).Scan(&id, &key, &name, &actor, &actorName)
	if err != nil {
		return nil, fmt.Errorf("read webhook project error: %w", err)
	}

	payload := map[string]any{
		"project": map[string]any{"id": id, "key": key, "name": name},
		"actor":   nil,
	}
	if actor.Valid {
		payload["actor"] = map[string]any{"id": actor.String, "name": actorName.String}
	}

	return payload, nil
}

// queueItemWebhook tells the endpoints of a project of what happened to one of its items. It reads nothing but the
// endpoints when no one listens.
func queueItemWebhook(ctx context.Context, tx *sql.Tx, itemID string, actorID string, pick func([]string) string,
	changes []webhookChange, extra map[string]any,
) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT w.id, array_to_json(w.events) FROM thunderdome.project_item i
		JOIN thunderdome.project_webhook w ON w.project_id = i.project_id AND w.active
		WHERE i.id = $1`, itemID)
	if err != nil {
		return fmt.Errorf("list webhook endpoints error: %w", err)
	}
	endpoints, err := endpointsOf(rows)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(endpoints, func(e webhookEndpoint) bool { return pick(e.events) != "" }) {
		return nil
	}

	var projectID, id, key, title, itemType, status, category string
	var priority sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT i.project_id, i.id, i.item_key, i.title, t.name, s.name, s.category, pr.name
		FROM thunderdome.project_item i
		JOIN thunderdome.item_type t ON t.id = i.type_id
		JOIN thunderdome.item_status s ON s.id = i.status_id
		LEFT JOIN thunderdome.item_priority pr ON pr.id = i.priority_id
		WHERE i.id = $1`, itemID,
	).Scan(&projectID, &id, &key, &title, &itemType, &status, &category, &priority)
	if err != nil {
		return fmt.Errorf("read webhook item error: %w", err)
	}

	payload, err := projectPayload(ctx, tx, projectID, actorID)
	if err != nil {
		return err
	}
	item := map[string]any{
		"id": id, "key": key, "title": title, "type": itemType, "status": status, "statusCategory": category,
		"priority": nil,
	}
	if priority.Valid {
		item["priority"] = priority.String
	}
	payload["item"] = item
	if changes != nil {
		payload["changes"] = changes
	}
	for name, value := range extra {
		payload[name] = value
	}

	return queueWebhook(ctx, tx, endpoints, pick, payload)
}

// queueItemChangeWebhook tells of an item's save. An endpoint that chose status changes gets one when the status
// changed, and one that chose updates gets one for any change, unless it was told of the status already.
func queueItemChangeWebhook(ctx context.Context, tx *sql.Tx, itemID string, actorID string,
	changes []webhookChange,
) error {
	if len(changes) == 0 {
		return nil
	}
	statusChanged := slices.ContainsFunc(changes, func(c webhookChange) bool {
		return c.Field == thunderdome.ItemHistoryStatus
	})
	pick := func(events []string) string {
		if statusChanged && slices.Contains(events, thunderdome.WebhookEventItemStatusChanged) {
			return thunderdome.WebhookEventItemStatusChanged
		}
		if slices.Contains(events, thunderdome.WebhookEventItemUpdated) {
			return thunderdome.WebhookEventItemUpdated
		}

		return ""
	}

	return queueItemWebhook(ctx, tx, itemID, actorID, pick, changes, nil)
}

// queueSprintWebhook tells the endpoints of a project that a sprint started or completed
func queueSprintWebhook(ctx context.Context, tx *sql.Tx, projectID string, sprintID string, actorID string,
	event string,
) error {
	return queueGroupWebhook(ctx, tx, projectID, actorID, event, "sprint",
		`SELECT id, name, to_char(start_date, 'YYYY-MM-DD'), to_char(end_date, 'YYYY-MM-DD')
		FROM thunderdome.project_sprint WHERE id = $1`, sprintID, []string{"id", "name", "startDate", "endDate"})
}

// queueReleaseNotesWebhook tells the endpoints of a project that what shipped in a release was published
func queueReleaseNotesWebhook(ctx context.Context, tx *sql.Tx, projectID string, releaseID string,
	actorID string,
) error {
	return queueGroupWebhook(ctx, tx, projectID, actorID, thunderdome.WebhookEventReleaseNotesPublished, "release",
		`SELECT r.id, r.name, n.title FROM thunderdome.project_release r
		JOIN thunderdome.project_release_notes n ON n.release_id = r.id WHERE r.id = $1`,
		releaseID, []string{"id", "name", "title"})
}

// queueReleaseWebhook tells the endpoints of a project that a release shipped
func queueReleaseWebhook(ctx context.Context, tx *sql.Tx, projectID string, releaseID string, actorID string) error {
	return queueGroupWebhook(ctx, tx, projectID, actorID, thunderdome.WebhookEventReleaseReleased, "release",
		`SELECT id, name FROM thunderdome.project_release WHERE id = $1`, releaseID, []string{"id", "name"})
}

func queueGroupWebhook(ctx context.Context, tx *sql.Tx, projectID string, actorID string, event string, name string,
	query string, id string, fields []string,
) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, array_to_json(events) FROM thunderdome.project_webhook WHERE project_id = $1 AND active`, projectID)
	if err != nil {
		return fmt.Errorf("list webhook endpoints error: %w", err)
	}
	endpoints, err := endpointsOf(rows)
	if err != nil {
		return err
	}
	pick := exactly(event)
	if !slices.ContainsFunc(endpoints, func(e webhookEndpoint) bool { return pick(e.events) != "" }) {
		return nil
	}

	values := make([]sql.NullString, len(fields))
	dest := make([]any, len(fields))
	for i := range values {
		dest[i] = &values[i]
	}
	if err := tx.QueryRowContext(ctx, query, id).Scan(dest...); errors.Is(err, sql.ErrNoRows) {
		return nil
	} else if err != nil {
		return fmt.Errorf("read webhook %s error: %w", name, err)
	}
	group := make(map[string]any, len(fields))
	for i, field := range fields {
		group[field] = nil
		if values[i].Valid {
			group[field] = values[i].String
		}
	}

	payload, err := projectPayload(ctx, tx, projectID, actorID)
	if err != nil {
		return err
	}
	payload[name] = group

	return queueWebhook(ctx, tx, endpoints, pick, payload)
}
