package storyboard

import (
	"context"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type cellStub struct {
	StoryboardDataSvc
	added string
	moved *string
}

func (c *cellStub) CreateStoryboardStory(_ string, _ string, _ string, _ string, _ *string, releaseID string) (*thunderdome.StoryboardStory, error) {
	c.added = releaseID
	return &thunderdome.StoryboardStory{}, nil
}

func (c *cellStub) GetStoryboardGoals(string) []*thunderdome.StoryboardGoal {
	return make([]*thunderdome.StoryboardGoal, 0)
}

func (c *cellStub) MoveStoryboardStory(_ string, _ string, _ string, _ string, _ string, _ string, releaseID *string) ([]*thunderdome.StoryboardGoal, error) {
	c.moved = releaseID
	return make([]*thunderdome.StoryboardGoal, 0), nil
}

func TestStoryReleaseOfACell(t *testing.T) {
	ctx := context.Background()
	released, unscheduled := "release-1", ""

	t.Run("a story added in a release's cell is given that release", func(t *testing.T) {
		stub := &cellStub{}
		s := &Service{StoryboardService: stub}

		_, _, err, _ := s.AddStory(ctx, boardA, "alice", `{"goalId":"g","columnId":"c","releaseId":"release-1"}`)
		require.NoError(t, err)
		assert.Equal(t, released, stub.added)
	})

	tests := []struct {
		name  string
		extra string
		want  *string
	}{
		{name: "a move into a release's row schedules the story", extra: `,"releaseId":"release-1"`, want: &released},
		{name: "a move into the unscheduled row unschedules it", extra: `,"releaseId":""`, want: &unscheduled},
		{name: "a move that names no release keeps the story's own", extra: "", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &cellStub{}
			s := &Service{StoryboardService: stub, claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}

			_, _, err, _ := s.MoveStory(ctx, boardA, "alice",
				`{"storyId":"`+storyA+`","goalId":"g","columnId":"c","placeBefore":""`+tt.extra+`}`)
			require.NoError(t, err)
			assert.Equal(t, tt.want, stub.moved)
		})
	}
}
