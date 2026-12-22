package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// limitedColumn is a column an item was put in, of a board that keeps its columns to their limits
type limitedColumn struct {
	boardID, boardName, teamID string
	filters                    []byte
	limit                      int
	byStatus                   bool
	// fromSame is whether the item had a status of the same category before, and fromBacklog whether that was one the
	// board leaves out
	fromSame, fromBacklog bool
}

// checkBoardLimits refuses a change that put an item in a full column of a board that blocks that. It comes after the
// status is saved and before the change is committed, so that the item counts as the board will show it. fromStatusID
// is the status the item had, empty for a new one, which can always be added to the To do column.
func (s *Service) checkBoardLimits(ctx context.Context, tx *sql.Tx, projectID string, itemID string,
	fromStatusID string,
) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT b.id, b.name, COALESCE(b.team_id::text, ''), b.filters, l.wip_limit, b.column_mode = $4,
			COALESCE(was.category = st.category, false),
			EXISTS (SELECT 1 FROM thunderdome.project_backlog_status bs
				WHERE bs.board_id = b.id AND bs.status_id = was.id AND was.category = $5)
		FROM thunderdome.project_item i
		JOIN thunderdome.item_status st ON st.id = i.status_id
		JOIN thunderdome.project_board b ON b.project_id = i.project_id AND b.block_full_columns
		LEFT JOIN thunderdome.item_status was ON was.id::text = $3
		CROSS JOIN LATERAL (
			SELECT sl.wip_limit FROM thunderdome.project_board_status_limit sl
			WHERE b.column_mode = $4 AND sl.board_id = b.id AND sl.status_id = st.id
			UNION ALL
			SELECT cl.wip_limit FROM thunderdome.project_board_limit cl
			WHERE b.column_mode <> $4 AND cl.board_id = b.id AND cl.category = st.category
		) l
		WHERE i.project_id = $1 AND i.id = $2 AND ($3 <> '' OR st.category <> $5)
		ORDER BY b.is_default DESC, b.id`,
		projectID, itemID, fromStatusID, thunderdome.BoardColumnModeStatus, thunderdome.ItemCategoryToDo,
	)
	if err != nil {
		return fmt.Errorf("list limited columns error: %w", err)
	}
	defer rows.Close()

	var columns []limitedColumn
	for rows.Next() {
		var c limitedColumn
		if err := rows.Scan(&c.boardID, &c.boardName, &c.teamID, &c.filters, &c.limit, &c.byStatus, &c.fromSame,
			&c.fromBacklog); err != nil {
			return fmt.Errorf("scan limited column error: %w", err)
		}
		columns = append(columns, c)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list limited columns error: %w", err)
	}

	for _, c := range columns {
		if err := checkColumnLimit(ctx, tx, projectID, itemID, c); err != nil {
			return err
		}
	}

	return nil
}

func checkColumnLimit(ctx context.Context, tx *sql.Tx, projectID string, itemID string, c limitedColumn) error {
	sprintID, err := boardSprint(ctx, tx, projectID, c.teamID)
	if err != nil {
		return err
	}
	// it was in the column already, unless the board left it out for being in the backlog, which a sprint's isn't
	if !c.byStatus && c.fromSame && (!c.fromBacklog || sprintID != "") {
		return nil
	}

	filter, err := boardFilter(c.filters)
	if err != nil {
		return err
	}
	filter.BoardID, filter.SprintID, filter.HideOldDone, filter.HideBacklog = c.boardID, sprintID, true, true
	filter.HideUnbetPitches = true
	conditions, args := itemConditions(projectID, filter)
	args = append(args, itemID)
	item := fmt.Sprintf("$%d", len(args))
	same := `st.category = (SELECT own.category FROM thunderdome.project_item o
		JOIN thunderdome.item_status own ON own.id = o.status_id WHERE o.id = ` + item + `)`
	if c.byStatus {
		same = `st.id = (SELECT o.status_id FROM thunderdome.project_item o WHERE o.id = ` + item + `)`
	}

	var count int
	var shown bool
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*), COALESCE(BOOL_OR(i.id = `+item+`), false)
		FROM thunderdome.project_item i JOIN thunderdome.item_status st ON st.id = i.status_id
		WHERE `+strings.Join(conditions, " AND ")+` AND `+same, args...,
	).Scan(&count, &shown); err != nil {
		return fmt.Errorf("count board column error: %w", err)
	}
	if shown && count > c.limit {
		return &thunderdome.BoardColumnFullError{Board: c.boardName, Limit: c.limit}
	}

	return nil
}

// boardSprint is the running sprint a board opens with: that of its team, or for a board of the whole project the one
// of no team before any other. Empty when there is none, or when the project doesn't use sprints.
func boardSprint(ctx context.Context, tx *sql.Tx, projectID string, teamID string) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx,
		`SELECT sp.id FROM thunderdome.project_sprint sp
		WHERE sp.project_id = $1 AND sp.started_at IS NOT NULL AND sp.completed_at IS NULL
			AND ($2 = '' OR sp.team_id::text = $2)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
				WHERE f.project_id = $1 AND f.feature = $3)
		ORDER BY sp.team_id IS NOT NULL, sp.start_date NULLS LAST, sp.created_at, sp.id
		LIMIT 1`,
		projectID, teamID, thunderdome.ProjectFeatureSprints,
	).Scan(&id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("find board sprint error: %w", err)
	}

	return id, nil
}

// boardFilter reads the filters of a board, which are named by thunderdome.BoardFilterNames
func boardFilter(stored []byte) (thunderdome.ItemFilter, error) {
	var filter thunderdome.ItemFilter
	if len(stored) == 0 {
		return filter, nil
	}
	var values map[string]string
	if err := json.Unmarshal(stored, &values); err != nil {
		return filter, fmt.Errorf("read board filters error: %w", err)
	}
	filter.TypeID, filter.PriorityID = values["typeId"], values["priorityId"]
	filter.AssigneeID, filter.ReporterID = values["assigneeId"], values["reporterId"]
	filter.Label, filter.ReleaseID = strings.TrimSpace(values["label"]), values["releaseId"]
	filter.Flagged = values["flagged"] == "true"
	filter.TechDebt = values["techDebt"] == "true"

	return filter, nil
}
