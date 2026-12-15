package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const criterionColumns = `id, kind, COALESCE(type_id::text, ''), text, position`

func scanCriterion(row interface{ Scan(dest ...any) error }) (*thunderdome.DefinitionCriterion, error) {
	c := &thunderdome.DefinitionCriterion{}
	if err := row.Scan(&c.ID, &c.Kind, &c.TypeID, &c.Text, &c.Position); err != nil {
		return nil, err
	}

	return c, nil
}

func listCriteria(ctx context.Context, q querier, projectID string) ([]*thunderdome.DefinitionCriterion, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT `+criterionColumns+` FROM thunderdome.project_definition_criterion
		WHERE project_id = $1 ORDER BY kind DESC, position, created_at, id`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list definition criteria error: %w", err)
	}
	defer rows.Close()

	criteria := make([]*thunderdome.DefinitionCriterion, 0)
	for rows.Next() {
		c, err := scanCriterion(rows)
		if err != nil {
			return nil, fmt.Errorf("scan definition criterion error: %w", err)
		}
		criteria = append(criteria, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list definition criteria error: %w", err)
	}

	return criteria, nil
}

func listDefinitionRules(ctx context.Context, q querier, projectID string) ([]*thunderdome.DefinitionRule, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT kind, COALESCE(status_id::text, ''), mode FROM thunderdome.project_definition_rule
		WHERE project_id = $1 ORDER BY kind DESC, status_id`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list definition rules error: %w", err)
	}
	defer rows.Close()

	rules := make([]*thunderdome.DefinitionRule, 0)
	for rows.Next() {
		r := &thunderdome.DefinitionRule{}
		if err := rows.Scan(&r.Kind, &r.StatusID, &r.Mode); err != nil {
			return nil, fmt.Errorf("scan definition rule error: %w", err)
		}
		rules = append(rules, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list definition rules error: %w", err)
	}

	return rules, nil
}

// GetProjectDefinition gets the criteria of a project's definitions of done and ready, and the rules they are held to
func (s *Service) GetProjectDefinition(ctx context.Context, projectID string) (*thunderdome.ProjectDefinition, error) {
	var found string
	if err := s.DB.QueryRowContext(ctx, `SELECT id FROM thunderdome.project WHERE id = $1`, projectID).Scan(&found); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, thunderdome.ErrProjectNotFound
		}

		return nil, fmt.Errorf("get project error: %w", err)
	}
	criteria, err := listCriteria(ctx, s.DB, projectID)
	if err != nil {
		return nil, err
	}
	rules, err := listDefinitionRules(ctx, s.DB, projectID)
	if err != nil {
		return nil, err
	}

	return &thunderdome.ProjectDefinition{Criteria: criteria, Rules: rules}, nil
}

// openItemEntries are the checklist entries of a criterion on the items that aren't done, whose changes the
// definition passes on to
func openItemEntries(ctx context.Context, tx *sql.Tx, projectID string, criterionID string,
) ([]*thunderdome.ItemChecklistEntry, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT e.id, e.item_id, e.text, e.checked, e.position, e.created_at, COALESCE(e.criterion_id::text, '')
		FROM thunderdome.project_item_checklist_entry e
		JOIN thunderdome.project_item i ON i.id = e.item_id AND i.archived_at IS NULL
		JOIN thunderdome.item_status s ON s.id = i.status_id AND s.category <> $3
		WHERE e.criterion_id = $1 AND e.project_id = $2 ORDER BY e.item_id, e.position FOR UPDATE OF e`,
		criterionID, projectID, thunderdome.ItemCategoryDone)
	if err != nil {
		return nil, fmt.Errorf("list criterion entries error: %w", err)
	}
	defer rows.Close()

	entries := make([]*thunderdome.ItemChecklistEntry, 0)
	for rows.Next() {
		e, err := scanChecklistEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("scan criterion entry error: %w", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list criterion entries error: %w", err)
	}

	return entries, nil
}

// CreateDefinitionCriterion adds a criterion to the end of its definition, and to the checklists of the items not yet
// done that it applies to. The input must be normalized.
func (s *Service) CreateDefinitionCriterion(ctx context.Context, projectID string, userID string,
	input thunderdome.DefinitionCriterionInput,
) (*thunderdome.DefinitionCriterion, error) {
	var created *thunderdome.DefinitionCriterion
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if input.TypeID != "" {
			lookups, err := s.projectLookups(ctx, tx, projectID)
			if err != nil {
				return err
			}
			if findEntry(lookups.Types, input.TypeID) == nil {
				return thunderdome.ErrDefinitionInvalid
			}
		}

		var count, next int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*), COALESCE(MAX(position) + 1, 0) FROM thunderdome.project_definition_criterion
			WHERE project_id = $1 AND kind = $2`, projectID, input.Kind,
		).Scan(&count, &next); err != nil {
			return fmt.Errorf("count definition criteria error: %w", err)
		}
		if count >= thunderdome.DefinitionMaxCriteria {
			return thunderdome.ErrDefinitionLimitReached
		}

		c, err := scanCriterion(tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_definition_criterion (project_id, kind, type_id, text, position)
			VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5) RETURNING `+criterionColumns,
			projectID, input.Kind, input.TypeID, input.Text, next))
		if err != nil {
			return fmt.Errorf("create definition criterion error: %w", err)
		}
		created = c

		rows, err := tx.QueryContext(ctx,
			`INSERT INTO thunderdome.project_item_checklist_entry (project_id, item_id, text, position, criterion_id)
			SELECT $1, i.id, $2, COALESCE((SELECT MAX(e.position) + 1 FROM thunderdome.project_item_checklist_entry e
				WHERE e.item_id = i.id), 0), $3
			FROM thunderdome.project_item i JOIN thunderdome.item_status s ON s.id = i.status_id
			WHERE i.project_id = $1 AND i.archived_at IS NULL AND s.category <> $5
				AND ($4 = '' OR i.type_id = NULLIF($4, '')::uuid)
			RETURNING `+checklistColumns, projectID, c.Text, c.ID, input.TypeID, thunderdome.ItemCategoryDone)
		if err != nil {
			return fmt.Errorf("add criterion to items error: %w", err)
		}
		defer rows.Close()
		var added []*thunderdome.ItemChecklistEntry
		for rows.Next() {
			e, err := scanChecklistEntry(rows)
			if err != nil {
				return fmt.Errorf("scan criterion entry error: %w", err)
			}
			added = append(added, e)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("add criterion to items error: %w", err)
		}
		rows.Close()

		for _, e := range added {
			if err := recordChecklist(ctx, tx, e.ItemID, userID, thunderdome.ItemHistoryChecklist, false, e); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

// UpdateDefinitionCriterion changes the text of a criterion, and of its entries on the items not yet done. The text
// must be normalized.
func (s *Service) UpdateDefinitionCriterion(ctx context.Context, projectID string, criterionID string, userID string,
	text string,
) (*thunderdome.DefinitionCriterion, error) {
	var updated *thunderdome.DefinitionCriterion
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		c, err := scanCriterion(tx.QueryRowContext(ctx,
			`UPDATE thunderdome.project_definition_criterion SET text = $3 WHERE id = $1 AND project_id = $2
			RETURNING `+criterionColumns, criterionID, projectID, text))
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrDefinitionCriterionNotFound
		}
		if err != nil {
			return fmt.Errorf("update definition criterion error: %w", err)
		}
		updated = c

		entries, err := openItemEntries(ctx, tx, projectID, criterionID)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if e.Text == text {
				continue
			}
			if err := recordChecklist(ctx, tx, e.ItemID, userID, thunderdome.ItemHistoryChecklist, true, e); err != nil {
				return err
			}
			e.Text = text
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.project_item_checklist_entry SET text = $2 WHERE id = $1`, e.ID, text,
			); err != nil {
				return fmt.Errorf("update criterion entry error: %w", err)
			}
			if err := recordChecklist(ctx, tx, e.ItemID, userID, thunderdome.ItemHistoryChecklist, false, e); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

// DeleteDefinitionCriterion removes a criterion, and its entries from the items not yet done. Finished items keep
// theirs as entries of their own, as they were when the work was done.
func (s *Service) DeleteDefinitionCriterion(ctx context.Context, projectID string, criterionID string, userID string,
) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var found string
		err := tx.QueryRowContext(ctx,
			`SELECT id FROM thunderdome.project_definition_criterion WHERE id = $1 AND project_id = $2 FOR UPDATE`,
			criterionID, projectID,
		).Scan(&found)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrDefinitionCriterionNotFound
		}
		if err != nil {
			return fmt.Errorf("get definition criterion error: %w", err)
		}

		entries, err := openItemEntries(ctx, tx, projectID, criterionID)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := removeChecklistEntry(ctx, tx, projectID, e.ItemID, e.ID, userID); err != nil {
				return err
			}
		}

		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_definition_criterion WHERE id = $1`, criterionID,
		); err != nil {
			return fmt.Errorf("delete definition criterion error: %w", err)
		}

		return nil
	})
}

// SetDefinitionRules replaces the rules of a project. The rules must be normalized.
func (s *Service) SetDefinitionRules(ctx context.Context, projectID string, rules []*thunderdome.DefinitionRule) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		lookups, err := s.projectLookups(ctx, tx, projectID)
		if err != nil {
			return err
		}
		for _, r := range rules {
			if r.Kind == thunderdome.DefinitionDone && findEntry(lookups.Statuses, r.StatusID) == nil {
				return thunderdome.ErrDefinitionInvalid
			}
		}

		return setDefinitionRules(ctx, tx, projectID, rules)
	})
}

func setDefinitionRules(ctx context.Context, tx *sql.Tx, projectID string, rules []*thunderdome.DefinitionRule) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_definition_rule WHERE project_id = $1`, projectID,
	); err != nil {
		return fmt.Errorf("clear definition rules error: %w", err)
	}
	for _, r := range rules {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_definition_rule (project_id, kind, status_id, mode)
			VALUES ($1, $2, NULLIF($3, '')::uuid, $4)`, projectID, r.Kind, r.StatusID, r.Mode,
		); err != nil {
			return fmt.Errorf("create definition rule error: %w", err)
		}
	}

	return nil
}

// addDefinitionEntries gives an item just made the criteria that apply to its type, unticked, after any entries it
// has already
func addDefinitionEntries(ctx context.Context, tx *sql.Tx, projectID string, itemID string, typeID string) error {
	res, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_checklist_entry (project_id, item_id, text, position, criterion_id)
		SELECT $1, $2, c.text, COALESCE((SELECT MAX(e.position) + 1 FROM thunderdome.project_item_checklist_entry e
			WHERE e.item_id = $2), 0) + ROW_NUMBER() OVER (ORDER BY c.kind DESC, c.position, c.created_at, c.id) - 1, c.id
		FROM thunderdome.project_definition_criterion c
		WHERE c.project_id = $1 AND (c.type_id IS NULL OR c.type_id = $3) AND NOT EXISTS (
			SELECT 1 FROM thunderdome.project_item i JOIN thunderdome.item_status s ON s.id = i.status_id
			WHERE i.id = $2 AND s.category = $4)`, projectID, itemID, typeID, thunderdome.ItemCategoryDone)
	if err != nil {
		return fmt.Errorf("add definition entries error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil
	}

	return syncChecklistCounts(ctx, tx, itemID)
}

// definitionUnticked counts the entries of the items that come from criteria of the definition and aren't ticked
func definitionUnticked(ctx context.Context, tx *sql.Tx, kind string, itemIDs ...string) (int, error) {
	var unticked int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.project_item_checklist_entry e
		JOIN thunderdome.project_definition_criterion c ON c.id = e.criterion_id
		WHERE e.item_id = ANY($1::uuid[]) AND c.kind = $2 AND NOT e.checked`, itemIDs, kind,
	).Scan(&unticked); err != nil {
		return 0, fmt.Errorf("count unticked criteria error: %w", err)
	}

	return unticked, nil
}

// checkDefinitionDone confirms an item may enter the status: a rule of the project for it holds the item to its
// definition of done, unless the request goes past the rule, as far as its mode lets it
func checkDefinitionDone(ctx context.Context, tx *sql.Tx, projectID string, itemID string, statusID string) error {
	var mode string
	err := tx.QueryRowContext(ctx,
		`SELECT mode FROM thunderdome.project_definition_rule WHERE project_id = $1 AND kind = $2 AND status_id = $3`,
		projectID, thunderdome.DefinitionDone, statusID,
	).Scan(&mode)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("get definition rule error: %w", err)
	}

	return checkDefinitionRule(ctx, tx, thunderdome.DefinitionDone, mode, itemID)
}

// checkDefinitionReady confirms the items may enter a sprint, which a rule of the project can hold to its definition
// of ready
func checkDefinitionReady(ctx context.Context, tx *sql.Tx, projectID string, itemIDs ...string) error {
	var mode string
	err := tx.QueryRowContext(ctx,
		`SELECT mode FROM thunderdome.project_definition_rule WHERE project_id = $1 AND kind = $2 AND status_id IS NULL`,
		projectID, thunderdome.DefinitionReady,
	).Scan(&mode)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("get definition rule error: %w", err)
	}

	return checkDefinitionRule(ctx, tx, thunderdome.DefinitionReady, mode, itemIDs...)
}

func checkDefinitionRule(ctx context.Context, tx *sql.Tx, kind string, mode string, itemIDs ...string) error {
	unticked, err := definitionUnticked(ctx, tx, kind, itemIDs...)
	if err != nil || unticked == 0 {
		return err
	}
	if thunderdome.DefinitionOverrideFrom(ctx).Allows(mode) {
		return nil
	}

	return &thunderdome.DefinitionUnmetError{Kind: kind, Mode: mode, Unticked: unticked}
}

// ensureNotDefinition fails for an entry that comes from a criterion, which only the project's settings change
func ensureNotDefinition(ctx context.Context, tx *sql.Tx, entryID string) error {
	var fromCriterion bool
	err := tx.QueryRowContext(ctx,
		`SELECT criterion_id IS NOT NULL FROM thunderdome.project_item_checklist_entry WHERE id = $1`, entryID,
	).Scan(&fromCriterion)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("get item checklist entry error: %w", err)
	}
	if fromCriterion {
		return thunderdome.ErrChecklistEntryFromDefinition
	}

	return nil
}
