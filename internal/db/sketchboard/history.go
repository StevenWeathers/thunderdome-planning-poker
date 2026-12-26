package sketchboard

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the parts of an element that only say where it is
const placement = `'{x,y,w,h,angle,z}'::text[]`

// earlier gets, by ID, the elements a change is about to make different, as they are now, null where there is none. It
// also says how many it takes away.
func earlier(ctx context.Context, tx *sql.Tx, id string, change thunderdome.SketchboardChange) (string, int, error) {
	ids := slices.Clone(change.Remove)
	next := make(map[string]*thunderdome.SketchElement, len(change.Upsert))
	for _, element := range change.Upsert {
		ids = append(ids, element.ID)
		next[element.ID] = element
	}
	encoded, err := json.Marshal(next)
	if err != nil {
		return "", 0, fmt.Errorf("encode sketchboard elements error: %w", err)
	}

	var previous string
	var removed int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(jsonb_object_agg(i.id, e.data), '{}'),
			COUNT(*) FILTER (WHERE e.data IS NOT NULL AND NOT $3::jsonb ? i.id)
		FROM unnest($2::text[]) i(id)
		LEFT JOIN thunderdome.sketchboard_element e ON e.sketchboard_id = $1 AND e.id = i.id
		WHERE e.data IS DISTINCT FROM ($3::jsonb -> i.id)`,
		id, ids, string(encoded),
	).Scan(&previous, &removed); err != nil {
		return "", 0, fmt.Errorf("get sketchboard elements error: %w", err)
	}

	return previous, removed, nil
}

// record keeps a change in the board's history, within the transaction that made it, after it was made and while it
// holds the board. One person's edits made close together are one entry. A change that removes something isn't folded
// into an entry that removed nothing, so that what was there can be got back.
func record(ctx context.Context, tx *sql.Tx, id string, userID string, kind string, previous string, removed int,
	background *string,
) error {
	if previous == "{}" && background == nil && kind != thunderdome.SketchboardHistoryCreated {
		return nil
	}

	var latest struct {
		id, kind, by string
		removed      int
		open         bool
	}
	err := tx.QueryRowContext(ctx,
		`SELECT id, kind, COALESCE(created_by::text, ''), COALESCE((changes->>'removed')::int, 0),
			updated_at > clock_timestamp() - make_interval(secs => $2)
				AND started_at > clock_timestamp() - make_interval(secs => $3)
		FROM thunderdome.sketchboard_history WHERE sketchboard_id = $1 ORDER BY seq DESC LIMIT 1`,
		id, thunderdome.SketchboardHistoryQuiet.Seconds(), thunderdome.SketchboardHistorySpan.Seconds(),
	).Scan(&latest.id, &latest.kind, &latest.by, &latest.removed, &latest.open)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("get sketchboard history error: %w", err)
	}

	entry := latest.id
	folded := kind == thunderdome.SketchboardHistoryEdited && latest.kind == kind && latest.by == userID &&
		latest.open && (removed == 0 || latest.removed > 0)
	if folded {
		// what an element was before the entry began is what is kept
		_, err = tx.ExecContext(ctx,
			`UPDATE thunderdome.sketchboard_history SET previous = $2::jsonb || previous,
				background = COALESCE(background, $3), updated_at = clock_timestamp() WHERE id = $1`,
			entry, previous, background)
	} else {
		err = tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.sketchboard_history (sketchboard_id, kind, previous, background, created_by,
				started_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, clock_timestamp(), clock_timestamp()) RETURNING id`,
			id, kind, previous, background, userID).Scan(&entry)
	}
	if err != nil {
		return fmt.Errorf("save sketchboard history error: %w", err)
	}

	var differs bool
	if err := tx.QueryRowContext(ctx,
		`WITH c AS (
			SELECT COUNT(*) FILTER (WHERE p.value = 'null' AND e.data IS NOT NULL) AS added,
				COUNT(*) FILTER (WHERE p.value <> 'null' AND e.data IS NULL) AS removed,
				COUNT(*) FILTER (WHERE p.value <> 'null' AND e.data <> p.value
					AND e.data - `+placement+` = p.value - `+placement+`) AS moved,
				COUNT(*) FILTER (WHERE p.value <> 'null' AND e.data <> p.value
					AND e.data - `+placement+` <> p.value - `+placement+`) AS changed
			FROM thunderdome.sketchboard_history h
			CROSS JOIN LATERAL jsonb_each(h.previous) p
			LEFT JOIN thunderdome.sketchboard_element e ON e.sketchboard_id = h.sketchboard_id AND e.id = p.key
			WHERE h.id = $1
		)
		UPDATE thunderdome.sketchboard_history h SET changes = jsonb_build_object('added', c.added, 'removed', c.removed,
			'moved', c.moved, 'changed', c.changed, 'background', COALESCE(h.background <> s.background, false))
		FROM c, thunderdome.sketchboard s WHERE h.id = $1 AND s.id = h.sketchboard_id
		RETURNING c.added + c.removed + c.moved + c.changed > 0 OR COALESCE(h.background <> s.background, false)`,
		entry).Scan(&differs); err != nil {
		return fmt.Errorf("count sketchboard history error: %w", err)
	}

	if folded {
		// everything the entry did was undone
		if !differs {
			if _, err := tx.ExecContext(ctx,
				`DELETE FROM thunderdome.sketchboard_history WHERE id = $1`, entry); err != nil {
				return fmt.Errorf("remove sketchboard history error: %w", err)
			}
		}

		return nil
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.sketchboard_history WHERE sketchboard_id = $1 AND seq <= (
			SELECT seq FROM thunderdome.sketchboard_history WHERE sketchboard_id = $1 ORDER BY seq DESC OFFSET $2 LIMIT 1)`,
		id, thunderdome.SketchboardHistoryMax,
	); err != nil {
		return fmt.Errorf("trim sketchboard history error: %w", err)
	}

	return nil
}

const historyColumns = `h.id, h.kind, COALESCE(u.name, ''), h.started_at, h.updated_at, h.changes
	FROM thunderdome.sketchboard_history h
	JOIN thunderdome.sketchboard s ON s.id = h.sketchboard_id
	LEFT JOIN thunderdome.users u ON u.id = h.created_by
	WHERE s.`

func scanEntry(row interface{ Scan(dest ...any) error }) (*thunderdome.SketchboardHistoryEntry, error) {
	e := &thunderdome.SketchboardHistoryEntry{}
	var changes []byte
	if err := row.Scan(&e.ID, &e.Kind, &e.CreatedBy, &e.StartedAt, &e.UpdatedAt, &changes); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(changes, &e.Changes); err != nil {
		return nil, fmt.Errorf("decode sketchboard changes error: %w", err)
	}

	return e, nil
}

// ListSketchboardHistory gets who changed a board and when, newest first, without what was drawn
func (s *Service) ListSketchboardHistory(ctx context.Context, scope thunderdome.SketchboardScope, id string,
) ([]*thunderdome.SketchboardHistoryEntry, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+historyColumns+column+` = $1 AND s.id = $2 ORDER BY h.seq DESC`, ownerID, id)
	if err != nil {
		return nil, fmt.Errorf("list sketchboard history error: %w", err)
	}
	defer rows.Close()

	entries := make([]*thunderdome.SketchboardHistoryEntry, 0)
	for rows.Next() {
		entry, err := scanEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("scan sketchboard history error: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sketchboard history error: %w", err)
	}

	return entries, nil
}

// elementsByID reads what a board holds
func elementsByID(ctx context.Context, tx *sql.Tx, id string) (map[string]*thunderdome.SketchElement, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT data FROM thunderdome.sketchboard_element WHERE sketchboard_id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get sketchboard elements error: %w", err)
	}
	defer rows.Close()

	elements := make(map[string]*thunderdome.SketchElement)
	for rows.Next() {
		var data []byte
		element := &thunderdome.SketchElement{}
		if err := rows.Scan(&data); err != nil {
			return nil, fmt.Errorf("scan sketchboard element error: %w", err)
		}
		if err := json.Unmarshal(data, element); err != nil {
			return nil, fmt.Errorf("decode sketchboard element error: %w", err)
		}
		elements[element.ID] = element
	}

	return elements, rows.Err()
}

// stacked is the elements back to front
func stacked(elements map[string]*thunderdome.SketchElement) []*thunderdome.SketchElement {
	list := make([]*thunderdome.SketchElement, 0, len(elements))
	for _, element := range elements {
		list = append(list, element)
	}
	slices.SortFunc(list, func(a, b *thunderdome.SketchElement) int {
		if a.Z != b.Z {
			return a.Z - b.Z
		}

		return slices.Compare([]byte(a.ID), []byte(b.ID))
	})

	return list
}

// asOf is the board as an entry left it, found by putting back what the entries after it changed
func asOf(ctx context.Context, tx *sql.Tx, id string, background string, entryID string,
) (map[string]*thunderdome.SketchElement, string, error) {
	var seq int64
	err := tx.QueryRowContext(ctx,
		`SELECT seq FROM thunderdome.sketchboard_history WHERE sketchboard_id = $1 AND id = $2`, id, entryID).Scan(&seq)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", thunderdome.ErrSketchboardHistoryNotFound
	}
	if err != nil {
		return nil, "", fmt.Errorf("get sketchboard history error: %w", err)
	}
	elements, err := elementsByID(ctx, tx, id)
	if err != nil {
		return nil, "", err
	}

	rows, err := tx.QueryContext(ctx,
		`SELECT previous, background FROM thunderdome.sketchboard_history
		WHERE sketchboard_id = $1 AND seq > $2 ORDER BY seq DESC`, id, seq)
	if err != nil {
		return nil, "", fmt.Errorf("get sketchboard history error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var data []byte
		var color sql.NullString
		if err := rows.Scan(&data, &color); err != nil {
			return nil, "", fmt.Errorf("scan sketchboard history error: %w", err)
		}
		var previous map[string]*thunderdome.SketchElement
		if err := json.Unmarshal(data, &previous); err != nil {
			return nil, "", fmt.Errorf("decode sketchboard history error: %w", err)
		}
		for elementID, element := range previous {
			if element == nil {
				delete(elements, elementID)
			} else {
				elements[elementID] = element
			}
		}
		if color.Valid {
			background = color.String
		}
	}
	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("get sketchboard history error: %w", err)
	}

	return elements, background, nil
}

// held holds a board until the commit and gives its background and revision
func held(ctx context.Context, tx *sql.Tx, column string, ownerID string, id string) (string, int, error) {
	var background string
	var revision int
	err := tx.QueryRowContext(ctx,
		`SELECT background, revision FROM thunderdome.sketchboard WHERE `+column+` = $1 AND id = $2 FOR UPDATE`,
		ownerID, id).Scan(&background, &revision)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, thunderdome.ErrSketchboardNotFound
	}
	if err != nil {
		return "", 0, fmt.Errorf("get sketchboard error: %w", err)
	}

	return background, revision, nil
}

// GetSketchboardHistoryEntry gets an entry with the board as it left it
func (s *Service) GetSketchboardHistoryEntry(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	entryID string,
) (*thunderdome.SketchboardHistoryEntry, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	// the board is held, so that what is worked back from doesn't change on the way
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("get sketchboard history error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	background, _, err := held(ctx, tx, column, ownerID, id)
	if err != nil {
		return nil, err
	}
	elements, color, err := asOf(ctx, tx, id, background, entryID)
	if err != nil {
		return nil, err
	}
	entry, err := scanEntry(tx.QueryRowContext(ctx,
		`SELECT `+historyColumns+column+` = $1 AND s.id = $2 AND h.id = $3`, ownerID, id, entryID))
	if err != nil {
		return nil, fmt.Errorf("get sketchboard history error: %w", err)
	}
	entry.Content = &thunderdome.SketchboardContent{Background: color, Elements: stacked(elements)}

	return entry, nil
}

// restore makes a board what wanted gives, as a change of its own
func (s *Service) restore(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string,
	wanted func(tx *sql.Tx, background string) (map[string]*thunderdome.SketchElement, string, error),
) (*thunderdome.SketchboardRestored, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("restore sketchboard error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	background, revision, err := held(ctx, tx, column, ownerID, id)
	if err != nil {
		return nil, err
	}
	now, err := elementsByID(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	then, color, err := wanted(tx, background)
	if err != nil {
		return nil, err
	}

	restored := &thunderdome.SketchboardRestored{Revision: revision, Change: thunderdome.SketchboardChange{
		Upsert: make([]*thunderdome.SketchElement, 0), Remove: make([]string, 0),
	}}
	for elementID := range now {
		if then[elementID] == nil {
			restored.Change.Remove = append(restored.Change.Remove, elementID)
		}
	}
	for _, element := range stacked(then) {
		before, _ := json.Marshal(now[element.ID])
		after, err := json.Marshal(element)
		if err != nil {
			return nil, fmt.Errorf("encode sketchboard element error: %w", err)
		}
		if string(before) != string(after) {
			restored.Change.Upsert = append(restored.Change.Upsert, element)
		}
	}
	var was *string
	if color != background {
		was, restored.Background = &background, &color
	}
	if len(restored.Change.Upsert)+len(restored.Change.Remove) == 0 && was == nil {
		return restored, nil
	}

	previous, removed, err := earlier(ctx, tx, id, restored.Change)
	if err != nil {
		return nil, err
	}
	if len(restored.Change.Remove) > 0 {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.sketchboard_element WHERE sketchboard_id = $1 AND id = ANY($2)`,
			id, restored.Change.Remove); err != nil {
			return nil, fmt.Errorf("restore sketchboard error: %w", err)
		}
	}
	if err := upsert(ctx, tx, id, restored.Change.Upsert); err != nil {
		return nil, err
	}
	if err := tx.QueryRowContext(ctx,
		`UPDATE thunderdome.sketchboard SET background = $2, revision = revision + 1, updated_by = $3, updated_at = NOW(),
			element_count = $4 WHERE id = $1 RETURNING revision`, id, color, userID, len(then),
	).Scan(&restored.Revision); err != nil {
		return nil, fmt.Errorf("restore sketchboard error: %w", err)
	}
	if err := record(ctx, tx, id, userID, thunderdome.SketchboardHistoryRestored, previous, removed, was); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("restore sketchboard error: %w", err)
	}

	return restored, nil
}

// RestoreSketchboardHistory makes a board what it was after an entry of its history
func (s *Service) RestoreSketchboardHistory(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string, entryID string,
) (*thunderdome.SketchboardRestored, error) {
	return s.restore(ctx, scope, id, userID,
		func(tx *sql.Tx, background string) (map[string]*thunderdome.SketchElement, string, error) {
			return asOf(ctx, tx, id, background, entryID)
		})
}
