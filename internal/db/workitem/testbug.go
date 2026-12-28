package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// failedResultCase is the case of a failed result of an open run, which bugs can be linked to
func failedResultCase(ctx context.Context, q querier, projectID string, runID string, resultID string,
) (string, error) {
	caseID, err := resultCase(ctx, q, projectID, runID, resultID)
	if err != nil {
		return "", err
	}
	var failed bool
	if err := q.QueryRowContext(ctx,
		`SELECT status = 'failed' FROM thunderdome.test_result WHERE id = $1`, resultID,
	).Scan(&failed); err != nil {
		return "", fmt.Errorf("find test result error: %w", err)
	}
	if !failed {
		return "", thunderdome.ErrTestResultInvalid
	}

	return caseID, nil
}

// LinkTestResultBug links a bug to a failed result, and relates it to the work items the result's case checks
func (s *Service) LinkTestResultBug(ctx context.Context, projectID string, runID string, resultID string,
	itemID string, userID string,
) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		caseID, err := failedResultCase(ctx, tx, projectID, runID, resultID)
		if err != nil {
			return err
		}
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.test_result_bug (result_id, item_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			resultID, itemID,
		); err != nil {
			return fmt.Errorf("link test result bug error: %w", err)
		}

		return relateBug(ctx, tx, projectID, caseID, itemID, userID)
	})
}

// relateBug relates a bug to each active work item of the case it isn't related to yet
func relateBug(ctx context.Context, tx *sql.Tx, projectID string, caseID string, bugID string, userID string) error {
	bug := linkEnd{projectID: projectID, id: bugID}
	if err := tx.QueryRowContext(ctx,
		`SELECT item_key FROM thunderdome.project_item WHERE id = $1`, bugID,
	).Scan(&bug.key); err != nil {
		return fmt.Errorf("find bug error: %w", err)
	}

	rows, err := tx.QueryContext(ctx,
		`SELECT i.id, i.item_key FROM thunderdome.test_case_item l
		JOIN thunderdome.project_item i ON i.id = l.item_id
		WHERE l.case_id = $1 AND i.id <> $2 AND i.archived_at IS NULL
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item_link pl WHERE pl.link_type = 'relates'
				AND (pl.source_item_id, pl.target_item_id) IN ((i.id, $2), ($2, i.id)))
		ORDER BY i.id`, caseID, bugID)
	if err != nil {
		return fmt.Errorf("list items to relate error: %w", err)
	}
	defer rows.Close()
	others := make([]linkEnd, 0)
	for rows.Next() {
		other := linkEnd{projectID: projectID}
		if err := rows.Scan(&other.id, &other.key); err != nil {
			return fmt.Errorf("scan item to relate error: %w", err)
		}
		others = append(others, other)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return fmt.Errorf("list items to relate error: %w", err)
	}

	for _, other := range others {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_link (source_item_id, target_item_id, link_type, created_by)
			VALUES ($1, $2, 'relates', NULLIF($3, '')::uuid)`, bug.id, other.id, userID,
		); err != nil {
			return fmt.Errorf("relate bug error: %w", err)
		}
		if err := recordBothEnds(ctx, tx, bug, other, linkRelates, userID, true); err != nil {
			return err
		}
	}

	return nil
}

// UnlinkTestResultBug takes a bug off a result of an open run. How the bug relates to other items stays.
func (s *Service) UnlinkTestResultBug(ctx context.Context, projectID string, runID string, resultID string,
	itemID string,
) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if _, err := failedResultCase(ctx, tx, projectID, runID, resultID); err != nil {
			return err
		}

		return requireRow(tx.ExecContext(ctx,
			`DELETE FROM thunderdome.test_result_bug WHERE result_id = $1 AND item_id = $2`, resultID, itemID,
		))(thunderdome.ErrItemNotFound, "unlink test result bug")
	})
}

// ListTestCaseBugs gets the bugs linked to any result of a case, by key
func (s *Service) ListTestCaseBugs(ctx context.Context, projectID string, caseID string,
) ([]*thunderdome.TestLinkedItem, error) {
	if err := ensureTestCase(ctx, s.DB, projectID, caseID); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT i.id, COALESCE(i.item_key, ''), i.title FROM thunderdome.project_item i
		WHERE i.project_id = $1 AND EXISTS (SELECT 1 FROM thunderdome.test_result_bug b
			JOIN thunderdome.test_result r ON r.id = b.result_id WHERE b.item_id = i.id AND r.case_id = $2)
		ORDER BY i.item_key, i.id`, projectID, caseID)
	if err != nil {
		return nil, fmt.Errorf("list test case bugs error: %w", err)
	}
	defer rows.Close()

	bugs := make([]*thunderdome.TestLinkedItem, 0)
	for rows.Next() {
		b := &thunderdome.TestLinkedItem{}
		if err := rows.Scan(&b.ID, &b.Key, &b.Title); err != nil {
			return nil, fmt.Errorf("scan test case bug error: %w", err)
		}
		bugs = append(bugs, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list test case bugs error: %w", err)
	}

	return bugs, nil
}
