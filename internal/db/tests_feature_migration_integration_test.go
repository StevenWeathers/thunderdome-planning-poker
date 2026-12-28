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

// the version before tests were turned on by default
const beforeTestsEnabled = 20270406125000

func TestTestsAreTurnedOnByTheMigration(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	// as the earlier migration left the projects that existed before tests
	p := &thunderdome.Project{ProjectKey: "OLD", Name: "Old", TeamID: &f.team,
		DisabledFeatures: []string{thunderdome.ProjectFeatureTests}}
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
	template := insertID(t, d, `INSERT INTO thunderdome.project_template (team_id, name, content)
		VALUES ($1, 'Old', '{"disabledFeatures": ["wiki", "tests"]}') RETURNING id`, f.team)

	require.NoError(t, goose.DownTo(d.DB, "migrations", beforeTestsEnabled))
	require.NoError(t, goose.Up(d.DB, "migrations", goose.WithAllowMissing()))

	after := disabled()
	assert.NotContains(t, after, thunderdome.ProjectFeatureTests)
	assert.Len(t, after, len(before)-1, "the other features are left alone")
	var content string
	require.NoError(t, d.DB.QueryRowContext(ctx,
		`SELECT content->>'disabledFeatures' FROM thunderdome.project_template WHERE id = $1`, template).Scan(&content))
	assert.JSONEq(t, `["wiki"]`, content)
}
