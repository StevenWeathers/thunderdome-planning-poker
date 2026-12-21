package db_test

import (
	"context"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the version before projects without time categories were given the default ones
const beforeTimeCategoryBackfill = 20261221043450

func TestProjectsWithoutTimeCategoriesAreBackfilled(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	made := func(key string) string {
		p := &thunderdome.Project{ProjectKey: key, Name: key, TeamID: &f.team}
		require.NoError(t, projects.CreateProject(ctx, p))
		return p.ID
	}
	without, own := made("OLD"), made("OWN")

	require.NoError(t, goose.DownTo(d.DB, "migrations", beforeTimeCategoryBackfill))
	_, err := d.DB.Exec(`DELETE FROM thunderdome.project_time_category WHERE project_id = $1`, without)
	require.NoError(t, err)
	_, err = d.DB.Exec(`DELETE FROM thunderdome.project_time_category WHERE project_id = $1 AND name <> 'Other'`, own)
	require.NoError(t, err)
	require.NoError(t, goose.Up(d.DB, "migrations", goose.WithAllowMissing()))

	backfilled, err := items.ListTimeCategories(ctx, without, false)
	require.NoError(t, err)
	require.Len(t, backfilled, len(thunderdome.DefaultTimeCategories))
	for i, category := range backfilled {
		assert.Equal(t, thunderdome.DefaultTimeCategories[i].Name, category.Name)
		assert.Equal(t, thunderdome.DefaultTimeCategories[i].Color, category.Color)
	}
	kept, err := items.ListTimeCategories(ctx, own, false)
	require.NoError(t, err)
	assert.Len(t, kept, 1, "a project with categories of its own is left alone")
}
