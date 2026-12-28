package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// AssignTestRunCase gives a case of an open run to a member of the project, who is told of it, or to nobody
func (s *Service) AssignTestRunCase(ctx context.Context, projectID string, runID string, caseID string,
	assigneeID string, actorID string,
) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureOpenRun(ctx, tx, projectID, runID); err != nil {
			return err
		}
		if assigneeID != "" {
			users, err := assignableUsers(ctx, tx, projectID, []string{assigneeID})
			if err != nil {
				return err
			}
			if len(users) == 0 {
				return thunderdome.ErrItemAssigneeInvalid
			}
		}

		var before sql.NullString
		var title string
		err := tx.QueryRowContext(ctx,
			`SELECT rc.assignee_id, c.title FROM thunderdome.test_run_case rc
			JOIN thunderdome.test_case c ON c.id = rc.case_id
			WHERE rc.run_id = $1 AND rc.case_id = $2`, runID, caseID,
		).Scan(&before, &title)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrTestRunCaseNotFound
		}
		if err != nil {
			return fmt.Errorf("find test run case error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.test_run_case SET assignee_id = NULLIF($3, '')::uuid WHERE run_id = $1 AND case_id = $2`,
			runID, caseID, assigneeID,
		); err != nil {
			return fmt.Errorf("assign test run case error: %w", err)
		}
		if assigneeID == "" || assigneeID == before.String {
			return nil
		}

		return notification.Notify(ctx, tx, notification.Notice{
			Type: thunderdome.NotificationTypeTestCaseAssigned, ReferenceID: runID, TargetID: caseID, ActorID: actorID,
			Data: map[string]string{"projectId": projectID, "caseId": caseID, "name": title},
		}, []string{assigneeID})
	})
}
