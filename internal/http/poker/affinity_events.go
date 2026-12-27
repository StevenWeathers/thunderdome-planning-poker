package poker

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// claimCard is the kind of thing claimed while someone moves a card
const claimCard = "card"

type affinityPhaseValue struct {
	AffinityPhase     *string              `json:"affinityPhase"`
	AffinityConfirmed bool                 `json:"affinityConfirmed"`
	Plans             []*thunderdome.Story `json:"plans"`
}

// affinityEvent tells everyone the phase of an affinity game and its stories
func (s *Service) affinityEvent(pokerID string) ([]byte, error) {
	game, err := s.PokerService.GetGameByID(pokerID, "")
	if err != nil {
		return nil, err
	}

	value, err := json.Marshal(affinityPhaseValue{
		AffinityPhase: game.AffinityPhase, AffinityConfirmed: game.AffinityConfirmed, Plans: game.Stories,
	})
	if err != nil {
		return nil, err
	}

	return wshub.CreateSocketEvent("affinity_updated", string(value), ""), nil
}

// confirmedCards is the board of an affinity game that has been confirmed, or nil for any other game
func (s *Service) confirmedCards(ctx context.Context, pokerID string) []byte {
	game, err := s.PokerService.GetGameByID(pokerID, "")
	if err == nil && !game.AffinityConfirmed {
		return nil
	}
	var msg []byte
	if err == nil {
		msg, err = s.affinityEvent(pokerID)
	}
	if err != nil {
		s.logger.Ctx(ctx).Error("ended affinity board error", zap.Error(err), zap.String("poker_id", pokerID))
		return nil
	}

	return msg
}

// AffinityPhase handles the facilitator moving an affinity game on to sorting or review
func (s *Service) AffinityPhase(ctx context.Context, pokerID string, userID string, eventValue string) (any, []byte, error, bool) {
	var p struct {
		Phase string `json:"phase"`
	}
	if err := json.Unmarshal([]byte(eventValue), &p); err != nil {
		return nil, nil, err, false
	}

	if err := s.PokerService.SetAffinityPhase(ctx, pokerID, p.Phase); err != nil {
		return nil, nil, err, false
	}

	msg, err := s.affinityEvent(pokerID)
	return nil, msg, err, false
}

// AffinityConfirm handles the facilitator pointing every story from its column, and sends the estimates on
func (s *Service) AffinityConfirm(ctx context.Context, pokerID string, userID string, eventValue string) (any, []byte, error, bool) {
	estimates, err := s.PokerService.ConfirmAffinityEstimates(ctx, pokerID)
	if err != nil {
		return nil, nil, err, false
	}
	s.sendEstimates(context.WithoutCancel(ctx), pokerID, userID, estimates)

	msg, err := s.affinityEvent(pokerID)
	return nil, msg, err, false
}

// sendEstimates does for a whole board what finalizing does for one story, telling each storyboard only once
func (s *Service) sendEstimates(ctx context.Context, pokerID string, userID string, estimates []thunderdome.AffinityEstimate) {
	var storyboards []string
	for _, estimate := range estimates {
		s.applyEstimate(ctx, estimate.StoryID, userID, estimate.Points)
		s.pushEstimate(ctx, pokerID, userID, estimate.StoryID)

		storyboardID := s.writeStoryboardEstimate(ctx, estimate.StoryID, userID, estimate.Points)
		if storyboardID != "" && !slices.Contains(storyboards, storyboardID) {
			storyboards = append(storyboards, storyboardID)
		}
	}
	for _, storyboardID := range storyboards {
		s.storyboardChanged(storyboardID)
	}
}

// cardValue reads a card event and checks it names a card
func cardValue(eventValue string) (storyID string, column string, err error) {
	var p struct {
		StoryID string `json:"planId"`
		Column  string `json:"column"`
	}
	if err := json.Unmarshal([]byte(eventValue), &p); err != nil {
		return "", "", err
	}
	if uuid.Validate(p.StoryID) != nil {
		return "", "", errors.New("INVALID_ID")
	}

	return p.StoryID, p.Column, nil
}

// cardEvent says what happened to a card, without naming who when userID is empty
func cardEvent(event string, storyID string, userID string) []byte {
	value, _ := json.Marshal(map[string]string{"planId": storyID})

	return wshub.CreateSocketEvent(event, string(value), userID)
}

// CardHold claims a card while someone moves it. Clients send it again every few seconds until they let go.
func (s *Service) CardHold(ctx context.Context, pokerID string, userID string, eventValue string) (any, []byte, error, bool) {
	storyID, _, err := cardValue(eventValue)
	if err != nil {
		return nil, nil, err, false
	}
	hideIdentity, err := s.PokerService.CheckAffinityMove(ctx, pokerID, userID, storyID)
	if err != nil {
		return nil, nil, err, false
	}
	if err := s.cards.Claim(pokerID, claimCard, storyID, userID); err != nil {
		return nil, nil, err, false
	}

	if hideIdentity {
		userID = ""
	}

	return nil, cardEvent("card_held", storyID, userID), nil, false
}

// CardRelease lets go of a card without moving it
func (s *Service) CardRelease(ctx context.Context, pokerID string, userID string, eventValue string) (any, []byte, error, bool) {
	storyID, _, err := cardValue(eventValue)
	if err != nil {
		return nil, nil, err, false
	}
	if !s.cards.Release(pokerID, claimCard, storyID, userID) {
		return nil, nil, nil, false
	}
	// only the holder can let go, so who did doesn't need saying
	return nil, cardEvent("card_released", storyID, ""), nil, false
}

// CardMove puts a card in a column, or back among the unsized, and lets go of it
func (s *Service) CardMove(ctx context.Context, pokerID string, userID string, eventValue string) (any, []byte, error, bool) {
	storyID, column, err := cardValue(eventValue)
	if err != nil {
		return nil, nil, err, false
	}
	if err := s.cards.Check(pokerID, claimCard, storyID, userID); err != nil {
		return nil, nil, err, false
	}
	card, err := s.PokerService.MoveAffinityCard(ctx, pokerID, userID, storyID, column)
	if err != nil {
		return nil, nil, err, false
	}
	s.cards.Release(pokerID, claimCard, storyID, userID)

	value, err := json.Marshal(card)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, wshub.CreateSocketEvent("card_moved", string(value), card.MovedBy), nil, false
}
