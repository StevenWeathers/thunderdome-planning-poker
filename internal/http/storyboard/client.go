package storyboard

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
	return wshub.JoinHandler(s.hub, "storyboardId", s.identity(), wshub.Game[*thunderdome.Storyboard]{
		Name: "storyboard", NotFound: "storyboard not found", DuplicateError: "DUPLICATE_STORYBOARD_USER",
		JoinCodeEvent: "auth_storyboard",
		Open: func(roomID string, user *thunderdome.User) (*thunderdome.Storyboard, string, error) {
			storyboard, err := s.StoryboardService.GetStoryboardByID(roomID, user.ID)
			if err != nil {
				return nil, "", err
			}

			return storyboard, storyboard.JoinCode, nil
		},
		ActiveStatus: s.StoryboardService.GetStoryboardUserActiveStatus,
		Enter:        s.enter,
	})
}

// enter adds the user to the storyboard and gives what they and the others are told of it
func (s *Service) enter(ctx context.Context, storyboard *thunderdome.Storyboard, roomID string,
	user *thunderdome.User, watching bool,
) (string, string) {
	var updatedUsers []byte
	if !watching {
		users, _ := s.StoryboardService.AddUserToStoryboard(roomID, user.ID)
		updatedUsers, _ = json.Marshal(users)
	}

	s.remember(roomID, storyboard.Workshop)

	moderates, modErr := s.StoryboardService.CanModerateComments(ctx, roomID, user.ID)
	if modErr != nil {
		// without it only their own comments offer to be changed, which the server enforces anyway
		s.logger.Ctx(ctx).Error("error checking storyboard comment moderator", zap.Error(modErr),
			zap.String("storyboard_id", roomID), zap.String("session_user_id", user.ID))
	}
	storyboard.CanModerateComments = moderates
	init, _ := json.Marshal(storyboard)

	return string(init), string(updatedUsers)
}

func (s *Service) RetreatUser(roomID string, userID string) string {
	Users := s.StoryboardService.RetreatStoryboardUser(roomID, userID)
	UpdatedUsers, _ := json.Marshal(Users)

	return string(UpdatedUsers)
}

// APIEvent handles api driven events into the storyboard (if active)
func (s *Service) APIEvent(ctx context.Context, storyboardID string, userID, eventType string, eventValue string) (any, error) {
	return s.hub.ProcessAPIEventHandler(ctx, userID, storyboardID, eventType, eventValue)
}
