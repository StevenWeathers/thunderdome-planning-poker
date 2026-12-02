package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestItemWorkflowCanMove(t *testing.T) {
	workflow := &ItemWorkflow{Transitions: []*ItemWorkflowTransition{
		{FromStatusID: "todo", ToStatusID: "doing"},
		{FromStatusID: "doing", ToStatusID: "done"},
		{FromStatusID: "doing", ToStatusID: "todo"},
	}}

	tests := []struct {
		name     string
		workflow *ItemWorkflow
		from, to string
		want     bool
	}{
		{"no workflow", nil, "todo", "done", true},
		{"listed", workflow, "todo", "doing", true},
		{"not listed", workflow, "todo", "done", false},
		{"one of several", workflow, "doing", "todo", true},
		{"staying is always allowed", workflow, "todo", "todo", true},
		{"a status with no transitions moves anywhere", workflow, "done", "todo", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.workflow.CanMove(tt.from, tt.to))
		})
	}
}

func TestItemWorkflowMissing(t *testing.T) {
	workflow := &ItemWorkflow{Requirements: []*ItemWorkflowRequirement{
		{StatusID: "done", Fields: []string{ItemFieldStoryPoints, ItemFieldAssignee, ItemFieldDescription}},
	}}

	tests := []struct {
		name   string
		status string
		input  ItemInput
		want   []string
	}{
		{"nothing required for the status", "doing", ItemInput{}, nil},
		{"all missing, in a fixed order", "done", ItemInput{}, []string{"assignee", "storyPoints", "description"}},
		{"some filled in", "done", ItemInput{StoryPoints: "3"}, []string{"assignee", "description"}},
		{"blank values are missing", "done", ItemInput{StoryPoints: " ", Description: "  ", AssigneeIDs: []string{"u"}},
			[]string{"storyPoints", "description"}},
		{"all filled in", "done", ItemInput{StoryPoints: "3", Description: "<p>x</p>", AssigneeIDs: []string{"u"}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, workflow.Missing(tt.status, tt.input))
		})
	}

	var none *ItemWorkflow
	assert.Nil(t, none.Missing("done", ItemInput{}))
}

func TestItemWorkflowNormalize(t *testing.T) {
	t.Run("drops repeats and merges and sorts fields", func(t *testing.T) {
		workflow := &ItemWorkflow{
			Transitions: []*ItemWorkflowTransition{{"a", "b"}, {"a", "b"}, {"b", "a"}},
			Requirements: []*ItemWorkflowRequirement{
				{StatusID: "b", Fields: []string{"labels", "assignee", "labels"}},
				{StatusID: "b", Fields: []string{"priority"}},
				{StatusID: "a", Fields: nil},
			},
		}
		require.NoError(t, workflow.Normalize())

		assert.Len(t, workflow.Transitions, 2)
		require.Len(t, workflow.Requirements, 1)
		assert.Equal(t, []string{"assignee", "labels", "priority"}, workflow.Requirements[0].Fields)
	})

	tests := []struct {
		name     string
		workflow ItemWorkflow
	}{
		{"a status to itself", ItemWorkflow{Transitions: []*ItemWorkflowTransition{{"a", "a"}}}},
		{"a transition without a status", ItemWorkflow{Transitions: []*ItemWorkflowTransition{{"a", ""}}}},
		{"an unknown field", ItemWorkflow{Requirements: []*ItemWorkflowRequirement{{StatusID: "a", Fields: []string{"color"}}}}},
		{"a requirement without a status", ItemWorkflow{Requirements: []*ItemWorkflowRequirement{{Fields: []string{"labels"}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ErrorIs(t, tt.workflow.Normalize(), ErrItemWorkflowInvalid)
		})
	}
}

func TestItemFieldsRequiredError(t *testing.T) {
	err := error(&ItemFieldsRequiredError{Fields: []string{"assignee", "storyPoints"}})

	assert.ErrorIs(t, err, ErrItemFieldsRequired)
	assert.Equal(t, "ITEM_FIELDS_REQUIRED:assignee,storyPoints", err.Error())
}
