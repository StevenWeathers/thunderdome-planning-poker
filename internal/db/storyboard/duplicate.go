package storyboard

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// duplicateStatements copy a storyboard, $1 being the one to copy and $2 the new one. The temporary tables hold the new
// id of everything that is copied, which is how rows come to point at each other in the copy. People, comments,
// attachments, history and links to projects are not part of a copy, and neither are archived stories.
var duplicateStatements = []string{
	`CREATE TEMP TABLE dup_goal ON COMMIT DROP AS
		SELECT id AS old_id, gen_random_uuid() AS new_id FROM thunderdome.storyboard_goal WHERE storyboard_id = $1`,
	`CREATE TEMP TABLE dup_column ON COMMIT DROP AS
		SELECT id AS old_id, gen_random_uuid() AS new_id FROM thunderdome.storyboard_column WHERE storyboard_id = $1`,
	`CREATE TEMP TABLE dup_story ON COMMIT DROP AS
		SELECT id AS old_id, gen_random_uuid() AS new_id FROM thunderdome.storyboard_story
		WHERE storyboard_id = $1 AND archived_at IS NULL`,
	`CREATE TEMP TABLE dup_persona ON COMMIT DROP AS
		SELECT id AS old_id, gen_random_uuid() AS new_id FROM thunderdome.storyboard_persona WHERE storyboard_id = $1`,
	`CREATE TEMP TABLE dup_label ON COMMIT DROP AS
		SELECT id AS old_id, gen_random_uuid() AS new_id FROM thunderdome.storyboard_label WHERE storyboard_id = $1`,
	`CREATE TEMP TABLE dup_release ON COMMIT DROP AS
		SELECT id AS old_id, gen_random_uuid() AS new_id FROM thunderdome.storyboard_release WHERE storyboard_id = $1`,
	`CREATE TEMP TABLE dup_activity ON COMMIT DROP AS
		SELECT id AS old_id, gen_random_uuid() AS new_id FROM thunderdome.storyboard_activity WHERE storyboard_id = $1`,
	`INSERT INTO thunderdome.storyboard_activity (id, storyboard_id, name)
		SELECT m.new_id, $2, a.name
		FROM thunderdome.storyboard_activity a JOIN dup_activity m ON m.old_id = a.id`,
	`INSERT INTO thunderdome.storyboard_persona (id, storyboard_id, name, role, description)
		SELECT m.new_id, $2, p.name, p.role, p.description
		FROM thunderdome.storyboard_persona p JOIN dup_persona m ON m.old_id = p.id`,
	`INSERT INTO thunderdome.storyboard_label (id, storyboard_id, name, color)
		SELECT m.new_id, $2, l.name, l.color
		FROM thunderdome.storyboard_label l JOIN dup_label m ON m.old_id = l.id`,
	`INSERT INTO thunderdome.storyboard_release (id, storyboard_id, name, description, target_date, display_order)
		SELECT m.new_id, $2, r.name, r.description, r.target_date, r.display_order
		FROM thunderdome.storyboard_release r JOIN dup_release m ON m.old_id = r.id`,
	`INSERT INTO thunderdome.storyboard_goal (id, storyboard_id, name, description, display_order, default_story_color)
		SELECT m.new_id, $2, g.name, g.description, g.display_order, g.default_story_color
		FROM thunderdome.storyboard_goal g JOIN dup_goal m ON m.old_id = g.id`,
	`INSERT INTO thunderdome.storyboard_column (id, storyboard_id, goal_id, name, display_order, default_story_color, activity_id)
		SELECT m.new_id, $2, mg.new_id, c.name, c.display_order, c.default_story_color, ma.new_id
		FROM thunderdome.storyboard_column c
		JOIN dup_column m ON m.old_id = c.id
		JOIN dup_goal mg ON mg.old_id = c.goal_id
		LEFT JOIN dup_activity ma ON ma.old_id = c.activity_id`,
	`INSERT INTO thunderdome.storyboard_goal_persona (goal_id, persona_id)
		SELECT mg.new_id, mp.new_id
		FROM thunderdome.storyboard_goal_persona gp
		JOIN dup_goal mg ON mg.old_id = gp.goal_id
		JOIN dup_persona mp ON mp.old_id = gp.persona_id`,
	`INSERT INTO thunderdome.storyboard_column_persona (column_id, persona_id)
		SELECT mc.new_id, mp.new_id
		FROM thunderdome.storyboard_column_persona cp
		JOIN dup_column mc ON mc.old_id = cp.column_id
		JOIN dup_persona mp ON mp.old_id = cp.persona_id`,
	// the people a story was assigned to and the project statuses it was given stay with the original
	`INSERT INTO thunderdome.storyboard_story (id, storyboard_id, goal_id, column_id, name, color, content, points, link,
			display_order, status, release_id, due_date, author_id)
		SELECT m.new_id, $2, mg.new_id, mc.new_id, s.name, s.color, s.content, s.points, s.link,
			s.display_order, s.status, mr.new_id, s.due_date, $3
		FROM thunderdome.storyboard_story s
		JOIN dup_story m ON m.old_id = s.id
		JOIN dup_goal mg ON mg.old_id = s.goal_id
		JOIN dup_column mc ON mc.old_id = s.column_id
		LEFT JOIN dup_release mr ON mr.old_id = s.release_id`,
	`INSERT INTO thunderdome.storyboard_story_label (story_id, label_id)
		SELECT ms.new_id, ml.new_id
		FROM thunderdome.storyboard_story_label sl
		JOIN dup_story ms ON ms.old_id = sl.story_id
		JOIN dup_label ml ON ml.old_id = sl.label_id`,
	`INSERT INTO thunderdome.session_link
			(storyboard_story_id, wiki_page_id, diagram_id, sketchboard_id, created_by, created_at)
		SELECT ms.new_id, l.wiki_page_id, l.diagram_id, l.sketchboard_id, l.created_by, l.created_at
		FROM thunderdome.session_link l JOIN dup_story ms ON ms.old_id = l.storyboard_story_id`,
	`INSERT INTO thunderdome.storyboard_story_criterion (storyboard_id, story_id, text, done, created_date)
		SELECT $2, ms.new_id, c.text, c.done, c.created_date
		FROM thunderdome.storyboard_story_criterion c
		JOIN dup_story ms ON ms.old_id = c.story_id`,
	`INSERT INTO thunderdome.storyboard_story_dependency (storyboard_id, story_id, depends_on_id)
		SELECT $2, ms.new_id, md.new_id
		FROM thunderdome.storyboard_story_dependency d
		JOIN dup_story ms ON ms.old_id = d.story_id
		JOIN dup_story md ON md.old_id = d.depends_on_id`,
	`INSERT INTO thunderdome.storyboard_journey_cell (storyboard_id, column_id, row_kind, text, emotion, persona_id)
		SELECT $2, mc.new_id, j.row_kind, j.text, j.emotion, mp.new_id
		FROM thunderdome.storyboard_journey_cell j
		JOIN dup_column mc ON mc.old_id = j.column_id
		LEFT JOIN dup_persona mp ON mp.old_id = j.persona_id`,
}

// DuplicateStoryboard makes a copy of a storyboard for its owner: the goals, columns, stories with their labels,
// criteria, links and dependencies, the releases, personas, color legend and settings. The copy has no join or
// facilitator code. A teamID of the new storyboard is empty when it belongs to none.
func (d *Service) DuplicateStoryboard(ctx context.Context, sourceID string, ownerID string, name string, teamID string) (*thunderdome.Storyboard, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("duplicate storyboard begin transaction error: %w", err)
	}
	defer tx.Rollback()

	board := &thunderdome.Storyboard{OwnerID: ownerID, Name: name, TeamID: teamID, Users: make([]*thunderdome.StoryboardUser, 0)}
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.storyboard (owner_id, name, team_id, color_legend, estimation_scale_id, journey_enabled, story_template)
		SELECT $2, $3, NULLIF($4, '')::uuid, color_legend, estimation_scale_id, journey_enabled, story_template
		FROM thunderdome.storyboard WHERE id = $1 RETURNING id`,
		sourceID, ownerID, name, teamID,
	).Scan(&board.ID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}

		return nil, fmt.Errorf("duplicate storyboard insert error: %w", err)
	}

	for _, statement := range []string{
		`INSERT INTO thunderdome.storyboard_facilitator (storyboard_id, user_id) VALUES ($1, $2)`,
		`INSERT INTO thunderdome.storyboard_user (storyboard_id, user_id) VALUES ($1, $2)`,
	} {
		if _, err := tx.ExecContext(ctx, statement, board.ID, ownerID); err != nil {
			return nil, fmt.Errorf("duplicate storyboard owner insert error: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx,
		`CREATE TEMP TABLE dup_args ON COMMIT DROP AS SELECT $1::uuid AS source_id, $2::uuid AS new_id, $3::uuid AS owner_id`,
		sourceID, board.ID, ownerID,
	); err != nil {
		return nil, fmt.Errorf("duplicate storyboard arguments error: %w", err)
	}
	for _, statement := range duplicateExpanded {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return nil, fmt.Errorf("duplicate storyboard copy error: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("duplicate storyboard commit error: %w", err)
	}

	return board, nil
}

// the statements read the storyboards and the person from a table of arguments, so that none needs parameters
var duplicateExpanded = expandStatements(duplicateStatements, "dup_args", "source_id", "new_id", "owner_id")

// expandStatements swaps $1, $2 and so on in statements for what the table of arguments holds, which are the
// statements' own text and never input
func expandStatements(statements []string, table string, columns ...string) []string {
	pairs := make([]string, 0, len(columns)*2)
	for i, column := range columns {
		pairs = append(pairs, fmt.Sprintf("$%d", i+1), fmt.Sprintf("(SELECT %s FROM %s)", column, table))
	}
	replacer := strings.NewReplacer(pairs...)
	expanded := make([]string, len(statements))
	for i, statement := range statements {
		expanded[i] = replacer.Replace(statement)
	}

	return expanded
}
