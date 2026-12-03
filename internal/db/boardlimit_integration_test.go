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

	limits, err := items.GetBoardLimits(ctx, f.teamProject)
	require.NoError(t, err)
	assert.Empty(t, limits)

	require.NoError(t, items.SetBoardLimits(ctx, f.teamProject, thunderdome.BoardLimits{"todo": 5, "in_progress": 2}))
	limits, err = items.GetBoardLimits(ctx, f.teamProject)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.BoardLimits{"todo": 5, "in_progress": 2}, limits)

	// setting replaces, a column left out has no limit again
	require.NoError(t, items.SetBoardLimits(ctx, f.teamProject, thunderdome.BoardLimits{"done": 9}))
	limits, err = items.GetBoardLimits(ctx, f.teamProject)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.BoardLimits{"done": 9}, limits)

	assert.ErrorIs(t, items.SetBoardLimits(ctx, "00000000-0000-0000-0000-000000000000", nil), thunderdome.ErrProjectNotFound)
}
