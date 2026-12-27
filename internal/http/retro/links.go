package retro

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"

// LinksChanged tells everyone in the retro to read its links again. Each reads their own, as what is
// listed depends on what they can open.
func (s *Service) LinksChanged(retroID string) {
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("links_changed", "", ""), Room: retroID})
}
