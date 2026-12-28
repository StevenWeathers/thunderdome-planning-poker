package http

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/sprintreview"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/sprintreviewapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// SprintReviewDataSvc keeps Sprint Reviews
type SprintReviewDataSvc interface {
	sprintreview.DataSvc
	sprintreviewapi.DataSvc
}

// newSprintReviews makes the websocket service of Sprint Reviews
func (s *Service) newSprintReviews(transport wshub.Transport) *sprintreview.Service {
	return sprintreview.New(sprintreview.Config{
		Transport:          transport,
		ConfirmParticipant: s.sessionParticipantCheck(thunderdome.SessionTypeSprintReview),
		IsDisabled: func(ctx context.Context, reviewID string, userID string) (bool, error) {
			scope, err := s.TeamDataSvc.ViewerSessionScope(ctx, thunderdome.SessionTypeSprintReview, reviewID, userID)
			if err != nil || scope == nil {
				return false, err
			}

			return scope.Disabled, nil
		},
	}, s.Logger, s.Cookie.ValidateSessionCookie, s.Cookie.ValidateUserCookie, s.UserDataSvc, s.AuthDataSvc,
		s.SprintReviewDataSvc, s.Email)
}

// sprintReviewAPI serves the REST API of Sprint Reviews
func (s *Service) sprintReviewAPI(live *sprintreview.Service) *sprintreviewapi.Service {
	return &sprintreviewapi.Service{
		Guard:        s.guard(),
		Logger:       s.Logger,
		RequireTeams: s.Config.RequireTeams,
		Data:         s.SprintReviewDataSvc,
		Live:         live,
	}
}
