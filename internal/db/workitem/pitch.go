package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// pitchState is the state of the pitch item i with its row p, a pitch in a sprint being bet
const pitchState = `CASE WHEN i.sprint_id IS NOT NULL THEN '` + thunderdome.PitchStateBet + `'
	ELSE COALESCE(p.bet_state, '` + thunderdome.PitchStateShaping + `') END`

// outsideUnbetPitches leaves out, of a project with pitches on, the pitches that are in no sprint and everything under
// them. An item is at most two below a pitch.
const outsideUnbetPitches = `NOT EXISTS (SELECT 1 FROM thunderdome.project_item pitch
	JOIN thunderdome.item_type pt ON pt.id = pitch.type_id AND pt.is_pitch
	WHERE pitch.project_id = i.project_id AND pitch.sprint_id IS NULL
		AND pitch.id IN (i.id, i.parent_id,
			(SELECT up.parent_id FROM thunderdome.project_item up WHERE up.id = i.parent_id))
		AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature off
			WHERE off.project_id = i.project_id AND off.feature = '` + thunderdome.ProjectFeaturePitches + `'))`

// pitchesOn reports whether the project has pitches turned on
func pitchesOn(ctx context.Context, q querier, projectID string) (bool, error) {
	var on bool
	if err := q.QueryRowContext(ctx,
		`SELECT NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature
			WHERE project_id = $1 AND feature = $2)`,
		projectID, thunderdome.ProjectFeaturePitches,
	).Scan(&on); err != nil {
		return false, fmt.Errorf("get project pitches feature error: %w", err)
	}

	return on, nil
}

// offerPitches marks the pitch type as offered or not
func offerPitches(lookups *thunderdome.ItemLookups, offered bool) {
	for _, entry := range lookups.Types {
		if entry.IsPitch {
			entry.Hidden, entry.HiddenByParent = !offered, false
		}
	}
}

// addPitches fills in what the pitches among the items have. Their texts are only read for one looked at by itself.
func addPitches(ctx context.Context, q querier, items []*thunderdome.Item, texts bool) error {
	if len(items) == 0 {
		return nil
	}
	byID := make(map[string]*thunderdome.Item, len(items))
	ids := make([]string, 0, len(items))
	for _, item := range items {
		byID[item.ID] = item
		ids = append(ids, item.ID)
	}
	rows, err := q.QueryContext(ctx,
		`SELECT i.id, CASE WHEN $2 THEN COALESCE(p.solution, '') ELSE '' END,
			CASE WHEN $2 THEN COALESCE(p.rabbit_holes, '') ELSE '' END,
			CASE WHEN $2 THEN COALESCE(p.no_gos, '') ELSE '' END, COALESCE(p.appetite, ''), `+pitchState+`,
			CASE WHEN i.sprint_id IS NOT NULL THEN p.started_at END
		FROM thunderdome.project_item i
		JOIN thunderdome.item_type t ON t.id = i.type_id AND t.is_pitch
		LEFT JOIN thunderdome.project_item_pitch p ON p.item_id = i.id
		WHERE i.id = ANY($1::text[]::uuid[])`,
		ids, texts,
	)
	if err != nil {
		return fmt.Errorf("list item pitches error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id string
		pitch := &thunderdome.ItemPitch{}
		if err := rows.Scan(&id, &pitch.Solution, &pitch.RabbitHoles, &pitch.NoGos, &pitch.Appetite,
			&pitch.State, &pitch.StartedAt); err != nil {
			return fmt.Errorf("scan item pitch error: %w", err)
		}
		if item := byID[id]; item != nil {
			item.Pitch = pitch
		}
	}

	return rows.Err()
}

// storedPitch is a pitch's row, with what decides how it can be changed
type storedPitch struct {
	thunderdome.ItemPitch
	isPitch     bool
	inSprint    bool
	description string
}

func readPitch(ctx context.Context, tx *sql.Tx, projectID string, itemID string) (storedPitch, error) {
	var stored storedPitch
	err := tx.QueryRowContext(ctx,
		`SELECT t.is_pitch, i.sprint_id IS NOT NULL, COALESCE(i.description, ''), COALESCE(p.solution, ''),
			COALESCE(p.rabbit_holes, ''), COALESCE(p.no_gos, ''), COALESCE(p.appetite, ''),
			COALESCE(p.bet_state, '`+thunderdome.PitchStateShaping+`')
		FROM thunderdome.project_item i
		JOIN thunderdome.item_type t ON t.id = i.type_id
		LEFT JOIN thunderdome.project_item_pitch p ON p.item_id = i.id
		WHERE i.project_id = $1 AND i.id = $2`,
		projectID, itemID,
	).Scan(&stored.isPitch, &stored.inSprint, &stored.description, &stored.Solution, &stored.RabbitHoles,
		&stored.NoGos, &stored.Appetite, &stored.State)
	if errors.Is(err, sql.ErrNoRows) {
		return stored, thunderdome.ErrItemNotFound
	}
	if err != nil {
		return stored, fmt.Errorf("get item pitch error: %w", err)
	}

	return stored, nil
}

func writePitch(ctx context.Context, tx *sql.Tx, itemID string, pitch thunderdome.ItemPitch) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_pitch (item_id, solution, rabbit_holes, no_gos, appetite, bet_state)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (item_id) DO UPDATE SET solution = EXCLUDED.solution, rabbit_holes = EXCLUDED.rabbit_holes,
			no_gos = EXCLUDED.no_gos, appetite = EXCLUDED.appetite, bet_state = EXCLUDED.bet_state, updated_at = NOW()`,
		itemID, pitch.Solution, pitch.RabbitHoles, pitch.NoGos, pitch.Appetite, pitch.State,
	); err != nil {
		return fmt.Errorf("save item pitch error: %w", err)
	}

	return nil
}

// keepPitchRules follows up on an item being saved. A pitch in a sprint can't lose its description, its problem, and a
// ready one without one, however it lost it, goes back to shaping.
func keepPitchRules(ctx context.Context, tx *sql.Tx, projectID string, itemID string, oldDescription string) error {
	stored, err := readPitch(ctx, tx, projectID, itemID)
	if err != nil {
		return err
	}
	if !stored.isPitch || !thunderdome.RichTextEmpty(stored.description) {
		return nil
	}
	if stored.inSprint && !thunderdome.RichTextEmpty(oldDescription) {
		return thunderdome.ErrPitchInCycle
	}
	if stored.State != thunderdome.PitchStateReady {
		return nil
	}
	stored.State = thunderdome.PitchStateShaping

	return writePitch(ctx, tx, itemID, stored.ItemPitch)
}

// canBeReady reports whether a pitch has what being ready takes: its problem, the description, and an appetite
func canBeReady(description string, appetite string) bool {
	return !thunderdome.RichTextEmpty(description) && appetite != ""
}

// SetItemPitch changes what a pitch has beside its description, and whether it is being shaped or is ready
func (s *Service) SetItemPitch(ctx context.Context, projectID string, itemID string, userID string,
	patch thunderdome.ItemPitchPatch,
) (*thunderdome.Item, error) {
	if err := patch.Validate(); err != nil {
		return nil, err
	}
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		on, err := pitchesOn(ctx, tx, projectID)
		if err != nil {
			return err
		}
		if !on {
			return thunderdome.ErrPitchesOff
		}
		stored, err := readPitch(ctx, tx, projectID, itemID)
		if err != nil {
			return err
		}
		if !stored.isPitch {
			return thunderdome.ErrItemNotPitch
		}

		pitch := stored.ItemPitch
		for _, text := range []struct {
			to    *string
			given *string
		}{{&pitch.Solution, patch.Solution}, {&pitch.RabbitHoles, patch.RabbitHoles}, {&pitch.NoGos, patch.NoGos}} {
			if text.given != nil {
				*text.to = s.sanitize(*text.given)
			}
		}
		if patch.Appetite != nil {
			if stored.inSprint && stored.Appetite != "" && *patch.Appetite == "" {
				return thunderdome.ErrPitchInCycle
			}
			pitch.Appetite = *patch.Appetite
		}
		ready := canBeReady(stored.description, pitch.Appetite)
		if patch.State != nil {
			if stored.inSprint {
				return thunderdome.ErrPitchInCycle
			}
			if *patch.State == thunderdome.PitchStateReady {
				// one that wasn't bet on goes back to shaping first
				if stored.State == thunderdome.PitchStateNotBet {
					return thunderdome.ErrPitchInvalid
				}
				if !ready {
					return thunderdome.ErrPitchNotReady
				}
			}
			// only one that could be bet on is passed over
			if *patch.State == thunderdome.PitchStateNotBet && stored.State == thunderdome.PitchStateShaping {
				return thunderdome.ErrPitchNotReady
			}
			pitch.State = *patch.State
		}
		if pitch.State == thunderdome.PitchStateReady && !ready {
			pitch.State = thunderdome.PitchStateShaping
		}

		return s.savePitch(ctx, tx, itemID, userID, stored.ItemPitch, pitch)
	})
	if err != nil {
		return nil, err
	}
	s.pruneAfterChange(ctx, projectID)

	return s.GetItem(ctx, projectID, itemID)
}

// savePitch writes a changed pitch, with its history and telling those newly mentioned
func (s *Service) savePitch(ctx context.Context, tx *sql.Tx, itemID string, userID string,
	old thunderdome.ItemPitch, pitch thunderdome.ItemPitch,
) error {
	before, err := readItemState(ctx, tx, itemID)
	if err != nil {
		return err
	}
	if err := writePitch(ctx, tx, itemID, pitch); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET updated_at = NOW() WHERE id = $1`, itemID,
	); err != nil {
		return fmt.Errorf("touch pitch item error: %w", err)
	}

	mentioned := notification.NewlyMentioned(pitch.Solution+pitch.RabbitHoles+pitch.NoGos,
		old.Solution+old.RabbitHoles+old.NoGos, thunderdome.ItemMaxMentions)
	if err := watch(ctx, tx, itemID, mentioned, true); err != nil {
		return err
	}
	if err := notify(ctx, tx, itemID, userID, thunderdome.NotificationTypeItemMentioned, mentioned, nil); err != nil {
		return err
	}

	return recordChanges(ctx, tx, itemID, userID, before)
}

// followPitch follows up on an item changing sprint, which is how a pitch is bet on and withdrawn. With carry what is
// unfinished under a pitch goes into the sprint it goes to, or out of the one it leaves. from and to are empty for none. It
// does nothing for other items, or in a project with pitches off. A pitch that leaves is ready again if it can be.
func followPitch(ctx context.Context, tx *sql.Tx, userID string, itemID string, from string, to string,
	carry bool,
) error {
	if from == to {
		return nil
	}
	var projectID string
	err := tx.QueryRowContext(ctx,
		`SELECT i.project_id FROM thunderdome.project_item i
		JOIN thunderdome.item_type t ON t.id = i.type_id AND t.is_pitch
		WHERE i.id = $1 AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature off
			WHERE off.project_id = i.project_id AND off.feature = $2)`,
		itemID, thunderdome.ProjectFeaturePitches,
	).Scan(&projectID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("get moved pitch error: %w", err)
	}

	stored, err := readPitch(ctx, tx, projectID, itemID)
	if err != nil {
		return err
	}
	stored.State = thunderdome.PitchStateShaping
	if canBeReady(stored.description, stored.Appetite) {
		stored.State = thunderdome.PitchStateReady
	}
	if err := writePitch(ctx, tx, itemID, stored.ItemPitch); err != nil {
		return err
	}
	// a new bet starts counting its appetite again, at once when work under the pitch is already under way
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item_pitch SET started_at = CASE WHEN $2 <> '' AND EXISTS (
			SELECT 1 FROM thunderdome.project_item i
			JOIN thunderdome.item_status s ON s.id = i.status_id AND s.category = $3
			WHERE i.archived_at IS NULL AND (i.parent_id = $1 OR i.parent_id IN
				(SELECT id FROM thunderdome.project_item WHERE parent_id = $1))
		) THEN NOW() END WHERE item_id = $1`,
		itemID, to, thunderdome.ItemCategoryInProgress,
	); err != nil {
		return fmt.Errorf("restart pitch appetite error: %w", err)
	}
	if !carry {
		return nil
	}
	// an item is at most two below a pitch
	ids, err := queryIDs(ctx, tx,
		`SELECT i.id FROM thunderdome.project_item i
		JOIN thunderdome.item_status s ON s.id = i.status_id
		WHERE i.project_id = $1 AND i.archived_at IS NULL AND s.category <> $3
			AND (i.parent_id = $2 OR i.parent_id IN
				(SELECT id FROM thunderdome.project_item WHERE parent_id = $2 AND archived_at IS NULL))
			AND CASE WHEN $5 = '' THEN i.sprint_id = NULLIF($4, '')::uuid
				ELSE i.sprint_id IS DISTINCT FROM NULLIF($5, '')::uuid END`,
		projectID, itemID, thunderdome.ItemCategoryDone, from, to,
	)
	if err != nil {
		return err
	}

	return setGroup(ctx, tx, userID, sprintColumn, ids, to, false)
}

// markBetStarted notes that work has begun under a bet pitch, when the item given, or one right under it, is such work
// and is under way
func markBetStarted(ctx context.Context, tx *sql.Tx, itemID string) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_pitch (item_id, started_at)
		SELECT DISTINCT pitch.id, NOW() FROM thunderdome.project_item i
		JOIN thunderdome.item_status s ON s.id = i.status_id AND s.category = $2
		JOIN thunderdome.project_item pitch ON pitch.sprint_id IS NOT NULL AND pitch.id IN (i.parent_id,
			(SELECT up.parent_id FROM thunderdome.project_item up WHERE up.id = i.parent_id))
		JOIN thunderdome.item_type pt ON pt.id = pitch.type_id AND pt.is_pitch
		WHERE (i.id = $1 OR i.parent_id = $1) AND i.archived_at IS NULL
		ON CONFLICT (item_id) DO UPDATE SET
			started_at = COALESCE(thunderdome.project_item_pitch.started_at, EXCLUDED.started_at)`,
		itemID, thunderdome.ItemCategoryInProgress,
	); err != nil {
		return fmt.Errorf("start pitch appetite error: %w", err)
	}

	return nil
}

// SetItemNiceToHave marks a scope, an item right under a pitch, as one that can be cut, or as one that must be done
func (s *Service) SetItemNiceToHave(ctx context.Context, projectID string, itemID string, userID string,
	niceToHave bool,
) (*thunderdome.Item, error) {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		on, err := pitchesOn(ctx, tx, projectID)
		if err != nil {
			return err
		}
		if !on {
			return thunderdome.ErrPitchesOff
		}
		var scope bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.project_item i
				JOIN thunderdome.project_item pitch ON pitch.id = i.parent_id
				JOIN thunderdome.item_type pt ON pt.id = pitch.type_id AND pt.is_pitch
				WHERE i.project_id = $1 AND i.id = $2)`,
			projectID, itemID,
		).Scan(&scope); err != nil {
			return fmt.Errorf("get item scope error: %w", err)
		}
		if !scope {
			return thunderdome.ErrItemNotScope
		}

		before, err := readItemState(ctx, tx, itemID)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item SET nice_to_have = $3, updated_at = NOW()
			WHERE project_id = $1 AND id = $2 AND nice_to_have <> $3`,
			projectID, itemID, niceToHave,
		); err != nil {
			return fmt.Errorf("set item nice to have error: %w", err)
		}

		return recordChanges(ctx, tx, itemID, userID, before)
	})
	if err != nil {
		return nil, err
	}

	return s.GetItem(ctx, projectID, itemID)
}

// copyPitch gives a clone the texts and appetite of the pitch it is made from, still to be shaped
func copyPitch(ctx context.Context, tx *sql.Tx, sourceID string, cloneID string) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_pitch (item_id, solution, rabbit_holes, no_gos, appetite)
		SELECT $2, solution, rabbit_holes, no_gos, appetite FROM thunderdome.project_item_pitch WHERE item_id = $1`,
		sourceID, cloneID,
	); err != nil {
		return fmt.Errorf("copy item pitch error: %w", err)
	}

	return nil
}

// movePitchImages points the pictures in a pitch's texts at their copies in the project the item moves to
func movePitchImages(ctx context.Context, tx *sql.Tx, itemID string, rewrite func(string) (string, error)) error {
	var pitch thunderdome.ItemPitch
	err := tx.QueryRowContext(ctx,
		`SELECT solution, rabbit_holes, no_gos, appetite, bet_state FROM thunderdome.project_item_pitch
		WHERE item_id = $1`, itemID,
	).Scan(&pitch.Solution, &pitch.RabbitHoles, &pitch.NoGos, &pitch.Appetite, &pitch.State)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("get moving item pitch error: %w", err)
	}
	for _, text := range []*string{&pitch.Solution, &pitch.RabbitHoles, &pitch.NoGos} {
		if *text, err = rewrite(*text); err != nil {
			return err
		}
	}

	return writePitch(ctx, tx, itemID, pitch)
}
