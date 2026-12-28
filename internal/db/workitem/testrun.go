package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// latestTestResult joins each case of a run, rc, to what was last recorded for it
const latestTestResult = `LEFT JOIN LATERAL (
		SELECT status, title, created_at FROM thunderdome.test_result
		WHERE run_id = rc.run_id AND case_id = rc.case_id
		ORDER BY created_at DESC, id DESC LIMIT 1
	) latest ON TRUE`

// listTestRuns reads the runs matching the condition over r, newest first
func listTestRuns(ctx context.Context, q querier, condition string, args ...any) ([]*thunderdome.TestRun, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT r.id, r.plan_id, p.name, r.build, r.environment, r.closed_at, r.created_at,
			COUNT(*) FILTER (WHERE latest.status = 'passed'), COUNT(*) FILTER (WHERE latest.status = 'failed'),
			COUNT(*) FILTER (WHERE latest.status = 'blocked'), COUNT(*) FILTER (WHERE latest.status = 'skipped'),
			COUNT(rc.case_id) FILTER (WHERE latest.status IS NULL)
		FROM thunderdome.test_run r
		JOIN thunderdome.test_plan p ON p.id = r.plan_id
		LEFT JOIN thunderdome.test_run_case rc ON rc.run_id = r.id
		`+latestTestResult+`
		WHERE `+condition+`
		GROUP BY r.id, p.name
		ORDER BY r.created_at DESC, r.id`, args...)
	if err != nil {
		return nil, fmt.Errorf("list test runs error: %w", err)
	}
	defer rows.Close()

	runs := make([]*thunderdome.TestRun, 0)
	for rows.Next() {
		r := &thunderdome.TestRun{}
		if err := rows.Scan(&r.ID, &r.PlanID, &r.PlanName, &r.Build, &r.Environment, &r.ClosedAt, &r.CreatedAt,
			&r.Counts.Passed, &r.Counts.Failed, &r.Counts.Blocked, &r.Counts.Skipped, &r.Counts.NotRun,
		); err != nil {
			return nil, fmt.Errorf("scan test run error: %w", err)
		}
		runs = append(runs, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list test runs error: %w", err)
	}

	return runs, nil
}

func readTestRun(ctx context.Context, q querier, projectID string, runID string) (*thunderdome.TestRun, error) {
	runs, err := listTestRuns(ctx, q, `r.project_id = $1 AND r.id = $2`, projectID, runID)
	if err != nil {
		return nil, err
	}
	if len(runs) == 0 {
		return nil, thunderdome.ErrTestRunNotFound
	}

	return runs[0], nil
}

// ensureOpenRun checks that the run is the project's and may still be changed
func ensureOpenRun(ctx context.Context, q querier, projectID string, runID string) error {
	var closed bool
	err := q.QueryRowContext(ctx,
		`SELECT closed_at IS NOT NULL FROM thunderdome.test_run WHERE project_id = $1 AND id = $2`, projectID, runID,
	).Scan(&closed)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrTestRunNotFound
	}
	if err != nil {
		return fmt.Errorf("find test run error: %w", err)
	}
	if closed {
		return thunderdome.ErrTestRunClosed
	}

	return nil
}

// GetTestRun gets a run with its cases by title
func (s *Service) GetTestRun(ctx context.Context, projectID string, runID string) (*thunderdome.TestRunDetail, error) {
	run, err := readTestRun(ctx, s.DB, projectID, runID)
	if err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT c.id, COALESCE(latest.title, c.title), c.priority, COALESCE(latest.status, ''), latest.created_at,
			COALESCE(rc.assignee_id::text, ''), COALESCE(u.name, '')
		FROM thunderdome.test_run_case rc
		JOIN thunderdome.test_case c ON c.id = rc.case_id
		LEFT JOIN thunderdome.users u ON u.id = rc.assignee_id
		`+latestTestResult+`
		WHERE rc.run_id = $1
		ORDER BY lower(COALESCE(latest.title, c.title)), c.created_at, c.id`, runID)
	if err != nil {
		return nil, fmt.Errorf("list test run cases error: %w", err)
	}
	defer rows.Close()

	detail := &thunderdome.TestRunDetail{TestRun: *run, Cases: make([]*thunderdome.TestRunCase, 0)}
	for rows.Next() {
		c := &thunderdome.TestRunCase{}
		if err := rows.Scan(&c.CaseID, &c.Title, &c.Priority, &c.Status, &c.RecordedAt, &c.AssigneeID,
			&c.AssigneeName); err != nil {
			return nil, fmt.Errorf("scan test run case error: %w", err)
		}
		detail.Cases = append(detail.Cases, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list test run cases error: %w", err)
	}

	return detail, nil
}

// CreateTestRun starts a run of a plan with the cases the plan lists now, those archived left out
func (s *Service) CreateTestRun(ctx context.Context, projectID string, planID string, userID string,
	input thunderdome.TestRunInput,
) (*thunderdome.TestRunDetail, error) {
	if err := input.Normalize(); err != nil {
		return nil, err
	}

	var id string
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var runs int
		err := tx.QueryRowContext(ctx,
			`SELECT (SELECT COUNT(*) FROM thunderdome.test_run r WHERE r.plan_id = p.id)
			FROM thunderdome.test_plan p WHERE p.project_id = $1 AND p.id = $2`, projectID, planID,
		).Scan(&runs)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrTestPlanNotFound
		}
		if err != nil {
			return fmt.Errorf("find test plan error: %w", err)
		}
		if runs >= thunderdome.TestRunsMaxPerPlan {
			return thunderdome.ErrTestRunLimitReached
		}
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.test_run (project_id, plan_id, build, environment, created_by)
			VALUES ($1, $2, $3, $4, NULLIF($5, '')::uuid) RETURNING id`,
			projectID, planID, input.Build, input.Environment, userID,
		).Scan(&id); err != nil {
			return fmt.Errorf("create test run error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.test_run_case (run_id, case_id)
			SELECT $1, c.id FROM thunderdome.test_plan_case pc
			JOIN thunderdome.test_case c ON c.id = pc.case_id
			WHERE pc.plan_id = $2 AND c.archived_at IS NULL`, id, planID,
		); err != nil {
			return fmt.Errorf("create test run cases error: %w", err)
		}

		return queueTestWebhook(ctx, tx, projectID, id, userID, thunderdome.WebhookEventTestRunCreated, "")
	})
	if err != nil {
		return nil, err
	}

	return s.GetTestRun(ctx, projectID, id)
}

// UpdateTestRun changes what a run says it is run against
func (s *Service) UpdateTestRun(ctx context.Context, projectID string, runID string, input thunderdome.TestRunInput) error {
	if err := input.Normalize(); err != nil {
		return err
	}

	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureOpenRun(ctx, tx, projectID, runID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.test_run SET build = $3, environment = $4 WHERE project_id = $1 AND id = $2`,
			projectID, runID, input.Build, input.Environment,
		); err != nil {
			return fmt.Errorf("update test run error: %w", err)
		}

		return nil
	})
}

// SetTestRunClosed closes a run, which locks it, or reopens it
func (s *Service) SetTestRunClosed(ctx context.Context, projectID string, runID string, userID string, closed bool) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var wasClosed bool
		err := tx.QueryRowContext(ctx,
			`SELECT closed_at IS NOT NULL FROM thunderdome.test_run WHERE project_id = $1 AND id = $2 FOR UPDATE`,
			projectID, runID,
		).Scan(&wasClosed)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrTestRunNotFound
		}
		if err != nil {
			return fmt.Errorf("find test run error: %w", err)
		}
		if wasClosed == closed {
			return nil
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.test_run SET closed_at = CASE WHEN $3 THEN NOW() END
			WHERE project_id = $1 AND id = $2`, projectID, runID, closed,
		); err != nil {
			return fmt.Errorf("close test run error: %w", err)
		}
		if !closed {
			return nil
		}

		return queueTestWebhook(ctx, tx, projectID, runID, userID, thunderdome.WebhookEventTestRunClosed, "")
	})
}

// DeleteTestRun removes a run nothing was recorded in
func (s *Service) DeleteTestRun(ctx context.Context, projectID string, runID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureNoResults(ctx, tx, `run_id = $1 AND project_id = $2`, runID, projectID); err != nil {
			return err
		}

		return requireRow(tx.ExecContext(ctx,
			`DELETE FROM thunderdome.test_run WHERE project_id = $1 AND id = $2`, projectID, runID,
		))(thunderdome.ErrTestRunNotFound, "delete test run")
	})
}

// AddTestRunCases adds cases to an open run. Ones already in it stay as they are.
func (s *Service) AddTestRunCases(ctx context.Context, projectID string, runID string, caseIDs []string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureOpenRun(ctx, tx, projectID, runID); err != nil {
			return err
		}
		var usable, asked int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FILTER (WHERE c.id IS NOT NULL), COUNT(*)
			FROM (SELECT DISTINCT unnest($2::text[]::uuid[]) AS id) asked
			LEFT JOIN thunderdome.test_case c ON c.id = asked.id AND c.project_id = $1 AND c.archived_at IS NULL`,
			projectID, caseIDs,
		).Scan(&usable, &asked); err != nil {
			return fmt.Errorf("find test cases error: %w", err)
		}
		if usable != asked {
			return thunderdome.ErrTestCaseNotFound
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.test_run_case (run_id, case_id)
			SELECT $1, unnest($2::text[]::uuid[]) ON CONFLICT DO NOTHING`, runID, caseIDs,
		); err != nil {
			return fmt.Errorf("add test run cases error: %w", err)
		}

		return nil
	})
}

// RemoveTestRunCase takes a case not yet run out of an open run
func (s *Service) RemoveTestRunCase(ctx context.Context, projectID string, runID string, caseID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureOpenRun(ctx, tx, projectID, runID); err != nil {
			return err
		}
		if err := ensureNoResults(ctx, tx, `run_id = $1 AND case_id = $2`, runID, caseID); err != nil {
			return err
		}

		return requireRow(tx.ExecContext(ctx,
			`DELETE FROM thunderdome.test_run_case WHERE run_id = $1 AND case_id = $2`, runID, caseID,
		))(thunderdome.ErrTestRunCaseNotFound, "remove test run case")
	})
}

// ensureRunCase checks that the case is part of the run
func ensureRunCase(ctx context.Context, q querier, runID string, caseID string) error {
	var found bool
	if err := q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.test_run_case WHERE run_id = $1 AND case_id = $2)`, runID, caseID,
	).Scan(&found); err != nil {
		return fmt.Errorf("find test run case error: %w", err)
	}
	if !found {
		return thunderdome.ErrTestRunCaseNotFound
	}

	return nil
}

// GetTestRunCase gets a case of a run as it says now, with what was recorded for it, newest first
func (s *Service) GetTestRunCase(ctx context.Context, projectID string, runID string, caseID string,
) (*thunderdome.TestRunCaseDetail, error) {
	run, err := readTestRun(ctx, s.DB, projectID, runID)
	if err != nil {
		return nil, err
	}
	if err := ensureRunCase(ctx, s.DB, runID, caseID); err != nil {
		return nil, err
	}
	testCase, err := readTestCase(ctx, s.DB, projectID, caseID)
	if err != nil {
		return nil, err
	}
	results, err := listTestResults(ctx, s.DB, `tr.run_id = $1 AND tr.case_id = $2`, runID, caseID)
	if err != nil {
		return nil, err
	}

	detail := &thunderdome.TestRunCaseDetail{Run: *run, Case: testCase, Results: results}
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COALESCE(release_id::text, ''), COALESCE(sprint_id::text, '') FROM thunderdome.test_plan WHERE id = $1`,
		run.PlanID,
	).Scan(&detail.ReleaseID, &detail.SprintID); err != nil {
		return nil, fmt.Errorf("get test plan scope error: %w", err)
	}

	return detail, nil
}

// listTestResults reads the results matching the condition over tr, newest first, with their files
func listTestResults(ctx context.Context, q querier, condition string, args ...any) ([]*thunderdome.TestResult, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT tr.id, tr.status, tr.note, tr.title, tr.preconditions, tr.steps, tr.case_revision,
			COALESCE(tr.recorded_by::text, ''), COALESCE(u.name, ''), tr.created_at,
			COALESCE((SELECT json_agg(json_build_object('id', a.id, 'name', a.name, 'size', a.size) ORDER BY a.created_at)
				FROM thunderdome.test_result_file f
				JOIN thunderdome.test_case_attachment a ON a.id = f.attachment_id WHERE f.result_id = tr.id), '[]'),
			COALESCE((SELECT json_agg(json_build_object('id', a.id, 'name', a.name, 'size', a.size) ORDER BY a.created_at)
				FROM thunderdome.test_case_attachment a WHERE a.result_id = tr.id), '[]'),
			COALESCE((SELECT json_agg(json_build_object('id', i.id, 'itemKey', COALESCE(i.item_key, ''), 'title', i.title)
					ORDER BY i.item_key)
				FROM thunderdome.test_result_bug b
				JOIN thunderdome.project_item i ON i.id = b.item_id WHERE b.result_id = tr.id), '[]')
		FROM thunderdome.test_result tr
		LEFT JOIN thunderdome.users u ON u.id = tr.recorded_by
		WHERE `+condition+`
		ORDER BY tr.created_at DESC, tr.id DESC`, args...)
	if err != nil {
		return nil, fmt.Errorf("list test results error: %w", err)
	}
	defer rows.Close()

	results := make([]*thunderdome.TestResult, 0)
	for rows.Next() {
		r := &thunderdome.TestResult{}
		var steps, caseFiles, files, bugs []byte
		if err := rows.Scan(&r.ID, &r.Status, &r.Note, &r.Title, &r.Preconditions, &steps, &r.CaseRevision,
			&r.RecordedBy, &r.RecordedByName, &r.CreatedAt, &caseFiles, &files, &bugs); err != nil {
			return nil, fmt.Errorf("scan test result error: %w", err)
		}
		if err := errors.Join(json.Unmarshal(steps, &r.Steps), json.Unmarshal(caseFiles, &r.CaseFiles),
			json.Unmarshal(files, &r.Files), json.Unmarshal(bugs, &r.Bugs)); err != nil {
			return nil, fmt.Errorf("read test result error: %w", err)
		}
		results = append(results, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list test results error: %w", err)
	}

	return results, nil
}

// RecordTestResult keeps what a tester found for a case of an open run, with the case and its files as they are. It is
// refused when the case changed since the tester read it.
func (s *Service) RecordTestResult(ctx context.Context, projectID string, runID string, caseID string, userID string,
	input thunderdome.TestResultInput,
) (*thunderdome.TestResult, error) {
	if err := input.Normalize(); err != nil {
		return nil, err
	}
	input.Note = s.sanitize(input.Note)

	var recorded *thunderdome.TestResult
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureOpenRun(ctx, tx, projectID, runID); err != nil {
			return err
		}
		if err := ensureRunCase(ctx, tx, runID, caseID); err != nil {
			return err
		}
		var revision, count int
		if err := tx.QueryRowContext(ctx,
			`SELECT revision, (SELECT COUNT(*) FROM thunderdome.test_result WHERE run_id = $3 AND case_id = c.id)
			FROM thunderdome.test_case c WHERE c.project_id = $1 AND c.id = $2`, projectID, caseID, runID,
		).Scan(&revision, &count); err != nil {
			return fmt.Errorf("find test case error: %w", err)
		}
		if revision != input.Revision {
			return thunderdome.ErrTestCaseChanged
		}
		if count >= thunderdome.TestResultsMaxPerCase {
			return thunderdome.ErrTestResultLimitReached
		}

		var id string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.test_result
				(project_id, run_id, case_id, status, note, title, preconditions, steps, case_revision, recorded_by)
			SELECT project_id, $3, id, $4, $5, title, preconditions, steps, revision, NULLIF($6, '')::uuid
			FROM thunderdome.test_case WHERE project_id = $1 AND id = $2 RETURNING id`,
			projectID, caseID, runID, input.Status, input.Note, userID,
		).Scan(&id); err != nil {
			return fmt.Errorf("record test result error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.test_result_file (result_id, attachment_id)
			SELECT $1, id FROM thunderdome.test_case_attachment
			WHERE case_id = $2 AND result_id IS NULL AND removed_at IS NULL`, id, caseID,
		); err != nil {
			return fmt.Errorf("record test result files error: %w", err)
		}

		if err := queueTestWebhook(ctx, tx, projectID, runID, userID, thunderdome.WebhookEventTestResultRecorded, id); err != nil {
			return err
		}

		results, err := listTestResults(ctx, tx, `tr.id = $1`, id)
		if err != nil {
			return err
		}
		recorded = results[0]

		return nil
	})
	if err != nil {
		return nil, err
	}

	return recorded, nil
}
