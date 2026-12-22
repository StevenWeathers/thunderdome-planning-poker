package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWorkItemCooldowns(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	create := func(title string) *thunderdome.Item {
		in := thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "story").ID, ActorID: author}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, author, in)
		require.NoError(t, err)

		return item
	}
	newSprint := func(name string, endsIn int) *thunderdome.Sprint {
		input := thunderdome.SprintInput{Name: name}
		if endsIn != 0 {
			input.EndDate = time.Now().AddDate(0, 0, endsIn).Format("2006-01-02")
		}
		sprint, err := items.CreateSprint(ctx, f.teamProject, author, input)
		require.NoError(t, err)

		return sprint
	}
	get := func(item *thunderdome.Item) *thunderdome.Item {
		found, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)

		return found
	}
	cool := func(sprint *thunderdome.Sprint, item *thunderdome.Item) error {
		return items.SetItemsCooldown(ctx, f.teamProject, author, []string{item.ID}, sprint.ID, false, "", "")
	}
	titles := func(filter thunderdome.ItemFilter) []string {
		list, _, err := items.ListItems(ctx, f.teamProject, filter, 100, 0)
		require.NoError(t, err)
		result := make([]string, 0, len(list))
		for _, item := range list {
			result = append(result, item.Title)
		}

		return result
	}

	recent := newSprint("Recent", -3)
	long := newSprint("Long over", -60)
	undated := newSprint("Undated", 0)
	next := newSprint("Next", 30)
	bug, other := create("bug"), create("other")

	t.Run("needs the feature, an end date and a cooldown that isn't over", func(t *testing.T) {
		require.NoError(t, projects.SetProjectFeatures(ctx, f.teamProject, []string{"cooldown"}))
		assert.ErrorIs(t, cool(recent, bug), thunderdome.ErrCooldownInvalid)
		require.NoError(t, projects.SetProjectFeatures(ctx, f.teamProject, []string{}))
		assert.ErrorIs(t, cool(long, bug), thunderdome.ErrCooldownInvalid)
		assert.ErrorIs(t, cool(undated, bug), thunderdome.ErrCooldownInvalid)
	})

	t.Run("an item is in a sprint or a cooldown, not both", func(t *testing.T) {
		require.NoError(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{bug.ID}, next.ID, false, "", ""))
		require.NoError(t, cool(recent, bug))
		found := get(bug)
		assert.Nil(t, found.SprintID)
		assert.Equal(t, "Recent", found.CooldownSprintName)

		require.NoError(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{bug.ID}, next.ID, false, "", ""))
		assert.Nil(t, get(bug).CooldownSprintID)

		require.NoError(t, cool(recent, bug))
		require.NoError(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{bug.ID}, "", false, "", ""))
		assert.Nil(t, get(bug).CooldownSprintID)
	})

	t.Run("cooldown work counts in no sprint and isn't unplanned", func(t *testing.T) {
		require.NoError(t, cool(recent, bug))
		sprint, err := items.GetSprint(ctx, f.teamProject, recent.ID)
		require.NoError(t, err)
		assert.Zero(t, sprint.Progress.ToDo)
		assert.Equal(t, []string{"bug"}, titles(thunderdome.ItemFilter{CooldownSprintID: recent.ID}))
		assert.Equal(t, []string{"other"}, titles(thunderdome.ItemFilter{Backlog: true}))
		assert.Equal(t, []string{"bug", "other"}, titles(thunderdome.ItemFilter{SprintID: thunderdome.ItemFilterNoSprint}))
	})

	t.Run("unfinished work is unplanned again once the cooldown is over, and keeps its record", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project_sprint SET end_date = CURRENT_DATE - 60 WHERE id = $1`, recent.ID)
		require.NoError(t, err)

		assert.Equal(t, []string{"bug", "other"}, titles(thunderdome.ItemFilter{Backlog: true}))
		assert.Equal(t, "Recent", get(bug).CooldownSprintName)
	})

	t.Run("deleting the sprint takes the items out of its cooldown", func(t *testing.T) {
		require.NoError(t, cool(next, other))
		require.NoError(t, items.DeleteSprint(ctx, f.teamProject, next.ID, author))

		assert.Nil(t, get(other).CooldownSprintID)
	})
}
