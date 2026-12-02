package integration_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestValidateMappingEntriesToMake(t *testing.T) {
	lookups := projectLookups()
	users := []*thunderdome.ItemAssignee{{ID: "user-ada"}}
	create := thunderdome.ImportMappingCreate
	good := func() thunderdome.ImportMapping {
		return integration.SuggestMapping(importedSummary(), lookups, map[string]string{"ada@example.com": "user-ada"})
	}

	tests := []struct {
		name      string
		change    func(*thunderdome.ImportMapping)
		canCreate bool
		want      error
	}{
		{name: "a type, status and priority to make", canCreate: true, change: func(m *thunderdome.ImportMapping) {
			m.Types["Task"], m.Statuses["Backlog"], m.Priorities["Highest"] = create, create, create
		}},
		{name: "by someone who can not make them", want: thunderdome.ErrImportCreateForbidden,
			change: func(m *thunderdome.ImportMapping) { m.Types["Task"] = create }},
		{name: "a sub-task type, which is always the project's own", canCreate: true,
			want:   thunderdome.ErrImportMappingInvalid,
			change: func(m *thunderdome.ImportMapping) { m.Types["Subtask"] = create }},
		{name: "an epic type, which is always the project's own", canCreate: true,
			want:   thunderdome.ErrImportMappingInvalid,
			change: func(m *thunderdome.ImportMapping) { m.Types["Epic"] = create }},
		{name: "a type the project has, whatever the case", canCreate: true,
			want:   thunderdome.ErrImportMappingInvalid,
			change: func(m *thunderdome.ImportMapping) { m.Types["bug"] = create }},
		{name: "a status the project has", canCreate: true, want: thunderdome.ErrImportMappingInvalid,
			change: func(m *thunderdome.ImportMapping) { m.Statuses["Done"] = create }},
		{name: "a priority the project has", canCreate: true, want: thunderdome.ErrImportMappingInvalid,
			change: func(m *thunderdome.ImportMapping) { m.Priorities["High"] = create }},
		{name: "nothing asked for", canCreate: true, change: func(*thunderdome.ImportMapping) {}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mapping := good()
			tt.change(&mapping)

			err := integration.ValidateMapping(importedSummary(), mapping, lookups, users, tt.canCreate)

			if tt.want == nil {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, tt.want)
			}
		})
	}

	t.Run("a name too long to be an entry", func(t *testing.T) {
		summary := importedSummary()
		long := strings.Repeat("x", 51)
		summary.Types = append(summary.Types, thunderdome.ImportCount{Name: long})
		mapping := good()
		mapping.Types[long] = create

		err := integration.ValidateMapping(summary, mapping, lookups, users, true)

		assert.ErrorIs(t, err, thunderdome.ErrImportMappingInvalid)
	})

	t.Run("two names that would make one entry", func(t *testing.T) {
		summary := importedSummary()
		summary.Types = append(summary.Types, thunderdome.ImportCount{Name: "TASK"})
		mapping := good()
		mapping.Types["TASK"], mapping.Types["Task"] = create, create

		err := integration.ValidateMapping(summary, mapping, lookups, users, true)

		assert.ErrorIs(t, err, thunderdome.ErrImportMappingInvalid)
	})
}

func TestPreviewCountsWhatIsMade(t *testing.T) {
	lookups := projectLookups()
	summary := importedSummary()
	mapping := integration.SuggestMapping(summary, lookups, nil)
	mapping.Types["Task"], mapping.Statuses["Backlog"], mapping.Statuses["In Review"] = "create", "create", "create"
	mapping.Priorities["Highest"] = "create"
	items := []thunderdome.ImportItem{
		{Key: "A-1", Type: "Epic"},
		// a type that is made is a standard one, so it fits under an epic
		{Key: "A-2", Type: "Task", ParentKey: "A-1"},
	}

	preview := integration.PreviewMapping(items, summary, mapping, lookups, 10<<20)

	assert.Equal(t, thunderdome.ImportPreview{
		Create: 2, PeopleAsText: 3, NewTypes: 1, NewStatuses: 2, NewPriorities: 1,
	}, preview)
}

func TestMakingTheEntriesAnImportAsksFor(t *testing.T) {
	ctx := context.Background()
	create := thunderdome.ImportMappingCreate
	setup := func(refuse string) (*integration.Service, *importStore, *projectsStub) {
		server, _ := jiraProject(t, 200)
		service, imports := importService(server, true)
		summary := importedSummary()
		mapping := integration.SuggestMapping(summary, projectLookups(), nil)
		mapping.Types["Task"], mapping.Statuses["Backlog"], mapping.Statuses["In Review"] = create, create, create
		mapping.Priorities["Highest"] = create
		imports.imp = thunderdome.ProjectImport{
			ID: "import", State: thunderdome.ImportStateReady, Summary: &summary, Mapping: &mapping,
		}
		projects := &projectsStub{
			lookups: projectLookups(), users: []*thunderdome.ItemAssignee{{ID: "user-ada"}}, refuse: refuse,
		}
		service.ImportProjects = projects

		return service, imports, projects
	}

	t.Run("makes them first, in a fixed order, and keeps their IDs in the mapping", func(t *testing.T) {
		service, imports, projects := setup("")

		require.NoError(t, service.StartImportRun(ctx, "project", "import", true))

		// statuses go after those there are, to do before in progress, each ten further on
		assert.Equal(t, []string{
			"type:Task::0", "status:Backlog:todo:14", "status:In Review:in_progress:24", "priority:Highest::10",
		}, projects.made)
		require.NotNil(t, imports.saved)
		assert.Equal(t, "new-type-task", imports.saved.Types["Task"])
		assert.Equal(t, "new-status-backlog", imports.saved.Statuses["Backlog"])
		assert.Equal(t, "new-status-in-review", imports.saved.Statuses["In Review"])
		assert.Equal(t, "new-priority-highest", imports.saved.Priorities["Highest"])
		assert.Equal(t, thunderdome.ImportStateRunning, imports.imp.State)
	})

	t.Run("makes nothing for someone who can not, and does not start", func(t *testing.T) {
		service, imports, projects := setup("")

		err := service.StartImportRun(ctx, "project", "import", false)

		assert.ErrorIs(t, err, thunderdome.ErrImportCreateForbidden)
		assert.Empty(t, projects.made)
		assert.Equal(t, thunderdome.ImportStateReady, imports.imp.State)
	})

	t.Run("keeps what was made when one can not be, so asking again makes only the rest", func(t *testing.T) {
		service, imports, projects := setup("In Review")

		err := service.StartImportRun(ctx, "project", "import", true)

		assert.ErrorIs(t, err, thunderdome.ErrImportMappingInvalid)
		assert.Equal(t, thunderdome.ImportStateReady, imports.imp.State)
		require.NotNil(t, imports.saved)
		assert.Equal(t, "new-type-task", imports.saved.Types["Task"])
		assert.Equal(t, "new-status-backlog", imports.saved.Statuses["Backlog"])
		assert.Equal(t, "create", imports.saved.Statuses["In Review"])
		assert.Len(t, projects.made, 2)
	})

	t.Run("makes nothing when the mapping asks for nothing", func(t *testing.T) {
		service, imports, projects := setup("")
		mapping := integration.SuggestMapping(importedSummary(), projectLookups(), nil)
		imports.imp.Mapping = &mapping

		require.NoError(t, service.StartImportRun(ctx, "project", "import", false))

		assert.Empty(t, projects.made)
		assert.Equal(t, thunderdome.ImportStateRunning, imports.imp.State)
	})

	t.Run("is offered only to those who can make them", func(t *testing.T) {
		service, _, _ := setup("")

		allowed, err := service.ImportMappingOptions(ctx, "project", "import", true)
		require.NoError(t, err)
		refused, err := service.ImportMappingOptions(ctx, "project", "import", false)
		require.NoError(t, err)

		assert.True(t, allowed.CanCreate)
		assert.Equal(t, "create", allowed.Saved.Types["Task"])
		assert.False(t, refused.CanCreate)
		// what was asked for before isn't shown to someone who can't ask, who has to choose again
		assert.NotContains(t, refused.Saved.Types, "Task")
		assert.NotContains(t, refused.Saved.Statuses, "Backlog")
	})
}

func TestPrioritiesKeepTheOrderOfTheOtherTool(t *testing.T) {
	ctx := context.Background()
	create := thunderdome.ImportMappingCreate

	t.Run("the summary lists them highest first, with those not placed last", func(t *testing.T) {
		summary := integration.Summarize([]thunderdome.ImportItem{
			{Key: "A-1", Priority: "Low", PriorityRank: 4},
			{Key: "A-2", Priority: "Low", PriorityRank: 4},
			{Key: "A-3", Priority: "Highest", PriorityRank: 1},
			{Key: "A-4", Priority: "Custom"},
			{Key: "A-5", Priority: "Medium", PriorityRank: 3},
		}, false)

		names := make([]string, len(summary.Priorities))
		for i, p := range summary.Priorities {
			names[i] = p.Name
		}
		assert.Equal(t, []string{"Highest", "Medium", "Low", "Custom"}, names)
		assert.Equal(t, 4, summary.Priorities[2].Rank)
	})

	t.Run("those that are made rank as they did there, after the project's own", func(t *testing.T) {
		server, _ := jiraProject(t, 200)
		service, imports := importService(server, true)
		summary := importedSummary()
		// named so that the alphabet would give the opposite order
		summary.Priorities = []thunderdome.ImportCount{
			{Name: "Zeta", Count: 1, Rank: 1}, {Name: "Alpha", Count: 1, Rank: 2}, {Name: "Mid", Count: 1, Rank: 3},
			{Name: "Beta", Count: 1},
		}
		mapping := integration.SuggestMapping(summary, projectLookups(), nil)
		for _, p := range summary.Priorities {
			mapping.Priorities[p.Name] = create
		}
		imports.imp = thunderdome.ProjectImport{
			ID: "import", State: thunderdome.ImportStateReady, Summary: &summary, Mapping: &mapping,
		}
		projects := &projectsStub{lookups: projectLookups(), users: []*thunderdome.ItemAssignee{{ID: "user-ada"}}}
		service.ImportProjects = projects

		require.NoError(t, service.StartImportRun(ctx, "project", "import", true))

		var made []string
		for _, m := range projects.made {
			if strings.HasPrefix(m, "priority:") {
				made = append(made, m)
			}
		}
		// each ten further on than the one before, the project's own having none here
		assert.Equal(t, []string{"priority:Zeta::10", "priority:Alpha::20", "priority:Mid::30", "priority:Beta::40"}, made)
	})
}
