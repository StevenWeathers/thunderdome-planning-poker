package storyboard

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"

// AttachmentsChanged tells everyone in the storyboard to read its attachments again. Each reads their own, as what is
// listed depends on what they can open.
func (s *Service) AttachmentsChanged(storyboardID string) {
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("attachments_changed", "", ""), Room: storyboardID})
}
