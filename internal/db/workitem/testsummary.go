package workitem

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// summarizedPlans picks the plans of the release $2 or the sprint $3 of project $1, one of which is empty
const summarizedPlans = `p.project_id = $1
	AND (p.release_id = NULLIF($2, '')::uuid OR p.sprint_id = NULLIF($3, '')::uuid)`

// GetTestSummary counts where the cases of a release's or a sprint's plans stand, by the latest result of each in any
// run of its plan. A plan's cases are those it lists, those added to its open runs and those with results in any run, and lists the runs of those plans, newest first
func (s *Service) GetTestSummary(ctx context.Context, projectID string, releaseID string, sprintID string,
) (*thunderdome.TestSummary, error) {
	summary := &thunderdome.TestSummary{}
	c := &summary.Counts
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FILTER (WHERE latest.status = 'passed'), COUNT(*) FILTER (WHERE latest.status = 'failed'),
			COUNT(*) FILTER (WHERE latest.status = 'blocked'), COUNT(*) FILTER (WHERE latest.status = 'skipped'),
			COUNT(*) FILTER (WHERE latest.status IS NULL)
		FROM thunderdome.test_plan p
		JOIN LATERAL (
			SELECT l.case_id FROM thunderdome.test_plan_case l
			JOIN thunderdome.test_case c ON c.id = l.case_id AND c.archived_at IS NULL
			WHERE l.plan_id = p.id
			UNION
			SELECT rc.case_id FROM thunderdome.test_run_case rc
			JOIN thunderdome.test_run o ON o.id = rc.run_id AND o.closed_at IS NULL
			JOIN thunderdome.test_case c ON c.id = rc.case_id AND c.archived_at IS NULL
			WHERE o.plan_id = p.id
			UNION
			SELECT tr.case_id FROM thunderdome.test_result tr
			JOIN thunderdome.test_run u ON u.id = tr.run_id
			WHERE u.plan_id = p.id
		) pc ON TRUE
		LEFT JOIN LATERAL (
			SELECT tr.status FROM thunderdome.test_result tr
			JOIN thunderdome.test_run u ON u.id = tr.run_id
			WHERE u.plan_id = p.id AND tr.case_id = pc.case_id
			ORDER BY tr.created_at DESC, tr.id DESC LIMIT 1
		) latest ON TRUE
		WHERE `+summarizedPlans,
		projectID, releaseID, sprintID,
	).Scan(&c.Passed, &c.Failed, &c.Blocked, &c.Skipped, &c.NotRun); err != nil {
		return nil, fmt.Errorf("count test results error: %w", err)
	}

	runs, err := listTestRuns(ctx, s.DB, summarizedPlans, projectID, releaseID, sprintID)
	if err != nil {
		return nil, err
	}
	summary.Runs = runs

	return summary, nil
}
