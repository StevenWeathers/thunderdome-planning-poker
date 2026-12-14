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

func TestProjectBoards(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	project := f.orgProject

	red := insert(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('red', $1) RETURNING id`, f.org)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.project_team (project_id, team_id) VALUES ($1, $2)`, project, red)
	require.NoError(t, err)

	t.Run("a project has a default board", func(t *testing.T) {
		boards, err := items.ListBoards(ctx, project)
		require.NoError(t, err)
		require.Len(t, boards, 1)
		assert.True(t, boards[0].IsDefault)
		assert.Equal(t, thunderdome.BoardColumnModeCategory, boards[0].ColumnMode)
		assert.Equal(t, thunderdome.BoardHideDoneDefaultDays, boards[0].HideDoneAfterDays)

		_, err = items.ListBoards(ctx, "00000000-0000-0000-0000-000000000000")
		assert.ErrorIs(t, err, thunderdome.ErrProjectNotFound)
	})

	var teamBoard *thunderdome.Board
	t.Run("boards are for the project or one of its teams", func(t *testing.T) {
		var err error
		teamBoard, err = items.CreateBoard(ctx, project, thunderdome.BoardInput{Name: "Red", TeamID: red,
			Filters: []byte(`{"label":"red"}`)})
		require.NoError(t, err)
		require.NotNil(t, teamBoard.TeamID)
		assert.Equal(t, "red", teamBoard.TeamName)
		assert.False(t, teamBoard.IsDefault)
		assert.JSONEq(t, `{"label":"red"}`, string(teamBoard.Filters))

		_, err = items.CreateBoard(ctx, project, thunderdome.BoardInput{Name: "RED"})
		assert.ErrorIs(t, err, thunderdome.ErrBoardExists)
		_, err = items.CreateBoard(ctx, project, thunderdome.BoardInput{Name: "Away", TeamID: f.soloTeam})
		assert.ErrorIs(t, err, thunderdome.ErrBoardInvalid)

		renamed, err := items.UpdateBoard(ctx, project, teamBoard.ID, thunderdome.BoardInput{Name: "Red team"})
		require.NoError(t, err)
		assert.Equal(t, "Red team", renamed.Name)
		assert.Nil(t, renamed.TeamID)
		assert.Nil(t, renamed.Filters)

		_, err = items.GetBoard(ctx, f.deptProject, teamBoard.ID)
		assert.ErrorIs(t, err, thunderdome.ErrBoardNotFound)
	})

	t.Run("each board has its own settings and limits", func(t *testing.T) {
		require.NoError(t, items.SetBoardSettings(ctx, project, teamBoard.ID, thunderdome.BoardSettings{
			ColumnMode: thunderdome.BoardColumnModeStatus,
		}))
		require.NoError(t, items.SetBoardLimits(ctx, project, teamBoard.ID, thunderdome.BoardLimits{"todo": 3}))
		require.NoError(t, items.SetBoardLimits(ctx, project, "", thunderdome.BoardLimits{"done": 9}))

		own, err := items.GetBoardSettings(ctx, project, teamBoard.ID)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.BoardColumnModeStatus, own.ColumnMode)
		fallback, err := items.GetBoardSettings(ctx, project, "")
		require.NoError(t, err)
		assert.Equal(t, thunderdome.BoardColumnModeCategory, fallback.ColumnMode)

		ownLimits, err := items.GetBoardLimits(ctx, project, teamBoard.ID)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.BoardLimits{"todo": 3}, ownLimits)
		defaultLimits, err := items.GetBoardLimits(ctx, project, "")
		require.NoError(t, err)
		assert.Equal(t, thunderdome.BoardLimits{"done": 9}, defaultLimits)
	})

	t.Run("a board keeps its own backlog statuses off it", func(t *testing.T) {
		lookups, err := items.GetProjectItemLookups(ctx, project)
		require.NoError(t, err)
		var todo []*thunderdome.ItemLookup
		for _, status := range lookups.Statuses {
			if status.Category == thunderdome.ItemCategoryToDo && !status.Hidden {
				todo = append(todo, status)
			}
		}
		if len(todo) < 2 {
			t.Skip("the project offers one To do status")
		}
		in := thunderdome.ItemInput{Title: "held back", TypeID: lookups.Types[0].ID, StatusID: todo[0].ID, ActorID: author}
		require.NoError(t, in.Normalize())
		_, err = items.CreateItem(ctx, project, author, in)
		require.NoError(t, err)

		require.NoError(t, items.SetBoardSettings(ctx, project, teamBoard.ID, thunderdome.BoardSettings{
			ColumnMode: thunderdome.BoardColumnModeStatus, BacklogStatusIDs: []string{todo[0].ID},
		}))
		shown := func(board string) int {
			_, count, err := items.ListItems(ctx, project, thunderdome.ItemFilter{HideBacklog: true, BoardID: board}, 100, 0)
			require.NoError(t, err)

			return count
		}
		assert.Equal(t, 0, shown(teamBoard.ID))
		assert.Equal(t, 1, shown(""))
	})

	t.Run("the default can change, and only another board can be deleted", func(t *testing.T) {
		defaultBoard, err := items.GetBoard(ctx, project, "")
		require.NoError(t, err)
		assert.ErrorIs(t, items.DeleteBoard(ctx, project, defaultBoard.ID), thunderdome.ErrBoardDefault)

		require.NoError(t, items.SetDefaultBoard(ctx, project, teamBoard.ID))
		now, err := items.GetBoard(ctx, project, "")
		require.NoError(t, err)
		assert.Equal(t, teamBoard.ID, now.ID)
		// the settings endpoints follow the default
		settings, err := items.GetBoardSettings(ctx, project, "")
		require.NoError(t, err)
		assert.Equal(t, thunderdome.BoardColumnModeStatus, settings.ColumnMode)

		require.NoError(t, items.DeleteBoard(ctx, project, defaultBoard.ID))
		boards, err := items.ListBoards(ctx, project)
		require.NoError(t, err)
		require.Len(t, boards, 1)
		assert.Equal(t, teamBoard.ID, boards[0].ID)
		assert.ErrorIs(t, items.DeleteBoard(ctx, project, defaultBoard.ID), thunderdome.ErrBoardNotFound)
	})
}
