package projectapi

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/pokerapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// handleGetProjectPokerGames retrieves Planning Poker games for a specific project
//
//	@Summary		Get Project Planning Poker Games
//	@Description	Retrieve Planning Poker games for a specific project
//	@Tags			projects,poker
//	@Produce		json
//	@Param			teamId		query	string	false	"a project team the new session belongs to"
//	@Param			projectId	path	string	true	"the project ID to get Planning Poker games for"
//	@Param			limit		query	int		false	"Max number of results to return"
//	@Param			offset		query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200			object	http.standardJsonResponse{data=[]thunderdome.Poker}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/poker [get]
func (s *Service) handleGetProjectPokerGames() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		projectID := r.PathValue("projectId")
		idErr := validate.Var(projectID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		limit, offset := web.LimitOffset(r)

		games, err := s.ProjectDataSvc.ListPokerGames(ctx, projectID, limit, offset)
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINTERNAL, err.Error()))
			return
		}

		web.Success(w, http.StatusOK, games, nil)
	}
}

// handleCreateProjectPokerGame creates a new Planning Poker game associated with a specific project
//
//	@Summary		Create Project Planning Poker Game
//	@Description	Create a new Planning Poker game associated with a specific project
//	@Tags			projects,poker
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path	string						true	"the project ID to associate the Planning Poker game with"
//	@Param			body		body	pokerapi.BattleRequestBody	true	"The Planning Poker game request body"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.Poker}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/poker [post]
func (s *Service) handleCreateProjectPokerGame() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		projectID := r.PathValue("projectId")
		if err := validate.Var(projectID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var b = pokerapi.BattleRequestBody{}
		jsonErr := json.Unmarshal(body, &b)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(b)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		// set a default for backwards compatibility
		scale := &thunderdome.EstimationScale{}
		var scaleErr error
		if b.EstimationScaleID == "" {
			scale, scaleErr = s.PokerDataSvc.GetDefaultPublicEstimationScale(ctx)
			if scaleErr != nil {
				s.Logger.Error("create poker error", zap.Error(scaleErr))
				web.Failure(w, http.StatusInternalServerError, scaleErr)
				return
			}
			b.EstimationScaleID = scale.ID
		} else {
			scale, scaleErr = s.PokerDataSvc.GetEstimationScale(ctx, b.EstimationScaleID)
			if scaleErr != nil {
				s.Logger.Error("create poker error", zap.Error(scaleErr))
				web.Failure(w, http.StatusInternalServerError, scaleErr)
				return
			}
		}

		scope, _, ok := s.projectSessionScope(w, r)
		if !ok {
			return
		}
		if !projectCanUse(scope, scale.IsPublic, scale.OrganizationID, scale.TeamID) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "ESTIMATION_SCALE_NOT_FOUND"))
			return
		}

		// verify that the point values allowed are in the estimation scale
		for _, point := range b.PointValuesAllowed {
			if !slices.Contains(scale.Values, point) {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "POINT_VALUES_NOT_IN_SCALE"))
				return
			}
		}

		// before the game is made, so that a refused item doesn't leave an empty one behind
		if len(b.WorkItemIds) > 0 {
			if !s.Config.FeatureProject {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrGameItemInvalid.Error()))
				return
			}
			if err := s.WorkItemDataSvc.CheckGameItems(ctx, projectID, sessionUserID, b.WorkItemIds); err != nil {
				failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "check poker work items", err)
				return
			}
		}

		var newGame *thunderdome.Poker
		var err error
		// a team's games belong to the team
		if scope.TeamID != "" {
			newGame, err = s.PokerDataSvc.TeamCreateGame(ctx, scope.TeamID, sessionUserID, b.Name, b.EstimationScaleID, b.PointValuesAllowed, b.Stories, b.AutoFinishVoting, b.PointAverageRounding, b.JoinCode, b.FacilitatorCode, b.HideVoterIdentity, b.VotingMode, b.VoteTimer())
		} else {
			newGame, err = s.PokerDataSvc.CreateGame(ctx, sessionUserID, b.Name, b.EstimationScaleID, b.PointValuesAllowed, b.Stories, b.AutoFinishVoting, b.PointAverageRounding, b.JoinCode, b.FacilitatorCode, b.HideVoterIdentity, b.VotingMode, b.VoteTimer())
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("handlePokerCreate error", zap.Error(err),
				zap.String("entity_user_id", sessionUserID), zap.String("poker_name", b.Name),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		if b.VotingMode == thunderdome.PokerVotingModeAffinity && b.AffinitySortStyle == thunderdome.PokerAffinityStyleTurns {
			// the game is made by now, so a failure leaves it sorting freely, which its facilitator can change
			if _, err := s.PokerDataSvc.SetAffinityStyle(ctx, newGame.ID, b.AffinitySortStyle); err != nil {
				s.Logger.Ctx(ctx).Error("handlePokerCreate set sorting style error", zap.Error(err),
					zap.String("poker_id", newGame.ID), zap.String("session_user_id", sessionUserID))
			}
		}

		err = s.ProjectDataSvc.AssociatePoker(ctx, projectID, newGame.ID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handlePokerCreate associate poker with project error", zap.Error(err),
				zap.String("poker_id", newGame.ID),
				zap.String("project_id", projectID),
				zap.String("session_user_id", sessionUserID))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if len(b.WorkItemIds) > 0 {
			if err := s.WorkItemDataSvc.AddItemsToGame(ctx, newGame.ID, sessionUserID, b.WorkItemIds,
				s.WorkItemURL); err != nil {
				failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "add poker work items", err)
				return
			}
		}

		// when facilitators array is passed add additional facilitators to poker
		if len(b.Facilitators) > 0 {
			updatedFacilitators, err := s.PokerDataSvc.AddFacilitatorsByEmail(ctx, newGame.ID, b.Facilitators)
			if err != nil {
				s.Logger.Error("error adding additional poker facilitators", zap.String("poker_id", newGame.ID),
					zap.String("entity_user_id", sessionUserID), zap.Any("poker_facilitators", b.Facilitators),
					zap.String("session_user_id", sessionUserID))
			} else {
				newGame.Facilitators = updatedFacilitators
			}
		}

		web.Success(w, http.StatusOK, newGame, nil)
	}
}

// handleProjectPokerGameRemove handles removing Planning Poker game from a project
//
//	@Summary		Remove Project Planning Poker Game
//	@Description	Remove a Planning Poker game from the project
//	@Tags			projects,poker
//	@Produce		json
//	@Param			projectId	path	string	true	"the project ID"
//	@Param			gameId		path	string	true	"the game ID"
//	@Success		200			object	http.standardJsonResponse{}
//	@Success		403			object	http.standardJsonResponse{}
//	@Success		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/poker/{gameId} [delete]
func (s *Service) handleProjectPokerGameRemove() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		projectID := r.PathValue("projectId")
		idErr := validate.Var(projectID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		gameID := r.PathValue("gameId")
		idErr = validate.Var(gameID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		err := s.ProjectDataSvc.RemovePokerGame(ctx, projectID, gameID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleProjectPokerGameRemove error", zap.Error(err), zap.String("project_id", projectID),
				zap.String("game_id", gameID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleLinkProjectPokerGame links an existing Planning Poker game to a project
//
//	@Summary		Link Project Planning Poker Game
//	@Description	Link a Planning Poker game the session user facilitates to the project
//	@Tags			projects,poker
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			gameId		path		string	true	"the game ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/poker/{gameId} [post]
func (s *Service) handleLinkProjectPokerGame() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.linkProjectSession(w, r, "gameId", thunderdome.SessionTypePoker, s.PokerDataSvc.ConfirmFacilitator,
			func(projectID string, gameID string) error {
				return s.ProjectDataSvc.AssociatePoker(r.Context(), projectID, gameID)
			})
	}
}
