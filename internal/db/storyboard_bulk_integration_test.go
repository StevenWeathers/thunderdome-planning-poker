package db_test

import (
	"context"
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestStoryboardBulkUpdate checks changing the color, status and release of many stories at once.
func TestStoryboardBulkUpdate(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	userID := insertUser(t, d)

	newBoard := func() (boardID string, storyIDs []string) {
		boardID = insertID(t, d, `INSERT INTO thunderdome.storyboard (owner_id, name)
			VALUES ($1, 'integration') RETURNING id`, userID)
		goalID := insertID(t, d, `INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
			VALUES ($1, 'goal', 'a0') RETURNING id`, boardID)
		columnID := insertID(t, d, `INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
			VALUES ($1, $2, 'column', 'a0') RETURNING id`, boardID, goalID)
		for _, order := range []string{"a0", "a1", "a2"} {
			storyIDs = append(storyIDs, insertID(t, d, `INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, display_order)
				VALUES ($1, $2, $3, $4) RETURNING id`, boardID, goalID, columnID, order))
		}
		return boardID, storyIDs
	}
	stories := func(goals []*thunderdome.StoryboardGoal) map[string]*thunderdome.StoryboardStory {
		out := map[string]*thunderdome.StoryboardStory{}
		for _, goal := range goals {
			for _, column := range goal.Columns {
				for _, story := range column.Stories {
					out[story.ID] = story
				}
			}
		}
		return out
	}
	str := func(s string) *string { return &s }

	t.Run("changes only the chosen stories and only the fields given", func(t *testing.T) {
		boardID, ids := newBoard()
		release, err := svc.CreateStoryboardRelease(ctx, boardID, userID, "MVP", "", "")
		require.NoError(t, err)

		goals, err := svc.BulkReviseStories(ctx, boardID, userID, thunderdome.StoryboardStoryBulkUpdate{
			StoryIDs: ids[:2], Color: str("red"), Status: str("done"), ReleaseID: &release.ID,
		})

		require.NoError(t, err)
		got := stories(goals)
		for _, id := range ids[:2] {
			assert.Equal(t, "red", got[id].Color)
			assert.Equal(t, "done", got[id].Status)
			assert.True(t, got[id].Closed)
			require.NotNil(t, got[id].ReleaseID)
			assert.Equal(t, release.ID, *got[id].ReleaseID)
		}
		assert.NotEqual(t, "red", got[ids[2]].Color)
		assert.False(t, got[ids[2]].Closed)
		assert.Nil(t, got[ids[2]].ReleaseID)

		// the color is left alone, and an empty release unschedules
		goals, err = svc.BulkReviseStories(ctx, boardID, userID, thunderdome.StoryboardStoryBulkUpdate{
			StoryIDs: ids[:1], Status: str("todo"), ReleaseID: str(""),
		})
		require.NoError(t, err)
		got = stories(goals)
		assert.Equal(t, "red", got[ids[0]].Color)
		assert.False(t, got[ids[0]].Closed)
		assert.Nil(t, got[ids[0]].ReleaseID)
		assert.True(t, got[ids[1]].Closed)
	})

	t.Run("leaves the stories of another storyboard alone", func(t *testing.T) {
		boardID, _ := newBoard()
		_, otherIDs := newBoard()

		goals, err := svc.BulkReviseStories(ctx, boardID, userID, thunderdome.StoryboardStoryBulkUpdate{
			StoryIDs: otherIDs, Status: str("done"),
		})

		require.NoError(t, err)
		for _, story := range stories(goals) {
			assert.False(t, story.Closed)
		}
		var closed int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.storyboard_story WHERE id = ANY($1) AND closed`, otherIDs).Scan(&closed))
		assert.Equal(t, 0, closed)
	})

	t.Run("rejects what is not valid and changes nothing", func(t *testing.T) {
		boardID, ids := newBoard()
		other, _ := newBoard()
		foreign, err := svc.CreateStoryboardRelease(ctx, other, userID, "Theirs", "", "")
		require.NoError(t, err)

		tests := []struct {
			name   string
			update thunderdome.StoryboardStoryBulkUpdate
			err    error
		}{
			{"no stories", thunderdome.StoryboardStoryBulkUpdate{Color: str("red")}, thunderdome.ErrStoryboardBulkUpdateInvalid},
			{"nothing to change", thunderdome.StoryboardStoryBulkUpdate{StoryIDs: ids}, thunderdome.ErrStoryboardBulkUpdateInvalid},
			{"blank color", thunderdome.StoryboardStoryBulkUpdate{StoryIDs: ids, Color: str(" ")}, thunderdome.ErrStoryboardBulkUpdateInvalid},
			{"unknown status", thunderdome.StoryboardStoryBulkUpdate{StoryIDs: ids, Status: str("blocked")}, thunderdome.ErrStoryboardStoryStatusInvalid},
			{"release of another storyboard", thunderdome.StoryboardStoryBulkUpdate{StoryIDs: ids, ReleaseID: &foreign.ID}, thunderdome.ErrStoryboardReleaseNotFound},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				_, err := svc.BulkReviseStories(ctx, boardID, userID, tt.update)
				assert.ErrorIs(t, err, tt.err)
			})
		}
	})
}
