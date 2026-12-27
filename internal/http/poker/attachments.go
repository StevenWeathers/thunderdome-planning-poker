package poker

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"

// AttachmentsChanged tells everyone in the game to read their stories' attachments again. Each reads their own, as what
// is listed depends on what they can open.
func (s *Service) AttachmentsChanged(gameID string) {
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("attachments_changed", "", ""), Room: gameID})
}
