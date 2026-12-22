package workitem

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// cooldownNotOver is whether the cooldown after the sprint aliased sp is still to end, which one without an end date is
const cooldownNotOver = `COALESCE(sp.end_date + 7 * COALESCE((SELECT setting.cooldown_weeks
	FROM thunderdome.project_setting setting WHERE setting.project_id = sp.project_id), 2) >= CURRENT_DATE, TRUE)`

// checkCooldown confirms an item can be put in the cooldown after a sprint: the project has cooldowns, the sprint has an
// end date for one to follow and it isn't over, and the item isn't a pitch, which is only ever bet into a sprint
func checkCooldown(ctx context.Context, q querier, projectID string, sprintID string, itemID string) error {
	var open, pitch bool
	err := q.QueryRowContext(ctx,
		`SELECT sp.end_date IS NOT NULL AND `+cooldownNotOver+`
				AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature off
					WHERE off.project_id = sp.project_id AND off.feature IN ($3, $4)),
			EXISTS (SELECT 1 FROM thunderdome.project_item_pitch p WHERE p.item_id = NULLIF($5, '')::uuid)
		FROM thunderdome.project_sprint sp WHERE sp.project_id = $1 AND sp.id = $2`,
		projectID, sprintID, thunderdome.ProjectFeatureCooldown, thunderdome.ProjectFeatureSprints, itemID,
	).Scan(&open, &pitch)
	if err == sql.ErrNoRows {
		return thunderdome.ErrCooldownInvalid
	}
	if err != nil {
		return fmt.Errorf("check cooldown error: %w", err)
	}
	if !open || pitch {
		return thunderdome.ErrCooldownInvalid
	}

	return nil
}

// SetItemsCooldown puts items in the cooldown after a sprint, taking them out of any sprint, and places a single one
// among its neighbors when either is given
func (s *Service) SetItemsCooldown(ctx context.Context, projectID string, userID string, itemIDs []string,
	sprintID string, includeChildren bool, afterID string, beforeID string,
) error {
	ranking := afterID != "" || beforeID != ""
	if ranking && len(itemIDs) != 1 {
		return thunderdome.ErrItemRankInvalid
	}

	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		ids, err := itemsToGroup(ctx, tx, projectID, sprintColumn, itemIDs, includeChildren)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if err := checkCooldown(ctx, tx, projectID, sprintID, id); err != nil {
				return err
			}
		}
		if err := checkDefinitionReady(ctx, tx, projectID, ids...); err != nil {
			return err
		}
		if err := setGroup(ctx, tx, userID, sprintColumn, ids, "", false); err != nil {
			return err
		}
		if err := setGroup(ctx, tx, userID, cooldownColumn, ids, sprintID, false); err != nil {
			return err
		}
		if !ranking {
			return nil
		}

		return placeItem(ctx, tx, projectID, itemIDs[0], afterID, beforeID)
	})
}
