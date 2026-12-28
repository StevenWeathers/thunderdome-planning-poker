package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const testPlanColumns = `p.id, p.project_id, p.name, COALESCE(p.release_id::text, ''), COALESCE(p.sprint_id::text, ''),
	(SELECT COUNT(*) FROM thunderdome.test_plan_case pc WHERE pc.plan_id = p.id),
	(SELECT COUNT(*) FROM thunderdome.test_run r WHERE r.plan_id = p.id), p.created_at, p.updated_at`

func scanTestPlan(row interface{ Scan(dest ...any) error }, p *thunderdome.TestPlan) error {
	return row.Scan(&p.ID, &p.ProjectID, &p.Name, &p.ReleaseID, &p.SprintID, &p.CaseCount, &p.RunCount, &p.CreatedAt,
		&p.UpdatedAt)
}

// ListTestPlans gets the project's test plans, newest first
func (s *Service) ListTestPlans(ctx context.Context, projectID string) ([]*thunderdome.TestPlan, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+testPlanColumns+` FROM thunderdome.test_plan p WHERE p.project_id = $1
		ORDER BY p.created_at DESC, p.id`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list test plans error: %w", err)
	}
	defer rows.Close()

	plans := make([]*thunderdome.TestPlan, 0)
	for rows.Next() {
		p := &thunderdome.TestPlan{}
		if err := scanTestPlan(rows, p); err != nil {
			return nil, fmt.Errorf("scan test plan error: %w", err)
		}
		plans = append(plans, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list test plans error: %w", err)
	}

	return plans, nil
}

// GetTestPlan gets a plan with its cases by title and its runs, newest first
func (s *Service) GetTestPlan(ctx context.Context, projectID string, planID string) (*thunderdome.TestPlanDetail, error) {
	plan := &thunderdome.TestPlanDetail{Cases: make([]*thunderdome.TestCaseSummary, 0)}
	err := scanTestPlan(s.DB.QueryRowContext(ctx,
		`SELECT `+testPlanColumns+` FROM thunderdome.test_plan p WHERE p.project_id = $1 AND p.id = $2`,
		projectID, planID), &plan.TestPlan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrTestPlanNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get test plan error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+testCaseSummaryColumns+` FROM thunderdome.test_plan_case pc
		JOIN thunderdome.test_case c ON c.id = pc.case_id
		WHERE pc.plan_id = $1 ORDER BY lower(c.title), c.created_at, c.id`, planID)
	if err != nil {
		return nil, fmt.Errorf("list test plan cases error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		c := &thunderdome.TestCaseSummary{}
		if err := scanTestCaseSummary(rows, c); err != nil {
			return nil, fmt.Errorf("scan test plan case error: %w", err)
		}
		plan.Cases = append(plan.Cases, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list test plan cases error: %w", err)
	}

	plan.Runs, err = listTestRuns(ctx, s.DB, `r.plan_id = $1`, planID)
	if err != nil {
		return nil, err
	}

	return plan, nil
}

// ensurePlanScope checks that the release or sprint a plan is for is the project's
func ensurePlanScope(ctx context.Context, q querier, projectID string, input thunderdome.TestPlanInput) error {
	for table, id := range map[string]string{"project_release": input.ReleaseID, "project_sprint": input.SprintID} {
		if id == "" {
			continue
		}
		var found bool
		if err := q.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.`+table+` WHERE project_id = $1 AND id = $2)`, projectID, id,
		).Scan(&found); err != nil {
			return fmt.Errorf("find test plan %s error: %w", table, err)
		}
		if !found {
			return thunderdome.ErrTestPlanInvalid
		}
	}

	return nil
}

// setTestPlanCases makes a plan list the cases of the project named. A case already listed stays when it has since
// been archived, others can't be added once archived.
func setTestPlanCases(ctx context.Context, tx *sql.Tx, projectID string, planID string, caseIDs []string) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.test_plan_case WHERE plan_id = $1 AND case_id <> ALL($2::text[]::uuid[])`,
		planID, caseIDs,
	); err != nil {
		return fmt.Errorf("remove test plan cases error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.test_plan_case (plan_id, case_id)
		SELECT $1, id FROM thunderdome.test_case
		WHERE project_id = $2 AND id = ANY($3::text[]::uuid[]) AND archived_at IS NULL
		ON CONFLICT DO NOTHING`,
		planID, projectID, caseIDs,
	); err != nil {
		return fmt.Errorf("add test plan cases error: %w", err)
	}

	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.test_plan_case WHERE plan_id = $1`, planID,
	).Scan(&count); err != nil {
		return fmt.Errorf("count test plan cases error: %w", err)
	}
	if count != len(caseIDs) {
		return thunderdome.ErrTestCaseNotFound
	}

	return nil
}

// CreateTestPlan adds a plan to a project
func (s *Service) CreateTestPlan(ctx context.Context, projectID string, input thunderdome.TestPlanInput,
) (*thunderdome.TestPlanDetail, error) {
	if err := input.Normalize(); err != nil {
		return nil, err
	}

	var id string
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.test_plan WHERE project_id = $1`, projectID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count test plans error: %w", err)
		}
		if count >= thunderdome.TestPlansMaxPerProject {
			return thunderdome.ErrTestPlanLimitReached
		}
		if err := ensurePlanScope(ctx, tx, projectID, input); err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.test_plan (project_id, name, release_id, sprint_id)
			VALUES ($1, $2, NULLIF($3, '')::uuid, NULLIF($4, '')::uuid) RETURNING id`,
			projectID, input.Name, input.ReleaseID, input.SprintID,
		).Scan(&id); err != nil {
			return fmt.Errorf("create test plan error: %w", err)
		}

		return setTestPlanCases(ctx, tx, projectID, id, input.CaseIDs)
	})
	if err != nil {
		return nil, err
	}

	return s.GetTestPlan(ctx, projectID, id)
}

// UpdateTestPlan replaces what a plan says. Runs already made keep the cases they took.
func (s *Service) UpdateTestPlan(ctx context.Context, projectID string, planID string,
	input thunderdome.TestPlanInput,
) (*thunderdome.TestPlanDetail, error) {
	if err := input.Normalize(); err != nil {
		return nil, err
	}

	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensurePlanScope(ctx, tx, projectID, input); err != nil {
			return err
		}
		if err := requireRow(tx.ExecContext(ctx,
			`UPDATE thunderdome.test_plan SET name = $3, release_id = NULLIF($4, '')::uuid,
				sprint_id = NULLIF($5, '')::uuid, updated_at = NOW()
			WHERE project_id = $1 AND id = $2`,
			projectID, planID, input.Name, input.ReleaseID, input.SprintID,
		))(thunderdome.ErrTestPlanNotFound, "update test plan"); err != nil {
			return err
		}

		return setTestPlanCases(ctx, tx, projectID, planID, input.CaseIDs)
	})
	if err != nil {
		return nil, err
	}

	return s.GetTestPlan(ctx, projectID, planID)
}

// DeleteTestPlan removes a plan and its runs, unless results were recorded in one of them
func (s *Service) DeleteTestPlan(ctx context.Context, projectID string, planID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureNoResults(ctx, tx,
			`run_id IN (SELECT id FROM thunderdome.test_run WHERE plan_id = $1 AND project_id = $2)`, planID, projectID,
		); err != nil {
			return err
		}

		return requireRow(tx.ExecContext(ctx,
			`DELETE FROM thunderdome.test_plan WHERE project_id = $1 AND id = $2`, projectID, planID,
		))(thunderdome.ErrTestPlanNotFound, "delete test plan")
	})
}

// ensureNoResults keeps history: what results were recorded for can't be removed
func ensureNoResults(ctx context.Context, q querier, condition string, args ...any) error {
	var found bool
	if err := q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.test_result WHERE `+condition+`)`, args...,
	).Scan(&found); err != nil {
		return fmt.Errorf("find test results error: %w", err)
	}
	if found {
		return thunderdome.ErrTestHasResults
	}

	return nil
}
