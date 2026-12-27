package diagramapi

import (
	"errors"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (s *Service) imageFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	for _, known := range []struct {
		err    error
		status int
		code   string
	}{
		{thunderdome.ErrImageNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrImageInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrImageDimensions, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrImageTooLarge, http.StatusRequestEntityTooLarge, web.EINVALID},
		{thunderdome.ErrImageQuotaReached, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrProjectArchived, http.StatusConflict, web.ECONFLICT},
	} {
		if errors.Is(err, known.err) {
			web.Failure(w, known.status, web.Errorf(known.code, known.err.Error()))
			return
		}
	}
	s.diagramFailure(w, r, action, err)
}

// handleDiagramImageUpload stores an image for a diagram of a team, department or organization. A project's are
// uploaded as its other images are.
//
//	@Summary		Upload Diagram Image
//	@Description	stores a picture for a diagram, within the storage its owner has for images
//	@Tags			diagram
//	@Accept			multipart/form-data
//	@Produce		json
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			file			formData	file	true	"the image"
//	@Success		200				{object}	http.standardJsonResponse{data=web.ProjectImageResponse}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		413				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/diagram-files/images [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagram-files/images [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagram-files/images [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagram-files/images [post]
//	@Router			/organizations/{orgId}/diagram-files/images [post]
func (s *Service) handleDiagramImageUpload(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := web.PathIDs(w, r, pathName)
		if !ok {
			return
		}
		scope := ownerScope(pathName, owner[0])
		image, err := web.ReadImageUpload(w, r)
		if err != nil {
			s.imageFailure(w, r, "upload diagram image", err)
			return
		}
		id, err := s.Images.Add(r.Context(), scope, r.PathValue("orgId"), userID(r), image)
		if err != nil {
			s.imageFailure(w, r, "upload diagram image", err)
			return
		}

		web.Success(w, http.StatusOK, web.ProjectImageResponse{ID: id}, nil)
	}
}

// handleGetDiagramImage gets an image of a team's, department's or organization's diagrams
//
//	@Summary		Get Diagram Image
//	@Description	gets an image of the diagram's owner
//	@Tags			diagram
//	@Produce		image/png,image/jpeg,image/gif,image/webp
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			imageId			path		string	true	"the image ID"
//	@Success		200				{file}		binary
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/diagram-files/images/{imageId} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagram-files/images/{imageId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagram-files/images/{imageId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagram-files/images/{imageId} [get]
//	@Router			/organizations/{orgId}/diagram-files/images/{imageId} [get]
func (s *Service) handleGetDiagramImage(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "imageId")
		if !ok {
			return
		}
		image, err := s.Images.Get(r.Context(), ownerScope(pathName, ids[0]), ids[1])
		if err != nil {
			s.imageFailure(w, r, "get diagram image", err)
			return
		}

		web.ServeImage(w, image)
	}
}

// handleDiagramMentionable gets who a comment on a team's, department's or organization's diagram can mention
//
//	@Summary		Get Diagram Mentionable
//	@Description	gets the people a comment on the diagram can mention
//	@Tags			diagram
//	@Produce		json
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiMentionable}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/diagrams/{diagramId}/mentionable [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/mentionable [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/mentionable [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/mentionable [get]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/mentionable [get]
func (s *Service) handleDiagramMentionable(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		scope := ownerScope(pathName, ids[0])
		if _, err := s.DiagramDataSvc.GetDiagram(r.Context(), scope, ids[1]); err != nil {
			s.diagramFailure(w, r, "get diagram", err)
			return
		}
		people, err := s.Owners.Mentionable(r.Context(), scope)
		if err != nil {
			s.diagramFailure(w, r, "list diagram mentionable", err)
			return
		}

		web.Success(w, http.StatusOK, people, nil)
	}
}
