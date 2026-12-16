package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const acceptanceColumns = `c.id, c.item_id, c.text, c.given, c.when_text, c.then_text, c.met, c.met_by,
	COALESCE(u.name, ''), c.met_at, c.position, c.created_at`

const acceptanceTables = `FROM thunderdome.project_item_acceptance_criterion c LEFT JOIN thunderdome.users u ON u.id = c.met_by`

func scanAcceptance(row interface{ Scan(dest ...any) error }) (*thunderdome.ItemAcceptanceCriterion, error) {
	c := &thunderdome.ItemAcceptanceCriterion{}
	var metBy sql.NullString
	if err := row.Scan(&c.ID, &c.ItemID, &c.Text, &c.Given, &c.When, &c.Then, &c.Met, &metBy, &c.MetByName, &c.MetAt,
		&c.Position, &c.CreatedAt); err != nil {
		return nil, err
	}
	if metBy.Valid {
		c.MetBy = &metBy.String
	}

	return c, nil
}

// recordAcceptance adds a change of the criteria to an item's history, and brings the counts kept on the item up to
// date
func recordAcceptance(ctx context.Context, tx *sql.Tx, itemID string, userID string, field string, from bool,
	criterion *thunderdome.ItemAcceptanceCriterion,
) error {
	value := []thunderdome.ItemHistoryValue{{ID: criterion.ID, Name: criterion.Text}}
	var before, after []thunderdome.ItemHistoryValue
	if from {
		before = value
	} else {
		after = value
	}
	if err := addHistory(ctx, tx, itemID, userID, field, before, after); err != nil {
		return err
	}

	return syncAcceptanceCounts(ctx, tx, itemID)
}

// syncAcceptanceCounts counts an item's criteria again, and marks the item changed
func syncAcceptanceCounts(ctx context.Context, tx *sql.Tx, itemID string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET updated_at = NOW(),
			acceptance_total = (SELECT COUNT(*) FROM thunderdome.project_item_acceptance_criterion WHERE item_id = $1),
			acceptance_met = (SELECT COUNT(*) FROM thunderdome.project_item_acceptance_criterion WHERE item_id = $1 AND met)
		WHERE id = $1`, itemID,
	); err != nil {
		return fmt.Errorf("count item criteria error: %w", err)
	}

	return nil
}

func listAcceptance(ctx context.Context, q querier, itemID string) ([]*thunderdome.ItemAcceptanceCriterion, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT `+acceptanceColumns+` `+acceptanceTables+`
		WHERE c.item_id = $1 ORDER BY c.position, c.created_at, c.id`, itemID)
	if err != nil {
		return nil, fmt.Errorf("list item criteria error: %w", err)
	}
	defer rows.Close()

	criteria := make([]*thunderdome.ItemAcceptanceCriterion, 0)
	for rows.Next() {
		c, err := scanAcceptance(rows)
		if err != nil {
			return nil, fmt.Errorf("scan item criterion error: %w", err)
		}
		criteria = append(criteria, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item criteria error: %w", err)
	}

	return criteria, nil
}

func getAcceptance(ctx context.Context, q querier, criterionID string) (*thunderdome.ItemAcceptanceCriterion, error) {
	c, err := scanAcceptance(q.QueryRowContext(ctx,
		`SELECT `+acceptanceColumns+` `+acceptanceTables+` WHERE c.id = $1`, criterionID))
	if err != nil {
		return nil, fmt.Errorf("get item criterion error: %w", err)
	}

	return c, nil
}

// ListItemAcceptanceCriteria gets an item's acceptance criteria in order
func (s *Service) ListItemAcceptanceCriteria(ctx context.Context, projectID string, itemID string,
) ([]*thunderdome.ItemAcceptanceCriterion, error) {
	if err := ensureItem(ctx, s.DB, projectID, itemID); err != nil {
		return nil, err
	}

	return listAcceptance(ctx, s.DB, itemID)
}

// AddItemAcceptanceCriterion adds a criterion, which has been normalized, to the end of an item's acceptance criteria
func (s *Service) AddItemAcceptanceCriterion(ctx context.Context, projectID string, itemID string, userID string,
	input thunderdome.ItemAcceptanceCriterionInput,
) (*thunderdome.ItemAcceptanceCriterion, error) {
	var added *thunderdome.ItemAcceptanceCriterion
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		// the project lock keeps simultaneous additions from passing the limit together
		var count, next int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*), COALESCE(MAX(position) + 1, 0) FROM thunderdome.project_item_acceptance_criterion
			WHERE item_id = $1`, itemID,
		).Scan(&count, &next); err != nil {
			return fmt.Errorf("count item criteria error: %w", err)
		}
		if count >= thunderdome.ItemAcceptanceMaxPerItem {
			return thunderdome.ErrAcceptanceLimitReached
		}

		var id string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_item_acceptance_criterion (project_id, item_id, text, given, when_text, then_text,
				position)
			VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			projectID, itemID, input.Text, input.Given, input.When, input.Then, next,
		).Scan(&id); err != nil {
			return fmt.Errorf("create item criterion error: %w", err)
		}
		criterion, err := getAcceptance(ctx, tx, id)
		if err != nil {
			return err
		}
		added = criterion

		return recordAcceptance(ctx, tx, itemID, userID, thunderdome.ItemHistoryAcceptance, false, criterion)
	})
	if err != nil {
		return nil, err
	}

	return added, nil
}

// UpdateItemAcceptanceCriterion changes a criterion's text or steps, whether it is met, or its place among the item's criteria.
// Meeting it records who did and when.
func (s *Service) UpdateItemAcceptanceCriterion(ctx context.Context, projectID string, itemID string, criterionID string,
	userID string, patch thunderdome.ItemAcceptanceCriterionPatch,
) (*thunderdome.ItemAcceptanceCriterion, error) {
	var updated *thunderdome.ItemAcceptanceCriterion
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		var locked string
		err := tx.QueryRowContext(ctx,
			`SELECT id FROM thunderdome.project_item_acceptance_criterion
			WHERE id = $1 AND item_id = $2 AND project_id = $3 FOR UPDATE`, criterionID, itemID, projectID,
		).Scan(&locked)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrAcceptanceCriterionNotFound
		}
		if err != nil {
			return fmt.Errorf("lock item criterion error: %w", err)
		}
		criterion, err := getAcceptance(ctx, tx, criterionID)
		if err != nil {
			return err
		}

		if patch.Text != nil && *patch.Text != criterion.Text {
			// history keeps what a criterion was said to be, so it reads as one replaced by another
			if err := recordAcceptance(ctx, tx, itemID, userID, thunderdome.ItemHistoryAcceptance, true, criterion); err != nil {
				return err
			}
			criterion.Text = *patch.Text
			if err := recordAcceptance(ctx, tx, itemID, userID, thunderdome.ItemHistoryAcceptance, false, criterion); err != nil {
				return err
			}
		}
		if patch.Given != nil {
			criterion.Given = *patch.Given
		}
		if patch.When != nil {
			criterion.When = *patch.When
		}
		if patch.Then != nil {
			criterion.Then = *patch.Then
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item_acceptance_criterion SET text = $2, given = $3, when_text = $4, then_text = $5
			WHERE id = $1`, criterionID, criterion.Text, criterion.Given, criterion.When, criterion.Then,
		); err != nil {
			return fmt.Errorf("update item criterion error: %w", err)
		}

		if patch.Met != nil && *patch.Met != criterion.Met {
			criterion.Met = *patch.Met
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.project_item_acceptance_criterion
				SET met = $2, met_by = CASE WHEN $2 THEN $3::uuid END, met_at = CASE WHEN $2 THEN NOW() END
				WHERE id = $1`, criterionID, criterion.Met, userID,
			); err != nil {
				return fmt.Errorf("update item criterion error: %w", err)
			}
			// met has the criterion as what it became, set back as what it was
			if err := recordAcceptance(ctx, tx, itemID, userID, thunderdome.ItemHistoryAcceptanceMet, !criterion.Met,
				criterion); err != nil {
				return err
			}
		}
		if err := syncAcceptanceCounts(ctx, tx, itemID); err != nil {
			return err
		}

		if patch.Position != nil {
			if err := moveAcceptance(ctx, tx, itemID, criterionID, *patch.Position); err != nil {
				return err
			}
		}

		updated, err = getAcceptance(ctx, tx, criterionID)

		return err
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

// moveAcceptance puts a criterion at a place among its item's, which is the last one if there is no such place
func moveAcceptance(ctx context.Context, tx *sql.Tx, itemID string, criterionID string, position int) error {
	criteria, err := listAcceptance(ctx, tx, itemID)
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(criteria))
	for _, c := range criteria {
		if c.ID != criterionID {
			ids = append(ids, c.ID)
		}
	}
	position = max(0, min(position, len(ids)))
	ids = append(ids[:position], append([]string{criterionID}, ids[position:]...)...)

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item_acceptance_criterion c SET position = o.position - 1
		FROM unnest($1::text[]) WITH ORDINALITY AS o(id, position) WHERE c.id = o.id::uuid AND c.item_id = $2`,
		ids, itemID,
	); err != nil {
		return fmt.Errorf("move item criterion error: %w", err)
	}

	return nil
}

// DeleteItemAcceptanceCriterion removes a criterion from an item, which is recorded in the item's history
func (s *Service) DeleteItemAcceptanceCriterion(ctx context.Context, projectID string, itemID string, criterionID string,
	userID string,
) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		var id string
		err := tx.QueryRowContext(ctx,
			`SELECT id FROM thunderdome.project_item_acceptance_criterion
			WHERE id = $1 AND item_id = $2 AND project_id = $3 FOR UPDATE`, criterionID, itemID, projectID,
		).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrAcceptanceCriterionNotFound
		}
		if err != nil {
			return fmt.Errorf("get item criterion error: %w", err)
		}
		criterion, err := getAcceptance(ctx, tx, criterionID)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_item_acceptance_criterion WHERE id = $1`, criterionID,
		); err != nil {
			return fmt.Errorf("delete item criterion error: %w", err)
		}

		return recordAcceptance(ctx, tx, itemID, userID, thunderdome.ItemHistoryAcceptance, true, criterion)
	})
}

// copyAcceptance gives an item the criteria of another, none of them met
func copyAcceptance(ctx context.Context, tx *sql.Tx, projectID string, fromItemID string, toItemID string) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_acceptance_criterion (project_id, item_id, text, given, when_text, then_text, position)
		SELECT $1, $3, text, given, when_text, then_text, position FROM thunderdome.project_item_acceptance_criterion
		WHERE item_id = $2 AND project_id = $1`, projectID, fromItemID, toItemID,
	); err != nil {
		return fmt.Errorf("copy item criteria error: %w", err)
	}

	return syncAcceptanceCounts(ctx, tx, toItemID)
}

// createTemplateAcceptance gives an item just made the acceptance criteria of a template, none of them met
func createTemplateAcceptance(ctx context.Context, tx *sql.Tx, projectID string, itemID string, templateID string,
) error {
	if templateID == "" {
		return nil
	}

	var stored []byte
	err := tx.QueryRowContext(ctx,
		`SELECT acceptance_criteria FROM thunderdome.project_item_template WHERE project_id = $1 AND id = $2`,
		projectID, templateID,
	).Scan(&stored)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrItemTemplateNotFound
	}
	if err != nil {
		return fmt.Errorf("get item template error: %w", err)
	}
	var criteria []thunderdome.ItemAcceptanceCriterionInput
	if err := json.Unmarshal(stored, &criteria); err != nil {
		return fmt.Errorf("decode item template error: %w", err)
	}

	return insertAcceptance(ctx, tx, projectID, itemID, criteria)
}

// insertAcceptance adds criteria that have been normalized, none of them met, after those the item has
func insertAcceptance(ctx context.Context, tx *sql.Tx, projectID string, itemID string,
	criteria []thunderdome.ItemAcceptanceCriterionInput,
) error {
	if len(criteria) == 0 {
		return nil
	}

	var next int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(position) + 1, 0) FROM thunderdome.project_item_acceptance_criterion WHERE item_id = $1`, itemID,
	).Scan(&next); err != nil {
		return fmt.Errorf("count item criteria error: %w", err)
	}
	for index, c := range criteria {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_acceptance_criterion (project_id, item_id, text, given, when_text, then_text,
				position)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			projectID, itemID, c.Text, c.Given, c.When, c.Then, next+index,
		); err != nil {
			return fmt.Errorf("add item criteria error: %w", err)
		}
	}

	return syncAcceptanceCounts(ctx, tx, itemID)
}

// unmetAcceptanceCount counts the criteria of an item that aren't met
func unmetAcceptanceCount(ctx context.Context, q querier, itemID string) (int, error) {
	var unmet int
	if err := q.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.project_item_acceptance_criterion WHERE item_id = $1 AND NOT met`, itemID,
	).Scan(&unmet); err != nil {
		return 0, fmt.Errorf("count unmet criteria error: %w", err)
	}

	return unmet, nil
}

// encodeAcceptanceCriteria writes the criteria of a template as it keeps them
func encodeAcceptanceCriteria(criteria []thunderdome.ItemAcceptanceCriterionInput) (string, error) {
	if criteria == nil {
		criteria = []thunderdome.ItemAcceptanceCriterionInput{}
	}
	encoded, err := json.Marshal(criteria)
	if err != nil {
		return "", fmt.Errorf("encode acceptance criteria error: %w", err)
	}

	return string(encoded), nil
}
