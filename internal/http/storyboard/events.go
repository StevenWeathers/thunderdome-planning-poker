package storyboard

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// AddGoal handles adding a goal to storyboard
func (s *Service) AddGoal(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var goalInput struct {
		Name              string  `json:"name"`
		DefaultStoryColor *string `json:"defaultStoryColor"`
		Description       string  `json:"description"`
	}
	err := json.Unmarshal([]byte(eventValue), &goalInput)
	if err != nil {
		return nil, nil, err, false
	}
	goalInput.Description = strings.TrimSpace(goalInput.Description)
	if utf8.RuneCountInString(goalInput.Description) > thunderdome.StoryboardGoalDescriptionMaxLength {
		return nil, nil, errors.New("INVALID_GOAL_DESCRIPTION"), false
	}

	goal, err := s.StoryboardService.CreateStoryboardGoal(storyboardID, userID, goalInput.Name, goalInput.DefaultStoryColor, goalInput.Description)
	if err != nil {
		return nil, nil, err, false
	}
	goals := s.StoryboardService.GetStoryboardGoals(storyboardID)
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("goal_added", string(updatedGoals), "")

	return goal, msg, nil, false
}

// ReviseGoal handles revising a storyboard goal
func (s *Service) ReviseGoal(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var goalObj struct {
		GoalID            string  `json:"goalId"`
		Name              string  `json:"name"`
		DefaultStoryColor *string `json:"defaultStoryColor"`
		Description       *string `json:"description"`
	}
	err := json.Unmarshal([]byte(eventValue), &goalObj)
	if err != nil {
		return nil, nil, err, false
	}
	if goalObj.Description != nil {
		trimmed := strings.TrimSpace(*goalObj.Description)
		if utf8.RuneCountInString(trimmed) > thunderdome.StoryboardGoalDescriptionMaxLength {
			return nil, nil, errors.New("INVALID_GOAL_DESCRIPTION"), false
		}
		goalObj.Description = &trimmed
	}

	goals, err := s.StoryboardService.ReviseGoalName(storyboardID, userID, goalObj.GoalID, goalObj.Name, goalObj.DefaultStoryColor, goalObj.Description)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("goal_revised", string(updatedGoals), "")

	return nil, msg, nil, false
}

// DeleteGoal handles deleting a storyboard goal
func (s *Service) DeleteGoal(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	goals, err := s.StoryboardService.DeleteStoryboardGoal(storyboardID, userID, eventValue)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("goal_deleted", string(updatedGoals), "")

	return nil, msg, nil, false
}

// MoveGoal handles reordering a storyboard goal
func (s *Service) MoveGoal(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var moveGoalInput struct {
		GoalID      string `json:"goalId"`
		PlaceBefore string `json:"placeBefore"`
	}
	err := json.Unmarshal([]byte(eventValue), &moveGoalInput)
	if err != nil {
		return nil, nil, err, false
	}

	err = s.StoryboardService.MoveStoryboardGoal(storyboardID, userID, moveGoalInput.GoalID, moveGoalInput.PlaceBefore)
	if err != nil {
		return nil, nil, err, false
	}

	goals := s.StoryboardService.GetStoryboardGoals(storyboardID)
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("goal_moved", string(updatedGoals), "")

	return nil, msg, nil, false
}

// AddColumn handles adding a column to storyboard goal
func (s *Service) AddColumn(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var columnInput struct {
		GoalID            string  `json:"goalId"`
		Name              string  `json:"name"`
		DefaultStoryColor *string `json:"defaultStoryColor"`
	}
	err := json.Unmarshal([]byte(eventValue), &columnInput)
	if err != nil {
		return nil, nil, err, false
	}

	column, err := s.StoryboardService.CreateStoryboardColumn(storyboardID, columnInput.GoalID, userID, columnInput.Name, columnInput.DefaultStoryColor)
	if err != nil {
		return nil, nil, err, false
	}
	goals := s.StoryboardService.GetStoryboardGoals(storyboardID)
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("column_added", string(updatedGoals), "")

	return column, msg, nil, false
}

// ReviseColumn handles revising a storyboard goal column
func (s *Service) ReviseColumn(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var columnObj struct {
		ColumnID          string  `json:"id"`
		Name              string  `json:"name"`
		DefaultStoryColor *string `json:"defaultStoryColor"`
	}
	err := json.Unmarshal([]byte(eventValue), &columnObj)
	if err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.ReviseStoryboardColumn(storyboardID, userID, columnObj.ColumnID, columnObj.Name, columnObj.DefaultStoryColor)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("column_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// DeleteColumn handles deleting a storyboard goal column
func (s *Service) DeleteColumn(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	goals, err := s.StoryboardService.DeleteStoryboardColumn(storyboardID, userID, eventValue)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_deleted", string(updatedGoals), "")

	return nil, msg, nil, false
}

// DeleteColumns handles deleting multiple storyboard columns at once
func (s *Service) DeleteColumns(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		ColumnIDs []string `json:"columnIds"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}
	if len(rs.ColumnIDs) == 0 {
		return nil, nil, errors.New("NO_COLUMNS_SELECTED"), false
	}

	goals, err := s.StoryboardService.DeleteStoryboardColumns(storyboardID, userID, rs.ColumnIDs)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_deleted", string(updatedGoals), "")

	return nil, msg, nil, false
}

// MoveColumn handles moving a storyboard column between goals
func (s *Service) MoveColumn(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var moveColumnInput struct {
		ColumnID    string `json:"columnId"`
		GoalID      string `json:"goalId"`
		PlaceBefore string `json:"placeBefore"`
	}
	err := json.Unmarshal([]byte(eventValue), &moveColumnInput)
	if err != nil {
		return nil, nil, err, false
	}

	err = s.StoryboardService.MoveStoryboardColumn(storyboardID, userID, moveColumnInput.ColumnID, moveColumnInput.GoalID, moveColumnInput.PlaceBefore)
	if err != nil {
		return nil, nil, err, false
	}

	// send every goal, a move between goals changes the source as well as the destination
	goals := s.StoryboardService.GetStoryboardGoals(storyboardID)
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("column_moved", string(updatedGoals), "")

	return nil, msg, nil, false
}

// ColumnPersonaAdd handles adding a persona to a storyboard goal column
func (s *Service) ColumnPersonaAdd(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		ColumnID  string `json:"column_id"`
		PersonaID string `json:"persona_id"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.ColumnPersonaAdd(storyboardID, rs.ColumnID, rs.PersonaID)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("column_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// ColumnPersonaRemove handles removing a persona from a storyboard goal column
func (s *Service) ColumnPersonaRemove(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		ColumnID  string `json:"column_id"`
		PersonaID string `json:"persona_id"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.ColumnPersonaRemove(storyboardID, rs.ColumnID, rs.PersonaID)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("column_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// AddStory handles adding a story to storyboard
func (s *Service) AddStory(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var ns struct {
		GoalID   string  `json:"goalId"`
		ColumnID string  `json:"columnId"`
		Color    *string `json:"color"`
	}
	err := json.Unmarshal([]byte(eventValue), &ns)
	if err != nil {
		return nil, nil, err, false
	}

	story, err := s.StoryboardService.CreateStoryboardStory(storyboardID, ns.GoalID, ns.ColumnID, userID, ns.Color)
	if err != nil {
		return nil, nil, err, false
	}
	goals := s.StoryboardService.GetStoryboardGoals(storyboardID)
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_added", string(updatedGoals), "")

	return story, msg, nil, false
}

// UpdateStoryName handles revising a storyboard story name
func (s *Service) UpdateStoryName(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	goalObj := make(map[string]string)
	err := json.Unmarshal([]byte(eventValue), &goalObj)
	if err != nil {
		return nil, nil, err, false
	}
	storyID := goalObj["storyId"]
	storyName := goalObj["name"]

	goals, err := s.StoryboardService.ReviseStoryName(storyboardID, userID, storyID, storyName)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// UpdateStoryContent handles revising a storyboard story content
func (s *Service) UpdateStoryContent(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	goalObj := make(map[string]string)
	err := json.Unmarshal([]byte(eventValue), &goalObj)
	if err != nil {
		return nil, nil, err, false
	}
	storyID := goalObj["storyId"]
	storyContent := goalObj["content"]

	goals, err := s.StoryboardService.ReviseStoryContent(storyboardID, userID, storyID, storyContent)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// UpdateStoryColor handles revising a storyboard story color
func (s *Service) UpdateStoryColor(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	goalObj := make(map[string]string)
	err := json.Unmarshal([]byte(eventValue), &goalObj)
	if err != nil {
		return nil, nil, err, false
	}
	storyID := goalObj["storyId"]
	storyColor := goalObj["color"]

	goals, err := s.StoryboardService.ReviseStoryColor(storyboardID, userID, storyID, storyColor)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// UpdateStoryPoints handles revising a storyboard story points
func (s *Service) UpdateStoryPoints(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		StoryID string `json:"storyId"`
		Points  string `json:"points"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.ReviseStoryPoints(storyboardID, userID, rs.StoryID, rs.Points)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// UpdateStoryClosed handles revising a storyboard story closed status
func (s *Service) UpdateStoryClosed(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		StoryID string `json:"storyId"`
		Closed  bool   `json:"closed"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.ReviseStoryClosed(storyboardID, userID, rs.StoryID, rs.Closed)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// UpdateStoryLink handles revising a storyboard story link
func (s *Service) UpdateStoryLink(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	goalObj := make(map[string]string)
	err := json.Unmarshal([]byte(eventValue), &goalObj)
	if err != nil {
		return nil, nil, err, false
	}
	storyID := goalObj["storyId"]
	link := goalObj["link"]

	goals, err := s.StoryboardService.ReviseStoryLink(storyboardID, userID, storyID, link)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// MoveStory handles moving a storyboard story between columns/goals
func (s *Service) MoveStory(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	goalObj := make(map[string]string)
	err := json.Unmarshal([]byte(eventValue), &goalObj)
	if err != nil {
		return nil, nil, err, false
	}
	storyID := goalObj["storyId"]
	goalID := goalObj["goalId"]
	columnID := goalObj["columnId"]
	placeBefore := goalObj["placeBefore"]

	// someone else is mid drag with this story, their drop would be overwritten
	if err := s.claims.Check(storyboardID, "", storyID, userID); err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.MoveStoryboardStory(storyboardID, userID, storyID, goalID, columnID, placeBefore)
	if err != nil {
		return nil, nil, err, false
	}
	s.claims.Release(storyboardID, "", storyID, userID)
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_moved", string(updatedGoals), "")

	return nil, msg, nil, false
}

// DeleteStory handles deleting a storyboard story
func (s *Service) DeleteStory(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	goals, err := s.StoryboardService.DeleteStoryboardStory(storyboardID, userID, eventValue)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_deleted", string(updatedGoals), "")

	return nil, msg, nil, false
}

// DeleteStories handles deleting multiple storyboard stories at once
func (s *Service) DeleteStories(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		StoryIDs []string `json:"storyIds"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}
	if len(rs.StoryIDs) == 0 {
		return nil, nil, errors.New("NO_STORIES_SELECTED"), false
	}

	goals, err := s.StoryboardService.DeleteStoryboardStories(storyboardID, userID, rs.StoryIDs)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_deleted", string(updatedGoals), "")

	return nil, msg, nil, false
}

// AddStoryComment handles adding a storyboard story comment
func (s *Service) AddStoryComment(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		StoryID  string `json:"storyId"`
		Comment  string `json:"comment"`
		ParentID string `json:"parentId"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.AddStoryComment(storyboardID, userID, rs.StoryID, rs.Comment, rs.ParentID)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// EditStoryComment handles editing a storyboard story comment
func (s *Service) EditStoryComment(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		CommentID string `json:"commentId"`
		Comment   string `json:"comment"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.EditStoryComment(storyboardID, userID, rs.CommentID, rs.Comment)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// DeleteStoryComment handles deleting a storyboard story comment
func (s *Service) DeleteStoryComment(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		CommentID string `json:"commentId"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.DeleteStoryComment(storyboardID, userID, rs.CommentID)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// AddPersona handles adding a storyboard persona
func (s *Service) AddPersona(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		Name        string `json:"name"`
		Role        string `json:"role"`
		Description string `json:"description"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	personas, err := s.StoryboardService.AddStoryboardPersona(storyboardID, userID, rs.Name, rs.Role, rs.Description)
	if err != nil {
		return nil, nil, err, false
	}
	updatedPersonas, _ := json.Marshal(personas)
	msg := wshub.CreateSocketEvent("personas_updated", string(updatedPersonas), "")

	return nil, msg, nil, false
}

// UpdatePersona handles updating a storyboard persona
func (s *Service) UpdatePersona(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		PersonaID   string `json:"id"`
		Name        string `json:"name"`
		Role        string `json:"role"`
		Description string `json:"description"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	personas, err := s.StoryboardService.UpdateStoryboardPersona(storyboardID, userID, rs.PersonaID, rs.Name, rs.Role, rs.Description)
	if err != nil {
		return nil, nil, err, false
	}
	updatedPersonas, _ := json.Marshal(personas)
	msg := wshub.CreateSocketEvent("personas_updated", string(updatedPersonas), "")

	return nil, msg, nil, false
}

// DeletePersona handles deleting a storyboard persona
func (s *Service) DeletePersona(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	goals, err := s.StoryboardService.DeleteStoryboardPersona(storyboardID, userID, eventValue)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("personas_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// LoadPersonaTemplate handles adding the personas of a template to a storyboard
func (s *Service) LoadPersonaTemplate(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	personas, err := s.StoryboardService.AddStoryboardPersonasFromTemplate(ctx, storyboardID, eventValue, s.config.SubscriptionsEnabled)
	if err != nil {
		return nil, nil, err, false
	}
	updatedPersonas, _ := json.Marshal(personas)
	msg := wshub.CreateSocketEvent("personas_updated", string(updatedPersonas), "")

	return nil, msg, nil, false
}

// FacilitatorAdd handles adding a storyboard facilitator
func (s *Service) FacilitatorAdd(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		UserID string `json:"userId"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	storyboard, err := s.StoryboardService.StoryboardFacilitatorAdd(storyboardID, rs.UserID)
	if err != nil {
		return nil, nil, err, false
	}
	updatedStoryboard, _ := json.Marshal(storyboard)
	msg := wshub.CreateSocketEvent("storyboard_updated", string(updatedStoryboard), "")

	return nil, msg, nil, false
}

// FacilitatorRemove handles removing a storyboard facilitator
func (s *Service) FacilitatorRemove(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		UserID string `json:"userId"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	storyboard, err := s.StoryboardService.StoryboardFacilitatorRemove(storyboardID, rs.UserID)
	if err != nil {
		return nil, nil, err, false
	}
	updatedStoryboard, _ := json.Marshal(storyboard)
	msg := wshub.CreateSocketEvent("storyboard_updated", string(updatedStoryboard), "")

	return nil, msg, nil, false
}

// FacilitatorSelf handles self-promoting a user to a facilitator
func (s *Service) FacilitatorSelf(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	facilitatorCode, err := s.StoryboardService.GetStoryboardFacilitatorCode(storyboardID)
	if err != nil {
		return nil, nil, err, false
	}

	if eventValue == facilitatorCode {
		storyboard, err := s.StoryboardService.StoryboardFacilitatorAdd(storyboardID, userID)
		if err != nil {
			return nil, nil, err, false
		}
		updatedStoryboard, _ := json.Marshal(storyboard)

		msg := wshub.CreateSocketEvent("storyboard_updated", string(updatedStoryboard), "")

		return nil, msg, nil, false
	} else {
		return nil, nil, errors.New("INCORRECT_FACILITATOR_CODE"), false
	}
}

// ReviseColorLegend handles revising a storyboard color legend
func (s *Service) ReviseColorLegend(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	storyboard, err := s.StoryboardService.StoryboardReviseColorLegend(storyboardID, userID, eventValue)
	if err != nil {
		return nil, nil, err, false
	}
	updatedStoryboard, _ := json.Marshal(storyboard)
	msg := wshub.CreateSocketEvent("storyboard_updated", string(updatedStoryboard), "")

	return nil, msg, nil, false
}

// EditStoryboard handles editing the storyboard settings
func (s *Service) EditStoryboard(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rb struct {
		Name            string `json:"storyboardName"`
		JoinCode        string `json:"joinCode"`
		FacilitatorCode string `json:"facilitatorCode"`
		// omitted leaves the point scale unchanged, empty removes it
		EstimationScaleID *string                      `json:"estimationScaleId,omitempty"`
		EstimationScale   *thunderdome.EstimationScale `json:"estimationScale,omitempty"`
	}
	err := json.Unmarshal([]byte(eventValue), &rb)
	if err != nil {
		return nil, nil, err, false
	}

	// never trust a client supplied scale, it is only sent back to clients after being looked up
	rb.EstimationScale = nil
	if rb.EstimationScaleID != nil && *rb.EstimationScaleID != "" {
		scales, err := s.StoryboardService.GetStoryboardEstimationScales(ctx, storyboardID, s.config.SubscriptionsEnabled)
		if err != nil {
			return nil, nil, err, false
		}
		i := slices.IndexFunc(scales, func(es *thunderdome.EstimationScale) bool { return es.ID == *rb.EstimationScaleID })
		if i == -1 {
			return nil, nil, thunderdome.ErrStoryboardEstimationScaleNotFound, false
		}
		rb.EstimationScale = scales[i]
	}

	err = s.StoryboardService.EditStoryboard(
		storyboardID,
		rb.Name,
		rb.JoinCode,
		rb.FacilitatorCode,
		rb.EstimationScaleID,
	)
	if err != nil {
		return nil, nil, err, false
	}

	// this is broadcast to every participant, only facilitators may know the code
	rb.FacilitatorCode = ""

	updatedStoryboard, _ := json.Marshal(rb)
	msg := wshub.CreateSocketEvent("storyboard_edited", string(updatedStoryboard), "")

	return nil, msg, nil, false
}

// Delete handles deleting the storyboard
func (s *Service) Delete(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	err := s.StoryboardService.DeleteStoryboard(storyboardID, userID)
	if err != nil {
		return nil, nil, err, false
	}
	msg := wshub.CreateSocketEvent("storyboard_conceded", "", "")

	return nil, msg, nil, false
}

// Abandon handles setting abandoned true so storyboard doesn't show up in users storyboard list, then leaves storyboard
func (s *Service) Abandon(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	_, err := s.StoryboardService.AbandonStoryboard(storyboardID, userID)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, nil, errors.New("ABANDONED_STORYBOARD"), true
}

// UpdateStoryStatus handles revising a storyboard story status
func (s *Service) UpdateStoryStatus(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		StoryID  string `json:"storyId"`
		Status   string `json:"status"`
		StatusID string `json:"statusId"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	var goals []*thunderdome.StoryboardGoal
	if rs.StatusID != "" {
		goals, err = s.StoryboardService.ReviseStoryProjectStatus(ctx, storyboardID, userID, rs.StoryID, rs.StatusID)
	} else {
		goals, err = s.StoryboardService.ReviseStoryStatus(storyboardID, userID, rs.StoryID, rs.Status)
	}
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// releasesUpdated is the message that gives everyone a storyboard's releases
func releasesUpdated(releases []*thunderdome.StoryboardRelease) []byte {
	updatedReleases, _ := json.Marshal(releases)

	return wshub.CreateSocketEvent("releases_updated", string(updatedReleases), "")
}

// AddRelease handles adding a release to a storyboard
func (s *Service) AddRelease(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		TargetDate  string `json:"targetDate"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	release, err := s.StoryboardService.CreateStoryboardRelease(ctx, storyboardID, userID, input.Name, input.Description, input.TargetDate)
	if err != nil {
		return nil, nil, err, false
	}
	releases, err := s.StoryboardService.GetStoryboardReleases(ctx, storyboardID)
	if err != nil {
		return nil, nil, err, false
	}

	return release, releasesUpdated(releases), nil, false
}

// ReviseRelease handles revising a storyboard release
func (s *Service) ReviseRelease(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		ReleaseID   string `json:"releaseId"`
		Name        string `json:"name"`
		Description string `json:"description"`
		TargetDate  string `json:"targetDate"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	releases, err := s.StoryboardService.ReviseStoryboardRelease(ctx, storyboardID, userID, input.ReleaseID, input.Name, input.Description, input.TargetDate)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, releasesUpdated(releases), nil, false
}

// DeleteRelease handles deleting a storyboard release, whose stories are returned to unscheduled
func (s *Service) DeleteRelease(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	releases, goals, err := s.StoryboardService.DeleteStoryboardRelease(ctx, storyboardID, userID, eventValue)
	if err != nil {
		return nil, nil, err, false
	}
	// the stories of the release changed with it
	updated, _ := json.Marshal(map[string]any{"releases": releases, "goals": goals})

	return nil, wshub.CreateSocketEvent("release_deleted", string(updated), ""), nil, false
}

// MoveRelease handles reordering a storyboard release
func (s *Service) MoveRelease(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		ReleaseID   string `json:"releaseId"`
		PlaceBefore string `json:"placeBefore"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	releases, err := s.StoryboardService.MoveStoryboardRelease(ctx, storyboardID, userID, input.ReleaseID, input.PlaceBefore)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, releasesUpdated(releases), nil, false
}

// AssignStoryRelease handles scheduling a story into a release, or back to unscheduled with an empty release
func (s *Service) AssignStoryRelease(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		StoryID   string `json:"storyId"`
		ReleaseID string `json:"releaseId"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	if err := s.claims.Check(storyboardID, "", input.StoryID, userID); err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.AssignStoryRelease(ctx, storyboardID, userID, input.StoryID, input.ReleaseID)
	if err != nil {
		return nil, nil, err, false
	}
	s.claims.Release(storyboardID, "", input.StoryID, userID)
	updatedGoals, _ := json.Marshal(goals)

	return nil, wshub.CreateSocketEvent("story_updated", string(updatedGoals), ""), nil, false
}

// BulkUpdateStories handles changing the color, status or release of many storyboard stories at once
func (s *Service) BulkUpdateStories(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var update thunderdome.StoryboardStoryBulkUpdate
	if err := json.Unmarshal([]byte(eventValue), &update); err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.BulkReviseStories(ctx, storyboardID, userID, update)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// StoryCommentReactionAdd handles adding the user's reaction to a storyboard story comment
func (s *Service) StoryCommentReactionAdd(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		CommentID string `json:"commentId"`
		Reaction  string `json:"reaction"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.StoryCommentReactionAdd(storyboardID, rs.CommentID, userID, rs.Reaction)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}

// StoryCommentReactionDelete handles removing the user's own reaction from a storyboard story comment
func (s *Service) StoryCommentReactionDelete(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var rs struct {
		ReactionID string `json:"reactionId"`
	}
	err := json.Unmarshal([]byte(eventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.StoryCommentReactionDelete(storyboardID, userID, rs.ReactionID)
	if err != nil {
		return nil, nil, err, false
	}
	updatedGoals, _ := json.Marshal(goals)
	msg := wshub.CreateSocketEvent("story_updated", string(updatedGoals), "")

	return nil, msg, nil, false
}
