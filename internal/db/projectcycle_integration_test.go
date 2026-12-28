package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestProjectCycles(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)

	projectContext := func(projectID string) *thunderdome.ProjectContext {
		result, err := projects.GetProjectContext(ctx, projectID, user)
		require.NoError(t, err)

		return result
	}
	create := func(key string, enabled ...string) *thunderdome.Project {
		p := &thunderdome.Project{ProjectKey: key, Name: key, TeamID: &f.team, EnabledFeatures: enabled}
		require.NoError(t, projects.CreateProject(ctx, p))

		return p
	}

	plain := create("PLN")
	assert.Equal(t, []string{"cooldown", "cycles", "hillCharts", "pitches", "tests"}, projectContext(plain.ID).DisabledFeatures)

	cycling := create("CYC", "cycles")
	assert.Equal(t, []string{"cooldown", "hillCharts", "pitches", "tests"}, projectContext(cycling.ID).DisabledFeatures)
	assert.Equal(t, thunderdome.DefaultCycleWeeks, projectContext(cycling.ID).CycleWeeks)

	require.NoError(t, projects.SetCycleSettings(ctx, cycling.ID, thunderdome.CycleSettings{CycleWeeks: 4}))
	assert.Equal(t, 4, projectContext(cycling.ID).CycleWeeks)
	assert.ErrorIs(t, projects.SetCycleSettings(ctx, cycling.ID, thunderdome.CycleSettings{CycleWeeks: 40}),
		thunderdome.ErrCycleSettingsInvalid)

	assert.Equal(t, thunderdome.DefaultSprintWeeks, projectContext(cycling.ID).SprintWeeks)
	require.NoError(t, projects.SetSprintSettings(ctx, cycling.ID, thunderdome.SprintSettings{SprintWeeks: 3}))
	assert.Equal(t, 3, projectContext(cycling.ID).SprintWeeks)
	assert.Equal(t, 4, projectContext(cycling.ID).CycleWeeks, "saving the sprint length keeps the cycle length")
	assert.ErrorIs(t, projects.SetSprintSettings(ctx, cycling.ID, thunderdome.SprintSettings{SprintWeeks: 40}),
		thunderdome.ErrSprintSettingsInvalid)

	// a template keeps the features and lengths, and starts a project with them
	template, err := items.CreateProjectTemplate(ctx, cycling.ID, user, thunderdome.ProjectTemplateInput{Name: "Shaped"})
	require.NoError(t, err)
	copied := &thunderdome.Project{ProjectKey: "CPY", Name: "copy", TeamID: &f.team}
	require.NoError(t, items.CreateProjectFromTemplate(ctx, copied, template.ID, user, true))
	assert.Equal(t, []string{"cooldown", "hillCharts", "pitches", "tests"}, projectContext(copied.ID).DisabledFeatures)
	assert.Equal(t, 4, projectContext(copied.ID).CycleWeeks)
	assert.Equal(t, 3, projectContext(copied.ID).SprintWeeks)

	// a list of features named when creating wins over the template's, and leaves the opt in ones off
	without := &thunderdome.Project{ProjectKey: "NOC", Name: "without", TeamID: &f.team, DisabledFeatures: []string{}}
	require.NoError(t, items.CreateProjectFromTemplate(ctx, without, template.ID, user, true))
	assert.Equal(t, []string{"cooldown", "cycles", "hillCharts", "pitches", "tests"}, projectContext(without.ID).DisabledFeatures)
}
