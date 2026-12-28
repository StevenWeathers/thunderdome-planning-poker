package workitem

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
)

// queueTestWebhook tells the endpoints of a project of what happened to a test run, with the counts of its cases, and
// of the result recorded in it when there is one. It reads nothing but the endpoints when no one listens.
func queueTestWebhook(ctx context.Context, tx *sql.Tx, projectID string, runID string, actorID string, event string,
	resultID string,
) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, array_to_json(events) FROM thunderdome.project_webhook WHERE project_id = $1 AND active`, projectID)
	if err != nil {
		return fmt.Errorf("list webhook endpoints error: %w", err)
	}
	endpoints, err := endpointsOf(rows)
	if err != nil {
		return err
	}
	pick := exactly(event)
	if !slices.ContainsFunc(endpoints, func(e webhookEndpoint) bool { return pick(e.events) != "" }) {
		return nil
	}

	run, err := readTestRun(ctx, tx, projectID, runID)
	if err != nil {
		return err
	}
	payload, err := projectPayload(ctx, tx, projectID, actorID)
	if err != nil {
		return err
	}
	payload["testRun"] = map[string]any{
		"id": run.ID, "planId": run.PlanID, "planName": run.PlanName, "build": run.Build,
		"environment": run.Environment, "counts": run.Counts,
	}

	if resultID != "" {
		var caseID, title, status string
		if err := tx.QueryRowContext(ctx,
			`SELECT case_id, title, status FROM thunderdome.test_result WHERE id = $1`, resultID,
		).Scan(&caseID, &title, &status); err != nil {
			return fmt.Errorf("read webhook test result error: %w", err)
		}
		payload["testResult"] = map[string]any{
			"id": resultID, "status": status, "testCase": map[string]any{"id": caseID, "title": title},
		}
	}

	return queueWebhook(ctx, tx, endpoints, pick, payload)
}
