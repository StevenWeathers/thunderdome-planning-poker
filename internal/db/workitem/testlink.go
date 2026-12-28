package workitem

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ListTestCaseItems gets the work items a test case is linked to, by key
func (s *Service) ListTestCaseItems(ctx context.Context, projectID string, caseID string,
) ([]*thunderdome.TestLinkedItem, error) {
	if err := ensureTestCase(ctx, s.DB, projectID, caseID); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT i.id, COALESCE(i.item_key, ''), i.title FROM thunderdome.test_case_item l
		JOIN thunderdome.project_item i ON i.id = l.item_id
		WHERE l.case_id = $1 AND i.project_id = $2
		ORDER BY i.item_key, i.id`,
		caseID, projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("list test case items error: %w", err)
	}
	defer rows.Close()

	items := make([]*thunderdome.TestLinkedItem, 0)
	for rows.Next() {
		item := &thunderdome.TestLinkedItem{}
		if err := rows.Scan(&item.ID, &item.Key, &item.Title); err != nil {
			return nil, fmt.Errorf("scan test case item error: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list test case items error: %w", err)
	}

	return items, nil
}

// ListItemTestCases gets the test cases linked to a work item, by title
func (s *Service) ListItemTestCases(ctx context.Context, projectID string, itemID string,
) ([]*thunderdome.TestCaseSummary, error) {
	if err := ensureItem(ctx, s.DB, projectID, itemID); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+testCaseSummaryColumns+` FROM thunderdome.test_case_item l
		JOIN thunderdome.test_case c ON c.id = l.case_id
		WHERE l.item_id = $1 AND c.project_id = $2
		ORDER BY lower(c.title), c.created_at, c.id`,
		itemID, projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("list item test cases error: %w", err)
	}
	defer rows.Close()

	cases := make([]*thunderdome.TestCaseSummary, 0)
	for rows.Next() {
		c := &thunderdome.TestCaseSummary{}
		if err := scanTestCaseSummary(rows, c); err != nil {
			return nil, fmt.Errorf("scan item test case error: %w", err)
		}
		cases = append(cases, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item test cases error: %w", err)
	}

	return cases, nil
}

// LinkTestCaseItem links a test case to a work item of its project. One already linked stays as it is.
func (s *Service) LinkTestCaseItem(ctx context.Context, projectID string, caseID string, itemID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureTestCase(ctx, tx, projectID, caseID); err != nil {
			return err
		}
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.test_case_item (case_id, item_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			caseID, itemID,
		); err != nil {
			return fmt.Errorf("link test case item error: %w", err)
		}

		return nil
	})
}

// UnlinkTestCaseItem takes a work item off a test case
func (s *Service) UnlinkTestCaseItem(ctx context.Context, projectID string, caseID string, itemID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureTestCase(ctx, tx, projectID, caseID); err != nil {
			return err
		}

		return requireRow(tx.ExecContext(ctx,
			`DELETE FROM thunderdome.test_case_item WHERE case_id = $1 AND item_id = $2`, caseID, itemID,
		))(thunderdome.ErrItemNotFound, "unlink test case item")
	})
}
