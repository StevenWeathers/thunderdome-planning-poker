package sketchboardapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// IsImageUpload reports whether the request uploads a picture for a sketchboard, which is larger than other requests
func IsImageUpload(r *http.Request, prefix string) bool {
	path := strings.TrimPrefix(r.URL.Path, prefix+"/api/")

	return r.Method == http.MethodPost && strings.Contains(path, "/sketchboards/") && strings.HasSuffix(path, "/images")
}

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
	s.failure(w, r, action, err)
}

// boardOf checks that the request's sketchboard is one of its owner's
func (s *Service) boardOf(w http.ResponseWriter, r *http.Request, pathName string) (thunderdome.SketchboardScope, bool) {
	owner, id, ok := scopeAndID(w, r, pathName)
	if !ok {
		return owner, false
	}
	if _, err := s.SketchboardDataSvc.GetSketchboard(r.Context(), owner, id, 1); err != nil {
		s.failure(w, r, "get sketchboard", err)
		return owner, false
	}

	return owner, true
}

// handleImageUpload stores a picture to put on a sketchboard
//
//	@Summary		Upload Sketchboard Image
//	@Description	stores a PNG, JPEG, GIF or WebP image sent as the request body, of at most 5 MB, 20000 pixels a side
//	@Description	and 128 MB once decoded. It counts towards the images of the project, or of the wiki of another owner,
//	@Description	which may take 200 MB, or 100 MB without a subscription where the instance requires one.
//	@Tags			sketchboard
//	@Accept			png,jpeg,gif
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Param			image			body		string	true	"the image file"
//	@Success		200				{object}	http.standardJsonResponse{data=web.ProjectImageResponse}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		413				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/images [post]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/images [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/images [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/images [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/images [post]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/images [post]
func (s *Service) handleImageUpload(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := s.boardOf(w, r, pathName)
		if !ok {
			return
		}
		image, err := web.ReadImageUpload(w, r)
		if err != nil {
			s.imageFailure(w, r, "upload sketchboard image", err)
			return
		}
		id, err := s.Images.Add(r.Context(), owner, r.PathValue("orgId"), userID(r), image)
		if err != nil {
			s.imageFailure(w, r, "upload sketchboard image", err)
			return
		}

		web.Success(w, http.StatusOK, web.ProjectImageResponse{ID: id}, nil)
	}
}

// handleGetImage serves a picture on a sketchboard
//
//	@Summary		Get Sketchboard Image
//	@Description	get a picture of the sketchboard's owner, for everyone who can see the sketchboard
//	@Tags			sketchboard
//	@Produce		png,jpeg,gif
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Param			imageId			path		string	true	"the image ID"
//	@Success		200				{file}		file
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/images/{imageId} [get]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/images/{imageId} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/images/{imageId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/images/{imageId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/images/{imageId} [get]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/images/{imageId} [get]
func (s *Service) handleGetImage(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := s.boardOf(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "imageId")
		if !ok {
			return
		}
		image, err := s.Images.Get(r.Context(), owner, ids[0])
		if err != nil {
			s.imageFailure(w, r, "get sketchboard image", err)
			return
		}

		web.ServeImage(w, image)
	}
}
