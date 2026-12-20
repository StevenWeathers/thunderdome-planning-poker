package storyboardapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// storyboardSnapshotRequestBody is the name a snapshot is saved under
type storyboardSnapshotRequestBody struct {
	Name string `json:"name" validate:"required,max=255"`
} //	@name	http.storyboardSnapshotRequestBody

// handleStoryboardHistory handles getting what has been done to a storyboard, the latest first
//
//	@Summary		Get Storyboard History
//	@Description	Gets the activity log of the storyboard, which is kept for the configured number of days
//	@Tags			storyboard
//	@Produce		json
//	@Param			storyboardId	path	string	true	"the storyboard ID"
//	@Param			limit			query	int		false	"Max number of events"
//	@Param			offset			query	int		false	"Starting point for events"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.StoryboardEvent}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/history [get]
func (s *Service) handleStoryboardHistory() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		storyboardID := r.PathValue("storyboardId")
		if err := validate.Var(storyboardID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		limit, offset := web.LimitOffset(r)
		if limit > thunderdome.StoryboardHistoryMaxLimit {
			limit = thunderdome.StoryboardHistoryMaxLimit
		}

		events, err := s.StoryboardDataSvc.GetStoryboardEvents(ctx, storyboardID, sessionUserID, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleStoryboardHistory error", zap.Error(err),
				zap.String("storyboard_id", storyboardID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, events, nil)
	}
}

// handleStoryboardArchive handles getting the stories that were archived
//
//	@Summary		Get Storyboard Archive
//	@Description	Gets the stories that were taken off the board
//	@Tags			storyboard
//	@Produce		json
//	@Param			storyboardId	path	string	true	"the storyboard ID"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.StoryboardArchivedStory}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/archive [get]
func (s *Service) handleStoryboardArchive() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		storyboardID := r.PathValue("storyboardId")
		if err := validate.Var(storyboardID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		stories, err := s.StoryboardDataSvc.GetStoryboardArchive(ctx, storyboardID, sessionUserID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleStoryboardArchive error", zap.Error(err),
				zap.String("storyboard_id", storyboardID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, stories, nil)
	}
}

// confirmSnapshotFacilitator writes the failure itself and reports whether the person facilitates the storyboard
func (s *Service) confirmSnapshotFacilitator(w http.ResponseWriter, r *http.Request, storyboardID string, userID string) bool {
	if err := validate.Var(storyboardID, "required,uuid"); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}
	if err := s.StoryboardDataSvc.ConfirmStoryboardFacilitator(storyboardID, userID); err != nil {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_STORYBOARD_FACILITATOR"))
		return false
	}

	return true
}

// handleStoryboardSnapshots handles getting the snapshots saved of a storyboard
//
//	@Summary		Get Storyboard Snapshots
//	@Description	Gets the named snapshots of the storyboard, for its facilitators
//	@Tags			storyboard
//	@Produce		json
//	@Param			storyboardId	path	string	true	"the storyboard ID"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.StoryboardSnapshot}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/snapshots [get]
func (s *Service) handleStoryboardSnapshots() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		storyboardID := r.PathValue("storyboardId")
		if !s.confirmSnapshotFacilitator(w, r, storyboardID, sessionUserID) {
			return
		}

		snapshots, err := s.StoryboardDataSvc.GetStoryboardSnapshots(ctx, storyboardID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleStoryboardSnapshots error", zap.Error(err),
				zap.String("storyboard_id", storyboardID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, snapshots, nil)
	}
}

// handleStoryboardSnapshotCreate handles saving the storyboard as it is now
//
//	@Summary		Create Storyboard Snapshot
//	@Description	Saves the structure and stories of the storyboard under a name, up to a limit per storyboard
//	@Tags			storyboard
//	@Accept			json
//	@Produce		json
//	@Param			storyboardId	path	string							true	"the storyboard ID"
//	@Param			body			body	storyboardSnapshotRequestBody	true	"the name"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.StoryboardSnapshot}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		409				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/snapshots [post]
func (s *Service) handleStoryboardSnapshotCreate(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		storyboardID := r.PathValue("storyboardId")
		if !s.confirmSnapshotFacilitator(w, r, storyboardID, sessionUserID) {
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		var b storyboardSnapshotRequestBody
		if err := json.Unmarshal(body, &b); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		b.Name = strings.TrimSpace(b.Name)
		if err := validate.Struct(b); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		snapshot, err := s.StoryboardDataSvc.CreateStoryboardSnapshot(ctx, storyboardID, sessionUserID, b.Name)
		if err != nil {
			if errors.Is(err, thunderdome.ErrStoryboardSnapshotLimit) {
				web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
				return
			}
			s.Logger.Ctx(ctx).Error("handleStoryboardSnapshotCreate error", zap.Error(err),
				zap.String("storyboard_id", storyboardID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		sb.RecordHistory(ctx, storyboardID, sessionUserID, "snapshot_created", snapshot.Name)

		web.Success(w, http.StatusOK, snapshot, nil)
	}
}

// handleStoryboardSnapshotDelete handles forgetting a snapshot
//
//	@Summary		Delete Storyboard Snapshot
//	@Description	Deletes a snapshot of the storyboard, which leaves the storyboard as it is
//	@Tags			storyboard
//	@Produce		json
//	@Param			storyboardId	path	string	true	"the storyboard ID"
//	@Param			snapshotId		path	string	true	"the snapshot ID"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/snapshots/{snapshotId} [delete]
func (s *Service) handleStoryboardSnapshotDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		storyboardID := r.PathValue("storyboardId")
		snapshotID := r.PathValue("snapshotId")
		if !s.confirmSnapshotFacilitator(w, r, storyboardID, sessionUserID) {
			return
		}
		if err := validate.Var(snapshotID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.StoryboardDataSvc.DeleteStoryboardSnapshot(ctx, storyboardID, snapshotID); err != nil {
			if errors.Is(err, thunderdome.ErrStoryboardSnapshotNotFound) {
				web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
				return
			}
			s.Logger.Ctx(ctx).Error("handleStoryboardSnapshotDelete error", zap.Error(err),
				zap.String("storyboard_id", storyboardID), zap.String("snapshot_id", snapshotID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleStoryboardSnapshotRestore handles putting the storyboard back as a snapshot has it
//
//	@Summary		Restore Storyboard Snapshot
//	@Description	Replaces the structure and stories of the storyboard with the snapshot's. Everyone on the board is given the result.
//	@Tags			storyboard
//	@Produce		json
//	@Param			storyboardId	path	string	true	"the storyboard ID"
//	@Param			snapshotId		path	string	true	"the snapshot ID"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/snapshots/{snapshotId}/restore [post]
func (s *Service) handleStoryboardSnapshotRestore(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		storyboardID := r.PathValue("storyboardId")
		snapshotID := r.PathValue("snapshotId")
		if !s.confirmSnapshotFacilitator(w, r, storyboardID, sessionUserID) {
			return
		}
		if err := validate.Var(snapshotID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		name, err := s.StoryboardDataSvc.RestoreStoryboardSnapshot(ctx, storyboardID, snapshotID)
		if err != nil {
			if errors.Is(err, thunderdome.ErrStoryboardSnapshotNotFound) {
				web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
				return
			}
			s.Logger.Ctx(ctx).Error("handleStoryboardSnapshotRestore error", zap.Error(err),
				zap.String("storyboard_id", storyboardID), zap.String("snapshot_id", snapshotID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		sb.RecordHistory(ctx, storyboardID, sessionUserID, "snapshot_restored", name)
		if err := sb.BoardRestored(ctx, storyboardID); err != nil {
			s.Logger.Ctx(ctx).Error("handleStoryboardSnapshotRestore broadcast error", zap.Error(err),
				zap.String("storyboard_id", storyboardID))
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleStoryboardMentionable handles getting the people who can be mentioned in the comments of a storyboard
//
//	@Summary		Get Storyboard Mentionable People
//	@Description	Gets the people who can be mentioned in a story comment: those who joined the storyboard and, when it has no join code, its team and project members
//	@Tags			storyboard
//	@Produce		json
//	@Param			storyboardId	path	string	true	"the storyboard ID"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.StoryboardMentionable}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/mentionable [get]
func (s *Service) handleStoryboardMentionable() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		storyboardID := r.PathValue("storyboardId")
		if err := validate.Var(storyboardID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		people, err := s.StoryboardDataSvc.GetStoryboardMentionable(ctx, storyboardID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleStoryboardMentionable error", zap.Error(err),
				zap.String("storyboard_id", storyboardID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, people, nil)
	}
}
