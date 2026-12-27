package poker

import (
	"cmp"
	"context"
	"encoding/json"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ServeBattleWs handles websocket requests from the peer.
func (s *Service) ServeBattleWs() http.HandlerFunc {
	return wshub.JoinHandler(s.hub, "battleId", s.identity(), wshub.Game[*thunderdome.Poker]{
		Name: "poker", NotFound: "poker game not found", DuplicateError: "DUPLICATE_BATTLE_USER",
		JoinCodeEvent: "auth_game",
		Open: func(roomID string, user *thunderdome.User) (*thunderdome.Poker, string, error) {
			battle, err := s.PokerService.GetGameByID(roomID, user.ID)
			if err != nil {
				return nil, "", err
			}

			return battle, battle.JoinCode, nil
		},
		ActiveStatus: s.PokerService.GetUserActiveStatus,
		Enter: func(ctx context.Context, battle *thunderdome.Poker, roomID string, user *thunderdome.User, watching bool) (string, string) {
			var users []*thunderdome.PokerUser
			if !watching {
				users, _ = s.PokerService.AddUser(roomID, user.ID)
				if battle.VotingMode == thunderdome.PokerVotingModeAffinity {
					battle.AffinityTurn = cmp.Or(s.broadcastTurn(ctx, roomID), battle.AffinityTurn)
				}
			}
			updatedUsers, _ := json.Marshal(users)
			init, _ := json.Marshal(battle)

			return string(init), string(updatedUsers)
		},
	})
}

func (s *Service) RetreatUser(roomID string, userID string) string {
	users := s.PokerService.RetreatUser(roomID, userID)
	s.broadcastTurn(context.Background(), roomID)
	updatedUsers, _ := json.Marshal(users)

	return string(updatedUsers)
}

// APIEvent handles api driven events into the Planning Poker game (if active)
func (s *Service) APIEvent(ctx context.Context, pokerID string, userID, eventType string, eventValue string) (any, error) {
	return s.hub.ProcessAPIEventHandler(ctx, userID, pokerID, eventType, eventValue)
}
