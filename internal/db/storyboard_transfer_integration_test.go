package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestStoryboardDuplicateAndTransfer checks that a storyboard is copied with what makes it up, and that stories are
// copied or moved between storyboards with what they carry.
func TestStoryboardDuplicateAndTransfer(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	owner := insertUser(t, d)
	other := insert(`INSERT INTO thunderdome.users (name, type) VALUES ('Other', 'REGISTERED') RETURNING id`)

	type fixture struct{ board, goal, column, story, story2, label, release, comment string }
	build := func(t *testing.T) fixture {
		t.Helper()
		f := fixture{}
		f.board = insert(`INSERT INTO thunderdome.storyboard (owner_id, name, journey_enabled) VALUES ($1, 'source', true) RETURNING id`, owner)
		exec(`INSERT INTO thunderdome.storyboard_user (storyboard_id, user_id) VALUES ($1, $2), ($1, $3)`, f.board, owner, other)
		f.goal = insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, description, display_order)
			VALUES ($1, 'Goal', 'Why it matters', 'a0') RETURNING id`, f.board)
		f.column = insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
			VALUES ($1, $2, 'Column', 'a0') RETURNING id`, f.board, f.goal)
		f.label = insert(`INSERT INTO thunderdome.storyboard_label (storyboard_id, name, color) VALUES ($1, 'Backend', 'blue') RETURNING id`, f.board)
		f.release = insert(`INSERT INTO thunderdome.storyboard_release (storyboard_id, name, display_order) VALUES ($1, 'MVP', 'a0') RETURNING id`, f.board)
		f.story = insert(`INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, name, points, link, display_order, release_id, assignee_id)
			VALUES ($1, $2, $3, 'First', '3', 'https://example.com', 'a0', $4, $5) RETURNING id`, f.board, f.goal, f.column, f.release, other)
		f.story2 = insert(`INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, name, display_order)
			VALUES ($1, $2, $3, 'Second', 'a1') RETURNING id`, f.board, f.goal, f.column)
		exec(`INSERT INTO thunderdome.storyboard_story_label (story_id, label_id) VALUES ($1, $2)`, f.story, f.label)
		exec(`INSERT INTO thunderdome.storyboard_story_criterion (storyboard_id, story_id, text, done) VALUES ($1, $2, 'Done when', true)`, f.board, f.story)
		exec(`INSERT INTO thunderdome.storyboard_story_dependency (storyboard_id, story_id, depends_on_id) VALUES ($1, $2, $3)`, f.board, f.story2, f.story)
		f.comment = insert(`INSERT INTO thunderdome.storyboard_story_comment (storyboard_id, story_id, comment, user_id) VALUES ($1, $2, '<p>Hello</p>', $3) RETURNING id`, f.board, f.story, owner)
		exec(`INSERT INTO thunderdome.storyboard_story_comment (storyboard_id, story_id, comment, user_id, parent_id) VALUES ($1, $2, '<p>Reply</p>', $3, $4)`, f.board, f.story, other, f.comment)
		exec(`INSERT INTO thunderdome.storyboard_story_comment_reaction (comment_id, user_id, reaction) VALUES ($1, $2, '👍')`, f.comment, other)

		return f
	}
	target := func(t *testing.T) (board, goal, column string) {
		t.Helper()
		board = insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'target') RETURNING id`, owner)
		exec(`INSERT INTO thunderdome.storyboard_user (storyboard_id, user_id) VALUES ($1, $2)`, board, owner)
		goal = insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order) VALUES ($1, 'Goal', 'a0') RETURNING id`, board)
		column = insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order) VALUES ($1, $2, 'Column', 'a0') RETURNING id`, board, goal)
		exec(`INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, name, display_order) VALUES ($1, $2, $3, 'Already', 'a0')`, board, goal, column)

		return board, goal, column
	}
	count := func(query string, args ...any) int {
		t.Helper()
		var n int
		require.NoError(t, d.DB.QueryRowContext(ctx, query, args...).Scan(&n))

		return n
	}

	t.Run("a duplicate has the structure and stories, and none of the people or discussion", func(t *testing.T) {
		f := build(t)

		copied, err := svc.DuplicateStoryboard(ctx, f.board, other, "copy", "")

		require.NoError(t, err)
		assert.NotEqual(t, f.board, copied.ID)
		goals := svc.GetStoryboardGoals(copied.ID)
		require.Len(t, goals, 1)
		assert.Equal(t, "Why it matters", goals[0].Description)
		require.Len(t, goals[0].Columns, 1)
		require.Len(t, goals[0].Columns[0].Stories, 2)
		first := goals[0].Columns[0].Stories[0]
		assert.Equal(t, "First", first.Name)
		assert.Equal(t, "3", first.Points)
		assert.Equal(t, "https://example.com", first.Link)
		assert.NotEqual(t, f.story, first.ID)
		assert.Len(t, first.LabelIDs, 1)
		assert.Len(t, first.Criteria, 1)
		assert.True(t, first.Criteria[0].Done)
		assert.Nil(t, first.AssigneeID, "people are not copied")
		assert.NotNil(t, first.ReleaseID)
		assert.NotEqual(t, f.release, *first.ReleaseID)
		assert.Empty(t, first.Comments)
		assert.Equal(t, []string{first.ID}, goals[0].Columns[0].Stories[1].DependsOn)
		assert.Equal(t, 1, count(`SELECT count(*) FROM thunderdome.storyboard_facilitator WHERE storyboard_id = $1 AND user_id = $2`, copied.ID, other))
		assert.Equal(t, 2, count(`SELECT count(*) FROM thunderdome.storyboard_story WHERE storyboard_id = $1`, f.board),
			"the source still has its stories")
		assert.True(t, count(`SELECT count(*) FROM thunderdome.storyboard WHERE id = $1 AND journey_enabled`, copied.ID) == 1)
	})

	t.Run("a missing storyboard can't be duplicated", func(t *testing.T) {
		_, err := svc.DuplicateStoryboard(ctx, "00000000-0000-0000-0000-000000000000", owner, "copy", "")

		assert.Error(t, err)
	})

	t.Run("copying puts stories at the end of the column with their labels, criteria and discussion", func(t *testing.T) {
		f := build(t)
		board, goal, column := target(t)

		res, err := svc.TransferStoryboardStories(ctx, f.board, board, goal, column, []string{f.story2, f.story}, false, owner)

		require.NoError(t, err)
		assert.Equal(t, 2, res.Stories)
		assert.Equal(t, 2, count(`SELECT count(*) FROM thunderdome.storyboard_story WHERE storyboard_id = $1`, f.board))
		goals := svc.GetStoryboardGoals(board)
		stories := goals[0].Columns[0].Stories
		require.Len(t, stories, 3)
		assert.Equal(t, []string{"Already", "First", "Second"}, []string{stories[0].Name, stories[1].Name, stories[2].Name},
			"the stories keep the order they have on their board")
		assert.Len(t, stories[1].LabelIDs, 1)
		assert.Len(t, stories[1].Criteria, 1)
		require.Len(t, stories[1].Comments, 2)
		assert.Equal(t, 1, count(`SELECT count(*) FROM thunderdome.storyboard_label WHERE storyboard_id = $1 AND name = 'Backend' AND color = 'blue'`, board))
		assert.Nil(t, stories[1].ReleaseID, "the target has no such release")
		assert.Nil(t, stories[1].AssigneeID, "the target doesn't have that person")
		assert.Empty(t, stories[2].DependsOn, "dependencies stay with the board")
		assert.Equal(t, 1, count(`SELECT count(*) FROM thunderdome.storyboard_story_comment c
			JOIN thunderdome.storyboard_story s ON s.id = c.story_id WHERE s.storyboard_id = $1 AND c.parent_id IS NOT NULL`, board),
			"a reply is still a reply")
		assert.Equal(t, 1, count(`SELECT count(*) FROM thunderdome.storyboard_story_comment_reaction r
			JOIN thunderdome.storyboard_story_comment c ON c.id = r.comment_id
			JOIN thunderdome.storyboard_story s ON s.id = c.story_id WHERE s.storyboard_id = $1`, board))
		assert.Equal(t, 2, count(`SELECT count(*) FROM thunderdome.storyboard_story_comment WHERE story_id = $1`, f.story),
			"the original keeps its discussion")
	})

	t.Run("copying within a storyboard and reusing its labels", func(t *testing.T) {
		f := build(t)

		_, err := svc.TransferStoryboardStories(ctx, f.board, f.board, f.goal, f.column, []string{f.story}, false, owner)

		require.NoError(t, err)
		assert.Equal(t, 3, count(`SELECT count(*) FROM thunderdome.storyboard_story WHERE storyboard_id = $1`, f.board))
		assert.Equal(t, 1, count(`SELECT count(*) FROM thunderdome.storyboard_label WHERE storyboard_id = $1`, f.board))
	})

	t.Run("moving keeps the story, its comments, and matches what the target has", func(t *testing.T) {
		f := build(t)
		board, goal, column := target(t)
		exec(`INSERT INTO thunderdome.storyboard_release (storyboard_id, name, display_order) VALUES ($1, 'mvp', 'a0')`, board)
		exec(`INSERT INTO thunderdome.storyboard_user (storyboard_id, user_id) VALUES ($1, $2)`, board, other)
		exec(`INSERT INTO thunderdome.storyboard_story_attachment (storyboard_id, story_id, created_by, name, content_type, size, storage, storage_key)
			VALUES ($1, $2, $3, 'a.txt', 'text/plain', 1, 'local', 'key')`, f.board, f.story, owner)

		res, err := svc.TransferStoryboardStories(ctx, f.board, board, goal, column, []string{f.story}, true, owner)

		require.NoError(t, err)
		assert.Equal(t, 1, res.Stories)
		assert.Equal(t, 0, count(`SELECT count(*) FROM thunderdome.storyboard_story WHERE storyboard_id = $1 AND id = $2`, f.board, f.story))
		story := svc.GetStoryboardGoals(board)[0].Columns[0].Stories[1]
		assert.Equal(t, f.story, story.ID)
		assert.Len(t, story.Comments, 2)
		assert.Len(t, story.LabelIDs, 1)
		require.NotNil(t, story.AssigneeID)
		assert.Equal(t, other, *story.AssigneeID, "that person is on the target")
		require.NotNil(t, story.ReleaseID, "the release of that name is on the target")
		assert.Equal(t, 1, count(`SELECT count(*) FROM thunderdome.storyboard_story_attachment WHERE storyboard_id = $1 AND story_id = $2`, board, f.story))
		assert.Equal(t, 0, count(`SELECT count(*) FROM thunderdome.storyboard_story_dependency WHERE storyboard_id = $1`, f.board),
			"a dependency on a story that left is let go")
	})

	t.Run("stories are not transferred when the request is not valid", func(t *testing.T) {
		f := build(t)
		board, goal, column := target(t)
		stranger := insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'stranger') RETURNING id`, owner)
		strangerGoal := insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order) VALUES ($1, 'G', 'a0') RETURNING id`, stranger)
		strangerColumn := insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order) VALUES ($1, $2, 'C', 'a0') RETURNING id`, stranger, strangerGoal)
		strangerStory := insert(`INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, name, display_order)
			VALUES ($1, $2, $3, 'Not here', 'a0') RETURNING id`, stranger, strangerGoal, strangerColumn)

		cases := map[string]struct {
			target, goal, column string
			ids                  []string
			move                 bool
		}{
			"no stories":               {board, goal, column, nil, false},
			"a story of another board": {board, goal, column, []string{strangerStory}, false},
			"a column of another goal": {board, goal, f.column, []string{f.story}, false},
			"a move to the same board": {f.board, f.goal, f.column, []string{f.story}, true},
		}
		for name, c := range cases {
			t.Run(name, func(t *testing.T) {
				_, err := svc.TransferStoryboardStories(ctx, f.board, c.target, c.goal, c.column, c.ids, c.move, owner)

				assert.ErrorIs(t, err, thunderdome.ErrStoryboardTransferInvalid)
			})
		}
		assert.Equal(t, 1, count(`SELECT count(*) FROM thunderdome.storyboard_story WHERE storyboard_id = $1`, board))
	})
}

// TestStoryboardTransferTargets checks that a person is offered the storyboards they facilitate, with their places.
func TestStoryboardTransferTargets(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	owner := insertUser(t, d)
	mine := insertID(t, d, `INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'mine') RETURNING id`, owner)
	_, err := d.DB.ExecContext(ctx, `INSERT INTO thunderdome.storyboard_facilitator (storyboard_id, user_id) VALUES ($1, $2)`, mine, owner)
	require.NoError(t, err)
	goal := insertID(t, d, `INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order) VALUES ($1, 'Goal', 'a0') RETURNING id`, mine)
	column := insertID(t, d, `INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order) VALUES ($1, $2, 'Column', 'a0') RETURNING id`, mine, goal)
	insertID(t, d, `INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'not mine') RETURNING id`, owner)

	targets, err := svc.GetStoryboardTransferTargets(ctx, owner)

	require.NoError(t, err)
	require.Len(t, targets, 1)
	assert.Equal(t, mine, targets[0].ID)
	require.Len(t, targets[0].Goals, 1)
	assert.Equal(t, goal, targets[0].Goals[0].ID)
	require.Len(t, targets[0].Goals[0].Columns, 1)
	assert.Equal(t, column, targets[0].Goals[0].Columns[0].ID)
}

// TestStoryboardGoalDescription checks that a goal keeps its description unless it is given a new one.
func TestStoryboardGoalDescription(t *testing.T) {
	d := testDB(t)
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	owner := insertUser(t, d)
	board := insertID(t, d, `INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'goals') RETURNING id`, owner)

	goal, err := svc.CreateStoryboardGoal(board, owner, "Goal", nil, "Because")
	require.NoError(t, err)
	assert.Equal(t, "Because", goal.Description)

	renamed := "Renamed"
	goals, err := svc.ReviseGoalName(board, owner, goal.ID, renamed, nil, nil)
	require.NoError(t, err)
	require.Len(t, goals, 1)
	assert.Equal(t, "Renamed", goals[0].Name)
	assert.Equal(t, "Because", goals[0].Description, "no description leaves it as it is")

	changed := "Another reason"
	goals, err = svc.ReviseGoalName(board, owner, goal.ID, renamed, nil, &changed)
	require.NoError(t, err)
	assert.Equal(t, "Another reason", goals[0].Description)

	empty := ""
	goals, err = svc.ReviseGoalName(board, owner, goal.ID, renamed, nil, &empty)
	require.NoError(t, err)
	assert.Equal(t, "", goals[0].Description, "an empty description clears it")
}
