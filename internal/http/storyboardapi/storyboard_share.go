package storyboardapi

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// How often one address may read shared storyboards, which also bounds guessing at tokens
const (
	sharedStoryboardLimit  = 120
	sharedStoryboardWindow = time.Minute
)

type storyboardShareResponse struct {
	// Token is empty when the storyboard isn't shared. The link is the app's /shared/storyboards/{token} page.
	Token string `json:"token"`
	// CanCreate is whether the user may create a link, or replace the one there is
	CanCreate bool `json:"canCreate"`
	// NeedsSubscription is set when the user could create a link if someone subscribed
	NeedsSubscription bool `json:"needsSubscription"`
	// Locked is set while an admin has locked public sharing, when a link isn't served and none can be made
	Locked bool `json:"locked"`
	// LockReason is why it was locked
	LockReason string `json:"lockReason"`
} //	@name	http.storyboardShareResponse

// storyboardShareNotifier tells the people of a storyboard about its share link
type storyboardShareNotifier interface {
	RecordHistory(ctx context.Context, storyboardID string, userID string, eventType string, subject string)
	ShareLinkChanged(storyboardID string, enabled bool)
}

// storyboardShareAccess is what a user may do with a storyboard's share link
type storyboardShareAccess struct {
	storyboardID, userID string
	create, remove       bool
}

// storyboardShare works out what the user may do with the share link of the {storyboardId} storyboard, which is for
// global admins, registered facilitators (who on a team board are also members or admins of the team) and, to remove
// it only, the admins of the team. It writes the failure response when they may do nothing.
func (s *Service) storyboardShare(w http.ResponseWriter, r *http.Request) (storyboardShareAccess, bool) {
	ctx := r.Context()
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	userType, _ := ctx.Value(web.ContextKeyUserType).(string)
	storyboardID := r.PathValue("storyboardId")
	access := storyboardShareAccess{storyboardID: storyboardID, userID: userID}
	if err := validate.Var(storyboardID, "required,uuid"); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return access, false
	}

	_, teamID, err := s.StoryboardDataSvc.GetStoryboardOwnership(ctx, storyboardID)
	if errors.Is(err, sql.ErrNoRows) {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrStoryboardNotFound.Error()))
		return access, false
	}
	if err != nil {
		s.storyboardShareFailure(w, r, access, "get storyboard ownership", err)
		return access, false
	}

	switch userType {
	case thunderdome.AdminUserType:
		access.create, access.remove = true, true
	case thunderdome.GuestUserType:
	default:
		facilitator := s.StoryboardDataSvc.ConfirmStoryboardFacilitator(storyboardID, userID) == nil &&
			s.Guard.SessionParticipantCheck(thunderdome.SessionTypeStoryboard)(ctx, storyboardID, userID) == nil
		if teamID == "" {
			access.create, access.remove = facilitator, facilitator
			break
		}
		roles, err := s.TeamDataSvc.TeamUserRolesByUserID(ctx, userID, teamID)
		if err != nil {
			s.storyboardShareFailure(w, r, access, "get storyboard team roles", err)
			return access, false
		}
		isAdmin := func(role *string) bool { return role != nil && *role == thunderdome.AdminUserType }
		teamAdmin := isAdmin(roles.TeamRole) || isAdmin(roles.DepartmentRole) || isAdmin(roles.OrganizationRole)
		member := teamAdmin || (roles.TeamRole != nil && !roles.IsViewer())
		access.create = facilitator && member
		access.remove = access.create || teamAdmin
	}

	if !access.remove {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "STORYBOARD_SHARE_FORBIDDEN"))
		return access, false
	}

	return access, true
}

// storyboardIsSubscribed reports whether what needs a subscription may be done to a storyboard: subscriptions are off,
// or the person is a global admin or subscribed, or so is the owner of the storyboard, or the team it belongs to,
// which an organization's subscription covers
func (s *Service) storyboardIsSubscribed(r *http.Request, storyboardID string) (bool, error) {
	if !s.Config.SubscriptionsEnabled {
		return true, nil
	}

	ctx := r.Context()
	if userType, _ := ctx.Value(web.ContextKeyUserType).(string); userType == thunderdome.AdminUserType {
		return true, nil
	}
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	if s.SubscriptionDataSvc.CheckActiveSubscriber(ctx, userID) == nil {
		return true, nil
	}

	ownerID, teamID, err := s.StoryboardDataSvc.GetStoryboardOwnership(ctx, storyboardID)
	if err != nil {
		return false, err
	}
	if ownerID != userID && s.SubscriptionDataSvc.CheckActiveSubscriber(ctx, ownerID) == nil {
		return true, nil
	}
	if teamID != "" {
		return s.TeamDataSvc.TeamIsSubscribed(ctx, teamID)
	}

	return false, nil
}

func (s *Service) storyboardShareFailure(w http.ResponseWriter, r *http.Request, access storyboardShareAccess,
	action string, err error,
) {
	if errors.Is(err, thunderdome.ErrPublicLinkLocked) {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, err.Error()))
		return
	}
	if errors.Is(err, thunderdome.ErrStoryboardNotFound) {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
		return
	}
	s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
		zap.String("storyboard_id", access.storyboardID), zap.String("session_user_id", access.userID))
	web.Failure(w, http.StatusInternalServerError, err)
}

// handleGetStoryboardShare gets the token of a storyboard's share link
//
//	@Summary		Get Storyboard Share
//	@Description	gets the token of a storyboard's view only link, empty when it isn't shared. For those who can
//	@Description	create or remove it.
//	@Tags			storyboard
//	@Produce		json
//	@Param			storyboardId	path		string	true	"Storyboard ID"
//	@Success		200				{object}	http.standardJsonResponse{data=storyboardShareResponse}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/share [get]
func (s *Service) handleGetStoryboardShare() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.storyboardShare(w, r)
		if !ok {
			return
		}

		token, lock, err := s.StoryboardDataSvc.GetStoryboardShare(r.Context(), access.storyboardID)
		if err != nil {
			s.storyboardShareFailure(w, r, access, "get storyboard share", err)
			return
		}
		response := storyboardShareResponse{
			Token:     token,
			CanCreate: access.create && s.Config.FeatureStoryboardPublicLinks,
		}
		if lock != nil {
			response.Locked, response.LockReason, response.CanCreate = true, lock.Reason, false
		}
		if response.CanCreate {
			subscribed, err := s.storyboardIsSubscribed(r, access.storyboardID)
			if err != nil {
				s.storyboardShareFailure(w, r, access, "check storyboard subscription", err)
				return
			}
			response.CanCreate, response.NeedsSubscription = subscribed, !subscribed
		}

		w.Header().Set("Cache-Control", "no-store")
		web.Success(w, http.StatusOK, response, nil)
	}
}

// handleStoryboardShareCreate gives a storyboard a share link
//
//	@Summary		Share Storyboard
//	@Description	gives a storyboard a view only link that anyone who has it can read, without signing in. A new link
//	@Description	replaces the old one. For registered facilitators, who on a team storyboard are also members or admins
//	@Description	of the team. When subscriptions are on, the user, the storyboard's owner or its team must be subscribed.
//	@Description	Refused with PUBLIC_LINK_LOCKED while an admin has locked public sharing of it.
//	@Tags			storyboard
//	@Produce		json
//	@Param			storyboardId	path		string	true	"Storyboard ID"
//	@Success		200				{object}	http.standardJsonResponse{data=storyboardShareResponse}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/share [post]
func (s *Service) handleStoryboardShareCreate(notifier storyboardShareNotifier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.storyboardShare(w, r)
		if !ok {
			return
		}
		if !s.Config.FeatureStoryboardPublicLinks || !access.create {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "STORYBOARD_SHARE_FORBIDDEN"))
			return
		}
		subscribed, err := s.storyboardIsSubscribed(r, access.storyboardID)
		if err != nil {
			s.storyboardShareFailure(w, r, access, "check storyboard subscription", err)
			return
		}
		if !subscribed {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "STORYBOARD_SHARE_SUBSCRIPTION_REQUIRED"))
			return
		}

		ctx := r.Context()
		token, replaced, err := s.StoryboardDataSvc.CreateStoryboardShare(ctx, access.storyboardID)
		if err != nil {
			s.storyboardShareFailure(w, r, access, "share storyboard", err)
			return
		}
		event := "create_share_link"
		if replaced {
			event = "replace_share_link"
		}
		s.storyboardShareChanged(ctx, notifier, access, event, true)

		w.Header().Set("Cache-Control", "no-store")
		web.Success(w, http.StatusOK, storyboardShareResponse{Token: token, CanCreate: true}, nil)
	}
}

// handleStoryboardShareDelete stops sharing a storyboard
//
//	@Summary		Stop Sharing Storyboard
//	@Description	removes a storyboard's view only link, which stops working at once. For those who can create one and,
//	@Description	on a team storyboard, the admins of the team.
//	@Tags			storyboard
//	@Produce		json
//	@Param			storyboardId	path		string	true	"Storyboard ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/share [delete]
func (s *Service) handleStoryboardShareDelete(notifier storyboardShareNotifier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.storyboardShare(w, r)
		if !ok {
			return
		}

		removed, err := s.StoryboardDataSvc.DeleteStoryboardShare(r.Context(), access.storyboardID)
		if err != nil {
			s.storyboardShareFailure(w, r, access, "stop sharing storyboard", err)
			return
		}
		if removed {
			s.storyboardShareChanged(r.Context(), notifier, access, "delete_share_link", false)
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// storyboardShareChanged notes in the history and the log that the link changed, and tells those on the storyboard.
// The token is never part of it.
func (s *Service) storyboardShareChanged(ctx context.Context, notifier storyboardShareNotifier,
	access storyboardShareAccess, event string, enabled bool,
) {
	s.Logger.Ctx(ctx).Info("storyboard share link changed", zap.String("event_type", event),
		zap.String("storyboard_id", access.storyboardID), zap.String("session_user_id", access.userID))
	notifier.RecordHistory(ctx, access.storyboardID, access.userID, event, "")
	notifier.ShareLinkChanged(access.storyboardID, enabled)
}

// handleGetSharedStoryboard gets a storyboard by its share token, for anyone who has the link
//
//	@Summary		Get Shared Storyboard
//	@Description	gets a storyboard shared by a view only link. No authentication; rate limited by client address.
//	@Tags			storyboard
//	@Produce		json
//	@Param			token	path		string	true	"Share token"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.SharedStoryboard}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		429		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Router			/shared/storyboards/{token} [get]
func (s *Service) handleGetSharedStoryboard() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Robots-Tag", "noindex")

		if l := s.ShareLimiter; l != nil && !l.Allow(ratelimit.ClientAddr(r, s.Config.TrustedProxies), time.Now()) {
			web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, "STORYBOARD_SHARE_RATE_LIMITED"))
			return
		}
		if !s.Config.FeatureStoryboardPublicLinks {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrStoryboardNotFound.Error()))
			return
		}

		shared, err := s.StoryboardDataSvc.GetSharedStoryboard(r.Context(), r.PathValue("token"))
		if errors.Is(err, thunderdome.ErrStoryboardNotFound) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
			return
		}
		if err != nil {
			s.Logger.Ctx(r.Context()).Error("get shared storyboard error", zap.Error(err))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, shared, nil)
	}
}

// RedactShareTokens keeps the tokens of shared storyboards and diagrams, which are secrets, out of the request's trace
func RedactShareTokens(h http.Handler, prefix string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, route := range []string{
			"/api/shared/storyboards/", "/shared/storyboards/", "/api/shared/diagrams/", "/shared/diagrams/",
		} {
			if strings.HasPrefix(r.URL.Path, prefix+route) {
				trace.SpanFromContext(r.Context()).SetAttributes(
					attribute.String("url.path", prefix+route+"{token}"),
					attribute.String("http.target", prefix+route+"{token}"),
				)
				break
			}
		}

		h.ServeHTTP(w, r)
	})
}
