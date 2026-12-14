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

func TestBoardLimits(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })

	limits, err := items.GetBoardLimits(ctx, f.teamProject, "")
	require.NoError(t, err)
	assert.Empty(t, limits)

	require.NoError(t, items.SetBoardLimits(ctx, f.teamProject, "", thunderdome.BoardLimits{"todo": 5, "in_progress": 2}))
	limits, err = items.GetBoardLimits(ctx, f.teamProject, "")
	require.NoError(t, err)
	assert.Equal(t, thunderdome.BoardLimits{"todo": 5, "in_progress": 2}, limits)

	// setting replaces, a column left out has no limit again
	require.NoError(t, items.SetBoardLimits(ctx, f.teamProject, "", thunderdome.BoardLimits{"done": 9}))
	limits, err = items.GetBoardLimits(ctx, f.teamProject, "")
	require.NoError(t, err)
	assert.Equal(t, thunderdome.BoardLimits{"done": 9}, limits)

	assert.ErrorIs(t, items.SetBoardLimits(ctx, "00000000-0000-0000-0000-000000000000", "", nil), thunderdome.ErrProjectNotFound)
}

func TestBoardLimitsByStatus(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })

	var status string
	require.NoError(t, d.DB.QueryRow(
		`SELECT id FROM thunderdome.item_status WHERE category = 'in_progress' ORDER BY sort_order LIMIT 1`,
	).Scan(&status))

	// a status takes a limit beside the categories, and comes back by its ID
	limits := thunderdome.BoardLimits{"todo": 5, status: 3}
	require.NoError(t, items.SetBoardLimits(ctx, f.teamProject, "", limits))
	got, err := items.GetBoardLimits(ctx, f.teamProject, "")
	require.NoError(t, err)
	assert.Equal(t, limits, got)

	// another project has its own
	got, err = items.GetBoardLimits(ctx, f.soloProject, "")
	require.NoError(t, err)
	assert.Empty(t, got)

	// setting replaces both kinds
	require.NoError(t, items.SetBoardLimits(ctx, f.teamProject, "", thunderdome.BoardLimits{"done": 2}))
	got, err = items.GetBoardLimits(ctx, f.teamProject, "")
	require.NoError(t, err)
	assert.Equal(t, thunderdome.BoardLimits{"done": 2}, got)

	// a status the project doesn't offer is refused, and nothing changes
	unknown := "6f1c7e0a-0000-4000-8000-000000000001"
	assert.ErrorIs(t, items.SetBoardLimits(ctx, f.teamProject, "", thunderdome.BoardLimits{unknown: 2}),
		thunderdome.ErrBoardLimitInvalid)
	got, err = items.GetBoardLimits(ctx, f.teamProject, "")
	require.NoError(t, err)
	assert.Equal(t, thunderdome.BoardLimits{"done": 2}, got)

	// a status another team made isn't offered either
	other := newLookup(t, "Waiting", 5, thunderdome.ItemCategoryInProgress)
	require.NoError(t, items.CreateItemLookup(ctx, thunderdome.ItemScope{TeamID: f.soloTeam}, thunderdome.ItemLookupStatus, other))
	assert.ErrorIs(t, items.SetBoardLimits(ctx, f.teamProject, "", thunderdome.BoardLimits{other.ID: 2}),
		thunderdome.ErrBoardLimitInvalid)

	// the limit of a status that is deleted goes with it
	require.NoError(t, items.SetBoardLimits(ctx, f.soloProject, "", thunderdome.BoardLimits{other.ID: 4, "todo": 1}))
	got, err = items.GetBoardLimits(ctx, f.soloProject, "")
	require.NoError(t, err)
	assert.Equal(t, thunderdome.BoardLimits{other.ID: 4, "todo": 1}, got)
	require.NoError(t, items.DeleteItemLookup(ctx, thunderdome.ItemScope{TeamID: f.soloTeam}, thunderdome.ItemLookupStatus, other.ID))
	got, err = items.GetBoardLimits(ctx, f.soloProject, "")
	require.NoError(t, err)
	assert.Equal(t, thunderdome.BoardLimits{"todo": 1}, got)
}

func TestBoardSettings(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })

	// a project that never set it has columns by category
	settings, err := items.GetBoardSettings(ctx, f.teamProject, "")
	require.NoError(t, err)
	assert.Equal(t, thunderdome.BoardColumnModeCategory, settings.ColumnMode)

	require.NoError(t, items.SetBoardSettings(ctx, f.teamProject, "", thunderdome.BoardSettings{ColumnMode: thunderdome.BoardColumnModeStatus}))
	settings, err = items.GetBoardSettings(ctx, f.teamProject, "")
	require.NoError(t, err)
	assert.Equal(t, thunderdome.BoardColumnModeStatus, settings.ColumnMode)

	// another project is unchanged, and the mode can be changed back
	settings, err = items.GetBoardSettings(ctx, f.soloProject, "")
	require.NoError(t, err)
	assert.Equal(t, thunderdome.BoardColumnModeCategory, settings.ColumnMode)
	require.NoError(t, items.SetBoardSettings(ctx, f.teamProject, "", thunderdome.BoardSettings{ColumnMode: thunderdome.BoardColumnModeCategory}))
	settings, err = items.GetBoardSettings(ctx, f.teamProject, "")
	require.NoError(t, err)
	assert.Equal(t, thunderdome.BoardColumnModeCategory, settings.ColumnMode)

	// the limits of both kinds of column survive a change of mode
	require.NoError(t, items.SetBoardLimits(ctx, f.teamProject, "", thunderdome.BoardLimits{"todo": 5}))
	require.NoError(t, items.SetBoardSettings(ctx, f.teamProject, "", thunderdome.BoardSettings{ColumnMode: thunderdome.BoardColumnModeStatus}))
	limits, err := items.GetBoardLimits(ctx, f.teamProject, "")
	require.NoError(t, err)
	assert.Equal(t, thunderdome.BoardLimits{"todo": 5}, limits)

	missing := "00000000-0000-0000-0000-000000000000"
	_, err = items.GetBoardSettings(ctx, missing, "")
	assert.ErrorIs(t, err, thunderdome.ErrProjectNotFound)
	assert.ErrorIs(t, items.SetBoardSettings(ctx, missing, "", thunderdome.BoardSettings{ColumnMode: "status"}), thunderdome.ErrProjectNotFound)
}
