package retro

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

	"go.uber.org/zap"
)

// ServeWs handles websocket requests from the peer.
func (s *Service) ServeWs() http.HandlerFunc {
	return wshub.JoinHandler(s.hub, "retroId", s.identity(), wshub.Game[*thunderdome.Retro]{
		Name: "retro", NotFound: "retro not found", DuplicateError: "DUPLICATE_RETRO_USER",
		JoinCodeEvent: "auth_retro",
		Open: func(roomID string, user *thunderdome.User) (*thunderdome.Retro, string, error) {
			retro, err := s.RetroService.RetroGetByID(roomID, user.ID)
			if err != nil {
				return nil, "", err
			}

			return retro, retro.JoinCode, nil
		},
		ActiveStatus: s.RetroService.GetRetroUserActiveStatus,
		Enter:        s.enter,
	})
}

// enter adds the user to the retro and gives what they and the others are told of it
func (s *Service) enter(ctx context.Context, retro *thunderdome.Retro, roomID string, user *thunderdome.User,
	watching bool,
) (string, string) {
	var updatedUsers []byte
	if !watching {
		users, _ := s.RetroService.RetroAddUser(roomID, user.ID)
		updatedUsers, _ = json.Marshal(users)

		// retro was loaded before this user was marked active, send the current user list
		retro.Users = users
	}

	tagOptions, tagErr := s.RetroService.GetRetroTagOptions(ctx, roomID, s.config.SubscriptionsEnabled)
	if tagErr != nil {
		// presets are a convenience, custom tags still work without them
		s.logger.Ctx(ctx).Error("error getting retro tag options", zap.Error(tagErr),
			zap.String("retro_id", roomID), zap.String("session_user_id", user.ID))
		tagOptions = make([]string, 0)
	}
	retro.TagOptions = tagOptions

	moderates, modErr := s.RetroService.CanModerateComments(ctx, roomID, user.ID)
	if modErr != nil {
		// without it only their own comments offer to be changed, which the server enforces anyway
		s.logger.Ctx(ctx).Error("error checking retro comment moderator", zap.Error(modErr),
			zap.String("retro_id", roomID), zap.String("session_user_id", user.ID))
	}
	retro.CanModerateComments = moderates

	// what this retro keeps from its people is kept from this one too
	view := retro.View()
	s.views.set(roomID, view)
	init, _ := json.Marshal(view.RedactRetro(retro, user.ID))

	return string(init), string(updatedUsers)
}

func (s *Service) RetreatUser(roomID string, userID string) string {
	users := s.RetroService.RetroRetreatUser(roomID, userID)
	updatedUsers, _ := json.Marshal(users)

	return string(updatedUsers)
}

// APIEvent handles api driven events into the retro (if active)
func (s *Service) APIEvent(ctx context.Context, retroID string, userID, eventType string, eventValue string) (any, error) {
	return s.hub.ProcessAPIEventHandler(ctx, userID, retroID, eventType, eventValue)
}
