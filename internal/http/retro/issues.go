package retro

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"

// IssueLinksChanged tells everyone in the retro to read its issues again
func (s *Service) IssueLinksChanged(retroID string) {
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("issue_links_changed", "", ""), Room: retroID})
}
