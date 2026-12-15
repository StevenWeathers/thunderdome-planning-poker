package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const checklistColumns = `id, item_id, text, checked, position, created_at, COALESCE(criterion_id::text, '')`

func scanChecklistEntry(row interface{ Scan(dest ...any) error }) (*thunderdome.ItemChecklistEntry, error) {
	e := &thunderdome.ItemChecklistEntry{}
	if err := row.Scan(&e.ID, &e.ItemID, &e.Text, &e.Checked, &e.Position, &e.CreatedAt, &e.CriterionID); err != nil {
		return nil, err
	}

	return e, nil
}

// recordChecklist adds a change of the checklist to an item's history, and brings the counts kept on the item up to
// date. Checking an entry is history but tells nobody.
func recordChecklist(ctx context.Context, tx *sql.Tx, itemID string, userID string, field string, from bool,
	entry *thunderdome.ItemChecklistEntry,
) error {
	value := []thunderdome.ItemHistoryValue{{ID: entry.ID, Name: entry.Text}}
	var before, after []thunderdome.ItemHistoryValue
	if from {
		before = value
	} else {
		after = value
	}
	if err := addHistory(ctx, tx, itemID, userID, field, before, after); err != nil {
		return err
	}

	return syncChecklistCounts(ctx, tx, itemID)
}

// syncChecklistCounts counts an item's entries again, and marks the item changed
func syncChecklistCounts(ctx context.Context, tx *sql.Tx, itemID string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET updated_at = NOW(),
			checklist_total = (SELECT COUNT(*) FROM thunderdome.project_item_checklist_entry WHERE item_id = $1),
			checklist_done = (SELECT COUNT(*) FROM thunderdome.project_item_checklist_entry
				WHERE item_id = $1 AND checked)
		WHERE id = $1`, itemID,
	); err != nil {
		return fmt.Errorf("count item checklist error: %w", err)
	}

	return nil
}

func listChecklist(ctx context.Context, q querier, itemID string) ([]*thunderdome.ItemChecklistEntry, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT `+checklistColumns+` FROM thunderdome.project_item_checklist_entry
		WHERE item_id = $1 ORDER BY position, created_at, id`, itemID)
	if err != nil {
		return nil, fmt.Errorf("list item checklist error: %w", err)
	}
	defer rows.Close()

	entries := make([]*thunderdome.ItemChecklistEntry, 0)
	for rows.Next() {
		e, err := scanChecklistEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("scan item checklist entry error: %w", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item checklist error: %w", err)
	}

	return entries, nil
}

// ListItemChecklist gets an item's checklist in order
func (s *Service) ListItemChecklist(ctx context.Context, projectID string, itemID string,
) ([]*thunderdome.ItemChecklistEntry, error) {
	if err := ensureItem(ctx, s.DB, projectID, itemID); err != nil {
		return nil, err
	}

	return listChecklist(ctx, s.DB, itemID)
}

// AddItemChecklistEntries adds entries, whose text has been checked, to the end of an item's checklist
func (s *Service) AddItemChecklistEntries(ctx context.Context, projectID string, itemID string, userID string,
	texts []string,
) ([]*thunderdome.ItemChecklistEntry, error) {
	added := make([]*thunderdome.ItemChecklistEntry, 0, len(texts))
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		// the project lock keeps simultaneous additions from passing the limit together
		var count, next int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*), COALESCE(MAX(position) + 1, 0) FROM thunderdome.project_item_checklist_entry
			WHERE item_id = $1`, itemID,
		).Scan(&count, &next); err != nil {
			return fmt.Errorf("count item checklist error: %w", err)
		}
		if count+len(texts) > thunderdome.ItemChecklistMaxPerItem {
			return thunderdome.ErrChecklistLimitReached
		}

		for index, text := range texts {
			entry, err := scanChecklistEntry(tx.QueryRowContext(ctx,
				`INSERT INTO thunderdome.project_item_checklist_entry (project_id, item_id, text, position)
				VALUES ($1, $2, $3, $4) RETURNING `+checklistColumns, projectID, itemID, text, next+index))
			if err != nil {
				return fmt.Errorf("create item checklist entry error: %w", err)
			}
			added = append(added, entry)
			if err := recordChecklist(ctx, tx, itemID, userID, thunderdome.ItemHistoryChecklist, false, entry); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return added, nil
}

// UpdateItemChecklistEntry changes an entry's text, whether it is checked, or its place in the checklist
func (s *Service) UpdateItemChecklistEntry(ctx context.Context, projectID string, itemID string, entryID string,
	userID string, patch thunderdome.ItemChecklistEntryPatch,
) (*thunderdome.ItemChecklistEntry, error) {
	var updated *thunderdome.ItemChecklistEntry
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		entry, err := scanChecklistEntry(tx.QueryRowContext(ctx,
			`SELECT `+checklistColumns+` FROM thunderdome.project_item_checklist_entry
			WHERE id = $1 AND item_id = $2 AND project_id = $3 FOR UPDATE`, entryID, itemID, projectID))
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrChecklistEntryNotFound
		}
		if err != nil {
			return fmt.Errorf("get item checklist entry error: %w", err)
		}

		if patch.Text != nil && *patch.Text != entry.Text {
			if err := ensureNotDefinition(ctx, tx, entryID); err != nil {
				return err
			}
			// history keeps what an entry was said to be, so it reads as one entry replaced by another
			if err := recordChecklist(ctx, tx, itemID, userID, thunderdome.ItemHistoryChecklist, true, entry); err != nil {
				return err
			}
			entry.Text = *patch.Text
			if err := recordChecklist(ctx, tx, itemID, userID, thunderdome.ItemHistoryChecklist, false, entry); err != nil {
				return err
			}
		}
		if patch.Checked != nil && *patch.Checked != entry.Checked {
			entry.Checked = *patch.Checked
			// checked has the entry as what it became, unchecked as what it was
			if err := recordChecklist(ctx, tx, itemID, userID, thunderdome.ItemHistoryChecklistChecked,
				!entry.Checked, entry); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item_checklist_entry SET text = $2, checked = $3 WHERE id = $1`,
			entryID, entry.Text, entry.Checked,
		); err != nil {
			return fmt.Errorf("update item checklist entry error: %w", err)
		}
		if err := syncChecklistCounts(ctx, tx, itemID); err != nil {
			return err
		}

		if patch.Position != nil {
			if err := moveChecklistEntry(ctx, tx, itemID, entryID, *patch.Position); err != nil {
				return err
			}
		}

		updated, err = scanChecklistEntry(tx.QueryRowContext(ctx,
			`SELECT `+checklistColumns+` FROM thunderdome.project_item_checklist_entry WHERE id = $1`, entryID))
		if err != nil {
			return fmt.Errorf("get item checklist entry error: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

// moveChecklistEntry puts an entry at a place in its item's checklist, which is the last one if there is no such place
func moveChecklistEntry(ctx context.Context, tx *sql.Tx, itemID string, entryID string, position int) error {
	entries, err := listChecklist(ctx, tx, itemID)
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.ID != entryID {
			ids = append(ids, e.ID)
		}
	}
	position = max(0, min(position, len(ids)))
	ids = append(ids[:position], append([]string{entryID}, ids[position:]...)...)

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item_checklist_entry e SET position = o.position - 1
		FROM unnest($1::text[]) WITH ORDINALITY AS o(id, position) WHERE e.id = o.id::uuid AND e.item_id = $2`,
		ids, itemID,
	); err != nil {
		return fmt.Errorf("move item checklist entry error: %w", err)
	}

	return nil
}

// removeChecklistEntry deletes an entry of an item, which is recorded in the item's history
func removeChecklistEntry(ctx context.Context, tx *sql.Tx, projectID string, itemID string, entryID string,
	userID string,
) error {
	entry, err := scanChecklistEntry(tx.QueryRowContext(ctx,
		`DELETE FROM thunderdome.project_item_checklist_entry WHERE id = $1 AND item_id = $2 AND project_id = $3
		RETURNING `+checklistColumns, entryID, itemID, projectID))
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrChecklistEntryNotFound
	}
	if err != nil {
		return fmt.Errorf("delete item checklist entry error: %w", err)
	}

	return recordChecklist(ctx, tx, itemID, userID, thunderdome.ItemHistoryChecklist, true, entry)
}

// DeleteItemChecklistEntry removes an entry from an item's checklist
func (s *Service) DeleteItemChecklistEntry(ctx context.Context, projectID string, itemID string, entryID string,
	userID string,
) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		if err := ensureNotDefinition(ctx, tx, entryID); err != nil {
			return err
		}

		return removeChecklistEntry(ctx, tx, projectID, itemID, entryID, userID)
	})
}

// ConvertItemChecklistEntry turns an entry into a sub-item with its text as title, of the first type offered one level
// below the item, and removes the entry
func (s *Service) ConvertItemChecklistEntry(ctx context.Context, projectID string, itemID string, entryID string,
	userID string,
) (*thunderdome.Item, error) {
	var createdID string
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		var text string
		err := tx.QueryRowContext(ctx,
			`SELECT text FROM thunderdome.project_item_checklist_entry
			WHERE id = $1 AND item_id = $2 AND project_id = $3 FOR UPDATE`, entryID, itemID, projectID,
		).Scan(&text)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrChecklistEntryNotFound
		}
		if err != nil {
			return fmt.Errorf("get item checklist entry error: %w", err)
		}

		if err := ensureNotDefinition(ctx, tx, entryID); err != nil {
			return err
		}

		var level int
		if err := tx.QueryRowContext(ctx,
			`SELECT t.hierarchy_level FROM thunderdome.project_item i JOIN thunderdome.item_type t ON t.id = i.type_id
			WHERE i.id = $1`, itemID,
		).Scan(&level); err != nil {
			return fmt.Errorf("get item level error: %w", err)
		}
		lookups, err := s.projectLookups(ctx, tx, projectID)
		if err != nil {
			return err
		}
		var typeID string
		for _, entry := range lookups.Types {
			if !entry.Hidden && entry.HierarchyLevel == level+1 {
				typeID = entry.ID
				break
			}
		}
		if typeID == "" {
			return thunderdome.ErrChecklistNoSubItemType
		}

		createdID, err = s.createItem(ctx, tx, projectID, userID,
			thunderdome.ItemInput{Title: text, TypeID: typeID, ParentID: itemID})
		if err != nil {
			return err
		}

		return removeChecklistEntry(ctx, tx, projectID, itemID, entryID, userID)
	})
	if err != nil {
		return nil, err
	}

	return s.GetItem(ctx, projectID, createdID)
}

// copyChecklist gives an item the entries of another, unchecked
func copyChecklist(ctx context.Context, tx *sql.Tx, projectID string, fromItemID string, toItemID string) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_checklist_entry (project_id, item_id, text, position)
		SELECT $1, $3, text, position FROM thunderdome.project_item_checklist_entry
		WHERE item_id = $2 AND project_id = $1`, projectID, fromItemID, toItemID,
	); err != nil {
		return fmt.Errorf("copy item checklist error: %w", err)
	}

	return syncChecklistCounts(ctx, tx, toItemID)
}
