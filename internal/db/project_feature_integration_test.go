package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// A project has everything on until its admins turn something off
func TestProjectFeatures(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)

	disabled := func(projectID string) []string {
		details, err := projects.GetProjectContext(ctx, projectID, user)
		require.NoError(t, err)

		return details.DisabledFeatures
	}

	assert.Equal(t, []string{}, disabled(f.teamProject))

	require.NoError(t, projects.SetProjectFeatures(ctx, f.teamProject, []string{"timeline", "releases"}))
	assert.Equal(t, []string{"releases", "timeline"}, disabled(f.teamProject))

	require.NoError(t, projects.SetProjectFeatures(ctx, f.teamProject, []string{"board"}))
	assert.Equal(t, []string{"board"}, disabled(f.teamProject))

	require.NoError(t, projects.SetProjectFeatures(ctx, f.teamProject, []string{}))
	assert.Equal(t, []string{}, disabled(f.teamProject))
}

// A project can start with features off, and then has nothing else changed
func TestCreateProjectWithFeaturesOff(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)

	created := &thunderdome.Project{
		ProjectKey: "KBNFT", Name: "Kanban", TeamID: &f.team,
		DisabledFeatures: []string{"sprints", "releases"},
	}
	require.NoError(t, projects.CreateProject(ctx, created))

	details, err := projects.GetProjectContext(ctx, created.ID, user)
	require.NoError(t, err)
	assert.Equal(t, []string{"cooldown", "cycles", "hillCharts", "pitches", "releases", "sprints", "tests"}, details.DisabledFeatures)

	plain := &thunderdome.Project{ProjectKey: "PLNFT", Name: "Plain", TeamID: &f.team}
	require.NoError(t, projects.CreateProject(ctx, plain))
	details, err = projects.GetProjectContext(ctx, plain.ID, user)
	require.NoError(t, err)
	assert.Equal(t, []string{"cooldown", "cycles", "hillCharts", "pitches", "tests"}, details.DisabledFeatures)
}
