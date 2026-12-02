package retro

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"

// IssueLinksChanged tells everyone in the retro to read its issues again
func (s *Service) IssueLinksChanged(retroID string) {
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("issue_links_changed", "", ""), Room: retroID})
}

// SessionWorkItemsChanged tells everyone in the retro to read its work items again
func (s *Service) SessionWorkItemsChanged(sessionID string) {
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("session_work_items_changed", "", ""), Room: sessionID})
}
