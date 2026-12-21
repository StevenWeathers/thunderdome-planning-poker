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

// TestStoryboardReleases checks the releases of a storyboard and the scheduling of its stories into them.
func TestStoryboardReleases(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	userID := insertUser(t, d)

	newBoard := func() (boardID string, storyIDs []string) {
		boardID = insertID(t, d, `INSERT INTO thunderdome.storyboard (owner_id, name)
			VALUES ($1, 'integration') RETURNING id`, userID)
		// stories of two goals, which a release schedules across
		for _, order := range []string{"a0", "a1"} {
			goalID := insertID(t, d, `INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
				VALUES ($1, 'goal', $2) RETURNING id`, boardID, order)
			columnID := insertID(t, d, `INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
				VALUES ($1, $2, 'column', 'a0') RETURNING id`, boardID, goalID)
			storyIDs = append(storyIDs, insertID(t, d, `INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, display_order)
				VALUES ($1, $2, $3, 'a0') RETURNING id`, boardID, goalID, columnID))
		}
		return boardID, storyIDs
	}
	names := func(releases []*thunderdome.StoryboardRelease) []string {
		out := make([]string, 0, len(releases))
		for _, release := range releases {
			out = append(out, release.Name)
		}
		return out
	}
	releaseIDs := func(goals []*thunderdome.StoryboardGoal) []*string {
		var out []*string
		for _, goal := range goals {
			for _, column := range goal.Columns {
				for _, story := range column.Stories {
					out = append(out, story.ReleaseID)
				}
			}
		}
		return out
	}

	t.Run("adds, orders, moves and revises releases", func(t *testing.T) {
		boardID, _ := newBoard()
		var created []*thunderdome.StoryboardRelease
		for _, name := range []string{"Alpha", "Beta", "GA"} {
			release, err := svc.CreateStoryboardRelease(ctx, boardID, userID, " "+name+" ", "", "")
			require.NoError(t, err)
			created = append(created, release)
		}
		releases, err := svc.GetStoryboardReleases(ctx, boardID)
		require.NoError(t, err)
		assert.Equal(t, []string{"Alpha", "Beta", "GA"}, names(releases))

		releases, err = svc.MoveStoryboardRelease(ctx, boardID, userID, created[2].ID, created[0].ID)
		require.NoError(t, err)
		assert.Equal(t, []string{"GA", "Alpha", "Beta"}, names(releases))
		releases, err = svc.MoveStoryboardRelease(ctx, boardID, userID, created[2].ID, "")
		require.NoError(t, err)
		assert.Equal(t, []string{"Alpha", "Beta", "GA"}, names(releases))
		releases, err = svc.MoveStoryboardRelease(ctx, boardID, userID, created[2].ID, created[1].ID)
		require.NoError(t, err)
		assert.Equal(t, []string{"Alpha", "GA", "Beta"}, names(releases))

		releases, err = svc.ReviseStoryboardRelease(ctx, boardID, userID, created[1].ID, "Beta 2", "Prove it", "2027-03-01")
		require.NoError(t, err)
		revised := releases[2]
		assert.Equal(t, "Beta 2", revised.Name)
		assert.Equal(t, "Prove it", revised.Description)
		assert.Equal(t, "2027-03-01", revised.TargetDate)

		releases, err = svc.ReviseStoryboardRelease(ctx, boardID, userID, created[1].ID, "Beta 2", "", "")
		require.NoError(t, err)
		assert.Equal(t, "", releases[2].TargetDate)
	})

	t.Run("refuses invalid releases", func(t *testing.T) {
		boardID, _ := newBoard()
		_, err := svc.CreateStoryboardRelease(ctx, boardID, userID, "  ", "", "")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardReleaseInvalid)
		_, err = svc.CreateStoryboardRelease(ctx, boardID, userID, "MVP", "", "soon")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardReleaseInvalid)
	})

	t.Run("only changes the releases of its own storyboard", func(t *testing.T) {
		boardID, storyIDs := newBoard()
		otherID, _ := newBoard()
		other, err := svc.CreateStoryboardRelease(ctx, otherID, userID, "Other", "", "")
		require.NoError(t, err)

		_, err = svc.ReviseStoryboardRelease(ctx, boardID, userID, other.ID, "Hijacked", "", "")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardReleaseNotFound)
		_, _, err = svc.DeleteStoryboardRelease(ctx, boardID, userID, other.ID)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardReleaseNotFound)
		_, err = svc.MoveStoryboardRelease(ctx, boardID, userID, other.ID, "")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardReleaseNotFound)
		_, err = svc.AssignStoryRelease(ctx, boardID, userID, storyIDs[0], other.ID)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardReleaseNotFound)

		releases, err := svc.GetStoryboardReleases(ctx, otherID)
		require.NoError(t, err)
		assert.Equal(t, []string{"Other"}, names(releases))
	})

	t.Run("schedules stories across goals and unschedules them on delete", func(t *testing.T) {
		boardID, storyIDs := newBoard()
		mvp, err := svc.CreateStoryboardRelease(ctx, boardID, userID, "MVP", "", "")
		require.NoError(t, err)
		later, err := svc.CreateStoryboardRelease(ctx, boardID, userID, "Later", "", "")
		require.NoError(t, err)

		_, err = svc.AssignStoryRelease(ctx, boardID, userID, storyIDs[0], mvp.ID)
		require.NoError(t, err)
		goals, err := svc.AssignStoryRelease(ctx, boardID, userID, storyIDs[1], mvp.ID)
		require.NoError(t, err)
		for _, id := range releaseIDs(goals) {
			require.NotNil(t, id)
			assert.Equal(t, mvp.ID, *id)
		}

		goals, err = svc.AssignStoryRelease(ctx, boardID, userID, storyIDs[1], later.ID)
		require.NoError(t, err)
		assert.Equal(t, mvp.ID, *releaseIDs(goals)[0])
		assert.Equal(t, later.ID, *releaseIDs(goals)[1])

		releases, goals, err := svc.DeleteStoryboardRelease(ctx, boardID, userID, mvp.ID)
		require.NoError(t, err)
		assert.Equal(t, []string{"Later"}, names(releases))
		assert.Nil(t, releaseIDs(goals)[0])
		assert.Equal(t, later.ID, *releaseIDs(goals)[1])

		goals, err = svc.AssignStoryRelease(ctx, boardID, userID, storyIDs[1], "")
		require.NoError(t, err)
		assert.Nil(t, releaseIDs(goals)[1])
	})

	t.Run("adds and moves stories into a release's cell", func(t *testing.T) {
		boardID, storyIDs := newBoard()
		mvp, err := svc.CreateStoryboardRelease(ctx, boardID, userID, "MVP", "", "")
		require.NoError(t, err)
		otherID, _ := newBoard()
		other, err := svc.CreateStoryboardRelease(ctx, otherID, userID, "Other", "", "")
		require.NoError(t, err)
		goals := svc.GetStoryboardGoals(boardID)
		goalID, columnID := goals[0].ID, goals[0].Columns[0].ID

		story, err := svc.CreateStoryboardStory(boardID, goalID, columnID, userID, nil, mvp.ID)
		require.NoError(t, err)
		added := releaseIDs(svc.GetStoryboardGoals(boardID))[1]
		require.NotNil(t, added)
		assert.Equal(t, mvp.ID, *added)

		_, err = svc.CreateStoryboardStory(boardID, goalID, columnID, userID, nil, other.ID)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardReleaseNotFound)
		_, err = svc.MoveStoryboardStory(boardID, userID, storyIDs[0], goalID, columnID, "", &other.ID)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardReleaseNotFound)

		goals, err = svc.MoveStoryboardStory(boardID, userID, storyIDs[0], goalID, columnID, "", &mvp.ID)
		require.NoError(t, err)
		require.Len(t, goals[0].Columns[0].Stories, 2)
		assert.Equal(t, story.ID, goals[0].Columns[0].Stories[0].ID)
		assert.Equal(t, mvp.ID, *goals[0].Columns[0].Stories[1].ReleaseID)

		goals, err = svc.MoveStoryboardStory(boardID, userID, storyIDs[0], goalID, columnID, story.ID, nil)
		require.NoError(t, err)
		assert.Equal(t, mvp.ID, *goals[0].Columns[0].Stories[0].ReleaseID, "a move that names no release keeps it")

		unscheduled := ""
		goals, err = svc.MoveStoryboardStory(boardID, userID, storyIDs[0], goalID, columnID, "", &unscheduled)
		require.NoError(t, err)
		assert.Nil(t, goals[0].Columns[0].Stories[1].ReleaseID)
	})

	t.Run("a storyboard carries its releases", func(t *testing.T) {
		boardID, _ := newBoard()
		_, err := svc.CreateStoryboardRelease(ctx, boardID, userID, "MVP", "", "")
		require.NoError(t, err)

		b, err := svc.GetStoryboardByID(boardID, userID)
		require.NoError(t, err)
		assert.Equal(t, []string{"MVP"}, names(b.Releases))
	})
}
