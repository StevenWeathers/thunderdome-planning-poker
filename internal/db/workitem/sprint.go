package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// sprintMembers is a query of a sprint's active items with the points that count for each, given an expression for the
// sprint's ID. An item's points are skipped when items under it in the sprint have some, so work counts once. One that
// is skipped isn't unestimated, the estimate is below it. A dropped item, closed without being delivered, is listed
// but its points don't stand in for those above it.
func sprintMembers(sprintID string) string {
	return fmt.Sprintf(`WITH RECURSIVE members AS (
			SELECT i.id, i.parent_id, s.category, s.not_delivered AS dropped,
				CASE WHEN i.story_points ~ '%[2]s' THEN i.story_points::numeric END AS points
			FROM thunderdome.project_item i
			JOIN thunderdome.item_status s ON s.id = i.status_id
			WHERE i.sprint_id = %[1]s AND i.archived_at IS NULL
		), covered AS (
			SELECT parent_id AS id FROM members WHERE points IS NOT NULL AND parent_id IS NOT NULL AND NOT dropped
			UNION
			SELECT i.parent_id FROM thunderdome.project_item i JOIN covered c ON i.id = c.id
			WHERE i.parent_id IS NOT NULL
		)
		SELECT m.id, m.category, CASE WHEN c.id IS NULL THEN m.points END AS points,
			m.points IS NULL AND c.id IS NULL AS unestimated, m.dropped
		FROM members m
		LEFT JOIN covered c ON c.id = m.id`, sprintID, pointsText)
}

// progressOf adds up rows of category, points and unestimated. Callers leave out the dropped ones, so that closing
// work without delivering it doesn't look like progress.
const progressOf = `SELECT COUNT(*) FILTER (WHERE category = 'todo') AS to_do,
		COUNT(*) FILTER (WHERE category = 'in_progress') AS in_progress,
		COUNT(*) FILTER (WHERE category = 'done') AS done,
		COALESCE(SUM(points), 0)::float8 AS points,
		COALESCE(SUM(points) FILTER (WHERE category = 'done'), 0)::float8 AS done_points,
		COUNT(*) FILTER (WHERE unestimated) AS unestimated`

// sprintQuery selects sprints with their progress: of the items in them, or once completed of what was recorded then
var sprintQuery = `SELECT sp.id, sp.project_id, sp.name, sp.goal, sp.team_id, COALESCE(team.name, ''),
		COALESCE(to_char(sp.start_date, 'YYYY-MM-DD'), ''), COALESCE(to_char(sp.end_date, 'YYYY-MM-DD'), ''),
		CASE WHEN sp.completed_at IS NOT NULL THEN 'completed' WHEN sp.started_at IS NOT NULL THEN 'active'
			ELSE 'planned' END,
		sp.started_at, sp.completed_at, sp.created_at, sp.updated_at,
		p.to_do, p.in_progress, p.done, p.points, p.done_points, p.unestimated,
		COALESCE(to_char(sp.end_date + 7 * COALESCE((SELECT setting.cooldown_weeks FROM thunderdome.project_setting setting
			WHERE setting.project_id = sp.project_id), 2), 'YYYY-MM-DD'), '')
	FROM thunderdome.project_sprint sp
	LEFT JOIN thunderdome.team ON team.id = sp.team_id
	CROSS JOIN LATERAL (
		` + progressOf + `
		FROM (
			SELECT live.category, live.points, live.unestimated, live.dropped
			FROM (` + sprintMembers("sp.id") + `) live
			WHERE sp.completed_at IS NULL
			UNION ALL
			SELECT r.end_category, r.end_points, r.end_unestimated, r.end_not_delivered
			FROM thunderdome.project_sprint_item r
			WHERE sp.completed_at IS NOT NULL AND r.sprint_id = sp.id AND r.at_end
		) counted
		WHERE NOT counted.dropped
	) p
	WHERE sp.project_id = $1`

func scanSprint(row interface{ Scan(dest ...any) error }) (*thunderdome.Sprint, error) {
	s := &thunderdome.Sprint{}
	if err := row.Scan(&s.ID, &s.ProjectID, &s.Name, &s.Goal, &s.TeamID, &s.TeamName, &s.StartDate, &s.EndDate, &s.State, &s.StartedAt,
		&s.CompletedAt, &s.CreatedAt, &s.UpdatedAt, &s.Progress.ToDo, &s.Progress.InProgress, &s.Progress.Done,
		&s.Progress.Points, &s.Progress.DonePoints, &s.Progress.Unestimated, &s.CooldownEndDate); err != nil {
		return nil, err
	}

	return s, nil
}

// sprintTeamFilter is the condition for the sprints of one team, given the parameter holding its ID: all of the
// project's when empty, those with no team for SprintFilterNoTeam
func sprintTeamFilter(param string) string {
	return fmt.Sprintf(`(%[1]s = '' OR (%[1]s = '%[2]s' AND sp.team_id IS NULL) OR sp.team_id::text = %[1]s)`,
		param, thunderdome.SprintFilterNoTeam)
}

// ListSprints gets a project's sprints, or those of one team: the active ones, then those planned by start date, then
// those completed, newest first
func (s *Service) ListSprints(ctx context.Context, projectID string, teamID string) ([]*thunderdome.Sprint, error) {
	rows, err := s.DB.QueryContext(ctx,
		sprintQuery+` AND `+sprintTeamFilter("$2::text")+` ORDER BY sp.completed_at IS NOT NULL, sp.completed_at DESC,
			sp.started_at IS NULL, sp.start_date NULLS LAST, sp.created_at, sp.id`,
		projectID, teamID,
	)
	if err != nil {
		return nil, fmt.Errorf("list sprints error: %w", err)
	}
	defer rows.Close()

	sprints := make([]*thunderdome.Sprint, 0)
	for rows.Next() {
		sprint, err := scanSprint(rows)
		if err != nil {
			return nil, fmt.Errorf("scan sprint error: %w", err)
		}
		sprints = append(sprints, sprint)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprints error: %w", err)
	}

	return sprints, nil
}

// GetSprint gets one of a project's sprints
func (s *Service) GetSprint(ctx context.Context, projectID string, sprintID string) (*thunderdome.Sprint, error) {
	sprint, err := scanSprint(s.DB.QueryRowContext(ctx, sprintQuery+` AND sp.id = $2`, projectID, sprintID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSprintNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get sprint error: %w", err)
	}

	return sprint, nil
}

func sprintWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if pgErr.ConstraintName == "idx_project_sprint_active" {
			return thunderdome.ErrSprintActive
		}

		return thunderdome.ErrSprintExists
	}

	return fmt.Errorf("%s sprint error: %w", action, err)
}

// sprintState gets the state of one of a project's sprints
func sprintState(ctx context.Context, q querier, projectID string, sprintID string) (string, error) {
	var started, completed bool
	err := q.QueryRowContext(ctx,
		`SELECT started_at IS NOT NULL, completed_at IS NOT NULL FROM thunderdome.project_sprint
		WHERE project_id = $1 AND id = $2`,
		projectID, sprintID,
	).Scan(&started, &completed)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrSprintNotFound
	}
	if err != nil {
		return "", fmt.Errorf("find sprint error: %w", err)
	}

	switch {
	case completed:
		return thunderdome.SprintCompleted, nil
	case started:
		return thunderdome.SprintActive, nil
	}

	return thunderdome.SprintPlanned, nil
}

// checkSprint confirms an item can be put into the sprint: one of the project's that isn't completed
func checkSprint(ctx context.Context, q querier, projectID string, sprintID string) error {
	state, err := sprintState(ctx, q, projectID, sprintID)
	if errors.Is(err, thunderdome.ErrSprintNotFound) {
		return thunderdome.ErrSprintInvalid
	}
	if err != nil {
		return err
	}
	if state == thunderdome.SprintCompleted {
		return thunderdome.ErrSprintCompleted
	}

	return nil
}

// checkSprintTeam confirms a sprint can belong to the team: one that owns the project or takes part in it
func checkSprintTeam(ctx context.Context, q querier, projectID string, teamID string) error {
	if teamID == "" {
		return nil
	}

	var found bool
	if err := q.QueryRowContext(ctx,
		`SELECT EXISTS (
			SELECT 1 FROM thunderdome.project WHERE id = $1 AND team_id = $2::uuid
			UNION ALL
			SELECT 1 FROM thunderdome.project_team WHERE project_id = $1 AND team_id = $2::uuid
		)`,
		projectID, teamID,
	).Scan(&found); err != nil {
		return fmt.Errorf("find sprint team error: %w", err)
	}
	if !found {
		return thunderdome.ErrSprintInvalid
	}

	return nil
}

// CreateSprint adds a planned sprint to a project. The input must be normalized.
func (s *Service) CreateSprint(ctx context.Context, projectID string, userID string,
	input thunderdome.SprintInput,
) (*thunderdome.Sprint, error) {
	var id string
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := checkSprintTeam(ctx, tx, projectID, input.TeamID); err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_sprint (project_id, name, goal, team_id, start_date, end_date, created_by)
			VALUES ($1, $2, $3, NULLIF($7, '')::uuid, NULLIF($4, '')::date, NULLIF($5, '')::date, $6) RETURNING id`,
			projectID, input.Name, input.Goal, input.StartDate, input.EndDate, userID, input.TeamID,
		).Scan(&id); err != nil {
			return sprintWriteError("create", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.GetSprint(ctx, projectID, id)
}

// UpdateSprint replaces the values of a sprint that isn't completed. A running one keeps both its dates. The input
// must be normalized.
func (s *Service) UpdateSprint(ctx context.Context, projectID string, sprintID string,
	input thunderdome.SprintInput,
) (*thunderdome.Sprint, error) {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		state, err := sprintState(ctx, tx, projectID, sprintID)
		if err != nil {
			return err
		}
		if state == thunderdome.SprintCompleted {
			return thunderdome.ErrSprintCompleted
		}
		if state == thunderdome.SprintActive && !thunderdome.ValidSprintPeriod(input.StartDate, input.EndDate) {
			return thunderdome.ErrSprintInvalid
		}

		var stored string
		if err := tx.QueryRowContext(ctx,
			`SELECT COALESCE(team_id::text, '') FROM thunderdome.project_sprint WHERE id = $1`, sprintID,
		).Scan(&stored); err != nil {
			return fmt.Errorf("find sprint team error: %w", err)
		}
		if input.TeamID != stored {
			// a sprint that has started keeps its team: what it recorded belongs to it
			if state != thunderdome.SprintPlanned {
				return thunderdome.ErrSprintInvalid
			}
			if err := checkSprintTeam(ctx, tx, projectID, input.TeamID); err != nil {
				return err
			}
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_sprint SET name = $2, goal = $3, start_date = NULLIF($4, '')::date,
				end_date = NULLIF($5, '')::date, team_id = NULLIF($6, '')::uuid, updated_at = NOW()
			WHERE id = $1`,
			sprintID, input.Name, input.Goal, input.StartDate, input.EndDate, input.TeamID,
		); err != nil {
			return sprintWriteError("update", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.GetSprint(ctx, projectID, sprintID)
}

// DeleteSprint removes a sprint and its record, its items go back to the backlog
func (s *Service) DeleteSprint(ctx context.Context, projectID string, sprintID string, userID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if _, err := sprintState(ctx, tx, projectID, sprintID); err != nil {
			return err
		}
		ids, err := queryIDs(ctx, tx, `SELECT id FROM thunderdome.project_item WHERE sprint_id = $1`, sprintID)
		if err != nil {
			return err
		}
		if err := setGroup(ctx, tx, userID, sprintColumn, ids, "", false); err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_sprint WHERE id = $1`, sprintID,
		); err != nil {
			return fmt.Errorf("delete sprint error: %w", err)
		}

		return nil
	})
}

// StartSprint starts a planned sprint when no other is running, recording what is in it
func (s *Service) StartSprint(ctx context.Context, projectID string, sprintID string, startDate string,
	endDate string,
) error {
	if !thunderdome.ValidSprintPeriod(startDate, endDate) {
		return thunderdome.ErrSprintInvalid
	}

	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		state, err := sprintState(ctx, tx, projectID, sprintID)
		if err != nil {
			return err
		}
		switch state {
		case thunderdome.SprintCompleted:
			return thunderdome.ErrSprintCompleted
		case thunderdome.SprintActive:
			return thunderdome.ErrSprintActive
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_sprint SET start_date = $2::date, end_date = $3::date, started_at = NOW(),
				updated_at = NOW()
			WHERE id = $1`,
			sprintID, startDate, endDate,
		); err != nil {
			return sprintWriteError("start", err)
		}

		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_sprint_item (sprint_id, item_id, at_start, start_points)
			SELECT $1, live.id, TRUE, live.points FROM (`+sprintMembers("$1")+`) live`,
			sprintID,
		); err != nil {
			return fmt.Errorf("record sprint start error: %w", err)
		}

		return queueSprintWebhook(ctx, tx, projectID, sprintID, "", thunderdome.WebhookEventSprintStarted)
	})
}

// CompleteSprint completes the running sprint, recording what is in it. Unfinished items move to a planned sprint or
// back to the backlog, finished ones stay.
func (s *Service) CompleteSprint(ctx context.Context, projectID string, sprintID string, userID string,
	unfinished string, targetID string, extend ...thunderdome.SprintExtension,
) ([]*thunderdome.SprintDropItem, error) {
	var kept []*thunderdome.SprintDropItem

	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		state, err := sprintState(ctx, tx, projectID, sprintID)
		if err != nil {
			return err
		}
		if state != thunderdome.SprintActive {
			return thunderdome.ErrSprintNotActive
		}

		switch unfinished {
		case thunderdome.SprintUnfinishedBacklog:
			targetID = ""
		case thunderdome.SprintUnfinishedMove:
			if targetID == "" || targetID == sprintID {
				return thunderdome.ErrSprintInvalid
			}
			if err := checkSprint(ctx, tx, projectID, targetID); err != nil {
				return err
			}
		default:
			return thunderdome.ErrSprintInvalid
		}

		breaker, err := s.breakBets(ctx, tx, projectID, sprintID, userID, "", extend)
		if err != nil {
			return err
		}
		kept = breaker.kept

		return s.finishSprint(ctx, tx, projectID, sprintID, userID, targetID, breaker)
	})
	if err != nil {
		return nil, err
	}

	return kept, nil
}

// finishSprint records what is in the running sprint, moves what is unfinished to the target, the backlog when empty,
// and completes it
func (s *Service) finishSprint(ctx context.Context, tx *sql.Tx, projectID string, sprintID string, userID string,
	targetID string, breaker *betCircuitBreaker,
) error {
	// recorded before anything moves out
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_sprint_item (sprint_id, item_id, at_end, end_points, end_unestimated,
				end_category, end_not_delivered)
			SELECT $1, live.id, TRUE, live.points, live.unestimated, live.category, live.dropped
			FROM (`+sprintMembers("$1")+`) live
			ON CONFLICT (sprint_id, item_id) DO UPDATE SET at_end = TRUE, end_points = EXCLUDED.end_points,
				end_unestimated = EXCLUDED.end_unestimated, end_category = EXCLUDED.end_category,
				end_not_delivered = EXCLUDED.end_not_delivered`,
		sprintID,
	); err != nil {
		return fmt.Errorf("record sprint completion error: %w", err)
	}

	if err := breaker.move(ctx, tx, sprintID, userID); err != nil {
		return err
	}
	ids, err := queryIDs(ctx, tx,
		`SELECT i.id FROM thunderdome.project_item i
			JOIN thunderdome.item_status s ON s.id = i.status_id
			WHERE i.sprint_id = $1 AND i.archived_at IS NULL AND s.category <> $2`,
		sprintID, thunderdome.ItemCategoryDone,
	)
	if err != nil {
		return err
	}
	if err := setGroup(ctx, tx, userID, sprintColumn, ids, targetID, false); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_sprint SET completed_at = NOW(), completed_to = NULLIF($2, '')::uuid,
				updated_at = NOW()
			WHERE id = $1`,
		sprintID, targetID,
	); err != nil {
		return fmt.Errorf("complete sprint error: %w", err)
	}

	return queueSprintWebhook(ctx, tx, projectID, sprintID, userID, thunderdome.WebhookEventSprintCompleted)
}

// ReopenSprint makes a completed sprint the active one again, when no other is running. The unfinished items its
// completion moved on come back, unless they have been moved since or the sprint they went to has started. Those it
// dropped get their status back, unless it or their sprint has changed since.
func (s *Service) ReopenSprint(ctx context.Context, projectID string, sprintID string, userID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		state, err := sprintState(ctx, tx, projectID, sprintID)
		if err != nil {
			return err
		}
		if state != thunderdome.SprintCompleted {
			return thunderdome.ErrSprintNotCompleted
		}

		// found while the completion is still recorded
		ids, err := queryIDs(ctx, tx,
			`SELECT i.id FROM thunderdome.project_sprint sp
			JOIN thunderdome.project_sprint_item r ON r.sprint_id = sp.id AND r.at_end AND r.end_category <> $2
			JOIN thunderdome.project_item i ON i.id = r.item_id AND i.archived_at IS NULL
				AND i.sprint_id IS NOT DISTINCT FROM sp.completed_to
			LEFT JOIN thunderdome.project_sprint target ON target.id = sp.completed_to
			WHERE sp.id = $1 AND target.started_at IS NULL AND NOT EXISTS (
				SELECT 1 FROM thunderdome.project_sprint_bet_move m WHERE m.sprint_id = sp.id AND m.item_id = i.id
			)`,
			sprintID, thunderdome.ItemCategoryDone,
		)
		if err != nil {
			return err
		}

		if err := restoreDropped(ctx, tx, projectID, sprintID, userID); err != nil {
			return err
		}
		// while the sprint still says when it was completed
		if err := restoreBets(ctx, tx, projectID, sprintID, userID); err != nil {
			return err
		}

		// refused by the index when another sprint is running
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_sprint SET completed_at = NULL, completed_to = NULL, updated_at = NOW()
			WHERE id = $1`,
			sprintID,
		); err != nil {
			return sprintWriteError("reopen", err)
		}
		if err := setGroup(ctx, tx, userID, sprintColumn, ids, sprintID, false); err != nil {
			return err
		}

		// what was recorded at the start stays, the end is recorded again on the next completion
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_sprint_item WHERE sprint_id = $1 AND NOT at_start`, sprintID,
		); err != nil {
			return fmt.Errorf("clear sprint completion error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_sprint_item SET at_end = FALSE, end_points = NULL, end_unestimated = FALSE,
				end_category = NULL, end_not_delivered = FALSE
			WHERE sprint_id = $1`,
			sprintID,
		); err != nil {
			return fmt.Errorf("clear sprint completion error: %w", err)
		}

		return nil
	})
}

// ListSprintReport gets what was recorded of the items of a completed sprint, in their current order. Items deleted
// since are gone from it.
func (s *Service) ListSprintReport(ctx context.Context, projectID string, sprintID string,
) ([]*thunderdome.SprintReportItem, error) {
	state, err := sprintState(ctx, s.DB, projectID, sprintID)
	if err != nil {
		return nil, err
	}
	if state != thunderdome.SprintCompleted {
		return nil, thunderdome.ErrSprintNotCompleted
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT i.id, i.item_key, i.title, r.at_start, r.at_end,
			COALESCE(r.end_category = $2, FALSE) AND NOT r.end_not_delivered, r.end_not_delivered,
			r.start_points::float8, r.end_points::float8
		FROM thunderdome.project_sprint_item r
		JOIN thunderdome.project_item i ON i.id = r.item_id
		WHERE r.sprint_id = $1
		ORDER BY i.rank, i.id`,
		sprintID, thunderdome.ItemCategoryDone,
	)
	if err != nil {
		return nil, fmt.Errorf("list sprint report error: %w", err)
	}
	defer rows.Close()

	items := make([]*thunderdome.SprintReportItem, 0)
	for rows.Next() {
		item := &thunderdome.SprintReportItem{}
		if err := rows.Scan(&item.ID, &item.ItemKey, &item.Title, &item.AtStart, &item.AtEnd, &item.Done,
			&item.Dropped,
			&item.StartPoints, &item.EndPoints); err != nil {
			return nil, fmt.Errorf("scan sprint report error: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint report error: %w", err)
	}

	return items, nil
}

// SetItemsSprint puts active items into a sprint that isn't completed, or into the backlog when it is empty. With
// includeChildren the items under each go too, other than any in a sprint of their own. A single item can be ranked
// at the same time, as when dragged into place.
func (s *Service) SetItemsSprint(ctx context.Context, projectID string, userID string, itemIDs []string,
	sprintID string, includeChildren bool, afterID string, beforeID string,
) error {
	ranking := afterID != "" || beforeID != ""
	if ranking && len(itemIDs) != 1 {
		return thunderdome.ErrItemRankInvalid
	}

	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if sprintID != "" {
			if err := checkSprint(ctx, tx, projectID, sprintID); err != nil {
				return err
			}
		}
		ids, err := itemsToGroup(ctx, tx, projectID, sprintColumn, itemIDs, includeChildren)
		if err != nil {
			return err
		}
		if sprintID != "" {
			if err := checkDefinitionReady(ctx, tx, projectID, ids...); err != nil {
				return err
			}
		}
		if err := setGroup(ctx, tx, userID, sprintColumn, ids, sprintID, true); err != nil {
			return err
		}
		if !ranking {
			return nil
		}

		return placeItem(ctx, tx, projectID, itemIDs[0], afterID, beforeID)
	})
}
