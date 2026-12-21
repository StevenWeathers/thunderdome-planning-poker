package storyboard

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type activityStub struct {
	StoryboardDataSvc
	calls []string
	err   error
}

func (s *activityStub) CreateStoryboardActivity(_ context.Context, _ string, name string, columnIDs []string) (*thunderdome.StoryboardActivity, error) {
	s.calls = append(s.calls, fmt.Sprintf("create %s %v", name, columnIDs))

	return &thunderdome.StoryboardActivity{ID: "new", Name: name}, s.err
}

func (s *activityStub) ReviseStoryboardActivity(_ context.Context, _ string, activityID string, name string) error {
	s.calls = append(s.calls, "revise "+activityID+" "+name)

	return s.err
}

func (s *activityStub) DeleteStoryboardActivity(_ context.Context, _ string, activityID string) error {
	s.calls = append(s.calls, "delete "+activityID)

	return s.err
}

func (s *activityStub) MoveStoryboardActivity(_ context.Context, _ string, activityID string, placeBeforeID string) error {
	s.calls = append(s.calls, "move "+activityID+" "+placeBeforeID)

	return s.err
}

func (s *activityStub) SetStoryboardColumnActivity(_ context.Context, _ string, columnID string, activityID string) error {
	s.calls = append(s.calls, "set "+columnID+" "+activityID)

	return s.err
}

func (s *activityStub) GetStoryboardGoals(string) []*thunderdome.StoryboardGoal {
	return []*thunderdome.StoryboardGoal{}
}

func TestActivityEvents(t *testing.T) {
	ctx := context.Background()

	for name, tt := range map[string]struct {
		handle func(s *Service) eventHandler
		value  string
		call   string
	}{
		"add":    {func(s *Service) eventHandler { return s.AddActivity }, `{"name":"Buy","columnIds":["c1","c2"]}`, "create Buy [c1 c2]"},
		"revise": {func(s *Service) eventHandler { return s.ReviseActivity }, `{"activityId":"a1","name":"Pay"}`, "revise a1 Pay"},
		"delete": {func(s *Service) eventHandler { return s.DeleteActivity }, "a1", "delete a1"},
		"move":   {func(s *Service) eventHandler { return s.MoveActivity }, `{"activityId":"a1","placeBefore":"c1"}`, "move a1 c1"},
		"column": {func(s *Service) eventHandler { return s.SetColumnActivity }, `{"columnId":"c1","activityId":"a1"}`, "set c1 a1"},
	} {
		t.Run(name+" tells everyone the goals", func(t *testing.T) {
			stub := &activityStub{}

			_, msg, err, _ := tt.handle(&Service{StoryboardService: stub})(ctx, "board", "user", tt.value)

			require.NoError(t, err)
			assert.Equal(t, []string{tt.call}, stub.calls)
			assert.Equal(t, "activities_updated", decode(t, msg).Type)
		})

		t.Run(name+" passes on a failure", func(t *testing.T) {
			stub := &activityStub{err: thunderdome.ErrStoryboardActivityNotFound}

			_, msg, err, _ := tt.handle(&Service{StoryboardService: stub})(ctx, "board", "user", tt.value)

			assert.ErrorIs(t, err, thunderdome.ErrStoryboardActivityNotFound)
			assert.Nil(t, msg)
		})
	}

	t.Run("activity changes are part of the history", func(t *testing.T) {
		for _, event := range []string{"add_activity", "revise_activity", "delete_activity", "move_activity", "set_column_activity"} {
			assert.Contains(t, loggedEvents, event)
		}
	})
}
