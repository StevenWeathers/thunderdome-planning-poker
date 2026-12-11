package team

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// setCheckinWorkItems makes the work items a check-in names those given, which only the ones the person can open are
// asked of: what it names that they can't open is left as it was. A nil set leaves the check-in as it is.
func setCheckinWorkItems(ctx context.Context, tx *sql.Tx, checkinID string, userID string,
	refs *thunderdome.CheckinWorkItemRefs,
) error {
	if refs == nil {
		return nil
	}
	byField, err := refs.ByField()
	if err != nil {
		return err
	}

	// every item named must be in a project the person can open
	var wanted []string
	for _, ids := range byField {
		wanted = append(wanted, ids...)
	}
	known := map[string]bool{}
	if len(wanted) > 0 {
		rows, err := tx.QueryContext(ctx,
			`SELECT i.id FROM thunderdome.project_item i
			JOIN thunderdome.project ON project.id = i.project_id
			WHERE i.id = ANY($1::text[]::uuid[]) AND `+project.OpenTo("$2")+` AND `+project.Active,
			wanted, userID)
		if err != nil {
			return fmt.Errorf("find checkin work items error: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return fmt.Errorf("scan checkin work item error: %w", err)
			}
			known[id] = true
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("find checkin work items error: %w", err)
		}
		rows.Close()
	}
	for _, id := range wanted {
		if !known[id] {
			return thunderdome.ErrCheckinWorkItemInvalid
		}
	}

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.team_checkin_work_item w
		WHERE w.checkin_id = $1 AND EXISTS (
			SELECT 1 FROM thunderdome.project_item i
			JOIN thunderdome.project ON project.id = i.project_id
			WHERE i.id = w.item_id AND `+project.OpenTo("$2")+`)`,
		checkinID, userID,
	); err != nil {
		return fmt.Errorf("clear checkin work items error: %w", err)
	}

	for _, field := range []string{
		thunderdome.CheckinFieldYesterday, thunderdome.CheckinFieldToday, thunderdome.CheckinFieldBlockers,
	} {
		for _, id := range byField[field] {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.team_checkin_work_item (checkin_id, field, item_id, created_at)
				VALUES ($1, $2, $3, clock_timestamp())
				ON CONFLICT DO NOTHING`, checkinID, field, id,
			); err != nil {
				return fmt.Errorf("add checkin work item error: %w", err)
			}
		}
	}

	return nil
}

// addCheckinWorkItems fills in the work items the check-ins name, with only their IDs
func (d *CheckinService) addCheckinWorkItems(ctx context.Context, checkins []*thunderdome.TeamCheckin) error {
	if len(checkins) == 0 {
		return nil
	}
	byID := make(map[string]*thunderdome.TeamCheckin, len(checkins))
	ids := make([]string, 0, len(checkins))
	for _, c := range checkins {
		c.WorkItems = make([]*thunderdome.CheckinWorkItem, 0)
		byID[c.ID] = c
		ids = append(ids, c.ID)
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT w.checkin_id, w.field, w.item_id FROM thunderdome.team_checkin_work_item w
		WHERE w.checkin_id = ANY($1::text[]::uuid[]) ORDER BY w.created_at, w.item_id`, ids)
	if err != nil {
		return fmt.Errorf("list checkin work items error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var checkinID string
		entry := &thunderdome.CheckinWorkItem{}
		if err := rows.Scan(&checkinID, &entry.Field, &entry.ItemID); err != nil {
			return fmt.Errorf("scan checkin work item error: %w", err)
		}
		if c := byID[checkinID]; c != nil {
			c.WorkItems = append(c.WorkItems, entry)
		}
	}

	return rows.Err()
}
