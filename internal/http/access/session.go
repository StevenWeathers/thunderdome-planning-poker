package access

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ConfirmSessionParticipant returns thunderdome.ErrViewerReadOnly when the user may only watch the session: they are
// a viewer of its team or of a project it belongs to, and nothing else about it lets them take part, or they are
// disabled where it belongs. A disabled user can't even watch a session with a join code, which is
// thunderdome.ErrMemberDisabled.
func (g *Guard) ConfirmSessionParticipant(ctx context.Context, sessionType thunderdome.SessionType,
	sessionID string, userID string,
) error {
	scope, err := g.Teams.ViewerSessionScope(ctx, sessionType, sessionID, userID)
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
		roles, err := g.Teams.TeamUserRolesByUserID(ctx, userID, scope.TeamID)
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
		isMember, role, err := g.Projects.IsUserProjectMember(ctx, userID, projectID)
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

// SessionParticipantCheck is confirmSessionParticipant for one kind of session, as the websocket services take it
func (g *Guard) SessionParticipantCheck(sessionType thunderdome.SessionType,
) func(ctx context.Context, sessionID string, userID string) error {
	return func(ctx context.Context, sessionID string, userID string) error {
		err := g.ConfirmSessionParticipant(ctx, sessionType, sessionID, userID)
		if err != nil && !errors.Is(err, thunderdome.ErrViewerReadOnly) && !errors.Is(err, thunderdome.ErrMemberDisabled) {
			g.Logger.Ctx(ctx).Error("confirm session participant error", zap.Error(err),
				zap.String("session_type", string(sessionType)), zap.String("session_id", sessionID),
				zap.String("session_user_id", userID))
		}

		return err
	}
}

// ConfirmParticipantRequest rejects requests that change a session the user may only watch, and any request for one
// they may not open at all. It writes the failure response.
func (g *Guard) ConfirmParticipantRequest(w http.ResponseWriter, r *http.Request,
	sessionType thunderdome.SessionType, sessionID string,
) bool {
	return g.confirmSessionRequest(w, r, sessionType, sessionID, IsReadRequest(r))
}

// ConfirmSessionEditor rejects those who may only watch the session or not open it, even for a request that only
// reads. It writes the failure response.
func (g *Guard) ConfirmSessionEditor(w http.ResponseWriter, r *http.Request,
	sessionType thunderdome.SessionType, sessionID string,
) bool {
	return g.confirmSessionRequest(w, r, sessionType, sessionID, false)
}

// ConfirmSessionReader rejects requests from those who may not open the session at all, whatever the request does
// besides reading it. It writes the failure response.
func (g *Guard) ConfirmSessionReader(w http.ResponseWriter, r *http.Request,
	sessionType thunderdome.SessionType, sessionID string,
) bool {
	return g.confirmSessionRequest(w, r, sessionType, sessionID, true)
}

func (g *Guard) confirmSessionRequest(w http.ResponseWriter, r *http.Request,
	sessionType thunderdome.SessionType, sessionID string, reading bool,
) bool {
	ctx := r.Context()
	userID := ctx.Value(web.ContextKeyUserID).(string)
	err := g.SessionParticipantCheck(sessionType)(ctx, sessionID, userID)
	if reading && errors.Is(err, thunderdome.ErrViewerReadOnly) {
		return true
	}
	if errors.Is(err, thunderdome.ErrViewerReadOnly) || errors.Is(err, thunderdome.ErrMemberDisabled) {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, err.Error()))
		return false
	} else if err != nil {
		web.Failure(w, http.StatusInternalServerError, err)
		return false
	}

	return true
}

// StoryboardUserOnly validates that the session user may change the {storyboardId} storyboard (or is ADMIN)
//
//go:noinline
func (g *Guard) StoryboardUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		userType := ctx.Value(web.ContextKeyUserType).(string)
		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		if userType != thunderdome.AdminUserType {
			allowed, err := g.Storyboards.CanUserAccessStoryboard(ctx, storyboardID, userID)
			if errors.Is(err, sql.ErrNoRows) {
				web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "STORYBOARD_NOT_FOUND"))
				return
			} else if err != nil {
				g.Logger.Ctx(ctx).Error("storyboardUserOnly error", zap.Error(err),
					zap.String("storyboard_id", storyboardID), zap.String("session_user_id", userID))
				web.Failure(w, http.StatusInternalServerError, err)
				return
			}
			if !allowed {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "USER_MUST_JOIN_STORYBOARD"))
				return
			}
		}

		if !g.ConfirmParticipantRequest(w, r, thunderdome.SessionTypeStoryboard, storyboardID) {
			return
		}

		h(w, r)
	}
}

// RetroUserOnly validates that the session user may change the {retroId} retro's actions (or is ADMIN)
//
//go:noinline
func (g *Guard) RetroUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		userType := ctx.Value(web.ContextKeyUserType).(string)
		retroID := r.PathValue("retroId")
		idErr := validate.Var(retroID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		if userType != thunderdome.AdminUserType {
			allowed, err := g.Retros.CanUserAccessRetro(ctx, retroID, userID)
			if errors.Is(err, sql.ErrNoRows) {
				web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "RETRO_NOT_FOUND"))
				return
			} else if err != nil {
				g.Logger.Ctx(ctx).Error("retroUserOnly error", zap.Error(err),
					zap.String("retro_id", retroID), zap.String("session_user_id", userID))
				web.Failure(w, http.StatusInternalServerError, err)
				return
			}
			if !allowed {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "USER_MUST_JOIN_RETRO"))
				return
			}
		}

		if !g.ConfirmParticipantRequest(w, r, thunderdome.SessionTypeRetro, retroID) {
			return
		}

		h(w, r)
	}
}
