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

// tellWebhooks queues the event for the outbound webhooks of the owner of the wiki a page is in, a project, team,
// department or organization, that chose it. Failing to queue is logged and not returned, as what happened to the
// page has been saved and a missed notification is not a reason to say it hasn't. Pages that only some can read are
// not told of, as the endpoints are outside the app.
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

// webhookOwnerInfo is what the payload says of the owner of a wiki
type webhookOwnerInfo struct {
	// Column is what the owner's webhooks are kept by, and ID the owner in it
	Column string
	ID     string
	// Kind is the key the owner is under in a payload
	Kind    string
	Details map[string]any
	// WikiURL is where the owner's wiki is
	WikiURL string
}

func (s *Service) webhookOwner(ctx context.Context, scope thunderdome.WikiScope) (*webhookOwnerInfo, error) {
	column, id := owner(scope)
	info := &webhookOwnerInfo{Column: column, ID: id}
	var err error
	switch column {
	case "project_id":
		var key, name string
		err = s.DB.QueryRowContext(ctx, `SELECT project_key, name FROM thunderdome.project WHERE id = $1`, id).
			Scan(&key, &name)
		info.Kind, info.Details = "project", map[string]any{"id": id, "key": key, "name": name}
		info.WikiURL = s.AppURL + "/projects/" + id + "/wiki"
	case "team_id":
		var name string
		err = s.DB.QueryRowContext(ctx, `SELECT name FROM thunderdome.team WHERE id = $1`, id).Scan(&name)
		info.Kind, info.Details = "team", map[string]any{"id": id, "name": name}
		info.WikiURL = s.AppURL + "/team/" + id + "/wiki"
	case "department_id":
		var name, orgID string
		err = s.DB.QueryRowContext(ctx,
			`SELECT name, organization_id FROM thunderdome.organization_department WHERE id = $1`, id).Scan(&name, &orgID)
		info.Kind, info.Details = "department", map[string]any{"id": id, "name": name, "organizationId": orgID}
		info.WikiURL = s.AppURL + "/organization/" + orgID + "/department/" + id + "/wiki"
	default:
		var name string
		err = s.DB.QueryRowContext(ctx, `SELECT name FROM thunderdome.organization WHERE id = $1`, id).Scan(&name)
		info.Kind, info.Details = "organization", map[string]any{"id": id, "name": name}
		info.WikiURL = s.AppURL + "/organization/" + id + "/wiki"
	}
	if err != nil {
		return nil, err
	}

	return info, nil
}

func (s *Service) queueWebhooks(ctx context.Context, event string, pageID string, actorID string,
	approval map[string]any,
) error {
	var title, approvalStatus string
	var parentID, projectID, teamID, departmentID, organizationID sql.NullString
	var version int
	err := s.DB.QueryRowContext(ctx,
		`SELECT w.project_id, w.team_id, w.department_id, w.organization_id, p.title, p.parent_id, p.version,
			p.approval_status
		FROM thunderdome.wiki_page p
		JOIN thunderdome.wiki w ON w.id = p.wiki_id
		WHERE p.id = $1
			AND `+publicPage("p"), pageID,
	).Scan(&projectID, &teamID, &departmentID, &organizationID, &title, &parentID, &version, &approvalStatus)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read wiki webhook page error: %w", err)
	}
	info, err := s.webhookOwner(ctx, thunderdome.WikiScope{
		ProjectID: projectID.String, TeamID: teamID.String, DepartmentID: departmentID.String,
		OrganizationID: organizationID.String,
	})
	if err != nil {
		return fmt.Errorf("read wiki webhook owner error: %w", err)
	}

	// the column is one of the owner's, never from a request
	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, array_to_json(events) FROM thunderdome.project_webhook WHERE `+info.Column+` = $1 AND active`,
		info.ID)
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
		info.Kind:   info.Details,
		"actor":     nil,
		// the owner of the wiki and where it is
		"wiki": map[string]any{"owner": info.Kind, "id": info.ID, "url": info.WikiURL},
		// no body, those who want it can read the page
		"page": map[string]any{
			"id": pageID, "title": title, "parentId": nullable(parentID), "version": version,
			"url": info.WikiURL + "/" + pageID,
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
				WHERE webhook_id = $1 AND event = $4 AND attempts = 0 AND last_attempt_at IS NULL
					AND delivered_at IS NULL AND failed_at IS NULL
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
