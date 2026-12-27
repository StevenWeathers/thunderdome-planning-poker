package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/diagram"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDiagramFavorite(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	diagrams := &diagram.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	user := func(name string) string {
		return insert(`INSERT INTO thunderdome.users (name, email, type, verified)
			VALUES ($1::text, $1::text || '@example.com', 'REGISTERED', true) RETURNING id`, name)
	}
	mine, theirs := user("mine"), user("theirs")
	create := func(name string) string {
		created, err := diagrams.CreateDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, mine, name, thunderdome.DiagramData{})
		require.NoError(t, err)

		return created.ID
	}
	older, newer := create("Older"), create("Newer")
	names := func(userID string) []string {
		list, err := diagrams.ListDiagrams(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, userID)
		require.NoError(t, err)
		found := make([]string, 0, len(list))
		for _, item := range list {
			found = append(found, item.Name)
		}

		return found
	}

	assert.ErrorIs(t, diagrams.SetDiagramFavorite(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, older, mine, true),
		thunderdome.ErrDiagramNotFound)

	require.NoError(t, diagrams.SetDiagramFavorite(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, older, mine, true))
	require.NoError(t, diagrams.SetDiagramFavorite(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, older, mine, true))
	assert.Equal(t, []string{"Older", "Newer"}, names(mine), "favorites are first")
	assert.Equal(t, []string{"Newer", "Older"}, names(theirs), "and only for the one who marked them")

	favorite, err := diagrams.IsDiagramFavorite(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, older, mine)
	require.NoError(t, err)
	assert.True(t, favorite)
	copied, err := diagrams.CloneDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, older, mine, thunderdome.DiagramScope{ProjectID: f.teamProject}, "Copy", 0, nil)
	require.NoError(t, err)
	favorite, err = diagrams.IsDiagramFavorite(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, copied.ID, mine)
	require.NoError(t, err)
	assert.False(t, favorite, "a clone starts with none")

	require.NoError(t, diagrams.SetDiagramFavorite(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, older, mine, false))
	require.NoError(t, diagrams.SetDiagramFavorite(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, newer, mine, true))
	require.NoError(t, diagrams.DeleteDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, newer))
}
