package sketchboardapi

import (
	"errors"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the most a client may read of shared sketchboards in a minute, their pictures counted apart as one board shows many
const (
	sharedBoardLimit      = 120
	sharedBoardImageLimit = 600
)

type sketchboardShareResponse struct {
	// Token is empty when the board has no public link. The link is the app's /shared/sketchboards/{token} page.
	Token string `json:"token"`
	// Version is the published version the link shows, 0 for the newest one
	Version int `json:"version"`
	// CanCreate is whether a link may be made, or the one there is replaced
	CanCreate bool `json:"canCreate"`
	// NeedsSubscription is set when a link could be made if the owner were subscribed
	NeedsSubscription bool `json:"needsSubscription"`
	// Locked is set while an admin has locked public sharing, when a link isn't served and none can be made
	Locked bool `json:"locked"`
	// LockReason is why it was locked
	LockReason string `json:"lockReason"`
} //	@name	http.sketchboardShareResponse

type sketchboardShareRequestBody struct {
	// Version is the published version to show, 0 or left out for whichever is newest
	Version int `json:"version"`
} //	@name	http.sketchboardShareRequestBody

// registerShare adds the managing of a board's public link, which its owner's admins do
func (s *Service) registerShare(router *http.ServeMux, path string, pathName string, write guard) {
	share := path + "/{sketchboardId}/share"
	router.Handle("GET "+share, write(s.handleGetShare(pathName)))
	// one already made can always be taken away
	router.Handle("DELETE "+share, write(s.handleShareDelete(pathName)))
	if s.PublicLinks {
		router.Handle("POST "+share, write(s.handleShareCreate(pathName)))
	}
}

// registerShared adds the reading of public links, by anyone who has one
func (s *Service) registerShared(router *http.ServeMux, prefix string, projects bool) {
	if !s.PublicLinks {
		return
	}
	drawings := ratelimit.New(sharedBoardLimit, time.Minute)
	images := ratelimit.New(sharedBoardImageLimit, time.Minute)
	shared := prefix + "/api/shared/sketchboards/{token}"
	router.Handle("GET "+shared, s.handleGetShared(drawings, projects))
	if s.Images != nil {
		router.Handle("GET "+shared+"/images/{imageId}", web.WithImageNotice(s.handleGetSharedImage(images, projects)))
	}
}

// adminsBoard reads the owner and the board's ID of a request by one of the owner's admins, answering for any other
func adminsBoard(w http.ResponseWriter, r *http.Request, pathName string) (thunderdome.SketchboardScope, string, bool) {
	owner, id, ok := scopeAndID(w, r, pathName)
	if ok && !ownerAdmin(r, pathName) {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "SKETCHBOARD_SHARE_FORBIDDEN"))
		return owner, id, false
	}

	return owner, id, ok
}

// handleGetShare gets a board's public link
//
//	@Summary		Get Sketchboard Share
//	@Description	gets a board's public link, with an empty token when it has none. Admins of the owner only.
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Success		200				{object}	http.standardJsonResponse{data=sketchboardShareResponse}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/share [get]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/share [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/share [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/share [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/share [get]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/share [get]
func (s *Service) handleGetShare(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := adminsBoard(w, r, pathName)
		if !ok {
			return
		}
		share, err := s.SketchboardDataSvc.GetSketchboardShare(r.Context(), owner, id)
		if err != nil {
			s.failure(w, r, "get sketchboard share", err)
			return
		}
		response := sketchboardShareResponse{Token: share.Token, Version: share.Version, CanCreate: s.PublicLinks}
		if share.Lock != nil {
			response.Locked, response.LockReason, response.CanCreate = true, share.Lock.Reason, false
		}
		if response.CanCreate {
			paid, err := s.paid(r, owner)
			if err != nil {
				s.failure(w, r, "check sketchboard subscription", err)
				return
			}
			response.CanCreate, response.NeedsSubscription = paid, !paid
		}

		// the token is a secret
		w.Header().Set("Cache-Control", "no-store")
		web.Success(w, http.StatusOK, response, nil)
	}
}

// handleShareCreate gives a board a public link
//
//	@Summary		Share Sketchboard
//	@Description	gives a board a view only link that anyone who has it can read, without signing in. It shows a
//	@Description	published version, never the board being worked on: the one asked for, or with 0 whichever is newest
//	@Description	when it is read. Links to pages of the app aren't served. A new link replaces the old one, and moving
//	@Description	the board ends it. Admins of the owner only, and the owner must be subscribed when subscriptions are on.
//	@Description	Refused with SKETCHBOARD_UNPUBLISHED for a board with no published version, and with
//	@Description	PUBLIC_LINK_LOCKED while an admin has locked public sharing of it.
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			sketchboardId	path		string						true	"the sketchboard ID"
//	@Param			share			body		sketchboardShareRequestBody	true	"which version the link shows"
//	@Success		200				{object}	http.standardJsonResponse{data=sketchboardShareResponse}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/share [post]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/share [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/share [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/share [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/share [post]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/share [post]
func (s *Service) handleShareCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := adminsBoard(w, r, pathName)
		if !ok {
			return
		}
		paid, err := s.paid(r, owner)
		if err != nil {
			s.failure(w, r, "check sketchboard subscription", err)
			return
		}
		if !paid {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "SKETCHBOARD_SHARE_NEEDS_SUBSCRIPTION"))
			return
		}
		var body sketchboardShareRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if body.Version < 0 {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_VERSION"))
			return
		}
		token, err := s.SketchboardDataSvc.CreateSketchboardShare(r.Context(), owner, id, body.Version)
		if err != nil {
			s.failure(w, r, "share sketchboard", err)
			return
		}
		s.Logger.Ctx(r.Context()).Info("sketchboard shared by public link", zap.String("sketchboard_id", id),
			zap.Int("version", body.Version), zap.String("session_user_id", userID(r)))

		w.Header().Set("Cache-Control", "no-store")
		web.Success(w, http.StatusOK, sketchboardShareResponse{Token: token, Version: body.Version, CanCreate: true}, nil)
	}
}

// handleShareDelete takes a board's public link away
//
//	@Summary		Stop Sharing Sketchboard
//	@Description	takes a board's public link away, so that it no longer works. Admins of the owner only.
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/share [delete]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/share [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/share [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/share [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/share [delete]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/share [delete]
func (s *Service) handleShareDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := adminsBoard(w, r, pathName)
		if !ok {
			return
		}
		if err := s.SketchboardDataSvc.DeleteSketchboardShare(r.Context(), owner, id); err != nil {
			s.failure(w, r, "stop sharing sketchboard", err)
			return
		}
		s.Logger.Ctx(r.Context()).Info("sketchboard public link removed", zap.String("sketchboard_id", id),
			zap.String("session_user_id", userID(r)))
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// shared gets the board of a public link for a reader without an account. It answers for itself when it can't, without
// logging the address, which holds the token.
func (s *Service) shared(w http.ResponseWriter, r *http.Request, limiter *ratelimit.Limiter,
	proxies []netip.Prefix, projects bool,
) (*thunderdome.SharedSketchboard, bool) {
	// neither kept nor listed, as the link can be taken away at any time
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex")

	if !limiter.Allow(ratelimit.ClientAddr(r, proxies), time.Now()) {
		web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, "SKETCHBOARD_SHARE_RATE_LIMITED"))
		return nil, false
	}
	found, err := s.SketchboardDataSvc.GetSharedSketchboard(r.Context(), r.PathValue("token"))
	if errors.Is(err, thunderdome.ErrSketchboardNotFound) || (err == nil && !projects && found.Scope.ProjectID != "") {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrSketchboardNotFound.Error()))
		return nil, false
	}
	if err != nil {
		s.Logger.Ctx(r.Context()).Error("get shared sketchboard error", zap.Error(err))
		web.Failure(w, http.StatusInternalServerError, err)
		return nil, false
	}

	return found, true
}

// handleGetShared gets a board by the token of its public link
//
//	@Summary		Get Shared Sketchboard
//	@Description	gets the published version of a board that its public link shows, for anyone who has the link. It has
//	@Description	no links to pages of the app, and nothing says who made it.
//	@Tags			sketchboard
//	@Produce		json
//	@Param			token	path		string	true	"the share token"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.SharedSketchboard}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		429		{object}	http.standardJsonResponse{}
//	@Router			/shared/sketchboards/{token} [get]
func (s *Service) handleGetShared(limiter *ratelimit.Limiter, projects bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		found, ok := s.shared(w, r, limiter, s.TrustedProxies, projects)
		if !ok {
			return
		}
		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleGetSharedImage gets a picture of a board by the token of its public link
//
//	@Summary		Get Shared Sketchboard Image
//	@Description	gets a picture that the board of a public link shows, and no other
//	@Tags			sketchboard
//	@Produce		image/png,image/jpeg,image/gif,image/webp
//	@Param			token	path		string	true	"the share token"
//	@Param			imageId	path		string	true	"the image ID"
//	@Success		200		{file}		binary
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		429		{object}	http.standardJsonResponse{}
//	@Router			/shared/sketchboards/{token}/images/{imageId} [get]
func (s *Service) handleGetSharedImage(limiter *ratelimit.Limiter, projects bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		found, ok := s.shared(w, r, limiter, s.TrustedProxies, projects)
		if !ok {
			return
		}
		imageID := r.PathValue("imageId")
		if imageID == "" || !slices.ContainsFunc(found.Content.Elements, func(e *thunderdome.SketchElement) bool {
			return e.Image == imageID
		}) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrImageNotFound.Error()))
			return
		}
		image, err := s.Images.Get(r.Context(), found.Scope, imageID)
		if err != nil {
			s.failure(w, r, "get shared sketchboard image", err)
			return
		}

		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(web.ImageTransferTimeout))
		w.Header().Set("Content-Type", image.ContentType)
		w.Header().Set("Content-Length", strconv.Itoa(len(image.Data)))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(image.Data)
	}
}
