package db_test

import (
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
)

// TestDeleteStoryboardColumns checks that only the listed columns of the given storyboard are deleted, with their stories.
func TestDeleteStoryboardColumns(t *testing.T) {
	d := testDB(t)
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	userID := insertUser(t, d)

	newBoard := func() (string, string) {
		boardID := insertID(t, d, `INSERT INTO thunderdome.storyboard (owner_id, name)
			VALUES ($1, 'integration') RETURNING id`, userID)
		goalID := insertID(t, d, `INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
			VALUES ($1, 'goal', 'a0') RETURNING id`, boardID)
		return boardID, goalID
	}
	newColumn := func(boardID string, goalID string, order string) string {
		columnID := insertID(t, d, `INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
			VALUES ($1, $2, 'column', $3) RETURNING id`, boardID, goalID, order)
		insertID(t, d, `INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, display_order)
			VALUES ($1, $2, $3, 'a0') RETURNING id`, boardID, goalID, columnID)
		return columnID
	}

	boardID, goalID := newBoard()
	otherBoardID, otherGoalID := newBoard()
	first := newColumn(boardID, goalID, "a0")
	second := newColumn(boardID, goalID, "a1")
	kept := newColumn(boardID, goalID, "a2")
	other := newColumn(otherBoardID, otherGoalID, "a0")

	goals, err := svc.DeleteStoryboardColumns(boardID, userID, []string{first, second, other})
	require.NoError(t, err)

	require.Len(t, goals, 1)
	require.Len(t, goals[0].Columns, 1)
	assert.Equal(t, kept, goals[0].Columns[0].ID)
	stories := `SELECT count(*) FROM thunderdome.storyboard_story WHERE column_id = $1`
	assert.Equal(t, 0, count(t, d, stories, first))
	assert.Equal(t, 0, count(t, d, stories, second))
	assert.Equal(t, 1, count(t, d, stories, kept))
	assert.Equal(t, 1, count(t, d, stories, other))
}
