package integration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSummarizeCountsCommentsAndTheirAuthors(t *testing.T) {
	ada := thunderdome.ImportPerson{ID: "a", Name: "Ada", Email: "ada@example.com"}
	bob := thunderdome.ImportPerson{ID: "b", Name: "Bob"}
	items := []thunderdome.ImportItem{
		// Ada is the assignee and wrote comments, which is one issue she is named on
		{Key: "A-1", Type: "Task", Assignee: &ada, CommentCount: 3, CommentAuthors: []thunderdome.ImportPerson{ada, bob}},
		{Key: "A-2", Type: "Task", CommentCount: 1, CommentAuthors: []thunderdome.ImportPerson{bob},
			CommentsRestricted: 2, CommentsOver: 1},
		{Key: "A-3", Type: "Task", CommentsRestricted: 1},
	}

	summary := integration.Summarize(items, false)

	assert.Equal(t, 4, summary.Comments)
	assert.Equal(t, []thunderdome.ImportPersonCount{{ImportPerson: bob, Count: 2}, {ImportPerson: ada, Count: 1}}, summary.People)
	assert.Equal(t, 3, found(summary, thunderdome.ImportFindingCommentsRestricted), "comments, not issues")
	assert.Equal(t, 1, found(summary, thunderdome.ImportFindingCommentsOver))
}

func TestSummarizeHasNoCommentFindingsWhenNothingIsLeftOut(t *testing.T) {
	summary := integration.Summarize([]thunderdome.ImportItem{{Key: "A-1", Type: "Task", CommentCount: 2}}, false)

	assert.Equal(t, 2, summary.Comments)
	assert.Zero(t, found(summary, thunderdome.ImportFindingCommentsRestricted))
	assert.Zero(t, found(summary, thunderdome.ImportFindingCommentsOver))
}

func TestPreviewCountsTheComments(t *testing.T) {
	lookups := projectLookups()
	summary := importedSummary()
	mapping := integration.SuggestMapping(summary, lookups, nil)
	items := []thunderdome.ImportItem{
		{Key: "A-1", Type: "Epic", CommentCount: 2},
		{Key: "A-2", Type: "Task", CommentCount: 5},
	}

	preview := integration.PreviewMapping(items, summary, mapping, lookups, 10<<20)

	assert.Equal(t, 7, preview.Comments)
}
