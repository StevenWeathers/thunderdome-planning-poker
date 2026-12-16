package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestBoardBlocksFullColumns(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	project := f.teamProject

	lookups, err := items.GetProjectItemLookups(ctx, project)
	require.NoError(t, err)
	status := func(key string) string { return findLookup(lookups.Statuses, key).ID }
	input := func(title, statusKey string, labels ...string) thunderdome.ItemInput {
		in := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, "story").ID, StatusID: status(statusKey), Labels: labels,
			ActorID: author,
		}
		require.NoError(t, in.Normalize())

		return in
	}
	create := func(title, statusKey string, labels ...string) *thunderdome.Item {
		item, err := items.CreateItem(ctx, project, author, input(title, statusKey, labels...))
		require.NoError(t, err)

		return item
	}
	move := func(item *thunderdome.Item, statusKey string) error {
		return items.MoveItem(ctx, project, item.ID, author, status(statusKey), "", "")
	}
	statusOf := func(item *thunderdome.Item) string {
		found, err := items.GetItem(ctx, project, item.ID)
		require.NoError(t, err)

		return found.StatusID
	}
	set := func(boardID string, mode string, block bool, limits thunderdome.BoardLimits) {
		require.NoError(t, items.SetBoardLimits(ctx, project, boardID, limits))
		require.NoError(t, items.SetBoardSettings(ctx, project, boardID,
			thunderdome.BoardSettings{ColumnMode: mode, BlockFullColumns: &block}))
	}
	byCategory, byStatus := thunderdome.BoardColumnModeCategory, thunderdome.BoardColumnModeStatus

	create("going", "in-progress")
	waiting := create("waiting", "to-do")

	t.Run("a limit only warns until the board blocks", func(t *testing.T) {
		require.NoError(t, items.SetBoardLimits(ctx, project, "", thunderdome.BoardLimits{"in_progress": 1}))
		settings, err := items.GetBoardSettings(ctx, project, "")
		require.NoError(t, err)
		assert.False(t, *settings.BlockFullColumns)
		require.NoError(t, move(waiting, "in-progress"))
		require.NoError(t, move(waiting, "to-do"))
	})

	t.Run("the setting is kept when not given", func(t *testing.T) {
		set("", byCategory, true, thunderdome.BoardLimits{"in_progress": 1, "todo": 1})
		require.NoError(t, items.SetBoardSettings(ctx, project, "", thunderdome.BoardSettings{ColumnMode: byCategory}))
		settings, err := items.GetBoardSettings(ctx, project, "")
		require.NoError(t, err)
		assert.True(t, *settings.BlockFullColumns)
	})

	t.Run("a full column takes no more, however the status is changed", func(t *testing.T) {
		err := move(waiting, "in-progress")
		assert.ErrorIs(t, err, thunderdome.ErrBoardColumnFull)
		assert.Equal(t, "BOARD_COLUMN_FULL:1:Board", err.Error())

		_, err = items.UpdateItem(ctx, project, waiting.ID, input("waiting", "in-progress"))
		assert.ErrorIs(t, err, thunderdome.ErrBoardColumnFull)
		to := status("in-progress")
		assert.ErrorIs(t, items.ChangeItems(ctx, project, []string{waiting.ID},
			thunderdome.ItemBulkChange{StatusID: &to, ActorID: author}), thunderdome.ErrBoardColumnFull)
		_, err = items.CreateItem(ctx, project, author, input("another", "in-progress"))
		assert.ErrorIs(t, err, thunderdome.ErrBoardColumnFull)

		assert.Equal(t, status("to-do"), statusOf(waiting), "nothing is saved")
	})

	t.Run("new work can always be added to do", func(t *testing.T) {
		create("new", "to-do")
	})

	t.Run("a card moves within its column and out of it", func(t *testing.T) {
		second := create("second", "done")
		set("", byCategory, true, thunderdome.BoardLimits{"in_progress": 2})
		require.NoError(t, move(second, "in-progress"))
		// now over the limit, what is there can still change status
		set("", byCategory, true, thunderdome.BoardLimits{"in_progress": 1})
		require.NoError(t, move(second, "in-review"))
		require.NoError(t, move(second, "done"))
	})

	t.Run("a board by status has the limits of its statuses", func(t *testing.T) {
		set("", byStatus, true, thunderdome.BoardLimits{"in_progress": 1, status("in-review"): 1})
		require.NoError(t, move(waiting, "in-progress"), "the limit by category is of the other columns")
		require.NoError(t, move(waiting, "in-review"))
		other := create("other", "to-do")
		assert.ErrorIs(t, move(other, "in-review"), thunderdome.ErrBoardColumnFull)
		require.NoError(t, move(waiting, "to-do"))
		set("", byCategory, false, nil)
	})

	t.Run("a board only counts and holds back the cards it shows", func(t *testing.T) {
		board, err := items.CreateBoard(ctx, project,
			thunderdome.BoardInput{Name: "Red: ours", Filters: []byte(`{"label":"red"}`)})
		require.NoError(t, err)
		set(board.ID, byCategory, true, thunderdome.BoardLimits{"in_progress": 1})

		red, redToo := create("red", "to-do", "red"), create("red too", "to-do", "Red")
		require.NoError(t, move(red, "in-progress"), "the one in progress isn't red")
		require.NoError(t, move(waiting, "in-progress"), "it isn't on the board")
		err = move(redToo, "in-progress")
		assert.ErrorIs(t, err, thunderdome.ErrBoardColumnFull)
		assert.Equal(t, "BOARD_COLUMN_FULL:1:Red: ours", err.Error())

		require.NoError(t, items.DeleteBoard(ctx, project, board.ID))
		require.NoError(t, move(waiting, "to-do"))
		require.NoError(t, move(red, "done"))
	})

	t.Run("coming off the backlog is entering the column", func(t *testing.T) {
		ids := []string{status("backlog")}
		block := true
		backlogged := create("backlogged", "backlog")
		var ready int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item i
			JOIN thunderdome.item_status s ON s.id = i.status_id
			WHERE i.project_id = $1 AND s.category = 'todo' AND s.status_key <> 'backlog'`, project).Scan(&ready))
		require.NoError(t, items.SetBoardLimits(ctx, project, "", thunderdome.BoardLimits{"todo": ready}))
		require.NoError(t, items.SetBoardSettings(ctx, project, "", thunderdome.BoardSettings{
			ColumnMode: byCategory, BacklogStatusIDs: ids, BlockFullColumns: &block,
		}))
		assert.ErrorIs(t, move(backlogged, "to-do"), thunderdome.ErrBoardColumnFull)
		require.NoError(t, items.SetBoardLimits(ctx, project, "", thunderdome.BoardLimits{"todo": ready + 1}))
		require.NoError(t, move(backlogged, "to-do"))
	})

	t.Run("a running sprint is what the board counts", func(t *testing.T) {
		set("", byCategory, true, thunderdome.BoardLimits{"in_progress": 1})
		sprint, err := items.CreateSprint(ctx, project, author, thunderdome.SprintInput{Name: "Sprint 1"})
		require.NoError(t, err)
		planned, also := create("planned", "to-do"), create("also planned", "to-do")
		require.NoError(t, items.SetItemsSprint(ctx, project, author, []string{planned.ID, also.ID}, sprint.ID, false, "", ""))
		require.NoError(t, items.StartSprint(ctx, project, sprint.ID, "2027-01-04", "2027-01-15"))

		require.NoError(t, move(planned, "in-progress"), "what else is in progress isn't in the sprint")
		assert.ErrorIs(t, move(also, "in-progress"), thunderdome.ErrBoardColumnFull)
		require.NoError(t, move(waiting, "in-progress"), "it isn't in the sprint")
	})

	t.Run("what the project does on its own is not held back", func(t *testing.T) {
		require.NoError(t, items.SetProjectAutomation(ctx, project,
			thunderdome.ProjectAutomation{CloseParentWhenDone: true}))
		epic, err := items.CreateItem(ctx, project, author, func() thunderdome.ItemInput {
			in := input("epic", "to-do")
			in.TypeID = findLookup(lookups.Types, "epic").ID
			return in
		}())
		require.NoError(t, err)
		in := input("under the epic", "to-do")
		in.ParentID = epic.ID
		child, err := items.CreateItem(ctx, project, author, in)
		require.NoError(t, err)

		// one more done fits, the epic closing with it doesn't
		_, err = d.DB.Exec(`UPDATE thunderdome.project_sprint SET completed_at = NOW() WHERE project_id = $1`, project)
		require.NoError(t, err)
		var done int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item i
			JOIN thunderdome.item_status s ON s.id = i.status_id
			WHERE i.project_id = $1 AND s.category = 'done'`, project).Scan(&done))
		set("", byCategory, true, thunderdome.BoardLimits{"done": done + 1})
		require.NoError(t, move(child, "done"))
		assert.Equal(t, status("done"), statusOf(epic))
	})
}
