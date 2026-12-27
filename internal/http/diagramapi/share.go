package diagramapi

import (
	"errors"
	"net/http"
	"slices"
	"strconv"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the most a client may read of shared diagrams in a minute, their images counted apart as one drawing shows many
const (
	sharedDiagramLimit      = 120
	sharedDiagramImageLimit = 600
)

// SharedDiagramLimiters bound the public reads of shared diagrams, by client address
type SharedDiagramLimiters struct {
	drawings, images *ratelimit.Limiter
}

// NewSharedDiagramLimiters builds the limits on reading shared diagrams
func NewSharedDiagramLimiters() *SharedDiagramLimiters {
	return &SharedDiagramLimiters{
		drawings: ratelimit.New(sharedDiagramLimit, time.Minute),
		images:   ratelimit.New(sharedDiagramImageLimit, time.Minute),
	}
}

type diagramShareResponse struct {
	// Token is empty when the diagram has no public link. The link is the app's /shared/diagrams/{token} page.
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
} //	@name	http.diagramShareResponse

type diagramShareRequestBody struct {
	// Version is the published version to show, 0 or left out for whichever is newest
	Version int `json:"version" validate:"min=0"`
} //	@name	http.diagramShareRequestBody

// handleGetDiagramShare gets a diagram's public link
//
//	@Summary		Get Diagram Share
//	@Description	gets a diagram's public link, with an empty token when it has none. Project admins only.
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Success		200				{object}	http.standardJsonResponse{data=diagramShareResponse}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/share [get]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/share [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/share [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/share [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/share [get]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/share [get]
func (s *Service) handleGetDiagramShare(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		share, err := s.DiagramDataSvc.GetDiagramShare(r.Context(), ownerScope(pathName, ids[0]), ids[1])
		if err != nil {
			s.diagramFailure(w, r, "get diagram share", err)
			return
		}

		response := diagramShareResponse{
			Token:     share.Token,
			Version:   share.Version,
			CanCreate: s.PublicLinks,
		}
		if share.Lock != nil {
			response.Locked, response.LockReason, response.CanCreate = true, share.Lock.Reason, false
		}
		if userType, _ := r.Context().Value(web.ContextKeyUserType).(string); response.CanCreate &&
			userType != thunderdome.AdminUserType {
			paid, err := s.paid(r, ownerScope(pathName, ids[0]))
			if err != nil {
				s.diagramFailure(w, r, "check project subscription", err)
				return
			}
			response.CanCreate, response.NeedsSubscription = paid, !paid
		}

		// the token is a secret
		w.Header().Set("Cache-Control", "no-store")
		web.Success(w, http.StatusOK, response, nil)
	}
}

// handleDiagramShareCreate gives a diagram a public link
//
//	@Summary		Share Diagram
//	@Description	gives a diagram a view only link that anyone who has it can read, without signing in. It shows a
//	@Description	published version, never the drawing being worked on: the one asked for, or with 0 whichever is newest
//	@Description	when it is read. The shapes' links to work items, services and diagrams aren't served. A new link
//	@Description	replaces the old one, and moving the diagram to another owner ends it. Admins of the owner only, and the
//	@Description	owner must be subscribed when subscriptions are on. Refused with DIAGRAM_UNPUBLISHED for a diagram
//	@Description	with no published version, and with PUBLIC_LINK_LOCKED while an admin has locked public sharing of it.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string					false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string					false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string					true	"the diagram ID"
//	@Param			share			body		diagramShareRequestBody	true	"which version the link shows"
//	@Success		200				{object}	http.standardJsonResponse{data=diagramShareResponse}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/share [post]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/share [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/share [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/share [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/share [post]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/share [post]
func (s *Service) handleDiagramShareCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		if !s.PublicLinks {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "DIAGRAM_SHARE_FORBIDDEN"))
			return
		}
		if !s.confirmPaid(w, r, ownerScope(pathName, ids[0])) {
			return
		}
		var body diagramShareRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if body.Version < 0 {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_VERSION"))
			return
		}
		token, err := s.DiagramDataSvc.CreateDiagramShare(r.Context(), ownerScope(pathName, ids[0]), ids[1], body.Version)
		if err != nil {
			s.diagramFailure(w, r, "share diagram", err)
			return
		}
		s.Logger.Ctx(r.Context()).Info("diagram shared by public link", zap.String("diagram_id", ids[1]),
			zap.Int("version", body.Version), zap.String("session_user_id", sessionUserID(r)))

		w.Header().Set("Cache-Control", "no-store")
		web.Success(w, http.StatusOK, diagramShareResponse{Token: token, Version: body.Version, CanCreate: true}, nil)
	}
}

// handleDiagramShareDelete takes a diagram's public link away
//
//	@Summary		Stop Sharing Diagram
//	@Description	takes a diagram's public link away, so that it no longer works. Project admins only.
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/share [delete]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/share [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/share [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/share [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/share [delete]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/share [delete]
func (s *Service) handleDiagramShareDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		if err := s.DiagramDataSvc.DeleteDiagramShare(r.Context(), ownerScope(pathName, ids[0]), ids[1]); err != nil {
			s.diagramFailure(w, r, "stop sharing diagram", err)
			return
		}
		s.Logger.Ctx(r.Context()).Info("diagram public link removed", zap.String("diagram_id", ids[1]),
			zap.String("session_user_id", sessionUserID(r)))

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// sharedDiagram gets the diagram of a public link for a reader without an account. It answers for itself when it
// can't, without logging the address, which holds the token.
func (s *Service) sharedDiagram(w http.ResponseWriter, r *http.Request,
	limiter *ratelimit.Limiter) (*thunderdome.SharedDiagram, bool) {
	// neither kept nor listed, as the link can be taken away at any time
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex")

	if limiter != nil && !limiter.Allow(ratelimit.ClientAddr(r, s.TrustedProxies), time.Now()) {
		web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, "DIAGRAM_SHARE_RATE_LIMITED"))
		return nil, false
	}
	shared, err := s.DiagramDataSvc.GetSharedDiagram(r.Context(), r.PathValue("token"))
	if errors.Is(err, thunderdome.ErrDiagramNotFound) {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
		return nil, false
	}
	if err != nil {
		s.Logger.Ctx(r.Context()).Error("get shared diagram error", zap.Error(err))
		web.Failure(w, http.StatusInternalServerError, err)
		return nil, false
	}

	return shared, true
}

// handleGetSharedDiagram gets a diagram by the token of its public link
//
//	@Summary		Get Shared Diagram
//	@Description	gets the published version of a diagram that its public link shows, for anyone who has the link.
//	@Description	Its shapes have no links, and nothing says who made it.
//	@Tags			diagram
//	@Produce		json
//	@Param			token	path		string	true	"the share token"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.SharedDiagram}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		429		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Router			/shared/diagrams/{token} [get]
func (s *Service) handleGetSharedDiagram() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var limiter *ratelimit.Limiter
		if s.ShareLimiters != nil {
			limiter = s.ShareLimiters.drawings
		}
		shared, ok := s.sharedDiagram(w, r, limiter)
		if !ok {
			return
		}

		web.Success(w, http.StatusOK, shared, nil)
	}
}

// handleGetSharedDiagramFile gets an image of a diagram by the token of its public link
//
//	@Summary		Get Shared Diagram Image
//	@Description	gets an image that the drawing of a public link shows, and no other
//	@Tags			diagram
//	@Produce		image/png,image/jpeg,image/gif,image/webp
//	@Param			token	path		string	true	"the share token"
//	@Param			fileId	path		string	true	"the image ID"
//	@Success		200		{file}		binary
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		429		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Router			/shared/diagrams/{token}/files/{fileId} [get]
func (s *Service) handleGetSharedDiagramFile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var limiter *ratelimit.Limiter
		if s.ShareLimiters != nil {
			limiter = s.ShareLimiters.images
		}
		shared, ok := s.sharedDiagram(w, r, limiter)
		if !ok {
			return
		}
		fileID := r.PathValue("fileId")
		if fileID == "" || !slices.ContainsFunc(shared.Data.Nodes, func(n thunderdome.DiagramNode) bool {
			return n.Image == fileID
		}) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrImageNotFound.Error()))
			return
		}
		image, err := s.Images.Get(r.Context(), shared.Scope, fileID)
		if err != nil {
			s.imageFailure(w, r, "get shared diagram image", err)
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
