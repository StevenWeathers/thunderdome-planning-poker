package orgwebhook

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// membersSQL is the members of organization $1 by user ID, with what their endpoints are told the changes of, all as
// IDs. Disabled members stay in it, which is how being disabled and enabled is seen.
const membersSQL = `
	SELECT COALESCE(jsonb_object_agg(ou.user_id, jsonb_build_object(
		'disabled', ou.disabled_date IS NOT NULL,
		'roles', (SELECT COALESCE(jsonb_agg(jsonb_build_object('roleId', ur.role_id, 'primary', ur.is_primary)
				ORDER BY ur.role_id), '[]'::jsonb)
			FROM thunderdome.organization_user_role ur
			WHERE ur.organization_id = ou.organization_id AND ur.user_id = ou.user_id),
		'leads', (SELECT COALESCE(jsonb_agg(jsonb_build_object('leadId', l.lead_id, 'roleId', l.role_id,
				'kind', l.role_kind, 'primary', l.is_primary)
				ORDER BY l.lead_id, l.role_kind, l.role_id, l.is_primary), '[]'::jsonb)
			FROM thunderdome.organization_reporting_link l
			WHERE l.organization_id = ou.organization_id AND l.user_id = ou.user_id AND l.ended_at IS NULL)
	)), '{}'::jsonb)
	FROM thunderdome.organization_user ou WHERE ou.organization_id = $1::uuid`

type memberRole struct {
	RoleID  string `json:"roleId"`
	Primary bool   `json:"primary"`
}

type memberLead struct {
	LeadID string `json:"leadId"`
	// RoleID is empty once the role the line was under is removed
	RoleID  string `json:"roleId,omitempty"`
	Kind    string `json:"kind"`
	Primary bool   `json:"primary"`
}

type member struct {
	Disabled bool         `json:"disabled"`
	Roles    []memberRole `json:"roles"`
	Leads    []memberLead `json:"leads"`
}

// change is one event about one member, with what there was before and is now where it says
type change struct {
	event  string
	userID string
	field  string
	from   any
	to     any
}

// compare gives what happened to the members between two looks, in the order of their IDs
func compare(before, after map[string]member) []change {
	ids := slices.Collect(maps.Keys(after))
	for id := range before {
		if _, ok := after[id]; !ok {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)

	var changes []change
	for _, id := range ids {
		was, wasMember := before[id]
		is, isMember := after[id]
		if !isMember {
			changes = append(changes, change{event: thunderdome.WebhookEventMemberLeft, userID: id})
			continue
		}
		if !wasMember {
			changes = append(changes, change{event: thunderdome.WebhookEventMemberJoined, userID: id})
			// what they join with is compared with nothing
			was = member{Disabled: is.Disabled, Roles: []memberRole{}, Leads: []memberLead{}}
		}
		if was.Disabled != is.Disabled {
			event := thunderdome.WebhookEventMemberEnabled
			if is.Disabled {
				event = thunderdome.WebhookEventMemberDisabled
			}
			changes = append(changes, change{event: event, userID: id})
		}
		if !slices.Equal(was.Roles, is.Roles) {
			changes = append(changes, change{
				event: thunderdome.WebhookEventMemberRolesChanged, userID: id, field: "roles",
				from: was.Roles, to: is.Roles,
			})
		}
		if !slices.Equal(was.Leads, is.Leads) {
			changes = append(changes, change{
				event: thunderdome.WebhookEventMemberReportingLineChanged, userID: id, field: "leads",
				from: was.Leads, to: is.Leads,
			})
		}
	}

	return changes
}

// Collect queues what happened to the people of each organization that has an endpoint on since it was last called
func (s *Service) Collect(ctx context.Context) error {
	// also those whose snapshot and endpoints disagree, as when a sender turns the last one off
	rows, err := s.DB.QueryContext(ctx,
		`SELECT organization_id FROM thunderdome.organization_webhook_snapshot
		UNION SELECT people_organization_id FROM thunderdome.project_webhook
		WHERE people_organization_id IS NOT NULL AND active`)
	if err != nil {
		return fmt.Errorf("list organization webhook snapshots error: %w", err)
	}
	defer rows.Close()
	var organizations []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("scan organization webhook snapshot error: %w", err)
		}
		organizations = append(organizations, id)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list organization webhook snapshots error: %w", err)
	}

	for _, id := range organizations {
		// one organization failing doesn't keep the others waiting
		if err := s.collect(ctx, id); err != nil {
			s.Logger.Ctx(ctx).Error("organization webhook collect error", zap.Error(err),
				zap.String("organization_id", id))
		}
	}

	return nil
}

// collect queues the changes of one organization and moves its snapshot on, both or neither
func (s *Service) collect(ctx context.Context, organizationID string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin organization webhook collect error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// another instance that has it is looking already
	var locked bool
	if err := tx.QueryRowContext(ctx,
		`SELECT pg_try_advisory_xact_lock(hashtext($1))`, s.owned(organizationID).LockName(),
	).Scan(&locked); err != nil {
		return fmt.Errorf("lock organization webhook collect error: %w", err)
	}
	if !locked {
		return nil
	}

	// under the lock, as endpoints are saved, so the two can't end up disagreeing
	if err := keepSnapshot(organizationID)(ctx, tx); err != nil {
		return err
	}

	var was, is []byte
	err = tx.QueryRowContext(ctx,
		`SELECT s.members, c.members FROM thunderdome.organization_webhook_snapshot s,
			LATERAL (SELECT (`+membersSQL+`) AS members) c
		WHERE s.organization_id = $1::uuid AND s.members IS DISTINCT FROM c.members`, organizationID,
	).Scan(&was, &is)
	if errors.Is(err, sql.ErrNoRows) {
		return commit(tx)
	}
	if err != nil {
		return fmt.Errorf("read organization members error: %w", err)
	}
	var before, after map[string]member
	if err := json.Unmarshal(was, &before); err != nil {
		return fmt.Errorf("decode organization webhook snapshot error: %w", err)
	}
	if err := json.Unmarshal(is, &after); err != nil {
		return fmt.Errorf("decode organization members error: %w", err)
	}

	for _, c := range compare(before, after) {
		payload := map[string]any{
			"event":        c.event,
			"createdAt":    time.Now().UTC().Format(time.RFC3339),
			"organization": map[string]any{"id": organizationID},
			"member":       map[string]any{"id": c.userID},
		}
		if c.field != "" {
			payload[c.field] = map[string]any{"from": c.from, "to": c.to}
		}
		encoded, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("encode webhook payload error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_webhook_delivery (webhook_id, event, payload)
			SELECT id, $2::text, $3::jsonb FROM thunderdome.project_webhook
			WHERE people_organization_id = $1 AND active AND $2::text = ANY(events)`,
			organizationID, c.event, string(encoded),
		); err != nil {
			return fmt.Errorf("queue webhook delivery error: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.organization_webhook_snapshot SET members = $2::jsonb WHERE organization_id = $1`,
		organizationID, string(is),
	); err != nil {
		return fmt.Errorf("save organization webhook snapshot error: %w", err)
	}

	return commit(tx)
}

func commit(tx *sql.Tx) error {
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit organization webhook collect error: %w", err)
	}

	return nil
}
