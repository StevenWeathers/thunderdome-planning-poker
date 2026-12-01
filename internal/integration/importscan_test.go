package integration_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func found(summary thunderdome.ImportSummary, code string) int {
	for _, f := range summary.Findings {
		if f.Code == code {
			return f.Count
		}
	}
	return 0
}

func TestSummarize(t *testing.T) {
	ada := &thunderdome.ImportPerson{ID: "a", Name: "Ada", Email: "ada@example.com"}
	bob := &thunderdome.ImportPerson{ID: "b", Name: "Bob"}
	items := []thunderdome.ImportItem{
		{Key: "A-1", Type: "Epic", Status: "Open", StatusCategory: "todo", Priority: "High", Assignee: ada, Reporter: ada},
		{Key: "A-2", Type: "Story", Status: "Done", StatusCategory: "done", ParentKey: "A-1", Assignee: bob, Reporter: ada,
			Links: []thunderdome.ImportLink{{Kind: "Blocks", Key: "A-3"}, {Kind: "Cloners", Key: "A-9"}}},
		{Key: "A-3", Type: "Sub-task", IsSubTask: true, Status: "Open", StatusCategory: "todo", ParentKey: "A-2",
			Title: strings.Repeat("é", 256), StoryPoints: "123456789", Labels: []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}},
		// four levels under an epic is one more than work items have
		{Key: "A-4", Type: "Sub-task", IsSubTask: true, Status: "Open", ParentKey: "A-3", Labels: []string{strings.Repeat("x", 51)}},
		{Key: "A-5", Type: "Story", Status: "Open", ParentKey: "OTHER-1"},
	}

	summary := integration.Summarize(items, true)

	assert.Equal(t, 5, summary.Total)
	assert.True(t, summary.Truncated)
	assert.Equal(t, []thunderdome.ImportCount{
		{Name: "Story", Count: 2},
		{Name: "Sub-task", Count: 2, IsSubTask: true},
		{Name: "Epic", Count: 1},
	}, summary.Types)
	assert.Equal(t, []thunderdome.ImportCount{{Name: "High", Count: 1}}, summary.Priorities)
	assert.Equal(t, thunderdome.ImportCount{Name: "Open", Count: 4, Category: "todo"}, summary.Statuses[0])
	// a person who is both assignee and reporter of an issue is counted once for it
	assert.Equal(t, []thunderdome.ImportPersonCount{{ImportPerson: *ada, Count: 2}, {ImportPerson: *bob, Count: 1}}, summary.People)

	assert.Equal(t, 1, found(summary, thunderdome.ImportFindingTitleCut))
	assert.Equal(t, 1, found(summary, thunderdome.ImportFindingPointsDropped))
	assert.Equal(t, 1, found(summary, thunderdome.ImportFindingLabelsDropped))
	assert.Equal(t, 1, found(summary, thunderdome.ImportFindingLabelCut))
	assert.Equal(t, 1, found(summary, thunderdome.ImportFindingParentMissing))
	assert.Equal(t, 1, found(summary, thunderdome.ImportFindingTooDeep))
	assert.Equal(t, 1, found(summary, thunderdome.ImportFindingLinkConverted))
	assert.Equal(t, 1, found(summary, thunderdome.ImportFindingLinkMissing))
}

func TestSummarizeNothing(t *testing.T) {
	summary := integration.Summarize(nil, false)

	assert.Equal(t, 0, summary.Total)
	assert.NotNil(t, summary.Types)
	assert.NotNil(t, summary.People)
	assert.NotNil(t, summary.Findings)
}

func TestSummarizeStopsAtAParentLoop(t *testing.T) {
	summary := integration.Summarize([]thunderdome.ImportItem{
		{Key: "A-1", ParentKey: "A-2"}, {Key: "A-2", ParentKey: "A-1"},
	}, false)

	assert.Equal(t, 2, summary.Total)
}
