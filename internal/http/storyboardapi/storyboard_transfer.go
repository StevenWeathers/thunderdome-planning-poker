package storyboardapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type storyboardDuplicateRequestBody struct {
	// Name of the copy, which is the name of the storyboard with " (copy)" after it when left out
	Name string `json:"name" validate:"max=256"`
} //	@name	http.storyboardDuplicateRequestBody

// duplicateTeamID is the team a copy belongs to, which is that of the storyboard when the person is on it, and none
// when they are not
func (s *Service) duplicateTeamID(ctx context.Context, board *thunderdome.Storyboard, userID string) string {
	if board.TeamID == "" {
		return ""
	}
	if _, err := s.TeamDataSvc.TeamUserRoleByUserID(ctx, userID, board.TeamID); err != nil {
		return ""
	}

	return board.TeamID
}

// handleStoryboardDuplicate handles making a copy of a storyboard
//
//	@Summary		Duplicate Storyboard
//	@Description	Makes a copy of the storyboard for the facilitator, with its goals, columns, stories, releases, personas and settings. People, comments, attachments and history are not copied. The copy belongs to the same team when the facilitator is on it.
//	@Tags			storyboard
//	@Accept			json
//	@Produce		json
//	@Param			storyboardId	path	string							true	"the storyboard ID to copy"
//	@Param			storyboard		body	storyboardDuplicateRequestBody	false	"the name of the copy"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.Storyboard}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/duplicate [post]
func (s *Service) handleStoryboardDuplicate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		storyboardID := r.PathValue("storyboardId")
		if !s.confirmSnapshotFacilitator(w, r, storyboardID, sessionUserID) {
			return
		}

		var body storyboardDuplicateRequestBody
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if len(strings.TrimSpace(string(raw))) > 0 {
			if err := json.Unmarshal(raw, &body); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}
		body.Name = strings.TrimSpace(body.Name)
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		source, err := s.StoryboardDataSvc.GetStoryboardByID(storyboardID, sessionUserID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "STORYBOARD_NOT_FOUND"))
				return
			}
			s.Logger.Ctx(ctx).Error("handleStoryboardDuplicate get storyboard error", zap.Error(err),
				zap.String("storyboard_id", storyboardID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		teamID := s.duplicateTeamID(ctx, source, sessionUserID)
		if teamID == "" && s.Config.RequireTeams {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "STORYBOARD_CREATION_REQUIRES_TEAM"))
			return
		}
		name := body.Name
		if name == "" {
			name = strings.TrimSpace(source.Name)
			if runes := []rune(name); len(runes) > thunderdome.StoryboardNameMaxLength-7 {
				name = string(runes[:thunderdome.StoryboardNameMaxLength-7])
			}
			name += " (copy)"
		}

		copied, err := s.StoryboardDataSvc.DuplicateStoryboard(ctx, storyboardID, sessionUserID, name, teamID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "STORYBOARD_NOT_FOUND"))
				return
			}
			s.Logger.Ctx(ctx).Error("handleStoryboardDuplicate error", zap.Error(err),
				zap.String("storyboard_id", storyboardID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, copied, nil)
	}
}

type storyboardTransferRequestBody struct {
	// TargetStoryboardID is the storyboard the stories go to, which the person must facilitate as well
	TargetStoryboardID string   `json:"targetStoryboardId" validate:"required,uuid"`
	GoalID             string   `json:"goalId" validate:"required,uuid"`
	ColumnID           string   `json:"columnId" validate:"required,uuid"`
	StoryIDs           []string `json:"storyIds" validate:"required,min=1,max=500,dive,uuid"`
	// Move takes the stories off this storyboard, which a copy does not
	Move bool `json:"move"`
} //	@name	http.storyboardTransferRequestBody

// handleStoryboardStoriesTransfer handles copying or moving stories to another storyboard
//
//	@Summary		Copy or Move Storyboard Stories
//	@Description	Copies or moves stories to the end of a column of another storyboard, which the facilitator must facilitate too (a copy can also stay on the same storyboard). Labels and releases are matched by name, an assignee stays when they are on the target, and comments come along. A move keeps attachments, a copy leaves them behind.
//	@Tags			storyboard
//	@Accept			json
//	@Produce		json
//	@Param			storyboardId	path	string							true	"the storyboard ID the stories are on"
//	@Param			transfer		body	storyboardTransferRequestBody	true	"the stories and where they go"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.StoryboardTransferResult}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/stories/transfer [post]
func (s *Service) handleStoryboardStoriesTransfer(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		storyboardID := r.PathValue("storyboardId")
		if !s.confirmSnapshotFacilitator(w, r, storyboardID, sessionUserID) {
			return
		}

		var body storyboardTransferRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if body.TargetStoryboardID != storyboardID && !s.confirmSnapshotFacilitator(w, r, body.TargetStoryboardID, sessionUserID) {
			return
		}

		result, err := s.StoryboardDataSvc.TransferStoryboardStories(ctx, storyboardID, body.TargetStoryboardID,
			body.GoalID, body.ColumnID, body.StoryIDs, body.Move, sessionUserID)
		if err != nil {
			if errors.Is(err, thunderdome.ErrStoryboardTransferInvalid) || errors.Is(err, thunderdome.ErrStoryboardTransferLabelLimit) {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
			s.Logger.Ctx(ctx).Error("handleStoryboardStoriesTransfer error", zap.Error(err),
				zap.String("storyboard_id", storyboardID), zap.String("target_storyboard_id", body.TargetStoryboardID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		count := strconv.Itoa(result.Stories)
		boards := []string{body.TargetStoryboardID}
		if body.Move {
			sb.RecordHistory(ctx, storyboardID, sessionUserID, "stories_moved_out", count)
			sb.RecordHistory(ctx, body.TargetStoryboardID, sessionUserID, "stories_moved_in", count)
			boards = append(boards, storyboardID)
		} else {
			sb.RecordHistory(ctx, body.TargetStoryboardID, sessionUserID, "stories_copied_in", count)
		}
		for _, id := range boards {
			if err := sb.BoardRestored(ctx, id); err != nil {
				s.Logger.Ctx(ctx).Error("handleStoryboardStoriesTransfer broadcast error", zap.Error(err),
					zap.String("storyboard_id", id))
			}
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleStoryboardTransferTargets handles listing the storyboards stories can be copied or moved to
//
//	@Summary		Storyboard Transfer Targets
//	@Description	Lists the storyboards the facilitator facilitates, with their goals and columns, which is where stories can be copied or moved to
//	@Tags			storyboard
//	@Produce		json
//	@Param			storyboardId	path	string	true	"the storyboard ID the stories are on"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.StoryboardTransferTarget}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/transfer-targets [get]
func (s *Service) handleStoryboardTransferTargets() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		if !s.confirmSnapshotFacilitator(w, r, r.PathValue("storyboardId"), sessionUserID) {
			return
		}

		targets, err := s.StoryboardDataSvc.GetStoryboardTransferTargets(ctx, sessionUserID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleStoryboardTransferTargets error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, targets, nil)
	}
}
