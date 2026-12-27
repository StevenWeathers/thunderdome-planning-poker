package retro

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"

// AttachmentsChanged tells everyone in the retro to read its attachments again. Each reads their own, as what is
// listed depends on what they can open.
func (s *Service) AttachmentsChanged(retroID string) {
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("attachments_changed", "", ""), Room: retroID})
}
