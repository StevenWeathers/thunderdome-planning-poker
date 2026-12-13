package integration_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func projectLookups() *thunderdome.ItemLookups {
	lookups := projectLookupEntries()
	// every entry has the key its name gives it, as those of a project do
	for _, entries := range [][]*thunderdome.ItemLookup{lookups.Types, lookups.Statuses, lookups.Priorities} {
		for _, entry := range entries {
			keyed := &thunderdome.ItemLookup{Name: entry.Name}
			_ = thunderdome.NormalizeItemLookup(keyed)
			entry.Key = keyed.Key
		}
	}

	return lookups
}

func projectLookupEntries() *thunderdome.ItemLookups {
	return &thunderdome.ItemLookups{
		Types: []*thunderdome.ItemLookup{
			{ID: "t-epic", Name: "Epic", HierarchyLevel: 0},
			{ID: "t-story", Name: "Story", HierarchyLevel: 1},
			{ID: "t-bug", Name: "Bug", HierarchyLevel: 1},
			{ID: "t-sub", Name: "Sub-task", HierarchyLevel: 2},
			{ID: "t-old", Name: "Old", HierarchyLevel: 1, Hidden: true},
		},
		Statuses: []*thunderdome.ItemLookup{
			{ID: "s-done", Name: "Done", Category: "done", SortOrder: 4},
			{ID: "s-todo", Name: "To do", Category: "todo", SortOrder: 1},
			{ID: "s-doing", Name: "Doing", Category: "in_progress", SortOrder: 2},
			{ID: "s-hidden", Name: "Parked", Category: "todo", SortOrder: 0, Hidden: true},
		},
		Priorities: []*thunderdome.ItemLookup{{ID: "p-high", Name: "High"}, {ID: "p-low", Name: "Low"}},
	}
}

func importedSummary() thunderdome.ImportSummary {
	return thunderdome.ImportSummary{
		Types: []thunderdome.ImportCount{
			{Name: "Task", Count: 5}, {Name: "bug", Count: 2}, {Name: "Epic", Count: 1},
			{Name: "Subtask", Count: 3, IsSubTask: true}, {Name: "Spike", Count: 1},
		},
		Statuses: []thunderdome.ImportCount{
			{Name: "Backlog", Category: "todo"}, {Name: "In Review", Category: "in_progress"}, {Name: "Done", Category: "done"},
		},
		Priorities: []thunderdome.ImportCount{{Name: "High", Count: 1}, {Name: "Highest", Count: 1}},
		People: []thunderdome.ImportPersonCount{
			{ImportPerson: thunderdome.ImportPerson{ID: "a", Name: "Ada", Email: "Ada@Example.com"}},
			{ImportPerson: thunderdome.ImportPerson{ID: "b", Name: "Bob", Email: "bob@example.com"}},
			{ImportPerson: thunderdome.ImportPerson{Name: "No Id"}},
		},
	}
}

func TestSuggestMapping(t *testing.T) {
	mapping := integration.SuggestMapping(importedSummary(), projectLookups(), map[string]string{"ada@example.com": "user-ada"})

	assert.Equal(t, map[string]string{
		"Task":    "t-story", // nothing by that name, so the standard level
		"bug":     "t-bug",   // a name matches whatever its case
		"Epic":    "t-epic",
		"Subtask": "t-sub",
		"Spike":   "t-story",
	}, mapping.Types)
	assert.Equal(t, map[string]string{
		"Backlog":   "s-todo", // the first of its category, a hidden one is never offered
		"In Review": "s-doing",
		"Done":      "s-done",
	}, mapping.Statuses)
	assert.Equal(t, map[string]string{"High": "p-high", "Highest": ""}, mapping.Priorities)
	assert.Equal(t, map[string]string{"a": "user-ada"}, mapping.People, "only people whose email matched")
}

func TestSuggestMappingWithNothingToMatch(t *testing.T) {
	mapping := integration.SuggestMapping(importedSummary(), &thunderdome.ItemLookups{}, nil)

	assert.Empty(t, mapping.Types)
	assert.Empty(t, mapping.Statuses)
	assert.Equal(t, map[string]string{"High": "", "Highest": ""}, mapping.Priorities)
}

func TestValidateMapping(t *testing.T) {
	summary, lookups := importedSummary(), projectLookups()
	users := []*thunderdome.ItemAssignee{{ID: "user-ada"}}
	good := func() thunderdome.ImportMapping {
		return integration.SuggestMapping(summary, lookups, map[string]string{"ada@example.com": "user-ada"})
	}

	tests := []struct {
		name   string
		change func(*thunderdome.ImportMapping)
		valid  bool
	}{
		{name: "what is suggested", change: func(*thunderdome.ImportMapping) {}, valid: true},
		{name: "a type left out", change: func(m *thunderdome.ImportMapping) { delete(m.Types, "Task") }},
		{name: "a type with nothing chosen", change: func(m *thunderdome.ImportMapping) { m.Types["Task"] = "" }},
		{name: "a hidden type", change: func(m *thunderdome.ImportMapping) { m.Types["Task"] = "t-old" }},
		{name: "a type of another project", change: func(m *thunderdome.ImportMapping) { m.Types["Task"] = "elsewhere" }},
		{name: "a type the issues do not use", change: func(m *thunderdome.ImportMapping) { m.Types["Story"] = "t-story" }},
		{name: "a status left out", change: func(m *thunderdome.ImportMapping) { delete(m.Statuses, "Done") }},
		{name: "a hidden status", change: func(m *thunderdome.ImportMapping) { m.Statuses["Backlog"] = "s-hidden" }},
		{name: "a priority left out is none", change: func(m *thunderdome.ImportMapping) { delete(m.Priorities, "High") }, valid: true},
		{name: "a priority that is not one", change: func(m *thunderdome.ImportMapping) { m.Priorities["High"] = "nope" }},
		{name: "a priority the issues do not use", change: func(m *thunderdome.ImportMapping) { m.Priorities["Low"] = "p-low" }},
		{name: "someone with no access", change: func(m *thunderdome.ImportMapping) { m.People["b"] = "stranger" }},
		{name: "someone kept as text", change: func(m *thunderdome.ImportMapping) { m.People["b"] = "" }, valid: true},
		{name: "a person who is not named", change: func(m *thunderdome.ImportMapping) { m.People["nobody"] = "user-ada" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mapping := good()
			tt.change(&mapping)

			err := integration.ValidateMapping(summary, mapping, lookups, users, false)

			if tt.valid {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, thunderdome.ErrImportMappingInvalid)
			}
		})
	}
}

func TestPreviewMapping(t *testing.T) {
	lookups := projectLookups()
	items := []thunderdome.ImportItem{
		{Key: "A-1", Type: "Epic"},
		{Key: "A-2", Type: "Task", ParentKey: "A-1"},
		{Key: "A-3", Type: "Subtask", ParentKey: "A-2"},
		// a sub-task straight under an epic skips a level
		{Key: "A-4", Type: "Subtask", ParentKey: "A-1"},
		// a parent outside the import is not this preview's to count
		{Key: "A-5", Type: "Task", ParentKey: "OTHER-1"},
	}
	summary := importedSummary()
	mapping := integration.SuggestMapping(summary, lookups, map[string]string{"ada@example.com": "user-ada"})

	preview := integration.PreviewMapping(items, summary, mapping, lookups, 10<<20)

	assert.Equal(t, thunderdome.ImportPreview{Create: 5, ParentDropped: 1, PeopleMatched: 1, PeopleAsText: 2}, preview)

	// with epics made stories, A-2 is a story under a story, but A-4 now fits under one
	mapping.Types["Epic"] = "t-story"
	assert.Equal(t, 1, integration.PreviewMapping(items, summary, mapping, lookups, 10<<20).ParentDropped)
}

type projectsStub struct {
	lookups *thunderdome.ItemLookups
	users   []*thunderdome.ItemAssignee
	emails  map[string]string
	asked   []string
	// what the project has of sprints and releases
	sprints  []*thunderdome.Sprint
	releases []*thunderdome.Release
	// made are the entries the import had made, and refuse names that fail
	made   []string
	refuse string
	// fields are the custom fields the project has, and madeFields the names of those the import had made
	fields     []*thunderdome.CustomField
	madeFields []string
}

func (p *projectsStub) GetProjectCustomFields(context.Context, string) ([]*thunderdome.CustomField, error) {
	return p.fields, nil
}

func (p *projectsStub) CreateProjectCustomField(_ context.Context, _ string, input thunderdome.CustomFieldInput,
) (*thunderdome.CustomField, error) {
	p.madeFields = append(p.madeFields, input.Name)
	field := &thunderdome.CustomField{ID: "field-" + input.Name, Name: input.Name, Type: input.Type}
	p.fields = append(p.fields, field)

	return field, nil
}

func (p *projectsStub) GetProjectItemLookups(context.Context, string) (*thunderdome.ItemLookups, error) {
	return p.lookups, nil
}

func (p *projectsStub) GetItemAssignableUsers(context.Context, string) ([]*thunderdome.ItemAssignee, error) {
	return p.users, nil
}

func (p *projectsStub) AssignableUsersByEmail(_ context.Context, _ string, emails []string) (map[string]string, error) {
	p.asked = emails
	return p.emails, nil
}

func TestImportMapping(t *testing.T) {
	ctx := context.Background()
	readyImport := func() (*integration.Service, *importStore, *projectsStub) {
		server, _ := jiraProject(t, 200)
		service, imports := importService(server, true)
		summary := importedSummary()
		imports.imp = thunderdome.ProjectImport{ID: "import", State: thunderdome.ImportStateReady, Summary: &summary}
		imports.items = []thunderdome.ImportItem{{Key: "A-1", Type: "Epic"}, {Key: "A-2", Type: "Task", ParentKey: "A-1"}}
		projects := &projectsStub{
			lookups: projectLookups(), users: []*thunderdome.ItemAssignee{{ID: "user-ada", Name: "Ada"}},
			emails: map[string]string{"ada@example.com": "user-ada"},
		}
		service.ImportProjects = projects

		return service, imports, projects
	}

	t.Run("offers what to choose from, and a suggestion", func(t *testing.T) {
		service, _, projects := readyImport()

		options, err := service.ImportMappingOptions(ctx, "project", "import", false)

		require.NoError(t, err)
		assert.ElementsMatch(t, []string{"Ada@Example.com", "bob@example.com"}, projects.asked)
		assert.Equal(t, "user-ada", options.Suggested.People["a"])
		assert.Nil(t, options.Saved)
		assert.Len(t, options.Types, 4, "hidden ones are not offered")
		assert.Len(t, options.Statuses, 3)
		assert.Len(t, options.Users, 1)
	})

	t.Run("keeps a valid mapping and previews it", func(t *testing.T) {
		service, imports, _ := readyImport()
		options, err := service.ImportMappingOptions(ctx, "project", "import", false)
		require.NoError(t, err)

		preview, err := service.SaveImportMapping(ctx, "project", "import", false, options.Suggested)

		require.NoError(t, err)
		assert.Equal(t, 2, preview.Create)
		require.NotNil(t, imports.saved)
		assert.Equal(t, options.Suggested.Types, imports.saved.Types)
	})

	t.Run("refuses an incomplete one and keeps nothing", func(t *testing.T) {
		service, imports, _ := readyImport()

		_, err := service.SaveImportMapping(ctx, "project", "import", false, thunderdome.ImportMapping{})

		assert.ErrorIs(t, err, thunderdome.ErrImportMappingInvalid)
		assert.Nil(t, imports.saved)
	})

	t.Run("only once the issues are read", func(t *testing.T) {
		service, imports, _ := readyImport()
		imports.imp.State = thunderdome.ImportStateScanning

		_, err := service.ImportMappingOptions(ctx, "project", "import", false)
		assert.ErrorIs(t, err, thunderdome.ErrImportState)
		_, err = service.SaveImportMapping(ctx, "project", "import", false, thunderdome.ImportMapping{})
		assert.ErrorIs(t, err, thunderdome.ErrImportState)
	})
}

func (p *projectsStub) CreateImportLookup(_ context.Context, _ string, kind thunderdome.ItemLookupKind,
	entry *thunderdome.ItemLookup,
) error {
	if entry.Name == p.refuse {
		return thunderdome.ErrItemLookupExists
	}
	entry.ID = "new-" + string(kind) + "-" + entry.Key
	p.made = append(p.made, fmt.Sprintf("%s:%s:%s:%d", kind, entry.Name, entry.Category, entry.SortOrder))

	return nil
}
