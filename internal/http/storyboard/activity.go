package storyboard

import (
	"context"
	"encoding/json"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
)

// activitiesUpdated is the message that gives everyone the goals, which hold their activities and the columns in them
func (s *Service) activitiesUpdated(storyboardID string) []byte {
	goals, _ := json.Marshal(s.StoryboardService.GetStoryboardGoals(storyboardID))

	return wshub.CreateSocketEvent("activities_updated", string(goals), "")
}

// AddActivity handles grouping neighbouring columns under a new activity
func (s *Service) AddActivity(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		Name      string   `json:"name"`
		ColumnIDs []string `json:"columnIds"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}
	activity, err := s.StoryboardService.CreateStoryboardActivity(ctx, storyboardID, input.Name, input.ColumnIDs)
	if err != nil {
		return nil, nil, err, false
	}

	return activity, s.activitiesUpdated(storyboardID), nil, false
}

// ReviseActivity handles renaming an activity
func (s *Service) ReviseActivity(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		ActivityID string `json:"activityId"`
		Name       string `json:"name"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}
	if err := s.StoryboardService.ReviseStoryboardActivity(ctx, storyboardID, input.ActivityID, input.Name); err != nil {
		return nil, nil, err, false
	}

	return nil, s.activitiesUpdated(storyboardID), nil, false
}

// DeleteActivity handles removing an activity, whose columns stay
func (s *Service) DeleteActivity(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	if err := s.StoryboardService.DeleteStoryboardActivity(ctx, storyboardID, eventValue); err != nil {
		return nil, nil, err, false
	}

	return nil, s.activitiesUpdated(storyboardID), nil, false
}

// MoveActivity handles reordering an activity along with its columns
func (s *Service) MoveActivity(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		ActivityID  string `json:"activityId"`
		PlaceBefore string `json:"placeBefore"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}
	if err := s.StoryboardService.MoveStoryboardActivity(ctx, storyboardID, input.ActivityID, input.PlaceBefore); err != nil {
		return nil, nil, err, false
	}

	return nil, s.activitiesUpdated(storyboardID), nil, false
}

// SetColumnActivity handles putting a column in an activity or taking it out of one
func (s *Service) SetColumnActivity(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		ColumnID   string `json:"columnId"`
		ActivityID string `json:"activityId"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}
	if err := s.StoryboardService.SetStoryboardColumnActivity(ctx, storyboardID, input.ColumnID, input.ActivityID); err != nil {
		return nil, nil, err, false
	}

	return nil, s.activitiesUpdated(storyboardID), nil, false
}
