package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsStoryboardStoryStatus(t *testing.T) {
	tests := []struct {
		status string
		want   bool
	}{
		{status: StoryboardStoryStatusToDo, want: true},
		{status: StoryboardStoryStatusInProgress, want: true},
		{status: StoryboardStoryStatusDone, want: true},
		{status: "backlog"},
		{status: "DONE"},
		{status: ""},
	}

	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			assert.Equal(t, tt.want, IsStoryboardStoryStatus(tt.status))
		})
	}
}

func TestIsStoryboardStoryNoteKind(t *testing.T) {
	tests := []struct {
		kind string
		want bool
	}{
		{kind: StoryboardStoryNoteKindRisk, want: true},
		{kind: StoryboardStoryNoteKindQuestion, want: true},
		{kind: StoryboardStoryNoteKindDependency, want: true},
		{kind: StoryboardStoryNoteKindAssumption, want: true},
		{kind: "idea"},
		{kind: ""},
	}

	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			assert.Equal(t, tt.want, IsStoryboardStoryNoteKind(tt.kind))
		})
	}
}
