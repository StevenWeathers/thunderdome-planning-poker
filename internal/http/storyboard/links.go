package storyboard

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"

// LinksChanged tells everyone in the storyboard to read its links again. Each reads their own, as what is
// listed depends on what they can open.
func (s *Service) LinksChanged(storyboardID string) {
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("links_changed", "", ""), Room: storyboardID})
}
