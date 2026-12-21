package db_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestStoryboardShare checks a storyboard's view only link against the database.
func TestStoryboardShare(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy(),
		AESHashKey: "test-key"}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	owner := insertUser(t, d)
	teamID := insert(`INSERT INTO thunderdome.team (name) VALUES ('share') RETURNING id`)
	boardID := insert(`INSERT INTO thunderdome.storyboard (owner_id, name, team_id)
		VALUES ($1, 'Shared map', $2) RETURNING id`, owner, teamID)
	// a join code doesn't keep anyone from reading the link
	require.NoError(t, svc.EditStoryboard(boardID, "Shared map", "join-me", "", nil))
	goalID := insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
		VALUES ($1, 'goal', 'a0') RETURNING id`, boardID)
	columnID := insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
		VALUES ($1, $2, 'column', 'a0') RETURNING id`, boardID, goalID)
	insert(`INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, name, display_order)
		VALUES ($1, $2, $3, 'shown story', 'a0') RETURNING id`, boardID, goalID, columnID)
	insert(`INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, name, display_order, hidden)
		VALUES ($1, $2, $3, 'hidden story', 'a1', true) RETURNING id`, boardID, goalID, columnID)
	insert(`INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, name, display_order, archived_at)
		VALUES ($1, $2, $3, 'archived story', 'a2', NOW()) RETURNING id`, boardID, goalID, columnID)

	teamMarked := func() bool {
		t.Helper()
		boards, _ := (&team.Service{DB: d.DB, Logger: d.Logger}).TeamStoryboardList(ctx, teamID, 10, 0)
		require.Len(t, boards, 1)

		return boards[0].HasPublicLink
	}

	token, _, err := svc.GetStoryboardShare(ctx, boardID)
	require.NoError(t, err)
	assert.Empty(t, token)
	assert.False(t, teamMarked())

	first, replaced, err := svc.CreateStoryboardShare(ctx, boardID)
	require.NoError(t, err)
	assert.False(t, replaced)
	assert.Len(t, first, thunderdome.StoryboardShareTokenLength)
	assert.True(t, teamMarked())
	board, err := svc.GetStoryboardByID(boardID, "")
	require.NoError(t, err)
	assert.True(t, board.HasPublicLink)

	shared, err := svc.GetSharedStoryboard(ctx, first)
	require.NoError(t, err)
	assert.Equal(t, "Shared map", shared.Name)
	raw, err := json.Marshal(shared)
	require.NoError(t, err)
	assert.Contains(t, string(raw), "shown story")
	assert.NotContains(t, string(raw), "hidden story")
	assert.NotContains(t, string(raw), "archived story")
	assert.NotContains(t, string(raw), boardID)
	assert.NotContains(t, string(raw), teamID)

	second, replaced, err := svc.CreateStoryboardShare(ctx, boardID)
	require.NoError(t, err)
	assert.True(t, replaced)
	assert.NotEqual(t, first, second)
	_, err = svc.GetSharedStoryboard(ctx, first)
	assert.ErrorIs(t, err, thunderdome.ErrStoryboardNotFound)

	removed, err := svc.DeleteStoryboardShare(ctx, boardID)
	require.NoError(t, err)
	assert.True(t, removed)
	removed, err = svc.DeleteStoryboardShare(ctx, boardID)
	require.NoError(t, err)
	assert.False(t, removed)
	_, err = svc.GetSharedStoryboard(ctx, second)
	assert.ErrorIs(t, err, thunderdome.ErrStoryboardNotFound)

	t.Run("a deleted storyboard has no link", func(t *testing.T) {
		third, _, err := svc.CreateStoryboardShare(ctx, boardID)
		require.NoError(t, err)
		require.NoError(t, svc.DeleteStoryboard(boardID, owner))
		_, err = svc.GetSharedStoryboard(ctx, third)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardNotFound)
		_, _, err = svc.CreateStoryboardShare(ctx, boardID)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardNotFound)
	})
}
