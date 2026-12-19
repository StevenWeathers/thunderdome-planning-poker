package http

import (
	"context"
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// isReadRequest reports whether the request only reads
func isReadRequest(r *http.Request) bool {
	return r.Method == http.MethodGet || r.Method == http.MethodHead
}

// invitedParentRole is the role someone accepting an invite is given in the organization and department above it.
// Viewers stay viewers there, so that the invite doesn't let them take part in anything.
func invitedParentRole(invitedRole string) string {
	if invitedRole == thunderdome.EntityViewerUserType {
		return thunderdome.EntityViewerUserType
	}

	return thunderdome.EntityMemberUserType
}

// confirmSessionParticipant returns thunderdome.ErrViewerReadOnly when the user may only watch the session: they are
// a viewer of its team or of a project it belongs to, and nothing else about it lets them take part, or they are
// disabled where it belongs. A disabled user can't even watch a session with a join code, which is
// thunderdome.ErrMemberDisabled.
func (s *Service) confirmSessionParticipant(ctx context.Context, sessionType thunderdome.SessionType,
	sessionID string, userID string,
) error {
	scope, err := s.TeamDataSvc.ViewerSessionScope(ctx, sessionType, sessionID, userID)
	if err != nil || scope == nil {
		return err
	}

	if scope.Disabled {
		if scope.Private {
			return thunderdome.ErrMemberDisabled
		}
		return thunderdome.ErrViewerReadOnly
	}

	viewer := false

	if scope.TeamID != "" {
		roles, err := s.TeamDataSvc.TeamUserRolesByUserID(ctx, userID, scope.TeamID)
		if err != nil {
			return err
		}
		switch roles.EffectiveRole() {
		case "":
		case thunderdome.EntityViewerUserType:
			viewer = true
		default:
			return nil
		}
	} else if scope.OwnsSession {
		// others adding someone's own session to a project mustn't take it away from them
		return nil
	}

	for _, projectID := range scope.ProjectIDs {
		isMember, role, err := s.ProjectDataSvc.IsUserProjectMember(ctx, userID, projectID)
		if err != nil {
			return err
		}
		if !isMember {
			continue
		}
		if role != thunderdome.EntityViewerUserType {
			return nil
		}
		viewer = true
	}

	if viewer {
		return thunderdome.ErrViewerReadOnly
	}

	return nil
}

// sessionParticipantCheck is confirmSessionParticipant for one kind of session, as the websocket services take it
func (s *Service) sessionParticipantCheck(sessionType thunderdome.SessionType,
) func(ctx context.Context, sessionID string, userID string) error {
	return func(ctx context.Context, sessionID string, userID string) error {
		err := s.confirmSessionParticipant(ctx, sessionType, sessionID, userID)
		if err != nil && !errors.Is(err, thunderdome.ErrViewerReadOnly) && !errors.Is(err, thunderdome.ErrMemberDisabled) {
			s.Logger.Ctx(ctx).Error("confirm session participant error", zap.Error(err),
				zap.String("session_type", string(sessionType)), zap.String("session_id", sessionID),
				zap.String("session_user_id", userID))
		}

		return err
	}
}

// confirmParticipantRequest rejects requests that change a session the user may only watch, and any request for one
// they may not open at all. It writes the failure response.
func (s *Service) confirmParticipantRequest(w http.ResponseWriter, r *http.Request,
	sessionType thunderdome.SessionType, sessionID string,
) bool {
	return s.confirmSessionRequest(w, r, sessionType, sessionID, isReadRequest(r))
}

// confirmSessionReader rejects requests from those who may not open the session at all, whatever the request does
// besides reading it. It writes the failure response.
func (s *Service) confirmSessionReader(w http.ResponseWriter, r *http.Request,
	sessionType thunderdome.SessionType, sessionID string,
) bool {
	return s.confirmSessionRequest(w, r, sessionType, sessionID, true)
}

func (s *Service) confirmSessionRequest(w http.ResponseWriter, r *http.Request,
	sessionType thunderdome.SessionType, sessionID string, reading bool,
) bool {
	ctx := r.Context()
	userID := ctx.Value(contextKeyUserID).(string)
	err := s.sessionParticipantCheck(sessionType)(ctx, sessionID, userID)
	if reading && errors.Is(err, thunderdome.ErrViewerReadOnly) {
		return true
	}
	if errors.Is(err, thunderdome.ErrViewerReadOnly) || errors.Is(err, thunderdome.ErrMemberDisabled) {
		s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, err.Error()))
		return false
	} else if err != nil {
		s.Failure(w, r, http.StatusInternalServerError, err)
		return false
	}

	return true
}
