package storyboard

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// snapshotQuery reads a storyboard as the document a snapshot keeps. Rows are kept as they are, with their ids, so that
// restoring a snapshot puts back the same goals, columns and stories.
const snapshotQuery = `SELECT jsonb_build_object(
	'version', 1,
	'colorLegend', (SELECT color_legend FROM thunderdome.storyboard WHERE id = $1),
	'journeyEnabled', (SELECT journey_enabled FROM thunderdome.storyboard WHERE id = $1),
	'personas', (SELECT COALESCE(jsonb_agg(to_jsonb(r)), '[]') FROM thunderdome.storyboard_persona r WHERE r.storyboard_id = $1),
	'labels', (SELECT COALESCE(jsonb_agg(to_jsonb(r)), '[]') FROM thunderdome.storyboard_label r WHERE r.storyboard_id = $1),
	'releases', (SELECT COALESCE(jsonb_agg(to_jsonb(r)), '[]') FROM thunderdome.storyboard_release r WHERE r.storyboard_id = $1),
	'activities', (SELECT COALESCE(jsonb_agg(to_jsonb(r)), '[]') FROM thunderdome.storyboard_activity r WHERE r.storyboard_id = $1),
	'goals', (SELECT COALESCE(jsonb_agg(to_jsonb(r)), '[]') FROM thunderdome.storyboard_goal r WHERE r.storyboard_id = $1),
	'columns', (SELECT COALESCE(jsonb_agg(to_jsonb(r)), '[]') FROM thunderdome.storyboard_column r WHERE r.storyboard_id = $1),
	'stories', (SELECT COALESCE(jsonb_agg(to_jsonb(r)), '[]') FROM thunderdome.storyboard_story r WHERE r.storyboard_id = $1),
	'goalPersonas', (SELECT COALESCE(jsonb_agg(to_jsonb(r)), '[]') FROM thunderdome.storyboard_goal_persona r
		JOIN thunderdome.storyboard_goal g ON g.id = r.goal_id WHERE g.storyboard_id = $1),
	'columnPersonas', (SELECT COALESCE(jsonb_agg(to_jsonb(r)), '[]') FROM thunderdome.storyboard_column_persona r
		JOIN thunderdome.storyboard_column c ON c.id = r.column_id WHERE c.storyboard_id = $1),
	'storyLabels', (SELECT COALESCE(jsonb_agg(to_jsonb(r)), '[]') FROM thunderdome.storyboard_story_label r
		JOIN thunderdome.storyboard_story s ON s.id = r.story_id WHERE s.storyboard_id = $1),
	'criteria', (SELECT COALESCE(jsonb_agg(to_jsonb(r)), '[]') FROM thunderdome.storyboard_story_criterion r WHERE r.storyboard_id = $1),
	'notes', (SELECT COALESCE(jsonb_agg(to_jsonb(r)), '[]') FROM thunderdome.storyboard_story_note r WHERE r.storyboard_id = $1),
	'dependencies', (SELECT COALESCE(jsonb_agg(to_jsonb(r)), '[]') FROM thunderdome.storyboard_story_dependency r WHERE r.storyboard_id = $1),
	'journeyCells', (SELECT COALESCE(jsonb_agg(to_jsonb(r)), '[]') FROM thunderdome.storyboard_journey_cell r WHERE r.storyboard_id = $1)
)`

// restoreStatements put a storyboard back as a snapshot has it. $1 is the storyboard and $2 the snapshot. What the
// snapshot doesn't have is removed, what it has is written over what is there, so stories that are still on the board
// keep their comments and attachments. Stories that were deleted since lose theirs, and are not part of a snapshot.
var restoreStatements = []string{
	`UPDATE thunderdome.storyboard
		SET color_legend = COALESCE($2::jsonb->'colorLegend', color_legend),
			journey_enabled = COALESCE(($2::jsonb->>'journeyEnabled')::boolean, false), updated_date = NOW()
		WHERE id = $1`,
	// rows that the snapshot doesn't have, stories first so that nothing is left pointing at what is removed
	`DELETE FROM thunderdome.storyboard_story WHERE storyboard_id = $1
		AND id NOT IN (SELECT (e->>'id')::uuid FROM jsonb_array_elements($2::jsonb->'stories') e)`,
	`DELETE FROM thunderdome.storyboard_column WHERE storyboard_id = $1
		AND id NOT IN (SELECT (e->>'id')::uuid FROM jsonb_array_elements($2::jsonb->'columns') e)`,
	`DELETE FROM thunderdome.storyboard_goal WHERE storyboard_id = $1
		AND id NOT IN (SELECT (e->>'id')::uuid FROM jsonb_array_elements($2::jsonb->'goals') e)`,
	`DELETE FROM thunderdome.storyboard_release WHERE storyboard_id = $1
		AND id NOT IN (SELECT (e->>'id')::uuid FROM jsonb_array_elements($2::jsonb->'releases') e)`,
	`DELETE FROM thunderdome.storyboard_label WHERE storyboard_id = $1
		AND id NOT IN (SELECT (e->>'id')::uuid FROM jsonb_array_elements($2::jsonb->'labels') e)`,
	// personas are named uniquely, so they are all put back, which also clears what pointed at them
	`DELETE FROM thunderdome.storyboard_persona WHERE storyboard_id = $1`,
	`INSERT INTO thunderdome.storyboard_persona (id, storyboard_id, name, role, description, created_date, updated_date)
		SELECT r.id, $1, r.name, r.role, r.description, r.created_date, r.updated_date
		FROM jsonb_populate_recordset(NULL::thunderdome.storyboard_persona, $2::jsonb->'personas') r`,
	`INSERT INTO thunderdome.storyboard_label (id, storyboard_id, name, color, created_date)
		SELECT r.id, $1, r.name, r.color, r.created_date
		FROM jsonb_populate_recordset(NULL::thunderdome.storyboard_label, $2::jsonb->'labels') r
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, color = EXCLUDED.color`,
	// the order of what stays is made unique, so that rows can take each other's place while they are written
	`UPDATE thunderdome.storyboard_release SET display_order = 'z~' || id WHERE storyboard_id = $1`,
	`INSERT INTO thunderdome.storyboard_release (id, storyboard_id, name, description, target_date, display_order, created_date, updated_date)
		SELECT r.id, $1, r.name, r.description, r.target_date, r.display_order, r.created_date, r.updated_date
		FROM jsonb_populate_recordset(NULL::thunderdome.storyboard_release, $2::jsonb->'releases') r
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, description = EXCLUDED.description,
			target_date = EXCLUDED.target_date, display_order = EXCLUDED.display_order`,
	`UPDATE thunderdome.storyboard_goal SET display_order = 'z~' || id WHERE storyboard_id = $1`,
	`INSERT INTO thunderdome.storyboard_goal (id, storyboard_id, name, description, display_order, default_story_color, created_date, updated_date)
		SELECT r.id, $1, r.name, COALESCE(r.description, ''), r.display_order, r.default_story_color, r.created_date, r.updated_date
		FROM jsonb_populate_recordset(NULL::thunderdome.storyboard_goal, $2::jsonb->'goals') r
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, description = EXCLUDED.description,
			display_order = EXCLUDED.display_order, default_story_color = EXCLUDED.default_story_color, updated_date = NOW()`,
	// activities come before the columns that refer to them, and snapshots from before there were any have none
	`DELETE FROM thunderdome.storyboard_activity WHERE storyboard_id = $1
		AND id NOT IN (SELECT (e->>'id')::uuid FROM jsonb_array_elements($2::jsonb->'activities') e)`,
	`INSERT INTO thunderdome.storyboard_activity (id, storyboard_id, name, created_date, updated_date)
		SELECT r.id, $1, r.name, r.created_date, r.updated_date
		FROM jsonb_populate_recordset(NULL::thunderdome.storyboard_activity, $2::jsonb->'activities') r
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, updated_date = NOW()`,
	`UPDATE thunderdome.storyboard_column SET display_order = 'z~' || id WHERE storyboard_id = $1`,
	`INSERT INTO thunderdome.storyboard_column (id, storyboard_id, goal_id, name, display_order, default_story_color, activity_id, created_date, updated_date)
		SELECT r.id, $1, r.goal_id, r.name, r.display_order, r.default_story_color, r.activity_id, r.created_date, r.updated_date
		FROM jsonb_populate_recordset(NULL::thunderdome.storyboard_column, $2::jsonb->'columns') r
		ON CONFLICT (id) DO UPDATE SET goal_id = EXCLUDED.goal_id, name = EXCLUDED.name,
			display_order = EXCLUDED.display_order, default_story_color = EXCLUDED.default_story_color,
			activity_id = EXCLUDED.activity_id, updated_date = NOW()`,
	`UPDATE thunderdome.storyboard_story SET display_order = 'z~' || id WHERE storyboard_id = $1`,
	// people and statuses that are gone since are left out rather than stopping the restore
	`INSERT INTO thunderdome.storyboard_story (id, storyboard_id, goal_id, column_id, name, color, content, points, link,
			display_order, status, status_id, release_id, assignee_id, due_date, hidden, author_id,
			archived_at, archived_by, created_date, updated_date)
		SELECT r.id, $1, r.goal_id, r.column_id, r.name, r.color, r.content, r.points, r.link,
			r.display_order, r.status, (SELECT i.id FROM thunderdome.item_status i WHERE i.id = r.status_id),
			(SELECT rel.id FROM thunderdome.storyboard_release rel WHERE rel.id = r.release_id),
			(SELECT u.id FROM thunderdome.users u WHERE u.id = r.assignee_id), r.due_date, r.hidden,
			(SELECT u.id FROM thunderdome.users u WHERE u.id = r.author_id),
			r.archived_at, (SELECT u.id FROM thunderdome.users u WHERE u.id = r.archived_by), r.created_date, r.updated_date
		FROM jsonb_populate_recordset(NULL::thunderdome.storyboard_story, $2::jsonb->'stories') r
		ON CONFLICT (id) DO UPDATE SET goal_id = EXCLUDED.goal_id, column_id = EXCLUDED.column_id, name = EXCLUDED.name,
			color = EXCLUDED.color, content = EXCLUDED.content, points = EXCLUDED.points, link = EXCLUDED.link,
			display_order = EXCLUDED.display_order, status = EXCLUDED.status, status_id = EXCLUDED.status_id,
			release_id = EXCLUDED.release_id, assignee_id = EXCLUDED.assignee_id,
			due_date = EXCLUDED.due_date, hidden = EXCLUDED.hidden, archived_at = EXCLUDED.archived_at,
			archived_by = EXCLUDED.archived_by, updated_date = NOW()`,
	`DELETE FROM thunderdome.storyboard_goal_persona WHERE goal_id IN
		(SELECT id FROM thunderdome.storyboard_goal WHERE storyboard_id = $1)`,
	`INSERT INTO thunderdome.storyboard_goal_persona (goal_id, persona_id, created_date)
		SELECT r.goal_id, r.persona_id, r.created_date
		FROM jsonb_populate_recordset(NULL::thunderdome.storyboard_goal_persona, $2::jsonb->'goalPersonas') r
		ON CONFLICT DO NOTHING`,
	`DELETE FROM thunderdome.storyboard_column_persona WHERE column_id IN
		(SELECT id FROM thunderdome.storyboard_column WHERE storyboard_id = $1)`,
	`INSERT INTO thunderdome.storyboard_column_persona (column_id, persona_id, created_date)
		SELECT r.column_id, r.persona_id, r.created_date
		FROM jsonb_populate_recordset(NULL::thunderdome.storyboard_column_persona, $2::jsonb->'columnPersonas') r
		ON CONFLICT DO NOTHING`,
	`DELETE FROM thunderdome.storyboard_story_label WHERE story_id IN
		(SELECT id FROM thunderdome.storyboard_story WHERE storyboard_id = $1)`,
	`INSERT INTO thunderdome.storyboard_story_label (story_id, label_id)
		SELECT r.story_id, r.label_id
		FROM jsonb_populate_recordset(NULL::thunderdome.storyboard_story_label, $2::jsonb->'storyLabels') r
		ON CONFLICT DO NOTHING`,
	`DELETE FROM thunderdome.storyboard_story_criterion WHERE storyboard_id = $1`,
	`INSERT INTO thunderdome.storyboard_story_criterion (id, storyboard_id, story_id, text, done, created_date)
		SELECT r.id, $1, r.story_id, r.text, r.done, r.created_date
		FROM jsonb_populate_recordset(NULL::thunderdome.storyboard_story_criterion, $2::jsonb->'criteria') r`,
	`DELETE FROM thunderdome.storyboard_story_note WHERE storyboard_id = $1`,
	`INSERT INTO thunderdome.storyboard_story_note (id, storyboard_id, story_id, kind, text, user_id, created_date)
		SELECT r.id, $1, r.story_id, r.kind, r.text, (SELECT u.id FROM thunderdome.users u WHERE u.id = r.user_id), r.created_date
		FROM jsonb_populate_recordset(NULL::thunderdome.storyboard_story_note, $2::jsonb->'notes') r`,
	`DELETE FROM thunderdome.storyboard_story_dependency WHERE storyboard_id = $1`,
	`INSERT INTO thunderdome.storyboard_story_dependency (storyboard_id, story_id, depends_on_id)
		SELECT $1::uuid, r.story_id, r.depends_on_id
		FROM jsonb_populate_recordset(NULL::thunderdome.storyboard_story_dependency, $2::jsonb->'dependencies') r
		ON CONFLICT DO NOTHING`,
	`DELETE FROM thunderdome.storyboard_journey_cell WHERE storyboard_id = $1`,
	`INSERT INTO thunderdome.storyboard_journey_cell (storyboard_id, column_id, row_kind, text, emotion, persona_id, updated_date)
		SELECT $1::uuid, r.column_id, r.row_kind, r.text, r.emotion, r.persona_id, r.updated_date
		FROM jsonb_populate_recordset(NULL::thunderdome.storyboard_journey_cell, $2::jsonb->'journeyCells') r`,
	// a snapshot from before there were activities has them as a row of the journey
	journeyActivitiesStatement,
	`DELETE FROM thunderdome.storyboard_journey_cell WHERE storyboard_id = $1 AND row_kind = 'activity'`,
}

// CreateStoryboardSnapshot keeps a named copy of a storyboard, up to the most a storyboard has
func (d *Service) CreateStoryboardSnapshot(ctx context.Context, storyboardID string, userID string, name string) (*thunderdome.StoryboardSnapshot, error) {
	if !isUUID(userID) {
		userID = ""
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("create storyboard snapshot begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// a storyboard is locked while it is counted, so that two requests can't both take the last place
	if _, err := tx.ExecContext(ctx, `SELECT 1 FROM thunderdome.storyboard WHERE id = $1 FOR UPDATE`, storyboardID); err != nil {
		return nil, fmt.Errorf("create storyboard snapshot lock error: %w", err)
	}
	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT count(*) FROM thunderdome.storyboard_snapshot WHERE storyboard_id = $1`, storyboardID,
	).Scan(&count); err != nil {
		return nil, fmt.Errorf("create storyboard snapshot count error: %w", err)
	}
	if count >= thunderdome.StoryboardMaxSnapshots {
		return nil, thunderdome.ErrStoryboardSnapshotLimit
	}

	var data []byte
	if err := tx.QueryRowContext(ctx, snapshotQuery, storyboardID).Scan(&data); err != nil {
		return nil, fmt.Errorf("create storyboard snapshot read error: %w", err)
	}

	snapshot := &thunderdome.StoryboardSnapshot{Name: name, CreatedBy: userID}
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.storyboard_snapshot (storyboard_id, name, data, created_by)
		VALUES ($1, $2, $3, NULLIF($4, '')::uuid)
		RETURNING id, created_at, jsonb_array_length(data->'goals'), jsonb_array_length(data->'stories'),
			COALESCE((SELECT u.name FROM thunderdome.users u WHERE u.id = created_by), '');`,
		storyboardID, name, data, userID,
	).Scan(&snapshot.ID, &snapshot.CreatedAt, &snapshot.Goals, &snapshot.Stories, &snapshot.CreatedByName); err != nil {
		return nil, fmt.Errorf("create storyboard snapshot insert error: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("create storyboard snapshot commit error: %w", err)
	}

	return snapshot, nil
}

// GetStoryboardSnapshots lists the snapshots of a storyboard, the latest first
func (d *Service) GetStoryboardSnapshots(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardSnapshot, error) {
	rows, err := d.DB.QueryContext(ctx,
		`SELECT s.id, s.name, COALESCE(s.created_by::text, ''), COALESCE(u.name, ''), s.created_at,
			jsonb_array_length(s.data->'goals'), jsonb_array_length(s.data->'stories')
		FROM thunderdome.storyboard_snapshot s
		LEFT JOIN thunderdome.users u ON u.id = s.created_by
		WHERE s.storyboard_id = $1
		ORDER BY s.created_at DESC, s.id;`,
		storyboardID,
	)
	if err != nil {
		return nil, fmt.Errorf("get storyboard snapshots query error: %w", err)
	}
	defer func() { _ = rows.Close() }()

	snapshots := make([]*thunderdome.StoryboardSnapshot, 0)
	for rows.Next() {
		s := &thunderdome.StoryboardSnapshot{}
		if err := rows.Scan(&s.ID, &s.Name, &s.CreatedBy, &s.CreatedByName, &s.CreatedAt, &s.Goals, &s.Stories); err != nil {
			return nil, fmt.Errorf("get storyboard snapshots scan error: %w", err)
		}
		snapshots = append(snapshots, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get storyboard snapshots rows error: %w", err)
	}

	return snapshots, nil
}

// DeleteStoryboardSnapshot removes a snapshot of a storyboard
func (d *Service) DeleteStoryboardSnapshot(ctx context.Context, storyboardID string, snapshotID string) error {
	if !isUUID(snapshotID) {
		return thunderdome.ErrStoryboardSnapshotNotFound
	}
	result, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.storyboard_snapshot WHERE storyboard_id = $1 AND id = $2;`, storyboardID, snapshotID)
	if err != nil {
		return fmt.Errorf("delete storyboard snapshot error: %w", err)
	}
	if count, err := result.RowsAffected(); err == nil && count == 0 {
		return thunderdome.ErrStoryboardSnapshotNotFound
	}

	return nil
}

// RestoreStoryboardSnapshot puts a storyboard back as the snapshot has it, all or nothing. The name of the snapshot is
// returned.
func (d *Service) RestoreStoryboardSnapshot(ctx context.Context, storyboardID string, snapshotID string) (string, error) {
	if !isUUID(snapshotID) {
		return "", thunderdome.ErrStoryboardSnapshotNotFound
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("restore storyboard snapshot begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var name string
	var data []byte
	if err := tx.QueryRowContext(ctx,
		`SELECT name, data FROM thunderdome.storyboard_snapshot WHERE storyboard_id = $1 AND id = $2;`,
		storyboardID, snapshotID,
	).Scan(&name, &data); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", thunderdome.ErrStoryboardSnapshotNotFound
		}

		return "", fmt.Errorf("restore storyboard snapshot read error: %w", err)
	}

	for i, statement := range restoreStatements {
		// a statement is given only the parameters it uses, as Postgres can't type one that is left out
		var args []any
		switch {
		case strings.Contains(statement, "$1") && strings.Contains(statement, "$2"):
			args = []any{storyboardID, string(data)}
		case strings.Contains(statement, "$2"):
			statement = strings.ReplaceAll(statement, "$2", "$1")
			args = []any{string(data)}
		default:
			args = []any{storyboardID}
		}
		if _, err := tx.ExecContext(ctx, statement, args...); err != nil {
			return "", fmt.Errorf("restore storyboard snapshot step %d error: %w", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("restore storyboard snapshot commit error: %w", err)
	}

	return name, nil
}
