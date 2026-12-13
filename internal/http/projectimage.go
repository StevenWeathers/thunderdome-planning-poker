package http

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// imageTransferTimeout allows for slow connections, the server's own timeouts are set for small requests
const imageTransferTimeout = 2 * time.Minute

type projectImageResponse struct {
	ID string `json:"id"`
}

// isImageUpload matches the route that uploads a project's image, which takes a larger body than JSON requests and
// applies its own limit after confirming who is asking
func isImageUpload(r *http.Request, prefix string) bool {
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
//	@Success		200			{object}	standardJsonResponse{data=projectImageResponse}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		413			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/images [post]
func (s *Service) handleProjectImageUpload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		image, err := readImageUpload(w, r)
		if err != nil {
			s.workItemFailure(w, r, "upload image", err)
			return
		}

		maxTotal, err := s.projectImagesLimit(r.Context(), ids[0])
		if err != nil {
			s.workItemFailure(w, r, "upload image", err)
			return
		}

		userID, _ := r.Context().Value(contextKeyUserID).(string)
		id, err := s.WorkItemDataSvc.CreateImage(r.Context(), ids[0], userID, image, maxTotal)
		if err != nil {
			s.workItemFailure(w, r, "upload image", err)
			return
		}

		s.Success(w, r, http.StatusOK, projectImageResponse{ID: id}, nil)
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
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/images/{imageId} [get]
func (s *Service) handleGetProjectImage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "imageId")
		if !ok {
			return
		}

		image, err := s.WorkItemDataSvc.GetImage(r.Context(), ids[0], ids[1])
		if err != nil {
			s.workItemFailure(w, r, "get image", err)
			return
		}

		serveImage(w, image)
	}
}

// readImageUpload reads an image sent as the request body and checks that it is one that can be kept
func readImageUpload(w http.ResponseWriter, r *http.Request) (thunderdome.ProjectImage, error) {
	var none thunderdome.ProjectImage

	// other sites can't send an image content type without the browser asking first
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || !strings.HasPrefix(mediaType, "image/") {
		return none, thunderdome.ErrImageInvalid
	}

	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(imageTransferTimeout))
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, thunderdome.ProjectImageMaxBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return none, thunderdome.ErrImageTooLarge
		}
		return none, thunderdome.ErrImageInvalid
	}

	// the bytes decide the type, not what the request claims, and the dimensions are checked without decoding
	return thunderdome.NewProjectImage(data)
}

// projectImagesLimit is the most the project's images may take up together
func (s *Service) projectImagesLimit(ctx context.Context, projectID string) (int64, error) {
	paid, err := s.projectIsPaid(ctx, projectID)
	if err != nil || !paid {
		return thunderdome.ProjectImagesMaxFreeBytes, err
	}

	return thunderdome.ProjectImagesMaxTotalBytes, nil
}

func serveImage(w http.ResponseWriter, image *thunderdome.ProjectImage) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(imageTransferTimeout))
	w.Header().Set("Content-Type", image.ContentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(image.Data)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// only the viewer's browser may keep it, and not for so long that lost access goes unnoticed
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(image.Data)
}
