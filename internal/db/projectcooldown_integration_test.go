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

func TestProjectCooldown(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)

	weeks := func(projectID string) int {
		result, err := projects.GetProjectContext(ctx, projectID, user)
		require.NoError(t, err)

		return result.CooldownWeeks
	}

	cooling := &thunderdome.Project{ProjectKey: "COO", Name: "cooling", TeamID: &f.team,
		EnabledFeatures: []string{thunderdome.ProjectFeatureCooldown}}
	require.NoError(t, projects.CreateProject(ctx, cooling))
	assert.Equal(t, thunderdome.DefaultCooldownWeeks, weeks(cooling.ID))

	require.NoError(t, projects.SetCooldownSettings(ctx, cooling.ID, thunderdome.CooldownSettings{CooldownWeeks: 3}))
	require.NoError(t, projects.SetCycleSettings(ctx, cooling.ID, thunderdome.CycleSettings{CycleWeeks: 4}))
	assert.Equal(t, 3, weeks(cooling.ID), "saving the cycle length keeps the cooldown length")
	assert.ErrorIs(t, projects.SetCooldownSettings(ctx, cooling.ID, thunderdome.CooldownSettings{}),
		thunderdome.ErrCooldownSettingsInvalid)

	template, err := items.CreateProjectTemplate(ctx, cooling.ID, user, thunderdome.ProjectTemplateInput{Name: "Cool"})
	require.NoError(t, err)
	copied := &thunderdome.Project{ProjectKey: "CPY", Name: "copy", TeamID: &f.team}
	require.NoError(t, items.CreateProjectFromTemplate(ctx, copied, template.ID, user, true))
	context, err := projects.GetProjectContext(ctx, copied.ID, user)
	require.NoError(t, err)
	assert.NotContains(t, context.DisabledFeatures, thunderdome.ProjectFeatureCooldown)
	assert.Equal(t, 3, context.CooldownWeeks)
}
