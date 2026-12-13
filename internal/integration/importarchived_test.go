package integration

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestImportingArchivedIssues(t *testing.T) {
	ada, grace := thunderdome.ImportPerson{ID: "ada", Name: "Ada"}, thunderdome.ImportPerson{ID: "grace", Name: "Grace"}
	items := []thunderdome.ImportItem{
		{Key: "#1", Type: "Card", Status: "Doing", Assignee: &ada, CoAssignees: []thunderdome.ImportPerson{grace}},
		{Key: "#2", Type: "Card", Status: "Doing", Archived: true, CommentCount: 2, FilesLinked: 1},
		{Key: "#3", Type: "Card", Status: "Old", Archived: true},
	}
	summary := Summarize(items, false)

	assert.Equal(t, 2, summary.Archived)
	assert.Equal(t, []thunderdome.ImportCount{
		{Name: "Doing", Count: 2}, {Name: "Old", Count: 1, ArchivedOnly: true},
	}, summary.Statuses)
	assert.Len(t, summary.People, 2)
	assert.Equal(t, []thunderdome.ImportFinding{{Code: thunderdome.ImportFindingFilesLinked, Count: 1}}, summary.Findings)

	lookups := &thunderdome.ItemLookups{
		Types:    []*thunderdome.ItemLookup{{ID: "story", HierarchyLevel: thunderdome.ItemLevelStandard}},
		Statuses: []*thunderdome.ItemLookup{{ID: "doing"}},
	}
	mapping := thunderdome.ImportMapping{
		Types: map[string]string{"Card": "story"}, Statuses: map[string]string{"Doing": "doing"},
	}

	// a status only archived issues have needs a match only when they are imported
	assert.NoError(t, ValidateMapping(summary, mapping, lookups, nil, false))
	left := PreviewMapping(items, summary, mapping, lookups, 0)
	assert.Equal(t, 1, left.Create)
	assert.Equal(t, 0, left.Comments)

	mapping.IncludeArchived = true
	assert.ErrorIs(t, ValidateMapping(summary, mapping, lookups, nil, false), thunderdome.ErrImportMappingInvalid)
	all := PreviewMapping(items, summary, mapping, lookups, 0)
	assert.Equal(t, 3, all.Create)
	assert.Equal(t, 2, all.Comments)

	// a status asked to be made for issues left out isn't made
	mapping.IncludeArchived = false
	mapping.Statuses["Old"] = thunderdome.ImportMappingCreate
	assert.Equal(t, 0, PreviewMapping(items, summary, mapping, lookups, 0).NewStatuses)
}
