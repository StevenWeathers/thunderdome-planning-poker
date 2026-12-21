package storyboard

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type moveGoalStub struct {
	StoryboardDataSvc
	moveErr error
	moved   []string
}

func (s *moveGoalStub) MoveStoryboardGoal(storyboardID string, userID string, goalID string, placeBeforeID string) error {
	s.moved = []string{storyboardID, userID, goalID, placeBeforeID}
	return s.moveErr
}

func (s *moveGoalStub) GetStoryboardGoals(storyboardID string) []*thunderdome.StoryboardGoal {
	return []*thunderdome.StoryboardGoal{{ID: "goal-2"}, {ID: "goal-1"}}
}

func TestMoveGoal(t *testing.T) {
	input := `{"goalId":"goal-2","placeBefore":"goal-1"}`
	moved := []string{"board", "user", "goal-2", "goal-1"}

	tests := []struct {
		name      string
		input     string
		moveErr   error
		wantMoved []string
		wantErr   bool
	}{
		{name: "moves the goal", input: input, wantMoved: moved},
		{name: "invalid input", input: "nope", wantErr: true},
		{name: "data service error", input: input, moveErr: errors.New("move failed"), wantMoved: moved, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &moveGoalStub{moveErr: tt.moveErr}
			s := &Service{StoryboardService: stub}

			_, msg, err, _ := s.MoveGoal(context.Background(), "board", "user", tt.input)

			assert.Equal(t, tt.wantMoved, stub.moved)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, msg)
				return
			}
			require.NoError(t, err)
			goals, err := json.Marshal(stub.GetStoryboardGoals("board"))
			require.NoError(t, err)
			assert.Equal(t, wshub.CreateSocketEvent("goal_moved", string(goals), ""), msg)
		})
	}
}

type editStoryboardStub struct {
	StoryboardDataSvc
	scalesErr error
	edited    bool
	editedID  *string

	facilitatorCode string
}

func (s *editStoryboardStub) GetStoryboardEstimationScales(_ context.Context, _ string, _ bool) ([]*thunderdome.EstimationScale, error) {
	return []*thunderdome.EstimationScale{{ID: "scale-1", Name: "T-Shirt", Values: []string{"S", "M"}}}, s.scalesErr
}

func (s *editStoryboardStub) EditStoryboard(_ string, _ string, _ string, facilitatorCode string, estimationScaleID *string) error {
	s.facilitatorCode = facilitatorCode
	s.edited = true
	s.editedID = estimationScaleID
	return nil
}

func TestEditStoryboardEstimationScale(t *testing.T) {
	scaleID, empty := "scale-1", ""

	tests := []struct {
		name      string
		input     string
		scalesErr error
		wantID    *string
		wantScale bool
		wantErr   bool
	}{
		{name: "omitted keeps the scale", input: `{"storyboardName":"Board"}`},
		{name: "empty removes the scale", input: `{"storyboardName":"Board","estimationScaleId":""}`, wantID: &empty},
		{name: "assigns an available scale", input: `{"storyboardName":"Board","estimationScaleId":"scale-1"}`, wantID: &scaleID, wantScale: true},
		{name: "ignores a client supplied scale", input: `{"storyboardName":"Board","estimationScale":{"id":"forged"}}`},
		{name: "rejects an unavailable scale", input: `{"storyboardName":"Board","estimationScaleId":"other"}`, wantErr: true},
		{name: "scale lookup failure", input: `{"storyboardName":"Board","estimationScaleId":"scale-1"}`, scalesErr: errors.New("boom"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &editStoryboardStub{scalesErr: tt.scalesErr}
			s := &Service{StoryboardService: stub}

			_, msg, err, _ := s.EditStoryboard(context.Background(), "board", "user", tt.input)

			if tt.wantErr {
				assert.Error(t, err)
				assert.False(t, stub.edited)
				assert.Nil(t, msg)
				return
			}
			require.NoError(t, err)
			assert.True(t, stub.edited)
			assert.Equal(t, tt.wantID, stub.editedID)

			var event struct {
				Value string `json:"value"`
			}
			require.NoError(t, json.Unmarshal(msg, &event))
			assert.Equal(t, tt.wantScale, strings.Contains(event.Value, `"values":["S","M"]`))
			assert.NotContains(t, event.Value, "forged")
		})
	}
}

func TestEditStoryboardDoesNotBroadcastFacilitatorCode(t *testing.T) {
	stub := &editStoryboardStub{}
	s := &Service{StoryboardService: stub}

	_, msg, err, _ := s.EditStoryboard(context.Background(), "board", "user",
		`{"storyboardName":"Board","joinCode":"join","facilitatorCode":"top-secret"}`)

	require.NoError(t, err)
	assert.Equal(t, "top-secret", stub.facilitatorCode, "the code is still saved")
	assert.NotContains(t, string(msg), "top-secret")
	assert.Contains(t, string(msg), "join", "participants still receive the join code")
}

type deleteColumnsStub struct {
	StoryboardDataSvc
	deleteErr error
	deleted   []string
}

func (s *deleteColumnsStub) DeleteStoryboardColumns(_ string, _ string, columnIDs []string) ([]*thunderdome.StoryboardGoal, error) {
	s.deleted = columnIDs
	return []*thunderdome.StoryboardGoal{{ID: "goal-1"}}, s.deleteErr
}

func TestDeleteColumns(t *testing.T) {
	input := `{"columnIds":["column-1","column-2"]}`
	deleted := []string{"column-1", "column-2"}

	tests := []struct {
		name        string
		input       string
		deleteErr   error
		wantDeleted []string
		wantErr     bool
	}{
		{name: "deletes the columns", input: input, wantDeleted: deleted},
		{name: "invalid input", input: "nope", wantErr: true},
		{name: "no columns selected", input: `{"columnIds":[]}`, wantErr: true},
		{name: "data service error", input: input, deleteErr: errors.New("delete failed"), wantDeleted: deleted, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &deleteColumnsStub{deleteErr: tt.deleteErr}
			s := &Service{StoryboardService: stub}

			_, msg, err, _ := s.DeleteColumns(context.Background(), "board", "user", tt.input)

			assert.Equal(t, tt.wantDeleted, stub.deleted)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, msg)
				return
			}
			require.NoError(t, err)
			goals, err := json.Marshal([]*thunderdome.StoryboardGoal{{ID: "goal-1"}})
			require.NoError(t, err)
			assert.Equal(t, wshub.CreateSocketEvent("story_deleted", string(goals), ""), msg)
		})
	}
}

type storyStatusStub struct {
	StoryboardDataSvc
	statusErr error
	revised   []string
}

func (s *storyStatusStub) ReviseStoryStatus(storyboardID string, userID string, storyID string, status string) ([]*thunderdome.StoryboardGoal, error) {
	s.revised = []string{storyboardID, userID, storyID, status}
	return []*thunderdome.StoryboardGoal{{ID: "goal-1"}}, s.statusErr
}

func TestUpdateStoryStatus(t *testing.T) {
	revised := []string{"board", "user", "story-1", "in_progress"}

	tests := []struct {
		name        string
		input       string
		statusErr   error
		wantRevised []string
		wantErr     bool
	}{
		{name: "revises the status", input: `{"storyId":"story-1","status":"in_progress"}`, wantRevised: revised},
		{name: "invalid input", input: "nope", wantErr: true},
		{
			name: "data service error", input: `{"storyId":"story-1","status":"in_progress"}`,
			statusErr: thunderdome.ErrStoryboardStoryStatusInvalid, wantRevised: revised, wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &storyStatusStub{statusErr: tt.statusErr}
			s := &Service{StoryboardService: stub}

			_, msg, err, _ := s.UpdateStoryStatus(context.Background(), "board", "user", tt.input)

			assert.Equal(t, tt.wantRevised, stub.revised)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, msg)
				return
			}
			require.NoError(t, err)
			goals, err := json.Marshal([]*thunderdome.StoryboardGoal{{ID: "goal-1"}})
			require.NoError(t, err)
			assert.Equal(t, wshub.CreateSocketEvent("story_updated", string(goals), ""), msg)
		})
	}
}

type projectStatusStub struct {
	StoryboardDataSvc
	revised []string
}

func (s *projectStatusStub) ReviseStoryProjectStatus(_ context.Context, storyboardID string, userID string, storyID string, statusID string) ([]*thunderdome.StoryboardGoal, error) {
	s.revised = []string{storyboardID, userID, storyID, statusID}
	return []*thunderdome.StoryboardGoal{{ID: "goal-1"}}, nil
}

func TestUpdateStoryStatusProjectStatus(t *testing.T) {
	stub := &projectStatusStub{}
	s := &Service{StoryboardService: stub}

	_, msg, err, _ := s.UpdateStoryStatus(context.Background(), "board", "user", `{"storyId":"story-1","statusId":"status-1"}`)

	require.NoError(t, err)
	assert.Equal(t, []string{"board", "user", "story-1", "status-1"}, stub.revised)
	assert.NotNil(t, msg)
}

type releaseStub struct {
	StoryboardDataSvc
	revised []string
	deleted string
	err     error
}

func (s *releaseStub) CreateStoryboardRelease(_ context.Context, _ string, _ string, name string, description string, targetDate string) (*thunderdome.StoryboardRelease, error) {
	return &thunderdome.StoryboardRelease{ID: "release-1", Name: name, Description: description, TargetDate: targetDate}, s.err
}

func (s *releaseStub) GetStoryboardReleases(context.Context, string) ([]*thunderdome.StoryboardRelease, error) {
	return []*thunderdome.StoryboardRelease{{ID: "release-1", Name: "MVP"}}, nil
}

func (s *releaseStub) ReviseStoryboardRelease(_ context.Context, _ string, _ string, releaseID string, name string, description string, targetDate string) ([]*thunderdome.StoryboardRelease, error) {
	s.revised = []string{releaseID, name, description, targetDate}
	return s.GetStoryboardReleases(context.Background(), "")
}

func (s *releaseStub) DeleteStoryboardRelease(_ context.Context, _ string, _ string, releaseID string) ([]*thunderdome.StoryboardRelease, []*thunderdome.StoryboardGoal, error) {
	s.deleted = releaseID
	return []*thunderdome.StoryboardRelease{}, []*thunderdome.StoryboardGoal{{ID: "goal-1"}}, s.err
}

func TestReleaseEvents(t *testing.T) {
	releases, _ := json.Marshal([]*thunderdome.StoryboardRelease{{ID: "release-1", Name: "MVP"}})

	t.Run("adding gives everyone the releases and the requester the new one", func(t *testing.T) {
		s := &Service{StoryboardService: &releaseStub{}}

		release, msg, err, _ := s.AddRelease(context.Background(), "board", "user", `{"name":"MVP","description":"g","targetDate":"2027-03-01"}`)

		require.NoError(t, err)
		assert.Equal(t, &thunderdome.StoryboardRelease{ID: "release-1", Name: "MVP", Description: "g", TargetDate: "2027-03-01"}, release)
		assert.Equal(t, wshub.CreateSocketEvent("releases_updated", string(releases), ""), msg)
	})

	t.Run("revising passes the details on", func(t *testing.T) {
		stub := &releaseStub{}
		s := &Service{StoryboardService: stub}

		_, msg, err, _ := s.ReviseRelease(context.Background(), "board", "user", `{"releaseId":"release-1","name":"MVP","description":"g","targetDate":"2027-03-01"}`)

		require.NoError(t, err)
		assert.Equal(t, []string{"release-1", "MVP", "g", "2027-03-01"}, stub.revised)
		assert.Equal(t, wshub.CreateSocketEvent("releases_updated", string(releases), ""), msg)
	})

	t.Run("deleting gives everyone the stories that returned to unscheduled", func(t *testing.T) {
		stub := &releaseStub{}
		s := &Service{StoryboardService: stub}

		_, msg, err, _ := s.DeleteRelease(context.Background(), "board", "user", "release-1")

		require.NoError(t, err)
		assert.Equal(t, "release-1", stub.deleted)
		var event struct{ Value string }
		require.NoError(t, json.Unmarshal(msg, &event))
		assert.JSONEq(t, `{"releases":[],"goals":[{"id":"goal-1","name":"","description":"","default_story_color":null,"personas":null,"columns":null,"sort_order":"","activities":null}]}`, event.Value)
	})

	t.Run("errors and bad input are returned without a message", func(t *testing.T) {
		s := &Service{StoryboardService: &releaseStub{err: thunderdome.ErrStoryboardReleaseInvalid}}

		_, msg, err, _ := s.AddRelease(context.Background(), "board", "user", `{"name":""}`)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardReleaseInvalid)
		assert.Nil(t, msg)

		_, msg, err, _ = s.AddRelease(context.Background(), "board", "user", "nope")
		assert.Error(t, err)
		assert.Nil(t, msg)
	})
}

type bulkStub struct {
	StoryboardDataSvc
	got thunderdome.StoryboardStoryBulkUpdate
	err error
}

func (s *bulkStub) BulkReviseStories(_ context.Context, _ string, _ string, update thunderdome.StoryboardStoryBulkUpdate) ([]*thunderdome.StoryboardGoal, error) {
	s.got = update
	return []*thunderdome.StoryboardGoal{{ID: "goal-1"}}, s.err
}

func TestBulkUpdateStories(t *testing.T) {
	t.Run("passes only the fields given and tells everyone the stories changed", func(t *testing.T) {
		stub := &bulkStub{}
		s := &Service{StoryboardService: stub}

		_, msg, err, _ := s.BulkUpdateStories(context.Background(), "board", "user", `{"storyIds":["a","b"],"status":"done","releaseId":""}`)

		require.NoError(t, err)
		assert.Equal(t, []string{"a", "b"}, stub.got.StoryIDs)
		assert.Nil(t, stub.got.Color)
		require.NotNil(t, stub.got.Status)
		assert.Equal(t, "done", *stub.got.Status)
		require.NotNil(t, stub.got.ReleaseID)
		assert.Equal(t, "", *stub.got.ReleaseID)
		var event struct{ Type string }
		require.NoError(t, json.Unmarshal(msg, &event))
		assert.Equal(t, "story_updated", event.Type)
	})

	t.Run("errors and bad input are returned without a message", func(t *testing.T) {
		s := &Service{StoryboardService: &bulkStub{err: thunderdome.ErrStoryboardBulkUpdateInvalid}}

		_, msg, err, _ := s.BulkUpdateStories(context.Background(), "board", "user", `{"storyIds":[]}`)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardBulkUpdateInvalid)
		assert.Nil(t, msg)

		_, msg, err, _ = s.BulkUpdateStories(context.Background(), "board", "user", `not json`)
		assert.Error(t, err)
		assert.Nil(t, msg)
	})
}

type storyDataStub struct {
	StoryboardDataSvc
	calls []string
	err   error
}

func (s *storyDataStub) goals() []*thunderdome.StoryboardGoal {
	return []*thunderdome.StoryboardGoal{{ID: "goal-1"}}
}

func (s *storyDataStub) record(call ...string) ([]*thunderdome.StoryboardGoal, error) {
	s.calls = append(s.calls, strings.Join(call, "|"))
	return s.goals(), s.err
}

func (s *storyDataStub) ReviseStoryAssignee(_ context.Context, _ string, _ string, storyID string, assigneeID string) ([]*thunderdome.StoryboardGoal, error) {
	return s.record("assignee", storyID, assigneeID)
}

func (s *storyDataStub) ReviseStoryDueDate(_ context.Context, _ string, _ string, storyID string, dueDate string) ([]*thunderdome.StoryboardGoal, error) {
	return s.record("due", storyID, dueDate)
}

func (s *storyDataStub) ReviseStoryLabels(_ context.Context, _ string, _ string, storyID string, labelIDs []string) ([]*thunderdome.StoryboardGoal, error) {
	return s.record("labels", storyID, strings.Join(labelIDs, ","))
}

func (s *storyDataStub) CreateStoryboardLabel(_ context.Context, _ string, _ string, name string, color string) ([]*thunderdome.StoryboardLabel, error) {
	s.calls = append(s.calls, "add-label|"+name+"|"+color)
	return []*thunderdome.StoryboardLabel{{ID: "label-1", Name: name, Color: color}}, s.err
}

func (s *storyDataStub) DeleteStoryboardLabel(_ context.Context, _ string, _ string, labelID string) ([]*thunderdome.StoryboardLabel, []*thunderdome.StoryboardGoal, error) {
	s.calls = append(s.calls, "delete-label|"+labelID)
	return []*thunderdome.StoryboardLabel{}, s.goals(), s.err
}

func (s *storyDataStub) AddStoryNote(_ context.Context, _ string, userID string, storyID string, kind string, text string) ([]*thunderdome.StoryboardGoal, error) {
	return s.record("note", userID, storyID, kind, text)
}

func (s *storyDataStub) DeleteStoryNote(_ context.Context, _ string, _ string, noteID string) ([]*thunderdome.StoryboardGoal, error) {
	return s.record("delete-note", noteID)
}

func (s *storyDataStub) AddStoryCriterion(_ context.Context, _ string, _ string, storyID string, text string) ([]*thunderdome.StoryboardGoal, error) {
	return s.record("criterion", storyID, text)
}

func (s *storyDataStub) ReviseStoryCriterionDone(_ context.Context, _ string, _ string, criterionID string, done bool) ([]*thunderdome.StoryboardGoal, error) {
	return s.record("done", criterionID, strconv.FormatBool(done))
}

func (s *storyDataStub) AddStoryDependency(_ context.Context, _ string, _ string, storyID string, dependsOnID string) ([]*thunderdome.StoryboardGoal, error) {
	return s.record("depend", storyID, dependsOnID)
}

func (s *storyDataStub) GetStoryboardGoals(string) []*thunderdome.StoryboardGoal {
	return s.goals()
}

func eventType(t *testing.T, msg []byte) string {
	t.Helper()
	var event struct{ Type string }
	require.NoError(t, json.Unmarshal(msg, &event))

	return event.Type
}

func TestStoryDataEvents(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name  string
		run   func(s *Service) ([]byte, error)
		call  string
		event string
	}{
		{"assigning", func(s *Service) ([]byte, error) {
			_, msg, err, _ := s.UpdateStoryAssignee(ctx, "board", "user", `{"storyId":"s1","assigneeId":"u2"}`)
			return msg, err
		}, "assignee|s1|u2", "story_updated"},
		{"unassigning", func(s *Service) ([]byte, error) {
			_, msg, err, _ := s.UpdateStoryAssignee(ctx, "board", "user", `{"storyId":"s1","assigneeId":""}`)
			return msg, err
		}, "assignee|s1|", "story_updated"},
		{"due dates", func(s *Service) ([]byte, error) {
			_, msg, err, _ := s.UpdateStoryDueDate(ctx, "board", "user", `{"storyId":"s1","dueDate":"2027-03-01"}`)
			return msg, err
		}, "due|s1|2027-03-01", "story_updated"},
		{"giving labels", func(s *Service) ([]byte, error) {
			_, msg, err, _ := s.UpdateStoryLabels(ctx, "board", "user", `{"storyId":"s1","labelIds":["a","b"]}`)
			return msg, err
		}, "labels|s1|a,b", "story_updated"},
		{"adding a label", func(s *Service) ([]byte, error) {
			_, msg, err, _ := s.AddLabel(ctx, "board", "user", `{"name":"Backend","color":"blue"}`)
			return msg, err
		}, "add-label|Backend|blue", "labels_updated"},
		{"deleting a label", func(s *Service) ([]byte, error) {
			_, msg, err, _ := s.DeleteLabel(ctx, "board", "user", "label-1")
			return msg, err
		}, "delete-label|label-1", "label_deleted"},
		{"noting", func(s *Service) ([]byte, error) {
			_, msg, err, _ := s.AddStoryNote(ctx, "board", "user", `{"storyId":"s1","kind":"risk","text":"slips"}`)
			return msg, err
		}, "note|user|s1|risk|slips", "story_updated"},
		{"removing a note", func(s *Service) ([]byte, error) {
			_, msg, err, _ := s.DeleteStoryNote(ctx, "board", "user", "n1")
			return msg, err
		}, "delete-note|n1", "story_updated"},
		{"adding a criterion", func(s *Service) ([]byte, error) {
			_, msg, err, _ := s.AddStoryCriterion(ctx, "board", "user", `{"storyId":"s1","text":"Sends email"}`)
			return msg, err
		}, "criterion|s1|Sends email", "story_updated"},
		{"ticking a criterion", func(s *Service) ([]byte, error) {
			_, msg, err, _ := s.ToggleStoryCriterion(ctx, "board", "user", `{"criterionId":"c1","done":true}`)
			return msg, err
		}, "done|c1|true", "story_updated"},
		{"adding a dependency", func(s *Service) ([]byte, error) {
			_, msg, err, _ := s.AddStoryDependency(ctx, "board", "user", `{"storyId":"s1","dependsOnId":"s2"}`)
			return msg, err
		}, "depend|s1|s2", "story_updated"},
	}

	for _, tt := range tests {
		t.Run(tt.name+" tells everyone", func(t *testing.T) {
			stub := &storyDataStub{}

			msg, err := tt.run(&Service{StoryboardService: stub})

			require.NoError(t, err)
			assert.Equal(t, []string{tt.call}, stub.calls)
			assert.Equal(t, tt.event, eventType(t, msg))
		})

		t.Run(tt.name+" returns what failed without a message", func(t *testing.T) {
			stub := &storyDataStub{err: thunderdome.ErrStoryboardStoryNotFound}

			msg, err := tt.run(&Service{StoryboardService: stub})

			assert.ErrorIs(t, err, thunderdome.ErrStoryboardStoryNotFound)
			assert.Nil(t, msg)
		})
	}

	t.Run("bad input is returned without a message", func(t *testing.T) {
		s := &Service{StoryboardService: &storyDataStub{}}

		_, msg, err, _ := s.UpdateStoryAssignee(ctx, "board", "user", "nope")
		assert.Error(t, err)
		assert.Nil(t, msg)
		_, msg, err, _ = s.AddLabel(ctx, "board", "user", "nope")
		assert.Error(t, err)
		assert.Nil(t, msg)
	})

	t.Run("deleting a label gives everyone the stories that had it", func(t *testing.T) {
		_, msg, err, _ := (&Service{StoryboardService: &storyDataStub{}}).DeleteLabel(ctx, "board", "user", "label-1")

		require.NoError(t, err)
		var event struct{ Value string }
		require.NoError(t, json.Unmarshal(msg, &event))
		assert.JSONEq(t, `{"labels":[],"goals":[{"id":"goal-1","name":"","description":"","default_story_color":null,"personas":null,"columns":null,"sort_order":"","activities":null}]}`, event.Value)
	})

	t.Run("refreshing gives everyone the stories as they are", func(t *testing.T) {
		_, msg, err, _ := (&Service{StoryboardService: &storyDataStub{}}).RefreshStories(ctx, "board", "user", "")

		require.NoError(t, err)
		assert.Equal(t, "story_updated", eventType(t, msg))
	})
}
