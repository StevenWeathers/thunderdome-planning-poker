package poker

import (
	"context"
	"encoding/json"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type votingDeadlineEvent struct {
	Deadline *time.Time `json:"deadline"`
}

type votingPhaseEvent struct {
	AsyncPhase     *string              `json:"asyncPhase"`
	VotingDeadline *time.Time           `json:"votingDeadline"`
	VotingLocked   bool                 `json:"votingLocked"`
	ActiveStoryID  string               `json:"activePlanId"`
	Stories        []*thunderdome.Story `json:"plans"`
}

// AsyncVotingStart handles opening an async game for voting, either from setup or again from review
func (s *Service) AsyncVotingStart(ctx context.Context, pokerID string, userID string, eventValue string) (any, []byte, error, bool) {
	var p votingDeadlineEvent
	if err := json.Unmarshal([]byte(eventValue), &p); err != nil {
		return nil, nil, err, false
	}
	if err := s.PokerService.OpenAsyncVoting(ctx, pokerID, p.Deadline); err != nil {
		return nil, nil, err, false
	}

	return s.votingPhaseUpdated(pokerID)
}

// AsyncVotingEnd handles closing async voting, which moves the game to review
func (s *Service) AsyncVotingEnd(ctx context.Context, pokerID string, userID string, eventValue string) (any, []byte, error, bool) {
	if err := s.PokerService.CloseAsyncVoting(ctx, pokerID); err != nil {
		return nil, nil, err, false
	}

	return s.votingPhaseUpdated(pokerID)
}

// VotingDeadlineUpdate handles changing or removing the deadline while async voting is open
func (s *Service) VotingDeadlineUpdate(ctx context.Context, pokerID string, userID string, eventValue string) (any, []byte, error, bool) {
	var p votingDeadlineEvent
	if err := json.Unmarshal([]byte(eventValue), &p); err != nil {
		return nil, nil, err, false
	}
	if err := s.PokerService.UpdateVotingDeadline(ctx, pokerID, p.Deadline); err != nil {
		return nil, nil, err, false
	}

	return s.votingPhaseUpdated(pokerID)
}

// votingPhaseUpdated builds the broadcast of the game's phase and stories, read without a user ID so that
// no one's hidden votes are included
func (s *Service) votingPhaseUpdated(pokerID string) (any, []byte, error, bool) {
	game, err := s.PokerService.GetGameByID(pokerID, "")
	if err != nil {
		return nil, nil, err, false
	}
	value, err := json.Marshal(votingPhaseEvent{
		AsyncPhase:     game.AsyncPhase,
		VotingDeadline: game.VotingDeadline,
		VotingLocked:   game.VotingLocked,
		ActiveStoryID:  game.ActiveStoryID,
		Stories:        game.Stories,
	})
	if err != nil {
		return nil, nil, err, false
	}

	return nil, wshub.CreateSocketEvent("voting_phase_updated", string(value), ""), nil, false
}
