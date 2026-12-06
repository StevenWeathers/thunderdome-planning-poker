package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestStoryboardHistory checks the activity log, the archive and the snapshots of a storyboard.
func TestStoryboardHistory(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	owner := insertUser(t, d)
	other := insertUser(t, d)

	type board struct{ id, goal, column string }
	newBoard := func(t *testing.T) board {
		t.Helper()
		b := board{}
		b.id = insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'history') RETURNING id`, owner)
		b.goal = insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
			VALUES ($1, 'Goal', 'a0') RETURNING id`, b.id)
		b.column = insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
			VALUES ($1, $2, 'Column', 'a0') RETURNING id`, b.id, b.goal)

		return b
	}
	newStory := func(b board, name string, order string, hidden bool) string {
		return insert(`INSERT INTO thunderdome.storyboard_story
			(storyboard_id, goal_id, column_id, name, content, display_order, hidden, author_id)
			VALUES ($1, $2, $3, $4, '<p>Details</p>', $5, $6, $7) RETURNING id`,
			b.id, b.goal, b.column, name, order, hidden, owner)
	}
	storyNames := func(t *testing.T, id string) []string {
		t.Helper()
		names := make([]string, 0)
		for _, g := range svc.GetStoryboardGoals(id) {
			for _, c := range g.Columns {
				for _, s := range c.Stories {
					names = append(names, s.Name)
				}
			}
		}

		return names
	}

	t.Run("events are listed latest first and name the person", func(t *testing.T) {
		b := newBoard(t)
		require.NoError(t, svc.RecordStoryboardEvent(ctx, b.id, owner, "add_goal", "", "First", ""))
		require.NoError(t, svc.RecordStoryboardEvent(ctx, b.id, other, "delete_goal", "", "Second", ""))

		events, err := svc.GetStoryboardEvents(ctx, b.id, owner, 50, 0)

		require.NoError(t, err)
		require.Len(t, events, 2)
		assert.Equal(t, "delete_goal", events[0].Type)
		assert.Equal(t, "Second", events[0].Subject)
		assert.Equal(t, other, events[0].UserID)
		assert.Equal(t, "integration", events[0].UserName)
		page, err := svc.GetStoryboardEvents(ctx, b.id, owner, 1, 1)
		require.NoError(t, err)
		require.Len(t, page, 1)
		assert.Equal(t, "add_goal", page[0].Type)
	})

	t.Run("an events that is not valid is kept without the ids that are not ids", func(t *testing.T) {
		b := newBoard(t)

		require.NoError(t, svc.RecordStoryboardEvent(ctx, b.id, "nope", "add_goal", "nope", strings.Repeat("é", 400), ""))

		events, err := svc.GetStoryboardEvents(ctx, b.id, owner, 50, 0)
		require.NoError(t, err)
		require.Len(t, events, 1)
		assert.Empty(t, events[0].UserID)
		assert.Empty(t, events[0].StoryID)
		assert.Len(t, []rune(events[0].Subject), 255)
	})

	t.Run("repeated edits of a story by a person are one event", func(t *testing.T) {
		b := newBoard(t)
		story := newStory(b, "Story", "a0", false)

		for _, detail := range []string{"1", "2", "3"} {
			require.NoError(t, svc.RecordStoryboardEvent(ctx, b.id, owner, "update_story_points", story, "", detail))
		}
		require.NoError(t, svc.RecordStoryboardEvent(ctx, b.id, other, "update_story_points", story, "", "5"))
		require.NoError(t, svc.RecordStoryboardEvent(ctx, b.id, owner, "move_story", story, "", ""))
		require.NoError(t, svc.RecordStoryboardEvent(ctx, b.id, owner, "move_story", story, "", ""))

		events, err := svc.GetStoryboardEvents(ctx, b.id, owner, 50, 0)

		require.NoError(t, err)
		// the points by each person once, and every move
		require.Len(t, events, 4)
		var mine string
		for _, e := range events {
			if e.Type == "update_story_points" && e.UserID == owner {
				mine = e.Detail
			}
		}
		assert.Equal(t, "3", mine)
	})

	t.Run("the name of a story a brainstorm hides is left out for others", func(t *testing.T) {
		b := newBoard(t)
		secret := newStory(b, "Secret idea", "a0", true)
		require.NoError(t, svc.RecordStoryboardEvent(ctx, b.id, owner, "add_story", secret, "", ""))
		require.NoError(t, svc.RecordStoryboardEvent(ctx, b.id, owner, "update_story_color", secret, "", "red"))

		mine, err := svc.GetStoryboardEvents(ctx, b.id, owner, 50, 0)
		require.NoError(t, err)
		theirs, err := svc.GetStoryboardEvents(ctx, b.id, other, 50, 0)
		require.NoError(t, err)

		for _, e := range mine {
			assert.Equal(t, "Secret idea", e.Subject)
		}
		for _, e := range theirs {
			assert.Empty(t, e.Subject)
			assert.Empty(t, e.Detail)
		}
		assert.Empty(t, svc.StoryboardStoryName(ctx, b.id, secret))
		visible := newStory(b, "Plain", "a1", false)
		assert.Equal(t, "Plain", svc.StoryboardStoryName(ctx, b.id, visible))
		assert.Empty(t, svc.StoryboardStoryName(ctx, b.id, "nope"))
	})

	t.Run("old events are forgotten and recent ones are kept", func(t *testing.T) {
		b := newBoard(t)
		require.NoError(t, svc.RecordStoryboardEvent(ctx, b.id, owner, "add_goal", "", "Old", ""))
		exec(`UPDATE thunderdome.storyboard_event SET created_at = CURRENT_TIMESTAMP - interval '31 days' WHERE storyboard_id = $1`, b.id)
		require.NoError(t, svc.RecordStoryboardEvent(ctx, b.id, owner, "add_goal", "", "New", ""))

		require.NoError(t, svc.PruneStoryboardEvents(ctx, b.id, thunderdome.StoryboardHistoryDefaultDays))

		events, err := svc.GetStoryboardEvents(ctx, b.id, owner, 50, 0)
		require.NoError(t, err)
		require.Len(t, events, 1)
		assert.Equal(t, "New", events[0].Subject)
	})

	t.Run("the events stay when the person is deleted and go with the storyboard", func(t *testing.T) {
		b := newBoard(t)
		gone := insertUser(t, d)
		require.NoError(t, svc.RecordStoryboardEvent(ctx, b.id, gone, "add_goal", "", "Goal", ""))

		exec(`DELETE FROM thunderdome.users WHERE id = $1`, gone)

		events, err := svc.GetStoryboardEvents(ctx, b.id, owner, 50, 0)
		require.NoError(t, err)
		require.Len(t, events, 1)
		assert.Empty(t, events[0].UserID)

		exec(`DELETE FROM thunderdome.storyboard WHERE id = $1`, b.id)
		var count int
		require.NoError(t, d.DB.QueryRow(`SELECT count(*) FROM thunderdome.storyboard_event WHERE storyboard_id = $1`, b.id).Scan(&count))
		assert.Zero(t, count)
	})

	t.Run("archived stories leave the board and come back where they were", func(t *testing.T) {
		b := newBoard(t)
		one := newStory(b, "One", "a0", false)
		two := newStory(b, "Two", "a1", false)
		three := newStory(b, "Three", "a2", false)

		goals, err := svc.ArchiveStoryboardStories(ctx, b.id, owner, []string{one, three})
		require.NoError(t, err)
		require.Len(t, goals, 1)
		assert.Equal(t, []string{"Two"}, storyNames(t, b.id))

		archive, err := svc.GetStoryboardArchive(ctx, b.id, other)
		require.NoError(t, err)
		require.Len(t, archive, 2)
		assert.ElementsMatch(t, []string{"One", "Three"}, []string{archive[0].Name, archive[1].Name})
		assert.Equal(t, "Goal", archive[0].GoalName)
		assert.Equal(t, "Column", archive[0].ColumnName)
		assert.Equal(t, owner, archive[0].ArchivedBy)
		assert.Equal(t, "integration", archive[0].ArchivedByName)

		goals, err = svc.RestoreStoryboardStories(ctx, b.id, []string{one, three})
		require.NoError(t, err)
		require.Len(t, goals, 1)
		assert.Equal(t, []string{"One", "Two", "Three"}, storyNames(t, b.id))
		archive, err = svc.GetStoryboardArchive(ctx, b.id, owner)
		require.NoError(t, err)
		assert.Empty(t, archive)
		_ = two
	})

	t.Run("archiving and restoring only takes stories of the board that can be", func(t *testing.T) {
		b := newBoard(t)
		mine := newStory(b, "Mine", "a0", false)
		elsewhere := newStory(newBoard(t), "Elsewhere", "a0", false)

		for name, ids := range map[string][]string{"none": {}, "not an id": {"nope"}, "of another board": {elsewhere}} {
			_, err := svc.ArchiveStoryboardStories(ctx, b.id, owner, ids)
			assert.ErrorIs(t, err, thunderdome.ErrStoryboardStoriesInvalid, name)
		}
		// not archived yet, so there is nothing to restore
		_, err := svc.RestoreStoryboardStories(ctx, b.id, []string{mine})
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardStoriesInvalid)
		_, err = svc.ArchiveStoryboardStories(ctx, b.id, owner, []string{mine})
		require.NoError(t, err)
		_, err = svc.ArchiveStoryboardStories(ctx, b.id, owner, []string{mine})
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardStoriesInvalid)
	})

	t.Run("a hidden story keeps its name from others in the archive", func(t *testing.T) {
		b := newBoard(t)
		secret := newStory(b, "Secret", "a0", true)
		_, err := svc.ArchiveStoryboardStories(ctx, b.id, owner, []string{secret})
		require.NoError(t, err)

		theirs, err := svc.GetStoryboardArchive(ctx, b.id, other)
		require.NoError(t, err)
		require.Len(t, theirs, 1)
		assert.Empty(t, theirs[0].Name)
		mine, err := svc.GetStoryboardArchive(ctx, b.id, owner)
		require.NoError(t, err)
		assert.Equal(t, "Secret", mine[0].Name)
	})

	t.Run("a snapshot is created, listed and deleted", func(t *testing.T) {
		b := newBoard(t)
		newStory(b, "One", "a0", false)

		snapshot, err := svc.CreateStoryboardSnapshot(ctx, b.id, owner, "Before the review")
		require.NoError(t, err)
		assert.Equal(t, "Before the review", snapshot.Name)
		assert.Equal(t, 1, snapshot.Goals)
		assert.Equal(t, 1, snapshot.Stories)
		assert.Equal(t, "integration", snapshot.CreatedByName)

		list, err := svc.GetStoryboardSnapshots(ctx, b.id)
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Equal(t, snapshot.ID, list[0].ID)

		assert.ErrorIs(t, svc.DeleteStoryboardSnapshot(ctx, newBoard(t).id, snapshot.ID), thunderdome.ErrStoryboardSnapshotNotFound)
		assert.ErrorIs(t, svc.DeleteStoryboardSnapshot(ctx, b.id, "nope"), thunderdome.ErrStoryboardSnapshotNotFound)
		require.NoError(t, svc.DeleteStoryboardSnapshot(ctx, b.id, snapshot.ID))
		list, err = svc.GetStoryboardSnapshots(ctx, b.id)
		require.NoError(t, err)
		assert.Empty(t, list)
	})

	t.Run("a storyboard keeps the most snapshots and no more", func(t *testing.T) {
		b := newBoard(t)
		for i := 0; i < thunderdome.StoryboardMaxSnapshots; i++ {
			_, err := svc.CreateStoryboardSnapshot(ctx, b.id, owner, "Snapshot")
			require.NoError(t, err)
		}

		_, err := svc.CreateStoryboardSnapshot(ctx, b.id, owner, "One too many")

		assert.ErrorIs(t, err, thunderdome.ErrStoryboardSnapshotLimit)
	})

	t.Run("restoring a snapshot brings back what was deleted and removes what was added", func(t *testing.T) {
		b := newBoard(t)
		keep := newStory(b, "Keep", "a0", false)
		gone := newStory(b, "Deleted later", "a1", false)
		snapshot, err := svc.CreateStoryboardSnapshot(ctx, b.id, owner, "Good")
		require.NoError(t, err)

		// everything changes: a story is renamed and another deleted, a story, column and goal are added, the goal and
		// its column of the snapshot are renamed
		exec(`UPDATE thunderdome.storyboard_story SET name = 'Renamed' WHERE id = $1`, keep)
		exec(`DELETE FROM thunderdome.storyboard_story WHERE id = $1`, gone)
		newStory(b, "Added later", "a2", false)
		exec(`UPDATE thunderdome.storyboard_goal SET name = 'Other goal' WHERE id = $1`, b.goal)
		newGoal := insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
			VALUES ($1, 'Added goal', 'a1') RETURNING id`, b.id)
		exec(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
			VALUES ($1, $2, 'Added column', 'a0')`, b.id, newGoal)

		name, err := svc.RestoreStoryboardSnapshot(ctx, b.id, snapshot.ID)

		require.NoError(t, err)
		assert.Equal(t, "Good", name)
		assert.Equal(t, []string{"Keep", "Deleted later"}, storyNames(t, b.id))
		goals := svc.GetStoryboardGoals(b.id)
		require.Len(t, goals, 1)
		assert.Equal(t, "Goal", goals[0].Name)
		require.Len(t, goals[0].Columns, 1)
		// the story that is still there keeps its id
		assert.Equal(t, keep, goals[0].Columns[0].Stories[0].ID)
	})

	t.Run("restoring puts stories in the order of the snapshot when they were swapped", func(t *testing.T) {
		b := newBoard(t)
		first := newStory(b, "First", "a0", false)
		second := newStory(b, "Second", "a1", false)
		snapshot, err := svc.CreateStoryboardSnapshot(ctx, b.id, owner, "Order")
		require.NoError(t, err)
		exec(`UPDATE thunderdome.storyboard_story SET display_order = 'a5' WHERE id = $1`, first)
		exec(`UPDATE thunderdome.storyboard_story SET display_order = 'a0' WHERE id = $1`, second)
		assert.Equal(t, []string{"Second", "First"}, storyNames(t, b.id))

		_, err = svc.RestoreStoryboardSnapshot(ctx, b.id, snapshot.ID)

		require.NoError(t, err)
		assert.Equal(t, []string{"First", "Second"}, storyNames(t, b.id))
	})

	t.Run("restoring keeps archived stories archived and a snapshot of another board is refused", func(t *testing.T) {
		b := newBoard(t)
		archived := newStory(b, "Archived", "a0", false)
		_, err := svc.ArchiveStoryboardStories(ctx, b.id, owner, []string{archived})
		require.NoError(t, err)
		snapshot, err := svc.CreateStoryboardSnapshot(ctx, b.id, owner, "With archive")
		require.NoError(t, err)
		_, err = svc.RestoreStoryboardStories(ctx, b.id, []string{archived})
		require.NoError(t, err)

		_, err = svc.RestoreStoryboardSnapshot(ctx, b.id, snapshot.ID)

		require.NoError(t, err)
		assert.Empty(t, storyNames(t, b.id))
		_, err = svc.RestoreStoryboardSnapshot(ctx, newBoard(t).id, snapshot.ID)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardSnapshotNotFound)
		_, err = svc.RestoreStoryboardSnapshot(ctx, b.id, "nope")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardSnapshotNotFound)
	})
}
