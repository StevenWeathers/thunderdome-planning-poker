package storyboard

import (
	"encoding/json"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
)

// IssueLinksChanged tells everyone in the storyboard to read its issues again
func (s *Service) IssueLinksChanged(storyboardID string) {
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("issue_links_changed", "", ""), Room: storyboardID})
}

// SessionWorkItemsChanged tells everyone in the storyboard to read its work items again
func (s *Service) SessionWorkItemsChanged(sessionID string) {
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("session_work_items_changed", "", ""), Room: sessionID})
}

// StoryPointsChanged shows everyone in the storyboard the stories as they now are, after points were written to them
// from a game
func (s *Service) StoryPointsChanged(storyboardID string) {
	goals, err := json.Marshal(s.StoryboardService.GetStoryboardGoals(storyboardID))
	if err != nil {
		s.logger.Error("marshal storyboard goals error", zap.Error(err), zap.String("storyboard_id", storyboardID))
		return
	}
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("story_updated", string(goals), ""), Room: storyboardID})
}
