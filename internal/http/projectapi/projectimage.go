package projectapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// projectImageResponse is shared with the wiki handlers
type projectImageResponse = web.ProjectImageResponse

// IsImageUpload matches the route that uploads a project's image, which takes a larger body than JSON requests and
// applies its own limit after confirming who is asking
func IsImageUpload(r *http.Request, prefix string) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix+"/api/projects/")
	if !ok || r.Method != http.MethodPost {
		return false
	}
	projectID, ok := strings.CutSuffix(rest, "/images")

	return ok && projectID != "" && !strings.Contains(projectID, "/")
}

// handleProjectImageUpload stores an image for use in the project's rich text
//
//	@Summary		Upload Project Image
//	@Description	stores a PNG, JPEG, GIF or WebP image sent as the request body, of at most 5 MB, 20000 pixels a side
//	@Description	and 128 MB once decoded. Images are stored as sent, resize them before uploading. A project holds
//	@Description	200 MB of images, or 100 MB without a subscription where the instance requires one.
//	@Tags			workItem
//	@Accept			png,jpeg,gif
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			image		body		string	true	"the image file"
//	@Success		200			{object}	http.standardJsonResponse{data=web.ProjectImageResponse}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		413			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/images [post]
func (s *Service) handleProjectImageUpload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		image, err := web.ReadImageUpload(w, r)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "upload image", err)
			return
		}

		maxTotal, err := s.ProjectImagesLimit(r.Context(), ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "upload image", err)
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		id, err := s.WorkItemDataSvc.CreateImage(r.Context(), ids[0], userID, image, maxTotal)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "upload image", err)
			return
		}

		web.Success(w, http.StatusOK, projectImageResponse{ID: id}, nil)
	}
}

// handleGetProjectImage serves one of a project's images
//
//	@Summary		Get Project Image
//	@Description	get an image uploaded to the project
//	@Tags			workItem
//	@Produce		png,jpeg,gif
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			imageId		path		string	true	"the image ID"
//	@Success		200			{file}		file
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/images/{imageId} [get]
func (s *Service) handleGetProjectImage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "imageId")
		if !ok {
			return
		}

		image, err := s.WorkItemDataSvc.GetImage(r.Context(), ids[0], ids[1])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get image", err)
			return
		}

		web.ServeImage(w, image)
	}
}

// ProjectImagesLimit is the most the project's images may take up together
func (s *Service) ProjectImagesLimit(ctx context.Context, projectID string) (int64, error) {
	paid, err := s.Guard.ProjectIsPaid(ctx, projectID)
	if err != nil || !paid {
		return thunderdome.ProjectImagesMaxFreeBytes, err
	}

	return thunderdome.ProjectImagesMaxTotalBytes, nil
}
