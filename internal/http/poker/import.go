package poker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Importing is deliberately not a websocket event: anything sent over the socket is what the sender typed, and a
// story's recorded source must be an issue the server fetched.

// CanAddStories returns an error unless the user may add stories to the game, for checking before another tool is called
func (s *Service) CanAddStories(ctx context.Context, pokerID string, userID string) error {
	if err := s.PokerService.ConfirmFacilitator(pokerID, userID); err != nil {
		return err
	}

	return s.hub.ConfirmParticipant(ctx, pokerID, userID)
}

// AddImportedStories adds stories of fetched issues and shows them to everyone in the game
func (s *Service) AddImportedStories(ctx context.Context, pokerID string, userID string,
	stories []thunderdome.ImportedStory,
) error {
	if err := s.CanAddStories(ctx, pokerID, userID); err != nil {
		return err
	}
	if err := s.PokerService.AddImportedStories(ctx, pokerID, userID, stories); err != nil {
		return err
	}
	// everyone receives these, so no one's hidden votes are included
	updated, err := json.Marshal(s.PokerService.GetStories(pokerID, ""))
	if err != nil {
		return fmt.Errorf("marshal imported stories error: %w", err)
	}
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("plan_added", string(updated), ""), Room: pokerID})

	return nil
}
