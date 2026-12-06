package storyboard

import (
	"context"
	"encoding/json"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// storiesUpdated is the message that gives everyone the goals of a storyboard after a story changed
func storiesUpdated(goals []*thunderdome.StoryboardGoal) []byte {
	updatedGoals, _ := json.Marshal(goals)

	return wshub.CreateSocketEvent("story_updated", string(updatedGoals), "")
}

// labelsUpdated is the message that gives everyone a storyboard's labels
func labelsUpdated(labels []*thunderdome.StoryboardLabel) []byte {
	updatedLabels, _ := json.Marshal(labels)

	return wshub.CreateSocketEvent("labels_updated", string(updatedLabels), "")
}

// UpdateStoryAssignee handles assigning a story to a user, or to no one
func (s *Service) UpdateStoryAssignee(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		StoryID    string `json:"storyId"`
		AssigneeID string `json:"assigneeId"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.ReviseStoryAssignee(ctx, storyboardID, userID, input.StoryID, input.AssigneeID)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, storiesUpdated(goals), nil, false
}

// UpdateStoryDueDate handles setting when a story is due, or clearing it
func (s *Service) UpdateStoryDueDate(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		StoryID string `json:"storyId"`
		DueDate string `json:"dueDate"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.ReviseStoryDueDate(ctx, storyboardID, userID, input.StoryID, input.DueDate)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, storiesUpdated(goals), nil, false
}

// UpdateStoryLabels handles giving a story exactly the labels
func (s *Service) UpdateStoryLabels(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		StoryID  string   `json:"storyId"`
		LabelIDs []string `json:"labelIds"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.ReviseStoryLabels(ctx, storyboardID, userID, input.StoryID, input.LabelIDs)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, storiesUpdated(goals), nil, false
}

// AddLabel handles adding a label to the palette of a storyboard
func (s *Service) AddLabel(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	labels, err := s.StoryboardService.CreateStoryboardLabel(ctx, storyboardID, userID, input.Name, input.Color)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, labelsUpdated(labels), nil, false
}

// ReviseLabel handles renaming or recoloring a label of a storyboard
func (s *Service) ReviseLabel(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		LabelID string `json:"labelId"`
		Name    string `json:"name"`
		Color   string `json:"color"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	labels, err := s.StoryboardService.ReviseStoryboardLabel(ctx, storyboardID, userID, input.LabelID, input.Name, input.Color)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, labelsUpdated(labels), nil, false
}

// DeleteLabel handles removing a label from a storyboard and from its stories
func (s *Service) DeleteLabel(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	labels, goals, err := s.StoryboardService.DeleteStoryboardLabel(ctx, storyboardID, userID, eventValue)
	if err != nil {
		return nil, nil, err, false
	}
	// the stories that had the label changed with it
	updated, _ := json.Marshal(map[string]any{"labels": labels, "goals": goals})

	return nil, wshub.CreateSocketEvent("label_deleted", string(updated), ""), nil, false
}

// AddStoryNote handles noting a risk, question, dependency or assumption on a story
func (s *Service) AddStoryNote(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		StoryID string `json:"storyId"`
		Kind    string `json:"kind"`
		Text    string `json:"text"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.AddStoryNote(ctx, storyboardID, userID, input.StoryID, input.Kind, input.Text)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, storiesUpdated(goals), nil, false
}

// DeleteStoryNote handles removing a note of a story
func (s *Service) DeleteStoryNote(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	goals, err := s.StoryboardService.DeleteStoryNote(ctx, storyboardID, userID, eventValue)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, storiesUpdated(goals), nil, false
}

// AddStoryCriterion handles adding an acceptance criterion to a story
func (s *Service) AddStoryCriterion(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		StoryID string `json:"storyId"`
		Text    string `json:"text"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.AddStoryCriterion(ctx, storyboardID, userID, input.StoryID, input.Text)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, storiesUpdated(goals), nil, false
}

// EditStoryCriterion handles rewriting an acceptance criterion
func (s *Service) EditStoryCriterion(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		CriterionID string `json:"criterionId"`
		Text        string `json:"text"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.ReviseStoryCriterionText(ctx, storyboardID, userID, input.CriterionID, input.Text)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, storiesUpdated(goals), nil, false
}

// ToggleStoryCriterion handles ticking an acceptance criterion off, or back on
func (s *Service) ToggleStoryCriterion(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		CriterionID string `json:"criterionId"`
		Done        bool   `json:"done"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.ReviseStoryCriterionDone(ctx, storyboardID, userID, input.CriterionID, input.Done)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, storiesUpdated(goals), nil, false
}

// DeleteStoryCriterion handles removing an acceptance criterion
func (s *Service) DeleteStoryCriterion(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	goals, err := s.StoryboardService.DeleteStoryCriterion(ctx, storyboardID, userID, eventValue)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, storiesUpdated(goals), nil, false
}

// AddStoryDependency handles making a story wait on another
func (s *Service) AddStoryDependency(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		StoryID     string `json:"storyId"`
		DependsOnID string `json:"dependsOnId"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.AddStoryDependency(ctx, storyboardID, userID, input.StoryID, input.DependsOnID)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, storiesUpdated(goals), nil, false
}

// DeleteStoryDependency handles making a story stop waiting on another
func (s *Service) DeleteStoryDependency(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		StoryID     string `json:"storyId"`
		DependsOnID string `json:"dependsOnId"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.DeleteStoryDependency(ctx, storyboardID, userID, input.StoryID, input.DependsOnID)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, storiesUpdated(goals), nil, false
}

// RefreshStories gives everyone the goals of the storyboard as they are, which is how a change made outside the
// websocket, such as a file attached to a story, is shown
func (s *Service) RefreshStories(_ context.Context, storyboardID string, _ string, _ string) (any, []byte, error, bool) {
	return nil, storiesUpdated(s.StoryboardService.GetStoryboardGoals(storyboardID)), nil, false
}
