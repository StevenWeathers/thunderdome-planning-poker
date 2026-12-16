package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// pointsText matches story points that are a number, here and in queries
const pointsText = `^([0-9]+([.][0-9]+)?|[.][0-9]+)$`

var pointsPattern = regexp.MustCompile(pointsText)

// replayItems loads items as they are now, with the history that decides how they counted
func (s *Service) replayItems(ctx context.Context, projectID string, ids []string) (map[string]replayItem, error) {
	items := make(map[string]replayItem, len(ids))

	rows, err := s.DB.QueryContext(ctx,
		`SELECT i.id, i.created_at, COALESCE(i.sprint_id::text, ''), COALESCE(i.release_id::text, ''), st.category, COALESCE(i.parent_id::text, ''),
			COALESCE(i.story_points, ''), i.archived_at IS NOT NULL, st.not_delivered
		FROM thunderdome.project_item i
		JOIN thunderdome.item_status st ON st.id = i.status_id
		WHERE i.project_id = $1 AND i.id = ANY($2::text[]::uuid[])`,
		projectID, ids,
	)
	if err != nil {
		return nil, fmt.Errorf("list report items error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, storyPoints string
		var item replayItem
		if err := rows.Scan(&id, &item.createdAt, &item.now.sprintID, &item.now.releaseID, &item.now.category, &item.now.parentID,
			&storyPoints, &item.now.archived, &item.now.dropped); err != nil {
			return nil, fmt.Errorf("scan report item error: %w", err)
		}
		item.now.points = numericPoints(storyPoints)
		items[id] = item
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list report items error: %w", err)
	}

	// history keeps which status an item had, whether that status drops work is as it is set now
	droppedIDs, err := queryIDs(ctx, s.DB, `SELECT id FROM thunderdome.item_status WHERE not_delivered`)
	if err != nil {
		return nil, err
	}

	history, err := s.DB.QueryContext(ctx,
		`SELECT id, item_id, field, old_value, created_at FROM thunderdome.project_item_history
		WHERE item_id = ANY($1::text[]::uuid[]) AND field = ANY($2::text[])`,
		ids, []string{
			thunderdome.ItemHistorySprint, thunderdome.ItemHistoryRelease, thunderdome.ItemHistoryStatus,
			thunderdome.ItemHistoryParent,
			thunderdome.ItemHistoryStoryPoints, thunderdome.ItemHistoryArchived, thunderdome.ItemHistoryRestored,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("list report history error: %w", err)
	}
	defer history.Close()

	for history.Next() {
		var change replayChange
		var itemID string
		var from []byte
		if err := history.Scan(&change.id, &itemID, &change.field, &from, &change.at); err != nil {
			return nil, fmt.Errorf("scan report history error: %w", err)
		}
		if err := json.Unmarshal(from, &change.from); err != nil {
			return nil, fmt.Errorf("read report history error: %w", err)
		}
		change.fromDropped = change.field == thunderdome.ItemHistoryStatus &&
			slices.Contains(droppedIDs, firstValue(change.from).ID)
		if item, ok := items[itemID]; ok {
			item.changes = append(item.changes, change)
			items[itemID] = item
		}
	}
	if err := history.Err(); err != nil {
		return nil, fmt.Errorf("list report history error: %w", err)
	}

	return items, nil
}

// sprintCandidates gets the items that are or ever were in a sprint, along with everything above them, now or before,
// which decides how their points count
func (s *Service) sprintCandidates(ctx context.Context, projectID string, sprintID string) ([]string, error) {
	return s.groupCandidates(ctx, projectID, "sprint_id", thunderdome.ItemHistorySprint, sprintID)
}

// groupCandidates is sprintCandidates for a group an item is in by the column and history field given, which are the
// code's own, never input
func (s *Service) groupCandidates(ctx context.Context, projectID string, column string, field string, groupID string,
) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx,
		`WITH RECURSIVE above AS (
			-- what each item of the project has been under
			SELECT i.id AS item_id, i.parent_id FROM thunderdome.project_item i
			WHERE i.project_id = $1 AND i.parent_id IS NOT NULL
			UNION
			SELECT h.item_id, (h.old_value->0->>'id')::uuid FROM thunderdome.project_item_history h
			JOIN thunderdome.project_item i ON i.id = h.item_id
			WHERE i.project_id = $1 AND h.field = $4 AND h.old_value->0->>'id' IS NOT NULL
		), members AS (
			SELECT id FROM thunderdome.project_item WHERE project_id = $1 AND `+column+` = $2
			UNION
			SELECT h.item_id FROM thunderdome.project_item_history h
			JOIN thunderdome.project_item i ON i.id = h.item_id
			WHERE i.project_id = $1 AND h.field = $3
				AND (h.old_value->0->>'id' = $2::text OR h.new_value->0->>'id' = $2::text)
		), tree AS (
			SELECT id FROM members
			UNION SELECT above.parent_id FROM above JOIN tree ON above.item_id = tree.id
		)
		SELECT id FROM tree`,
		projectID, groupID, field, thunderdome.ItemHistoryParent,
	)
	if err != nil {
		return nil, fmt.Errorf("list sprint candidates error: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan sprint candidate error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint candidates error: %w", err)
	}

	return ids, nil
}

// GetSprintBurndown follows the work left in a sprint that has started, in days offsetMinutes ahead of UTC
func (s *Service) GetSprintBurndown(ctx context.Context, projectID string, sprintID string, offsetMinutes int,
) (*thunderdome.SprintBurndown, error) {
	period := sprintPeriod{id: sprintID}
	var startedAt, completedAt sql.NullTime
	err := s.DB.QueryRowContext(ctx,
		`SELECT id, COALESCE(to_char(start_date, 'YYYY-MM-DD'), ''), COALESCE(to_char(end_date, 'YYYY-MM-DD'), ''),
			started_at, completed_at
		FROM thunderdome.project_sprint WHERE project_id = $1 AND id = $2`,
		projectID, sprintID,
	).Scan(&period.id, &period.startDate, &period.endDate, &startedAt, &completedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSprintNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find sprint for burndown error: %w", err)
	}
	if !startedAt.Valid {
		return nil, thunderdome.ErrSprintNotActive
	}
	period.startedAt = startedAt.Time
	if completedAt.Valid {
		period.completedAt = &completedAt.Time
	}

	ids, err := s.sprintCandidates(ctx, projectID, period.id)
	if err != nil {
		return nil, err
	}
	items, err := s.replayItems(ctx, projectID, ids)
	if err != nil {
		return nil, err
	}

	// the database's clock stamped the history, so it says what now is
	var now time.Time
	if err := s.DB.QueryRowContext(ctx, `SELECT NOW()`).Scan(&now); err != nil {
		return nil, fmt.Errorf("get report time error: %w", err)
	}

	return burndown(items, period, now, time.FixedZone("viewer", offsetMinutes*60)), nil
}

// ListVelocity gets what the latest completed sprints committed to and finished, oldest first. Only those of one team
// when given, see sprintTeamFilter.
func (s *Service) ListVelocity(ctx context.Context, projectID string, teamID string,
) ([]*thunderdome.SprintVelocity, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT sp.id, sp.name, sp.completed_at,
			COUNT(*) FILTER (WHERE r.at_start),
			COALESCE(SUM(r.start_points) FILTER (WHERE r.at_start), 0)::float8,
			COUNT(*) FILTER (WHERE r.at_end AND r.end_category = $2 AND NOT r.end_not_delivered),
			COALESCE(SUM(r.end_points) FILTER (WHERE r.at_end AND r.end_category = $2 AND NOT r.end_not_delivered),
				0)::float8
		FROM thunderdome.project_sprint sp
		LEFT JOIN thunderdome.project_sprint_item r ON r.sprint_id = sp.id
		WHERE sp.project_id = $1 AND sp.completed_at IS NOT NULL AND `+sprintTeamFilter("$4::text")+`
		GROUP BY sp.id
		ORDER BY sp.completed_at DESC, sp.id
		LIMIT $3`,
		projectID, thunderdome.ItemCategoryDone, thunderdome.VelocitySprints, teamID,
	)
	if err != nil {
		return nil, fmt.Errorf("list velocity error: %w", err)
	}
	defer rows.Close()

	sprints := make([]*thunderdome.SprintVelocity, 0)
	for rows.Next() {
		v := &thunderdome.SprintVelocity{}
		if err := rows.Scan(&v.ID, &v.Name, &v.CompletedAt, &v.Committed.Items, &v.Committed.Points,
			&v.Completed.Items, &v.Completed.Points); err != nil {
			return nil, fmt.Errorf("scan velocity error: %w", err)
		}
		sprints = append(sprints, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list velocity error: %w", err)
	}
	slices.Reverse(sprints)

	return sprints, nil
}

// labeled is the condition for an item, as `i`, having the label a parameter names, any item when it is empty
func labeled(param string) string {
	return `(` + param + `::text = '' OR EXISTS (
		SELECT 1 FROM unnest(i.labels) AS label WHERE lower(label) = lower(` + param + `::text)))`
}

// ListCycleTimes gets how long the items that were delivered, and finished in the last days, took. Finishing is the
// last move into a done status, starting the first into one in progress. Points count as they do in a sprint: an item's
// own are skipped when delivered work under it has some, so that adding them up counts nothing twice.
func (s *Service) ListCycleTimes(ctx context.Context, projectID string, filter thunderdome.ReportFilter,
) ([]*thunderdome.CycleTimeItem, error) {
	rows, err := s.DB.QueryContext(ctx,
		`WITH RECURSIVE covered AS (
			SELECT c.parent_id AS id FROM thunderdome.project_item c
			JOIN thunderdome.item_status cs ON cs.id = c.status_id
			WHERE c.project_id = $1 AND c.parent_id IS NOT NULL AND c.story_points ~ $7 AND NOT cs.not_delivered
			UNION
			SELECT p.parent_id FROM covered JOIN thunderdome.project_item p ON p.id = covered.id
			WHERE p.parent_id IS NOT NULL
		)
		SELECT i.id, i.item_key, i.title, times.finished_at,
			EXTRACT(EPOCH FROM times.finished_at - i.created_at)::float8 / 86400,
			CASE WHEN times.started_at <= times.finished_at
				THEN EXTRACT(EPOCH FROM times.finished_at - times.started_at)::float8 / 86400 END,
			CASE WHEN i.story_points ~ $7 AND NOT EXISTS (SELECT 1 FROM covered WHERE covered.id = i.id)
				THEN i.story_points::float8 ELSE 0 END
		FROM thunderdome.project_item i
		JOIN thunderdome.item_status st ON st.id = i.status_id AND st.category = $2 AND NOT st.not_delivered
		CROSS JOIN LATERAL (
			SELECT MAX(h.created_at) FILTER (WHERE h.new_value->0->>'category' = $2
					AND COALESCE(h.old_value->0->>'category', '') <> $2) AS finished_at,
				MIN(h.created_at) FILTER (WHERE h.new_value->0->>'category' = $3) AS started_at
			FROM thunderdome.project_item_history h
			WHERE h.item_id = i.id AND h.field = ANY($4::text[])
		) times
		WHERE i.project_id = $1 AND times.finished_at >= NOW() - make_interval(days => $5)
			AND ($6 = '' OR i.type_id::text = $6) AND `+labeled("$8")+`
		ORDER BY times.finished_at, i.id`,
		projectID, thunderdome.ItemCategoryDone, thunderdome.ItemCategoryInProgress,
		[]string{thunderdome.ItemHistoryCreated, thunderdome.ItemHistoryStatus}, filter.Days, filter.TypeID, pointsText,
		filter.Label,
	)
	if err != nil {
		return nil, fmt.Errorf("list cycle times error: %w", err)
	}
	defer rows.Close()

	items := make([]*thunderdome.CycleTimeItem, 0)
	for rows.Next() {
		item := &thunderdome.CycleTimeItem{}
		if err := rows.Scan(&item.ID, &item.ItemKey, &item.Title, &item.FinishedAt, &item.LeadDays,
			&item.CycleDays, &item.Points); err != nil {
			return nil, fmt.Errorf("scan cycle time error: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list cycle times error: %w", err)
	}

	return items, nil
}
