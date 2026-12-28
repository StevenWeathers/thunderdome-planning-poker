package db_test

import (
	"context"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the version before the projects that predate tests had them turned on
const beforeTestsEnabled = 20270406125000

func TestExistingProjectsHaveTestsTurnedOn(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	// a new project starts with tests off, as the earlier migration left existing ones
	p := &thunderdome.Project{ProjectKey: "OLD", Name: "Old", TeamID: &f.team}
	require.NoError(t, projects.CreateProject(ctx, p))
	disabled := func() []string {
		rows, err := d.DB.QueryContext(ctx,
			`SELECT feature FROM thunderdome.project_disabled_feature WHERE project_id = $1`, p.ID)
		require.NoError(t, err)
		defer rows.Close()
		features := make([]string, 0)
		for rows.Next() {
			var feature string
			require.NoError(t, rows.Scan(&feature))
			features = append(features, feature)
		}
		require.NoError(t, rows.Err())
		return features
	}
	before := disabled()
	require.Contains(t, before, thunderdome.ProjectFeatureTests)

	require.NoError(t, goose.DownTo(d.DB, "migrations", beforeTestsEnabled))
	require.NoError(t, goose.Up(d.DB, "migrations", goose.WithAllowMissing()))

	after := disabled()
	assert.NotContains(t, after, thunderdome.ProjectFeatureTests)
	assert.Len(t, after, len(before)-1, "the other features are left alone")
}
