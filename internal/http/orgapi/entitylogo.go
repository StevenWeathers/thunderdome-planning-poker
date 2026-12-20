package orgapi

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type entityLogoResponse struct {
	// LogoVersion is when the logo was uploaded in milliseconds, 0 once there is none
	LogoVersion int64 `json:"logoVersion"`
} //	@name	http.entityLogoResponse

// IsEntityLogoUpload matches the API routes that take a logo as their body, which apply their own limit after
// confirming who is asking
func IsEntityLogoUpload(r *http.Request, prefix string) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix+"/api/")

	return ok && r.Method == http.MethodPost && strings.HasSuffix(rest, "/logo")
}

// logoPathNames are the path values naming the owner of a logo, by what owns it
var logoPathNames = map[thunderdome.EntityLogoKind]string{
	thunderdome.EntityLogoProject:      "projectId",
	thunderdome.EntityLogoTeam:         "teamId",
	thunderdome.EntityLogoOrganization: "orgId",
	thunderdome.EntityLogoDepartment:   "departmentId",
}

// logoOwnerID is the ID of what a logo request is about, which the middleware in front of the handler has confirmed
// the user may reach
func (s *Service) logoOwnerID(w http.ResponseWriter, r *http.Request, kind thunderdome.EntityLogoKind) (string, bool) {
	ids, ok := web.PathIDs(w, r, logoPathNames[kind])
	if !ok {
		return "", false
	}

	return ids[0], true
}

// handleEntityLogoUpload makes a picture the logo of a project, team, organization or department
//
//	@Summary		Upload Logo
//	@Description	stores a PNG, JPEG, GIF or WebP picture sent as the request body, of at most 2 MB and 8000 pixels a
//	@Description	side, as the logo of a project, team, organization or department. All of it is kept, scaled down to
//	@Description	fit a square of 256 pixels with transparent padding, and nothing else of the file is. Needs
//	@Description	feature.logo_uploads, an admin of what the logo is for, and with subscriptions enabled the subscription
//	@Description	of its organization or team, or of the owner of a project. The same is done for a department and an
//	@Description	organization at `/organizations/{orgId}/logo` and `/organizations/{orgId}/departments/{departmentId}/logo`,
//	@Description	for a team at `/organizations/{orgId}/teams/{teamId}/logo` and
//	@Description	`/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/logo` as well, and for a project at
//	@Description	`/projects/{projectId}/logo`.
//	@Tags			team
//	@Accept			png,jpeg,gif
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Param			image	body		string	true	"the picture"
//	@Success		200		{object}	http.standardJsonResponse{data=entityLogoResponse}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		413		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/logo [post]
func (s *Service) handleEntityLogoUpload(kind thunderdome.EntityLogoKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ownerID, ok := s.logoOwnerID(w, r, kind)
		if !ok {
			return
		}
		// a project's owner has to be subscribed, and the others' middleware has checked theirs
		if kind == thunderdome.EntityLogoProject && !s.Guard.ConfirmProjectSubscribed(w, r, ownerID) {
			return
		}

		// other sites can't send an image content type without the browser asking first
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || !strings.HasPrefix(mediaType, "image/") {
			s.entityLogoFailure(w, r, kind, ownerID, thunderdome.ErrImageInvalid)
			return
		}

		_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(web.ImageTransferTimeout))
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, thunderdome.EntityLogoMaxBytes))
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				err = thunderdome.ErrImageTooLarge
			} else {
				err = thunderdome.ErrImageInvalid
			}
			s.entityLogoFailure(w, r, kind, ownerID, err)
			return
		}

		// the bytes decide the type, not what the request claims
		logo, err := thunderdome.NewEntityLogo(data)
		if err != nil {
			s.entityLogoFailure(w, r, kind, ownerID, err)
			return
		}

		version, err := s.EntityLogoDataSvc.SetLogo(ctx, kind, ownerID, logo)
		if err != nil {
			s.entityLogoFailure(w, r, kind, ownerID, err)
			return
		}

		web.Success(w, http.StatusOK, entityLogoResponse{LogoVersion: version}, nil)
	}
}

// handleGetEntityLogoImage serves the logo of a project, team, organization or department
//
//	@Summary		Get Logo Picture
//	@Description	get the logo of a team, for those who can see the team. A project's, organization's and
//	@Description	department's are read from the same paths as they are uploaded to.
//	@Tags			team
//	@Produce		png
//	@Param			teamId	path		string	true	"the team ID"
//	@Success		200		{file}		file
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/logo [get]
func (s *Service) handleGetEntityLogoImage(kind thunderdome.EntityLogoKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID, ok := s.logoOwnerID(w, r, kind)
		if !ok {
			return
		}

		logo, err := s.EntityLogoDataSvc.GetLogo(r.Context(), kind, ownerID)
		if err != nil {
			s.entityLogoFailure(w, r, kind, ownerID, err)
			return
		}

		w.Header().Set("Content-Type", logo.ContentType)
		w.Header().Set("Content-Length", strconv.Itoa(len(logo.Data)))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// only the viewer's browser may keep it, and not for so long that a removed logo goes on being shown. A new
		// logo is read from a new address.
		w.Header().Set("Cache-Control", "private, max-age=3600")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(logo.Data)
	}
}

// handleEntityLogoDelete removes the logo of a project, team, organization or department
//
//	@Summary		Delete Logo
//	@Description	removes the logo of a team, which puts it back to its color tile. An admin of the team can, and a
//	@Description	global admin can remove any, whether or not uploads are on or the team is subscribed. A project's,
//	@Description	organization's and department's are removed from the same paths as they are uploaded to.
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Success		200		{object}	http.standardJsonResponse{data=entityLogoResponse}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/logo [delete]
func (s *Service) handleEntityLogoDelete(kind thunderdome.EntityLogoKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID, ok := s.logoOwnerID(w, r, kind)
		if !ok {
			return
		}

		if err := s.EntityLogoDataSvc.DeleteLogo(r.Context(), kind, ownerID); err != nil {
			s.entityLogoFailure(w, r, kind, ownerID, err)
			return
		}

		web.Success(w, http.StatusOK, entityLogoResponse{}, nil)
	}
}

// entityLogoFailure writes the response matching a logo error, which is the client's to fix unless unexpected
func (s *Service) entityLogoFailure(w http.ResponseWriter, r *http.Request, kind thunderdome.EntityLogoKind, ownerID string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrLogoNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrLogoNotFound.Error()))
	case errors.Is(err, thunderdome.ErrImageTooLarge):
		web.Failure(w, http.StatusRequestEntityTooLarge, web.Errorf(web.EINVALID, thunderdome.ErrImageTooLarge.Error()))
	case errors.Is(err, thunderdome.ErrImageInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrImageInvalid.Error()))
	case errors.Is(err, thunderdome.ErrImageDimensions):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrImageDimensions.Error()))
	default:
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string)
		s.Logger.Ctx(ctx).Error("entity logo error", zap.Error(err), zap.String("kind", string(kind)),
			zap.String("owner_id", ownerID), zap.String("session_user_id", sessionUserID))
		web.Failure(w, http.StatusInternalServerError, err)
	}
}

// RegisterEntityLogoRoutes serves the logos of teams, organizations and departments. A logo that was uploaded stays
// readable and removable when uploads are turned off or its owner's subscription ends.
func (s *Service) RegisterEntityLogoRoutes(router *http.ServeMux, prefix string) {
	upload := s.handleEntityLogoUpload

	// organizations and their departments, which are paid for by the organization
	orgPath := prefix + "/api/organizations/{orgId}"
	router.Handle("GET "+orgPath+"/logo", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetEntityLogoImage(thunderdome.EntityLogoOrganization))))
	router.Handle("DELETE "+orgPath+"/logo", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleEntityLogoDelete(thunderdome.EntityLogoOrganization))))
	router.Handle("GET "+orgPath+"/departments/{departmentId}/logo", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.handleGetEntityLogoImage(thunderdome.EntityLogoDepartment))))
	router.Handle("DELETE "+orgPath+"/departments/{departmentId}/logo", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleEntityLogoDelete(thunderdome.EntityLogoDepartment))))
	if s.Config.FeatureLogoUploads {
		router.Handle("POST "+orgPath+"/logo", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(upload(thunderdome.EntityLogoOrganization)))))
		router.Handle("POST "+orgPath+"/departments/{departmentId}/logo", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentAdminOnly(upload(thunderdome.EntityLogoDepartment)))))
	}

	// a team's own subscription counts as well as its organization's
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		path := prefix + teamPath
		router.Handle("GET "+path+"/logo", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetEntityLogoImage(thunderdome.EntityLogoTeam))))
		router.Handle("DELETE "+path+"/logo", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleEntityLogoDelete(thunderdome.EntityLogoTeam)))))
		if s.Config.FeatureLogoUploads {
			router.Handle("POST "+path+"/logo", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(upload(thunderdome.EntityLogoTeam))))))
		}
	}
}
