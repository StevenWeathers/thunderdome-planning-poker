package storyboardapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// MaxStoryboardImportBodyBytes is the most an import of up to the most rows can take, with room for long values
const MaxStoryboardImportBodyBytes = int64(4 << 20)

// IsStoryboardImport matches the API route that takes the rows of an import as its body, which applies its own limit
// once it has confirmed who is asking
func IsStoryboardImport(r *http.Request, prefix string) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix+"/api/storyboards/")
	if !ok || r.Method != http.MethodPost {
		return false
	}
	parts := strings.Split(rest, "/")

	return len(parts) == 2 && parts[0] != "" && parts[1] == "import"
}

type storyboardImportRequestBody struct {
	Rows []thunderdome.StoryboardImportRow `json:"rows"`
	// DryRun says what would be added, without adding it
	DryRun bool `json:"dryRun"`
} //	@name	http.storyboardImportRequestBody

// handleStoryboardImport handles adding the stories of a CSV file to a storyboard
//
//	@Summary		Import Storyboard Stories
//	@Description	Adds stories, in the columns of the CSV export, to the goals and columns they name, making those that are missing. Nothing is changed or removed, and nothing is added while a row has an error. With dryRun it only says what would be added. Facilitators only.
//	@Tags			storyboard
//	@Accept			json
//	@Produce		json
//	@Param			storyboardId	path	string						true	"the storyboard ID"
//	@Param			rows			body	storyboardImportRequestBody	true	"the rows to import"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.StoryboardImportResult}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		413				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/import [post]
func (s *Service) handleStoryboardImport(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		storyboardID := r.PathValue("storyboardId")
		if !s.confirmSnapshotFacilitator(w, r, storyboardID, sessionUserID) {
			return
		}

		var body storyboardImportRequestBody
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxStoryboardImportBodyBytes)).Decode(&body); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				web.Failure(w, http.StatusRequestEntityTooLarge, web.Errorf(web.EINVALID, "REQUEST_TOO_LARGE"))
				return
			}
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		result, err := s.StoryboardDataSvc.ImportStoryboardRows(ctx, storyboardID, sessionUserID, body.Rows, body.DryRun)
		if err != nil {
			if errors.Is(err, thunderdome.ErrStoryboardImportInvalid) {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
			s.Logger.Ctx(ctx).Error("handleStoryboardImport error", zap.Error(err),
				zap.String("storyboard_id", storyboardID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		if result.Applied {
			sb.RecordHistory(ctx, storyboardID, sessionUserID, "stories_imported", "")
			if err := sb.BoardRestored(ctx, storyboardID); err != nil {
				s.Logger.Ctx(ctx).Error("handleStoryboardImport broadcast error", zap.Error(err),
					zap.String("storyboard_id", storyboardID))
			}
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}
