package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const testCaseSummaryColumns = `c.id, c.project_id, COALESCE(c.folder_id::text, ''), c.title, c.priority,
	array_to_json(c.labels), c.archived_at, c.created_at, c.updated_at`

func scanTestCaseSummary(row interface{ Scan(dest ...any) error }, c *thunderdome.TestCaseSummary,
	extra ...any,
) error {
	var labels string
	if err := row.Scan(append([]any{&c.ID, &c.ProjectID, &c.FolderID, &c.Title, &c.Priority, &labels, &c.ArchivedAt,
		&c.CreatedAt, &c.UpdatedAt}, extra...)...); err != nil {
		return err
	}
	c.Labels = make([]string, 0)

	return json.Unmarshal([]byte(labels), &c.Labels)
}

// ListTestCases gets the project's test cases by title, either those in use or the archived ones
func (s *Service) ListTestCases(ctx context.Context, projectID string, archived bool,
) ([]*thunderdome.TestCaseSummary, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+testCaseSummaryColumns+` FROM thunderdome.test_case c
		WHERE c.project_id = $1 AND (c.archived_at IS NOT NULL) = $2
		ORDER BY lower(c.title), c.created_at, c.id`,
		projectID, archived,
	)
	if err != nil {
		return nil, fmt.Errorf("list test cases error: %w", err)
	}
	defer rows.Close()

	cases := make([]*thunderdome.TestCaseSummary, 0)
	for rows.Next() {
		c := &thunderdome.TestCaseSummary{}
		if err := scanTestCaseSummary(rows, c); err != nil {
			return nil, fmt.Errorf("scan test case error: %w", err)
		}
		cases = append(cases, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list test cases error: %w", err)
	}

	return cases, nil
}

// readTestCase reads one of the project's test cases
func readTestCase(ctx context.Context, q querier, projectID string, caseID string) (*thunderdome.TestCase, error) {
	c := &thunderdome.TestCase{}
	var steps []byte
	err := scanTestCaseSummary(q.QueryRowContext(ctx,
		`SELECT `+testCaseSummaryColumns+`, c.preconditions, c.steps, c.revision, COALESCE(c.created_by::text, ''),
			COALESCE((SELECT r.status = 'passed' AND r.case_revision <> c.revision FROM thunderdome.test_result r
				WHERE r.case_id = c.id ORDER BY r.created_at DESC, r.id DESC LIMIT 1), FALSE)
		FROM thunderdome.test_case c WHERE c.project_id = $1 AND c.id = $2`,
		projectID, caseID,
	), &c.TestCaseSummary, &c.Preconditions, &steps, &c.Revision, &c.CreatedBy, &c.ChangedSinceRun)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrTestCaseNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get test case error: %w", err)
	}
	c.Steps = make([]thunderdome.TestStep, 0)
	if err := json.Unmarshal(steps, &c.Steps); err != nil {
		return nil, fmt.Errorf("get test case steps error: %w", err)
	}

	return c, nil
}

// GetTestCase gets one of the project's test cases
func (s *Service) GetTestCase(ctx context.Context, projectID string, caseID string) (*thunderdome.TestCase, error) {
	return readTestCase(ctx, s.DB, projectID, caseID)
}

// sanitizeTestCase cleans the rich text of a test case before it is kept
func (s *Service) sanitizeTestCase(input *thunderdome.TestCaseInput) {
	input.Preconditions = s.sanitize(input.Preconditions)
	for i := range input.Steps {
		input.Steps[i].Action = s.sanitize(input.Steps[i].Action)
		input.Steps[i].Expected = s.sanitize(input.Steps[i].Expected)
	}
}

// CreateTestCase adds a test case to a project
func (s *Service) CreateTestCase(ctx context.Context, projectID string, userID string,
	input thunderdome.TestCaseInput,
) (*thunderdome.TestCase, error) {
	if err := input.Normalize(); err != nil {
		return nil, err
	}
	s.sanitizeTestCase(&input)
	steps, err := json.Marshal(input.Steps)
	if err != nil {
		return nil, fmt.Errorf("create test case steps error: %w", err)
	}

	var created *thunderdome.TestCase
	err = s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.test_case WHERE project_id = $1`, projectID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count test cases error: %w", err)
		}
		if count >= thunderdome.TestCasesMaxPerProject {
			return thunderdome.ErrTestCaseLimitReached
		}
		if err := ensureTestFolder(ctx, tx, projectID, input.FolderID); err != nil {
			return err
		}
		labels, err := managedLabels(ctx, tx, projectID, input.Labels)
		if err != nil {
			return err
		}

		var id string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.test_case
				(project_id, folder_id, title, preconditions, steps, priority, labels, created_by)
			VALUES ($1, NULLIF($2, '')::uuid, $3, $4, $5, $6, $7::text[], NULLIF($8, '')::uuid) RETURNING id`,
			projectID, input.FolderID, input.Title, input.Preconditions, string(steps), input.Priority, labels, userID,
		).Scan(&id); err != nil {
			return fmt.Errorf("create test case error: %w", err)
		}
		created, err = readTestCase(ctx, tx, projectID, id)

		return err
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

// UpdateTestCase replaces what a test case says
func (s *Service) UpdateTestCase(ctx context.Context, projectID string, caseID string,
	input thunderdome.TestCaseInput,
) (*thunderdome.TestCase, error) {
	if err := input.Normalize(); err != nil {
		return nil, err
	}
	s.sanitizeTestCase(&input)
	steps, err := json.Marshal(input.Steps)
	if err != nil {
		return nil, fmt.Errorf("update test case steps error: %w", err)
	}

	var updated *thunderdome.TestCase
	err = s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		stored, err := readTestCase(ctx, tx, projectID, caseID)
		if err != nil {
			return err
		}
		if err := ensureTestFolder(ctx, tx, projectID, input.FolderID); err != nil {
			return err
		}
		labels, err := managedLabels(ctx, tx, projectID, input.Labels)
		if err != nil {
			return err
		}
		// filing or labelling a case doesn't change what a tester reads
		changed := stored.Title != input.Title || stored.Preconditions != input.Preconditions ||
			!slices.Equal(stored.Steps, input.Steps)

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.test_case SET folder_id = NULLIF($3, '')::uuid, title = $4, preconditions = $5,
				steps = $6, priority = $7, labels = $8::text[], revision = revision + $9::int, updated_at = NOW()
			WHERE project_id = $1 AND id = $2`,
			projectID, caseID, input.FolderID, input.Title, input.Preconditions, string(steps), input.Priority, labels,
			boolToInt(changed),
		); err != nil {
			return fmt.Errorf("update test case error: %w", err)
		}
		updated, err = readTestCase(ctx, tx, projectID, caseID)

		return err
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}

	return 0
}

// SetTestCaseArchived takes a test case out of use, or puts it back
func (s *Service) SetTestCaseArchived(ctx context.Context, projectID string, caseID string, archived bool) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		return requireRow(tx.ExecContext(ctx,
			`UPDATE thunderdome.test_case
			SET archived_at = CASE WHEN $3 THEN COALESCE(archived_at, NOW()) END, updated_at = NOW()
			WHERE project_id = $1 AND id = $2`,
			projectID, caseID, archived,
		))(thunderdome.ErrTestCaseNotFound, "archive test case")
	})
}

// DeleteTestCase removes a test case nothing was recorded for
func (s *Service) DeleteTestCase(ctx context.Context, projectID string, caseID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		// a case with results is archived instead
		if err := ensureNoResults(ctx, tx, `case_id = $1 AND project_id = $2`, caseID, projectID); err != nil {
			return err
		}
		var locked bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.test_run_case rc
				JOIN thunderdome.test_run r ON r.id = rc.run_id
				WHERE rc.case_id = $1 AND r.project_id = $2 AND r.closed_at IS NOT NULL)`, caseID, projectID,
		).Scan(&locked); err != nil {
			return fmt.Errorf("find closed test runs error: %w", err)
		}
		if locked {
			return thunderdome.ErrTestCaseInClosedRun
		}

		return requireRow(tx.ExecContext(ctx,
			`DELETE FROM thunderdome.test_case WHERE project_id = $1 AND id = $2`, projectID, caseID,
		))(thunderdome.ErrTestCaseNotFound, "delete test case")
	})
}

// requireRow turns a change that touched nothing into the error for what isn't there
func requireRow(result sql.Result, err error) func(notFound error, action string) error {
	return func(notFound error, action string) error {
		if err != nil {
			return fmt.Errorf("%s error: %w", action, err)
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("%s error: %w", action, err)
		}
		if rows == 0 {
			return notFound
		}

		return nil
	}
}
