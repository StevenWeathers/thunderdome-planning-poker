package db_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Work in progress is as old as when it first started, and delivered work carries its points once
func TestWorkItemCardAges(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	inProgress := ""
	for _, status := range lookups.Statuses {
		if status.Category == thunderdome.ItemCategoryInProgress {
			inProgress = status.ID
			break
		}
	}
	require.NotEmpty(t, inProgress)
	toDo := lookups.Statuses[0]
	require.Equal(t, thunderdome.ItemCategoryToDo, toDo.Category)

	create := func(title string, typeKey string, parentID string, points string) *thunderdome.Item {
		in := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, typeKey).ID, ParentID: parentID, StoryPoints: points,
			ActorID: author,
		}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, author, in)
		require.NoError(t, err)

		return item
	}
	move := func(item *thunderdome.Item, statusID string) {
		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, author, statusID, "", ""))
	}
	done := findLookup(lookups.Statuses, "done").ID
	// makes everything recorded of an item so far as though it happened days earlier
	age := func(item *thunderdome.Item, days int) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project_item_history
			SET created_at = created_at - make_interval(days => $2) WHERE item_id = $1`, item.ID, days)
		require.NoError(t, err)
	}
	ages := func() *thunderdome.CardAges {
		result, err := items.GetCardAges(ctx, f.teamProject)
		require.NoError(t, err)

		return result
	}

	going := create("going", "story", "", "")
	move(going, inProgress)
	age(going, 5)

	// started, put back, and started again: it has been going since the first time
	resumed := create("resumed", "story", "", "")
	move(resumed, inProgress)
	age(resumed, 20)
	move(resumed, toDo.ID)
	move(resumed, inProgress)

	putBack := create("put back", "story", "", "")
	move(putBack, inProgress)
	move(putBack, toDo.ID)

	waiting := create("waiting", "story", "", "")

	t.Run("only work in progress has an age, from when it first started", func(t *testing.T) {
		result := ages()
		assert.Len(t, result.AgeDays, 2)
		assert.InDelta(t, 5, result.AgeDays[going.ID], 0.1)
		assert.InDelta(t, 20, result.AgeDays[resumed.ID], 0.1)
		assert.NotContains(t, result.AgeDays, putBack.ID)
		assert.NotContains(t, result.AgeDays, waiting.ID)
	})

	finish := func(title string, days int) {
		item := create(title, "story", "", "")
		move(item, inProgress)
		age(item, days)
		move(item, done)
	}

	t.Run("nothing is slow until 10 items have a cycle time", func(t *testing.T) {
		for i := 1; i <= 9; i++ {
			finish(fmt.Sprintf("finished %d", i), i)
		}
		assert.Nil(t, ages().SlowAfterDays)

		finish("finished 10", 10)
		slow := ages().SlowAfterDays
		require.NotNil(t, slow)
		assert.InDelta(t, 9, *slow, 0.1)
	})

	t.Run("points are not counted again for the parent", func(t *testing.T) {
		epic := create("estimated epic", "epic", "", "20")
		child := create("estimated child", "story", epic.ID, "3")
		alone := create("estimated alone", "epic", "", "8")
		unsized := create("unsized", "story", "", "XL")
		for _, item := range []*thunderdome.Item{epic, child, alone, unsized} {
			move(item, done)
		}

		finished, err := items.ListCycleTimes(ctx, f.teamProject, thunderdome.ReportFilter{Days: 30})
		require.NoError(t, err)
		points := make(map[string]float64, len(finished))
		for _, item := range finished {
			points[item.Title] = item.Points
		}
		assert.Zero(t, points["estimated epic"])
		assert.InDelta(t, 3, points["estimated child"], 0.001)
		assert.InDelta(t, 8, points["estimated alone"], 0.001)
		assert.Zero(t, points["unsized"])
	})
}
