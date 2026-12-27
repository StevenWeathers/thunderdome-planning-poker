package poker

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"

// LinksChanged tells everyone in the game to read their stories' links again. Each reads their own, as what
// is listed depends on what they can open.
func (s *Service) LinksChanged(gameID string) {
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("links_changed", "", ""), Room: gameID})
}
