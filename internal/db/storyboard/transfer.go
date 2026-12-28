package storyboard

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/fracdex"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// copyStatements copy chosen stories, which xfer_story lists with the id and place of their copy. $1 is the storyboard
// they come from, $2 the one they go to, $3 the goal, $4 the column and $5 the person who copies them.
var copyStatements = []string{
	`INSERT INTO thunderdome.storyboard_story (id, storyboard_id, goal_id, column_id, name, color, content, points, link,
			display_order, status, status_id, release_id, assignee_id, due_date, author_id)
		SELECT x.new_id, $2, $3, $4, s.name, s.color, s.content, s.points, s.link, x.display_order, s.status,
			CASE WHEN $1 = $2 OR EXISTS (SELECT 1 FROM thunderdome.project_storyboard a
				JOIN thunderdome.project_storyboard b ON b.project_id = a.project_id
				WHERE a.storyboard_id = $1 AND b.storyboard_id = $2) THEN s.status_id END,
			(SELECT tr.id FROM thunderdome.storyboard_release sr
				JOIN thunderdome.storyboard_release tr ON tr.storyboard_id = $2 AND lower(tr.name) = lower(sr.name)
				WHERE sr.id = s.release_id LIMIT 1),
			CASE WHEN EXISTS (SELECT 1 FROM thunderdome.storyboard_user u WHERE u.storyboard_id = $2 AND u.user_id = s.assignee_id)
				THEN s.assignee_id END,
			s.due_date, $5
		FROM thunderdome.storyboard_story s JOIN xfer_story x ON x.old_id = s.id`,
	`INSERT INTO thunderdome.session_link
			(storyboard_story_id, wiki_page_id, diagram_id, sketchboard_id, created_by, created_at)
		SELECT x.new_id, l.wiki_page_id, l.diagram_id, l.sketchboard_id, l.created_by, l.created_at
		FROM thunderdome.session_link l JOIN xfer_story x ON x.old_id = l.storyboard_story_id`,
	`INSERT INTO thunderdome.storyboard_story_criterion (storyboard_id, story_id, text, done, created_date)
		SELECT $2, x.new_id, c.text, c.done, c.created_date
		FROM thunderdome.storyboard_story_criterion c JOIN xfer_story x ON x.old_id = c.story_id`,
	`INSERT INTO thunderdome.storyboard_story_note (storyboard_id, story_id, kind, text, user_id, created_date)
		SELECT $2, x.new_id, n.kind, n.text, n.user_id, n.created_date
		FROM thunderdome.storyboard_story_note n JOIN xfer_story x ON x.old_id = n.story_id`,
	`CREATE TEMP TABLE xfer_comment ON COMMIT DROP AS
		SELECT c.id AS old_id, gen_random_uuid() AS new_id FROM thunderdome.storyboard_story_comment c
		JOIN xfer_story x ON x.old_id = c.story_id`,
	// a reply is given its parent once all the comments are there
	`INSERT INTO thunderdome.storyboard_story_comment (id, storyboard_id, story_id, comment, user_id, created_date, updated_date)
		SELECT m.new_id, $2, x.new_id, c.comment, c.user_id, c.created_date, c.updated_date
		FROM thunderdome.storyboard_story_comment c
		JOIN xfer_story x ON x.old_id = c.story_id JOIN xfer_comment m ON m.old_id = c.id`,
	`UPDATE thunderdome.storyboard_story_comment n SET parent_id = mp.new_id
		FROM xfer_comment m
		JOIN thunderdome.storyboard_story_comment c ON c.id = m.old_id
		JOIN xfer_comment mp ON mp.old_id = c.parent_id
		WHERE n.id = m.new_id`,
	`INSERT INTO thunderdome.storyboard_story_comment_reaction (comment_id, user_id, reaction)
		SELECT m.new_id, r.user_id, r.reaction
		FROM thunderdome.storyboard_story_comment_reaction r JOIN xfer_comment m ON m.old_id = r.comment_id`,
}

// moveStatements move chosen stories, with the same parameters. The stories keep their id, so that their comments,
// attachments and links to Planning Poker stay with them. What is only meaningful on the board they leave, which is
// how they depend on other stories, is let go.
var moveStatements = []string{
	`DELETE FROM thunderdome.storyboard_story_dependency
		WHERE story_id IN (SELECT old_id FROM xfer_story) OR depends_on_id IN (SELECT old_id FROM xfer_story)`,
	`DELETE FROM thunderdome.storyboard_story_label WHERE story_id IN (SELECT old_id FROM xfer_story)`,
	`UPDATE thunderdome.storyboard_story s SET storyboard_id = $2, goal_id = $3, column_id = $4,
			display_order = x.display_order, updated_date = NOW(),
			status_id = CASE WHEN EXISTS (SELECT 1 FROM thunderdome.project_storyboard a
				JOIN thunderdome.project_storyboard b ON b.project_id = a.project_id
				WHERE a.storyboard_id = $1 AND b.storyboard_id = $2) THEN s.status_id END,
			release_id = (SELECT tr.id FROM thunderdome.storyboard_release sr
				JOIN thunderdome.storyboard_release tr ON tr.storyboard_id = $2 AND lower(tr.name) = lower(sr.name)
				WHERE sr.id = s.release_id LIMIT 1),
			assignee_id = CASE WHEN EXISTS (SELECT 1 FROM thunderdome.storyboard_user u
				WHERE u.storyboard_id = $2 AND u.user_id = s.assignee_id) THEN s.assignee_id END
		FROM xfer_story x WHERE s.id = x.old_id`,
	`UPDATE thunderdome.storyboard_story_criterion SET storyboard_id = $2 WHERE story_id IN (SELECT old_id FROM xfer_story)`,
	`UPDATE thunderdome.storyboard_story_note SET storyboard_id = $2 WHERE story_id IN (SELECT old_id FROM xfer_story)`,
	`UPDATE thunderdome.storyboard_story_comment SET storyboard_id = $2 WHERE story_id IN (SELECT old_id FROM xfer_story)`,
	`UPDATE thunderdome.storyboard_story_attachment SET storyboard_id = $2 WHERE story_id IN (SELECT old_id FROM xfer_story)`,
	`DELETE FROM thunderdome.storyboard_story_dot WHERE story_id IN (SELECT old_id FROM xfer_story)`,
}

// TransferStoryboardStories copies or moves stories of a storyboard to the end of a column of another, or the same
// one when copying. The stories keep their order. Labels are matched by name, and the target gets those it lacks;
// releases are matched by name; an assignee stays when they are on the target; points, color, link, criteria and
// comments come along. A copy leaves attachments behind and starts without dependencies, a move keeps attachments.
func (d *Service) TransferStoryboardStories(ctx context.Context, sourceID string, targetID string, goalID string, columnID string, storyIDs []string, move bool, userID string) (*thunderdome.StoryboardTransferResult, error) {
	storyIDs = slices.Compact(slices.Sorted(slices.Values(storyIDs)))
	if len(storyIDs) == 0 || len(storyIDs) > thunderdome.StoryboardStoryBulkMaxStories || (move && sourceID == targetID) {
		return nil, thunderdome.ErrStoryboardTransferInvalid
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("transfer stories begin transaction error: %w", err)
	}
	defer tx.Rollback()

	// the boards are locked in one order, so that two transfers between them can't wait for each other
	lock := []string{sourceID, targetID}
	slices.Sort(lock)
	for _, id := range slices.Compact(lock) {
		if _, err := tx.ExecContext(ctx, `SELECT id FROM thunderdome.storyboard WHERE id = $1 FOR UPDATE`, id); err != nil {
			return nil, fmt.Errorf("transfer stories lock error: %w", err)
		}
	}

	var column string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.storyboard_column WHERE id = $1 AND goal_id = $2 AND storyboard_id = $3`,
		columnID, goalID, targetID,
	).Scan(&column); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, thunderdome.ErrStoryboardTransferInvalid
		}

		return nil, fmt.Errorf("transfer stories column error: %w", err)
	}

	// the stories as they are on the board, which is the order they are given on the target
	rows, err := tx.QueryContext(ctx,
		`SELECT s.id FROM thunderdome.storyboard_story s
		JOIN thunderdome.storyboard_goal g ON g.id = s.goal_id
		JOIN thunderdome.storyboard_column c ON c.id = s.column_id
		WHERE s.storyboard_id = $1 AND s.archived_at IS NULL AND s.id = ANY($2::uuid[])
		ORDER BY g.display_order, c.display_order, s.display_order`,
		sourceID, storyIDs)
	if err != nil {
		return nil, fmt.Errorf("transfer stories query error: %w", err)
	}
	ordered := make([]string, 0, len(storyIDs))
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, fmt.Errorf("transfer stories scan error: %w", err)
		}
		ordered = append(ordered, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("transfer stories rows error: %w", err)
	}
	rows.Close()
	if len(ordered) != len(storyIDs) {
		return nil, thunderdome.ErrStoryboardTransferInvalid
	}

	var last sql.NullString
	if err := tx.QueryRowContext(ctx,
		`SELECT MAX(display_order) FROM thunderdome.storyboard_story WHERE column_id = $1`, columnID,
	).Scan(&last); err != nil {
		return nil, fmt.Errorf("transfer stories last order error: %w", err)
	}
	keys := make([]string, len(ordered))
	previous := last.String
	for i := range ordered {
		key, err := fracdex.KeyBetween(previous, "")
		if err != nil {
			return nil, fmt.Errorf("transfer stories display order error: %w", err)
		}
		keys[i] = key
		previous = key
	}

	if _, err := tx.ExecContext(ctx,
		`CREATE TEMP TABLE xfer_args ON COMMIT DROP AS
		SELECT $1::uuid AS source_id, $2::uuid AS target_id, $3::uuid AS goal_id, $4::uuid AS column_id, $5::uuid AS user_id`,
		sourceID, targetID, goalID, columnID, userID,
	); err != nil {
		return nil, fmt.Errorf("transfer stories arguments error: %w", err)
	}

	// a copy has new ids, a move keeps them
	if _, err := tx.ExecContext(ctx,
		`CREATE TEMP TABLE xfer_story ON COMMIT DROP AS
		SELECT t.old_id, CASE WHEN $3 THEN t.old_id ELSE gen_random_uuid() END AS new_id, t.display_order
		FROM unnest($1::uuid[], $2::text[]) AS t(old_id, display_order)`,
		ordered, keys, move,
	); err != nil {
		return nil, fmt.Errorf("transfer stories mapping error: %w", err)
	}

	// the target gets the labels it lacks, in the colors they have
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.storyboard_label (storyboard_id, name, color)
		SELECT DISTINCT ON (lower(l.name)) $1::uuid, l.name, l.color
		FROM thunderdome.storyboard_label l
		JOIN thunderdome.storyboard_story_label sl ON sl.label_id = l.id
		WHERE sl.story_id IN (SELECT old_id FROM xfer_story)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.storyboard_label t
				WHERE t.storyboard_id = $1 AND lower(t.name) = lower(l.name))`,
		targetID,
	); err != nil {
		return nil, fmt.Errorf("transfer stories labels error: %w", err)
	}
	var labelCount int
	if err := tx.QueryRowContext(ctx,
		`SELECT count(*) FROM thunderdome.storyboard_label WHERE storyboard_id = $1`, targetID,
	).Scan(&labelCount); err != nil {
		return nil, fmt.Errorf("transfer stories label count error: %w", err)
	}
	if labelCount > thunderdome.StoryboardLabelMaxPerBoard {
		return nil, thunderdome.ErrStoryboardTransferLabelLimit
	}

	// labels are read before a move lets go of them
	if _, err := tx.ExecContext(ctx,
		`CREATE TEMP TABLE xfer_label ON COMMIT DROP AS
		SELECT DISTINCT x.new_id AS story_id, tl.id AS label_id
		FROM thunderdome.storyboard_story_label sl
		JOIN xfer_story x ON x.old_id = sl.story_id
		JOIN thunderdome.storyboard_label l ON l.id = sl.label_id
		JOIN thunderdome.storyboard_label tl ON tl.storyboard_id = $1 AND lower(tl.name) = lower(l.name)`,
		targetID,
	); err != nil {
		return nil, fmt.Errorf("transfer stories label map error: %w", err)
	}

	statements := copyExpanded
	if move {
		statements = moveExpanded
	}
	for _, statement := range statements {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return nil, fmt.Errorf("transfer stories copy error: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.storyboard_story_label (story_id, label_id) SELECT story_id, label_id FROM xfer_label`,
	); err != nil {
		return nil, fmt.Errorf("transfer stories label insert error: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("transfer stories commit error: %w", err)
	}

	return &thunderdome.StoryboardTransferResult{Stories: len(ordered)}, nil
}

var (
	copyExpanded = expandStatements(copyStatements, "xfer_args", "source_id", "target_id", "goal_id", "column_id", "user_id")
	moveExpanded = expandStatements(moveStatements, "xfer_args", "source_id", "target_id", "goal_id", "column_id", "user_id")
)

// GetStoryboardTransferTargets lists the storyboards the person facilitates, the most recently changed first, with
// their goals and columns, which is where stories can be copied or moved to
func (d *Service) GetStoryboardTransferTargets(ctx context.Context, userID string) ([]*thunderdome.StoryboardTransferTarget, error) {
	rows, err := d.DB.QueryContext(ctx,
		`SELECT s.id, s.name, COALESCE((
			SELECT json_agg(json_build_object('id', g.id, 'name', g.name, 'columns', COALESCE((
				SELECT json_agg(json_build_object('id', c.id, 'name', c.name, 'activity', COALESCE(a.name, ''))
					ORDER BY c.display_order)
				FROM thunderdome.storyboard_column c
				LEFT JOIN thunderdome.storyboard_activity a ON a.id = c.activity_id WHERE c.goal_id = g.id), '[]'::json)) ORDER BY g.display_order)
			FROM thunderdome.storyboard_goal g WHERE g.storyboard_id = s.id), '[]'::json)
		FROM thunderdome.storyboard s
		JOIN thunderdome.storyboard_facilitator f ON f.storyboard_id = s.id AND f.user_id = $1
		WHERE NOT `+db.SessionDisabled("storyboard", "s", "$1")+`
		ORDER BY s.updated_date DESC, s.name
		LIMIT $2`,
		userID, thunderdome.StoryboardTransferTargetsLimit)
	if err != nil {
		return nil, fmt.Errorf("get storyboard transfer targets query error: %w", err)
	}
	defer rows.Close()

	targets := make([]*thunderdome.StoryboardTransferTarget, 0)
	for rows.Next() {
		var target thunderdome.StoryboardTransferTarget
		var goals []byte
		if err := rows.Scan(&target.ID, &target.Name, &goals); err != nil {
			return nil, fmt.Errorf("get storyboard transfer targets scan error: %w", err)
		}
		if err := json.Unmarshal(goals, &target.Goals); err != nil {
			return nil, fmt.Errorf("get storyboard transfer targets goals error: %w", err)
		}
		targets = append(targets, &target)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get storyboard transfer targets rows error: %w", err)
	}

	return targets, nil
}
