package http

import (
	"context"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The access checks live in access, these names serve the handlers and routes still in this package

// guard checks access with this service's data services. Not inlined, so that each route doesn't copy it.
//
//go:noinline
func (s *Service) guard() *access.Guard {
	g := &access.Guard{
		Logger:         s.Logger,
		Cookies:        s.Cookie,
		APIKeys:        s.ApiKeyDataSvc,
		Sessions:       s.AuthDataSvc,
		Users:          s.UserDataSvc,
		Organizations:  s.OrganizationDataSvc,
		Teams:          s.TeamDataSvc,
		Projects:       s.ProjectDataSvc,
		Subscriptions:  s.SubscriptionDataSvc,
		Retros:         s.RetroDataSvc,
		Storyboards:    s.StoryboardDataSvc,
		ProjectFailure: s.projectFailure,
	}
	if s.Config != nil {
		g.Options = access.Options{
			ExternalAPIEnabled:        s.Config.ExternalAPIEnabled,
			ExternalAPIVerifyRequired: s.Config.ExternalAPIVerifyRequired,
			SubscriptionsEnabled:      s.Config.SubscriptionsEnabled,
		}
	}

	return g
}

func (s *Service) userOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().UserOnly(h)
}

func (s *Service) signedInOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().SignedInOnly(h)
}

func (s *Service) entityUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().EntityUserOnly(h)
}

func (s *Service) registeredUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().RegisteredUserOnly(h)
}

func (s *Service) adminOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().AdminOnly(h)
}

func (s *Service) verifiedUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().VerifiedUserOnly(h)
}

func (s *Service) subscribedEntityUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().SubscribedEntityUserOnly(h)
}

func (s *Service) subscribedUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().SubscribedUserOnly(h)
}

func (s *Service) orgUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().OrgUserOnly(h)
}

func (s *Service) orgAdminOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().OrgAdminOnly(h)
}

func (s *Service) departmentUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().DepartmentUserOnly(h)
}

func (s *Service) departmentAdminOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().DepartmentAdminOnly(h)
}

func (s *Service) teamUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().TeamUserOnly(h)
}

func (s *Service) teamAdminOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().TeamAdminOnly(h)
}

func (s *Service) subscribedOrgOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().SubscribedOrgOnly(h)
}

func (s *Service) subscribedTeamOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().SubscribedTeamOnly(h)
}

func (s *Service) projectUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().ProjectUserOnly(h)
}

func (s *Service) projectReaderOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().ProjectReaderOnly(h)
}

func (s *Service) projectAdminOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().ProjectAdminOnly(h)
}

func (s *Service) projectAdminOnlyAnyState(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().ProjectAdminOnlyAnyState(h)
}

func (s *Service) storyboardUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().StoryboardUserOnly(h)
}

func (s *Service) retroUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.guard().RetroUserOnly(h)
}

func (s *Service) confirmProjectAccess(w http.ResponseWriter, r *http.Request, projectIDs []string) bool {
	return s.guard().ConfirmProjectAccess(w, r, projectIDs)
}

func (s *Service) confirmProjectSubscribed(w http.ResponseWriter, r *http.Request, projectID string) bool {
	return s.guard().ConfirmProjectSubscribed(w, r, projectID)
}

func (s *Service) projectIsPaid(ctx context.Context, projectID string) (bool, error) {
	return s.guard().ProjectIsPaid(ctx, projectID)
}

func (s *Service) confirmSessionParticipant(ctx context.Context, sessionType thunderdome.SessionType,
	sessionID string, userID string,
) error {
	return s.guard().ConfirmSessionParticipant(ctx, sessionType, sessionID, userID)
}

func (s *Service) sessionParticipantCheck(sessionType thunderdome.SessionType,
) func(ctx context.Context, sessionID string, userID string) error {
	return s.guard().SessionParticipantCheck(sessionType)
}

func (s *Service) confirmParticipantRequest(w http.ResponseWriter, r *http.Request,
	sessionType thunderdome.SessionType, sessionID string,
) bool {
	return s.guard().ConfirmParticipantRequest(w, r, sessionType, sessionID)
}

func (s *Service) confirmSessionReader(w http.ResponseWriter, r *http.Request,
	sessionType thunderdome.SessionType, sessionID string,
) bool {
	return s.guard().ConfirmSessionReader(w, r, sessionType, sessionID)
}

func (s *Service) isProjectAdmin(r *http.Request) bool { return access.IsProjectAdmin(r) }

func isReadRequest(r *http.Request) bool { return access.IsReadRequest(r) }

func requestIsGlobalAdmin(r *http.Request) bool { return access.IsGlobalAdmin(r) }

func isTeamUserOrAnAdmin(r *http.Request) bool { return access.IsTeamUserOrAnAdmin(r) }

func withDelegatedUser(ctx context.Context, user *thunderdome.User) context.Context {
	return access.WithDelegatedUser(ctx, user)
}
