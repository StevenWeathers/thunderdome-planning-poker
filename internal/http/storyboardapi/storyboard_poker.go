package storyboardapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// storyboardPokerRequestBody is the stories to send to a Planning Poker game, and the game to add them to, or the
// name of a new one
type storyboardPokerRequestBody struct {
	StoryIDs []string `json:"storyIds" validate:"required,min=1,max=100,dive,uuid"`
	// GameID is a game the person facilitates, left empty to make a new game
	GameID string `json:"gameId" validate:"omitempty,uuid"`
	// Name is the name of the new game
	Name string `json:"name" validate:"max=256"`
} //	@name	http.storyboardPokerRequestBody

// handleStoryboardPokerSend handles sending stories of a storyboard to a Planning Poker game
//
//	@Summary		Send Storyboard Stories to Planning Poker
//	@Description	Adds the stories to a Planning Poker game the facilitator runs, or to a new one. The points a story is finalized with are written back to it.
//	@Tags			storyboard
//	@Accept			json
//	@Produce		json
//	@Param			storyboardId	path	string						true	"the storyboard ID"
//	@Param			body			body	storyboardPokerRequestBody	true	"the stories and the game"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.StoryboardPokerResult}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/poker [post]
func (s *Service) handleStoryboardPokerSend(pokerSvc *poker.Service, sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		storyboardID := r.PathValue("storyboardId")
		if err := validate.Var(storyboardID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		var b storyboardPokerRequestBody
		if err := json.Unmarshal(body, &b); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		b.Name = strings.TrimSpace(b.Name)
		if err := validate.Struct(b); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if b.GameID == "" && b.Name == "" {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "STORYBOARD_POKER_GAME_REQUIRED"))
			return
		}

		// only facilitators send stories
		if err := s.StoryboardDataSvc.ConfirmStoryboardFacilitator(storyboardID, sessionUserID); err != nil {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_STORYBOARD_FACILITATOR"))
			return
		}

		gameID := b.GameID
		if gameID != "" {
			game, err := s.PokerDataSvc.GetGameByID(gameID, sessionUserID)
			if err != nil || !slices.Contains(game.Facilitators, sessionUserID) {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrStoryboardPokerGameInvalid.Error()))
				return
			}
			// being listed as a facilitator isn't enough for someone who may only watch the game
			if !s.Guard.ConfirmParticipantRequest(w, r, thunderdome.SessionTypePoker, gameID) {
				return
			}
			b.Name = game.Name
		} else {
			game, ok := s.createStoryboardPokerGame(w, r, storyboardID, sessionUserID, b.Name)
			if !ok {
				return
			}
			gameID = game.ID
		}

		added, err := s.StoryboardDataSvc.AddStoriesToGame(ctx, storyboardID, gameID, b.StoryIDs,
			fmt.Sprintf("%s/storyboard/%s", s.BaseURL, storyboardID))
		if err != nil {
			// a game made only for these stories isn't left empty behind
			if b.GameID == "" {
				if delErr := s.PokerDataSvc.DeleteGame(gameID); delErr != nil {
					s.Logger.Ctx(ctx).Error("delete storyboard poker game error", zap.Error(delErr),
						zap.String("poker_id", gameID), zap.String("session_user_id", sessionUserID))
				}
			}
			if errors.Is(err, thunderdome.ErrStoryboardPokerStoriesInvalid) {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
			if errors.Is(err, thunderdome.ErrStoryboardPokerGameInvalid) {
				web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
				return
			}
			s.Logger.Ctx(ctx).Error("handleStoryboardPokerSend error", zap.Error(err),
				zap.String("storyboard_id", storyboardID), zap.String("poker_id", gameID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		if b.GameID != "" {
			// the people already in the game see the new stories
			pokerSvc.BroadcastStories(gameID)
		}
		// the cards show which game they were sent to
		sb.StoryPointsChanged(storyboardID)

		web.Success(w, http.StatusOK, thunderdome.StoryboardPokerResult{GameID: gameID, Name: b.Name, Added: added}, nil)
	}
}

// createStoryboardPokerGame makes the game stories of a storyboard are sent to, with the point scale of the storyboard
// and every point of it allowed. It belongs to the team of the storyboard when the person is one of its members. It
// writes the failure itself and reports whether there is a game.
func (s *Service) createStoryboardPokerGame(w http.ResponseWriter, r *http.Request, storyboardID string,
	userID string, name string,
) (*thunderdome.Poker, bool) {
	ctx := r.Context()
	board, err := s.StoryboardDataSvc.GetStoryboardByID(storyboardID, "")
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "STORYBOARD_NOT_FOUND"))
			return nil, false
		}
		s.Logger.Ctx(ctx).Error("storyboard poker get storyboard error", zap.Error(err),
			zap.String("storyboard_id", storyboardID), zap.String("session_user_id", userID))
		web.Failure(w, http.StatusInternalServerError, err)
		return nil, false
	}

	teamID := ""
	if board.TeamID != "" {
		if _, roleErr := s.TeamDataSvc.TeamUserRoleByUserID(ctx, userID, board.TeamID); roleErr == nil {
			teamID = board.TeamID
		}
	}
	if teamID == "" && s.Config.RequireTeams {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "BATTLE_CREATION_REQUIRES_TEAM"))
		return nil, false
	}

	var scale *thunderdome.EstimationScale
	if board.EstimationScaleID != "" {
		scale, err = s.PokerDataSvc.GetEstimationScale(ctx, board.EstimationScaleID)
	} else {
		scale, err = s.PokerDataSvc.GetDefaultPublicEstimationScale(ctx)
	}
	if err != nil {
		s.Logger.Ctx(ctx).Error("storyboard poker estimation scale error", zap.Error(err),
			zap.String("storyboard_id", storyboardID), zap.String("session_user_id", userID))
		web.Failure(w, http.StatusInternalServerError, err)
		return nil, false
	}

	timer := thunderdome.PokerVoteTimer{}
	var game *thunderdome.Poker
	if teamID != "" {
		game, err = s.PokerDataSvc.TeamCreateGame(ctx, teamID, userID, name, scale.ID, scale.Values, nil, false,
			"ceil", "", "", false, "sync", timer)
	} else {
		game, err = s.PokerDataSvc.CreateGame(ctx, userID, name, scale.ID, scale.Values, nil, false, "ceil", "", "",
			false, "sync", timer)
	}
	if err != nil {
		s.Logger.Ctx(ctx).Error("storyboard poker create game error", zap.Error(err),
			zap.String("storyboard_id", storyboardID), zap.String("session_user_id", userID))
		web.Failure(w, http.StatusInternalServerError, err)
		return nil, false
	}

	// a storyboard of a project makes games of the project
	if board.ProjectID != "" {
		if err := s.ProjectDataSvc.AssociatePoker(ctx, board.ProjectID, game.ID); err != nil {
			s.Logger.Ctx(ctx).Error("storyboard poker associate project error", zap.Error(err),
				zap.String("poker_id", game.ID), zap.String("project_id", board.ProjectID),
				zap.String("session_user_id", userID))
			if delErr := s.PokerDataSvc.DeleteGame(game.ID); delErr != nil {
				s.Logger.Ctx(ctx).Error("delete storyboard poker game error", zap.Error(delErr),
					zap.String("poker_id", game.ID), zap.String("session_user_id", userID))
			}
			web.Failure(w, http.StatusInternalServerError, err)
			return nil, false
		}
	}

	return game, true
}
