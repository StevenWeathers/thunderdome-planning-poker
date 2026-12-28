package workitem

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// traceTests gives each requirement the test cases linked to it and to every requirement derived from it, with the
// verdict of their latest results. With a release only the results of that release's plans and of sprint plans count.
// Nothing is given while the project's Tests are off.
func (s *Service) traceTests(ctx context.Context, projectID string, releaseID string,
	requirements []*thunderdome.TraceRequirement, parents map[string][]string,
) error {
	if releaseID == thunderdome.TraceabilityNoRelease {
		releaseID = ""
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT l.item_id, c.id, c.title, COALESCE(latest.status, ''),
			COALESCE(latest.status = 'passed' AND latest.case_revision <> c.revision, FALSE)
		FROM thunderdome.test_case_item l
		JOIN thunderdome.test_case c ON c.id = l.case_id AND c.archived_at IS NULL
		LEFT JOIN LATERAL (
			SELECT r.status, r.case_revision FROM thunderdome.test_result r
			JOIN thunderdome.test_run u ON u.id = r.run_id
			JOIN thunderdome.test_plan p ON p.id = u.plan_id
			WHERE r.case_id = c.id AND ($2 = '' OR p.release_id = NULLIF($2, '')::uuid OR p.sprint_id IS NOT NULL)
			ORDER BY r.created_at DESC, r.id DESC LIMIT 1
		) latest ON TRUE
		WHERE c.project_id = $1 AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
			WHERE f.project_id = $1 AND f.feature = $3)
		ORDER BY lower(c.title), c.id`,
		projectID, releaseID, thunderdome.ProjectFeatureTests,
	)
	if err != nil {
		return fmt.Errorf("list requirement tests error: %w", err)
	}
	defer rows.Close()

	own := make(map[string][]*thunderdome.TraceTestCase)
	for rows.Next() {
		var itemID string
		t := &thunderdome.TraceTestCase{}
		if err := rows.Scan(&itemID, &t.ID, &t.Title, &t.Status, &t.ChangedSinceRun); err != nil {
			return fmt.Errorf("scan requirement test error: %w", err)
		}
		own[itemID] = append(own[itemID], t)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list requirement tests error: %w", err)
	}

	rollUpTests(requirements, own, parents)

	return nil
}

// rollUpTests passes each requirement's cases up to those it derives from, counting a case once, and gives each the
// verdict that decides whether it is verified: failed if any failed, passed if all passed, otherwise not run. A
// requirement without cases keeps what done work says.
func rollUpTests(all []*thunderdome.TraceRequirement, own map[string][]*thunderdome.TraceTestCase,
	parents map[string][]string,
) {
	byID := make(map[string]*thunderdome.TraceRequirement, len(all))
	seen := make(map[string]map[string]bool, len(all))
	for _, r := range all {
		byID[r.ID] = r
		seen[r.ID] = make(map[string]bool)
		r.Tests = make([]*thunderdome.TraceTestCase, 0)
		r.Verified = r.VerifiedByWork
	}

	for _, r := range all {
		visited := map[string]bool{}
		queue := []string{r.ID}
		for len(queue) > 0 {
			id := queue[0]
			queue = queue[1:]
			if visited[id] {
				continue
			}
			visited[id] = true
			for _, t := range own[r.ID] {
				if !seen[id][t.ID] {
					seen[id][t.ID] = true
					byID[id].Tests = append(byID[id].Tests, t)
				}
			}
			queue = append(queue, parents[id]...)
		}
	}

	for _, r := range all {
		r.Verdict = thunderdome.TestVerdict(r.Tests)
		if r.Verdict != "" {
			r.Verified = r.Verdict == thunderdome.TestResultPassed
		}
	}
}
