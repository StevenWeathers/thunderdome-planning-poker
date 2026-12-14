package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (p *projectsStub) ListSprints(context.Context, string, string) ([]*thunderdome.Sprint, error) {
	return p.sprints, nil
}

func (p *projectsStub) ListReleases(context.Context, string) ([]*thunderdome.Release, error) {
	return p.releases, nil
}

func sprint(id string, name string, state string) thunderdome.ImportSprint {
	return thunderdome.ImportSprint{ID: id, Name: name, State: state}
}

func release(id string, name string, released bool) thunderdome.ImportRelease {
	return thunderdome.ImportRelease{ID: id, Name: name, Released: released}
}

func TestSummarizeCountsSprintsAndReleases(t *testing.T) {
	items := []thunderdome.ImportItem{
		{Key: "A-1", Type: "Task", Sprints: []thunderdome.ImportSprint{sprint("1", "Sprint 1", "closed"), sprint("2", "Sprint 2", "active")},
			Releases: []thunderdome.ImportRelease{release("10", "1.0", true)}},
		{Key: "A-2", Type: "Task", Sprints: []thunderdome.ImportSprint{sprint("2", "Sprint 2", "active")},
			// two versions can't both be kept, as a work item is in one release
			Releases: []thunderdome.ImportRelease{release("10", "1.0", true), release("11", "2.0", false)}},
		{Key: "A-3", Type: "Task"},
	}

	summary := integration.Summarize(items, false)

	assert.Equal(t, []thunderdome.ImportGroupCount{
		{Name: "Sprint 1", State: "closed", Count: 1}, {Name: "Sprint 2", State: "active", Count: 2},
	}, summary.Sprints)
	assert.Equal(t, []thunderdome.ImportGroupCount{
		{Name: "1.0", State: "released", Count: 2}, {Name: "2.0", State: "upcoming", Count: 1},
	}, summary.Releases)
	assert.Equal(t, 1, found(summary, thunderdome.ImportFindingReleasesDropped))
	assert.Zero(t, found(summary, thunderdome.ImportFindingSprintsNotStarted))
}

func TestSummarizeSaysWhenMoreThanOneSprintIsRunning(t *testing.T) {
	items := []thunderdome.ImportItem{
		{Key: "A-1", Type: "Task", Sprints: []thunderdome.ImportSprint{sprint("1", "Board A sprint", "active")}},
		{Key: "A-2", Type: "Task", Sprints: []thunderdome.ImportSprint{sprint("2", "Board B sprint", "active")}},
		{Key: "A-3", Type: "Task", Sprints: []thunderdome.ImportSprint{sprint("3", "Board C sprint", "active")}},
	}

	summary := integration.Summarize(items, false)

	// a project runs one, so the others are made planned
	assert.Equal(t, 2, found(summary, thunderdome.ImportFindingSprintsNotStarted))
}

func TestSummarizeWithNeitherHasNoLists(t *testing.T) {
	summary := integration.Summarize([]thunderdome.ImportItem{{Key: "A-1", Type: "Task"}}, false)

	assert.NotNil(t, summary.Sprints)
	assert.Empty(t, summary.Sprints)
	assert.NotNil(t, summary.Releases)
	assert.Empty(t, summary.Releases)
}

func TestPreviewSaysHowManySprintsAndReleasesAreMade(t *testing.T) {
	ctx := context.Background()
	server, _ := jiraProject(t, 200)
	service, imports := importService(server, true)
	summary := importedSummary()
	summary.Sprints = []thunderdome.ImportGroupCount{{Name: "Sprint 1", State: "closed", Count: 3}, {Name: "Sprint 2", State: "active", Count: 2}}
	summary.Releases = []thunderdome.ImportGroupCount{{Name: "1.0", State: "released", Count: 3}, {Name: "2.0", State: "upcoming", Count: 1}}
	mapping := integration.SuggestMapping(summary, projectLookups(), nil)
	imports.imp = thunderdome.ProjectImport{ID: "import", State: thunderdome.ImportStateReady, Summary: &summary}
	imports.items = []thunderdome.ImportItem{{Key: "A-1", Type: "Epic"}}
	// the project has a sprint and a release of those names already, whatever the case
	service.ImportProjects = &projectsStub{
		lookups: projectLookups(), users: []*thunderdome.ItemAssignee{},
		sprints:  []*thunderdome.Sprint{{Name: "SPRINT 1", CompletedAt: &time.Time{}}},
		releases: []*thunderdome.Release{{Name: "2.0"}},
	}

	preview, err := service.SaveImportMapping(ctx, "project", "import", false, mapping)

	require.NoError(t, err)
	assert.Equal(t, 1, preview.NewSprints)
	assert.Equal(t, 1, preview.NewReleases)
}
