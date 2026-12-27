package pokerapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetUserGames looks up Planning Poker games associated with UserID
//
//	@Summary		Get Planning Poker Games
//	@Description	get list of Planning Poker games for the user
//	@Tags			poker
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID to get Planning Poker games for"
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.Poker}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/battles [get]
func (s *Service) handleGetUserGames() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, offset := web.LimitOffset(r)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		games, count, err := s.PokerDataSvc.GetGamesByUser(userID, limit, offset)
		if err != nil {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "BATTLE_NOT_FOUND"))
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, games, meta)
	}
}

type BattleRequestBody struct {
	Name                 string               `json:"name" validate:"required"`
	EstimationScaleID    string               `json:"estimationScaleId"`
	PointValuesAllowed   []string             `json:"pointValuesAllowed" validate:"required"`
	AutoFinishVoting     bool                 `json:"autoFinishVoting"`
	Stories              []*thunderdome.Story `json:"plans"`
	PointAverageRounding string               `json:"pointAverageRounding" validate:"required,oneof=ceil round floor"`
	HideVoterIdentity    bool                 `json:"hideVoterIdentity"`
	VotingMode           string               `json:"votingMode" validate:"omitempty,oneof=sync async affinity"`
	// AffinitySortStyle is how an Affinity Estimation game starts sorting, free unless said otherwise
	AffinitySortStyle string   `json:"affinitySortStyle" validate:"omitempty,oneof=free turns"`
	Facilitators      []string `json:"battleLeaders"`
	JoinCode          string   `json:"joinCode"`
	FacilitatorCode   string   `json:"leaderCode"`
	VoteTimeLimitSec  int      `json:"voteTimeLimitSec" validate:"min=0,max=3600"`
	VoteTimeAutoEnd   bool     `json:"voteTimeAutoEnd"`
	ProjectIds        []string `json:"projectIds"`
	// WorkItemIds are the project's work items to make stories from, only for a project's games
	WorkItemIds []string `json:"workItemIds" validate:"max=100,dive,uuid"`
} //	@name	http.battleRequestBody

func (b BattleRequestBody) VoteTimer() thunderdome.PokerVoteTimer {
	return thunderdome.PokerVoteTimer{VoteTimeLimitSec: b.VoteTimeLimitSec, VoteTimeAutoEnd: b.VoteTimeAutoEnd}
}

// handlePokerCreate handles creating a Planning Poker game
//
//	@Summary		Create Planning Poker Game
//	@Description	Create a Planning Poker game associated to the user
//	@Tags			poker
//	@Produce		json
//	@Param			userId			path	string				true	"the user ID"
//	@Param			orgId			path	string				false	"the organization ID"
//	@Param			departmentId	path	string				false	"the department ID"
//	@Param			teamId			path	string				false	"the team ID"
//	@Param			battle			body	BattleRequestBody	false	"new Planning Poker game object"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.Poker}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/battles [post]
//	@Router			/teams/{teamId}/users/{userId}/battles [post]
//	@Router			/{orgId}/teams/{teamId}/users/{userId}/battles [post]
//	@Router			/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/battles [post]
func (s *Service) handlePokerCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		teamID := r.PathValue("teamId")
		if teamID == "" && s.Config.RequireTeams {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "BATTLE_CREATION_REQUIRES_TEAM"))
			return
		}

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var b = BattleRequestBody{}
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

		if !s.Guard.ConfirmProjectAccess(w, r, b.ProjectIds) {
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

		if !access.OwnedByRequestScope(r, scale.IsPublic, scale.OrganizationID, scale.TeamID) {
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

		var newGame *thunderdome.Poker
		var err error
		// if battle created with team association
		if teamID != "" {
			if access.IsTeamUserOrAnAdmin(r) {
				newGame, err = s.PokerDataSvc.TeamCreateGame(ctx, teamID, userID, b.Name, b.EstimationScaleID, b.PointValuesAllowed, b.Stories, b.AutoFinishVoting, b.PointAverageRounding, b.JoinCode, b.FacilitatorCode, b.HideVoterIdentity, b.VotingMode, b.VoteTimer())
				if err != nil {
					s.Logger.Ctx(ctx).Error("handlePokerCreate error", zap.Error(err),
						zap.String("entity_user_id", userID), zap.String("team_id", teamID),
						zap.String("poker_name", b.Name), zap.String("session_user_id", sessionUserID))
					web.Failure(w, http.StatusInternalServerError, err)
					return
				}
			} else {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_TEAM_USER"))
				return
			}
		} else {
			newGame, err = s.PokerDataSvc.CreateGame(ctx, userID, b.Name, b.EstimationScaleID, b.PointValuesAllowed, b.Stories, b.AutoFinishVoting, b.PointAverageRounding, b.JoinCode, b.FacilitatorCode, b.HideVoterIdentity, b.VotingMode, b.VoteTimer())
			if err != nil {
				s.Logger.Ctx(ctx).Error("handlePokerCreate error", zap.Error(err),
					zap.String("entity_user_id", userID), zap.String("poker_name", b.Name),
					zap.String("session_user_id", sessionUserID))
				web.Failure(w, http.StatusInternalServerError, err)
				return
			}
		}

		if b.VotingMode == thunderdome.PokerVotingModeAffinity && b.AffinitySortStyle == thunderdome.PokerAffinityStyleTurns {
			// the game is made by now, so a failure leaves it sorting freely, which its facilitator can change
			if _, err := s.PokerDataSvc.SetAffinityStyle(ctx, newGame.ID, b.AffinitySortStyle); err != nil {
				s.Logger.Ctx(ctx).Error("handlePokerCreate set sorting style error", zap.Error(err),
					zap.String("poker_id", newGame.ID), zap.String("session_user_id", sessionUserID))
			}
		}

		// Associate the Planning Poker game with the projects if provided
		if len(b.ProjectIds) > 0 {
			for _, projectID := range b.ProjectIds {
				err := s.ProjectDataSvc.AssociatePoker(ctx, projectID, newGame.ID)
				if err != nil {
					s.Logger.Ctx(ctx).Error("handlePokerCreate associate poker with project error", zap.Error(err),
						zap.String("poker_id", newGame.ID),
						zap.String("project_id", projectID),
						zap.String("session_user_id", sessionUserID))
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
			}
		}

		// when battleLeaders array is passed add additional leaders to battle
		if len(b.Facilitators) > 0 {
			updatedFacilitators, err := s.PokerDataSvc.AddFacilitatorsByEmail(ctx, newGame.ID, b.Facilitators)
			if err != nil {
				s.Logger.Error("error adding additional battle leaders", zap.String("poker_id", newGame.ID),
					zap.String("entity_user_id", userID), zap.Any("poker_facilitators", b.Facilitators),
					zap.String("session_user_id", sessionUserID))
			} else {
				newGame.Facilitators = updatedFacilitators
			}
		}

		web.Success(w, http.StatusOK, newGame, nil)
	}
}

type copyGameRequestBody struct {
	Name string `json:"name" validate:"required,max=256"`
	// AllStories brings the stories that have points too, otherwise only those without
	AllStories bool `json:"allStories"`
} //	@name	http.copyGameRequestBody

// handlePokerCopy handles creating a Planning Poker game from an existing one
//
//	@Summary		Copy Planning Poker Game
//	@Description	Create a Planning Poker game for the user from a game they facilitate, with its settings and its stories without points or all of them
//	@Tags			poker
//	@Produce		json
//	@Param			battleId	path	string				true	"the Planning Poker game ID to copy"
//	@Param			game		body	copyGameRequestBody	true	"name of the new game and which stories to bring"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.Poker}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/battles/{battleId}/copy [post]
func (s *Service) handlePokerCopy() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		userType := ctx.Value(web.ContextKeyUserType).(string)

		gameID := r.PathValue("battleId")
		if idErr := validate.Var(gameID, "required,uuid"); idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		var b copyGameRequestBody
		if jsonErr := json.NewDecoder(r.Body).Decode(&b); jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}
		b.Name = strings.TrimSpace(b.Name)
		if inputErr := validate.Struct(b); inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		if !s.Guard.ConfirmSessionReader(w, r, thunderdome.SessionTypePoker, gameID) {
			return
		}

		source, err := s.PokerDataSvc.GetGameByID(gameID, sessionUserID)
		if err != nil {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "BATTLE_NOT_FOUND"))
			return
		}
		if !slices.Contains(source.Facilitators, sessionUserID) && userType != thunderdome.AdminUserType {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_FACILITATOR"))
			return
		}

		newGame, err := s.PokerDataSvc.CopyGame(ctx, gameID, sessionUserID, b.Name, b.AllStories)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handlePokerCopy error", zap.Error(err),
				zap.String("poker_id", gameID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, newGame, nil)
	}
}

// handleGetPokerGames gets a list of Planning Poker games
//
//	@Summary		Get Planning Poker Games
//	@Description	get list of Planning Poker games
//	@Tags			poker
//	@Produce		json
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Param			active	query	boolean	false	"Only active Planning Poker games"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.Poker}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/battles [get]
func (s *Service) handleGetPokerGames() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		limit, offset := web.LimitOffset(r)
		query := r.URL.Query()
		var err error
		var count int
		var games []*thunderdome.Poker
		Active, _ := strconv.ParseBool(query.Get("active"))

		if Active {
			games, count, err = s.PokerDataSvc.GetActiveGames(limit, offset)
		} else {
			games, count, err = s.PokerDataSvc.GetGames(limit, offset)
		}

		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetPokerGames error", zap.Error(err),
				zap.Int("limit", limit), zap.Int("offset", offset), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, games, meta)
	}
}

// handleGetPokerGame gets the Planning Poker game by ID
//
//	@Summary		Get Planning Poker Game
//	@Description	get Planning Poker game by ID
//	@Tags			poker
//	@Produce		json
//	@Param			battleId	path	string	true	"the Planning Poker game ID to get"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.Poker}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/battles/{battleId} [get]
func (s *Service) handleGetPokerGame() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		gameID := r.PathValue("battleId")
		idErr := validate.Var(gameID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(web.ContextKeyUserID).(string)
		userType := r.Context().Value(web.ContextKeyUserType).(string)

		if !s.Guard.ConfirmSessionReader(w, r, thunderdome.SessionTypePoker, gameID) {
			return
		}

		game, err := s.PokerDataSvc.GetGameByID(gameID, sessionUserID)
		if err != nil {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "BATTLE_NOT_FOUND"))
			return
		}

		// don't allow retrieving battle details if battle has JoinCode and user hasn't joined yet
		if game.JoinCode != "" {
			userErr := s.PokerDataSvc.GetUserActiveStatus(gameID, sessionUserID)
			if userErr != nil && userErr.Error() != "DUPLICATE_BATTLE_USER" && userType != thunderdome.AdminUserType {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "USER_MUST_JOIN_BATTLE"))
				return
			}
		}

		web.Success(w, http.StatusOK, game, nil)
	}
}

type planRequestBody struct {
	Name               string `json:"planName"`
	Type               string `json:"type"`
	ReferenceID        string `json:"referenceId"`
	Link               string `json:"link"`
	Description        string `json:"description"`
	AcceptanceCriteria string `json:"acceptanceCriteria"`
	Priority           int32  `json:"priority"`
} //	@name	http.planRequestBody

// handlePokerStoryAdd handles adding a story to poker
//
//	@Summary		Create Planning Poker Story
//	@Description	Creates a poker story
//	@Param			battleId	path	string			true	"the Planning Poker game ID"
//	@Param			plan		body	planRequestBody	true	"new story object"
//	@Tags			poker
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/battles/{battleId}/plans [post]
func (s *Service) handlePokerStoryAdd(pokerSvc *poker.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		gameID := r.PathValue("battleId")
		idErr := validate.Var(gameID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var story = planRequestBody{}
		jsonErr := json.Unmarshal(body, &story)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(story)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		_, err := pokerSvc.APIEvent(ctx, gameID, sessionUserID, "add_plan", string(body))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handlePokerStoryAdd error", zap.Error(err),
				zap.String("poker_id", gameID), zap.String("session_user_id", sessionUserID),
				zap.String("story_name", story.Name))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type storyUpdateRequestBody struct {
	ID                 string `json:"planId" swaggerignore:"true"`
	Name               string `json:"planName"`
	Type               string `json:"type"`
	ReferenceID        string `json:"referenceId"`
	Link               string `json:"link"`
	Description        string `json:"description"`
	AcceptanceCriteria string `json:"acceptanceCriteria"`
	Priority           int32  `json:"priority"`
} //	@name	http.storyUpdateRequestBody

// handlePokerStoryUpdate handles updating a poker story
//
//	@Summary		Update Planning Poker Story
//	@Description	Updates a poker story
//	@Param			battleId	path	string					true	"the Planning Poker game ID"
//	@Param			planId		path	string					true	"the poker story ID"
//	@Param			story		body	storyUpdateRequestBody	true	"updated story object"
//	@Tags			poker
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/battles/{battleId}/plans/{planId} [put]
func (s *Service) handlePokerStoryUpdate(pokerSvc *poker.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		gameID := r.PathValue("battleId")
		idErr := validate.Var(gameID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(
				web.EINVALID, fmt.Errorf("invalid battleId: %v", idErr.Error()).Error()),
			)
			return
		}
		storyID := r.PathValue("planId")
		idErr = validate.Var(storyID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(
				web.EINVALID, fmt.Errorf("invalid storyId: %v", idErr.Error()).Error()),
			)
			return
		}
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var story = storyUpdateRequestBody{}
		jsonErr := json.Unmarshal(body, &story)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		story.ID = storyID
		inputErr := validate.Struct(story)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		updatedStory, err := json.Marshal(story)
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINTERNAL, err.Error()))
			return
		}

		_, err = pokerSvc.APIEvent(ctx, gameID, sessionUserID, "revise_plan", string(updatedStory))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handlePokerStoryUpdate error", zap.Error(err),
				zap.String("poker_id", gameID), zap.String("session_user_id", sessionUserID),
				zap.String("story_id", storyID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handlePokerStoryDelete handles deleting a story from poker
//
//	@Summary		Delete Planning Poker Story
//	@Description	Deletes a poker story
//	@Param			battleId	path	string	true	"the Planning Poker game ID"
//	@Param			planId		path	string	true	"the story ID"
//	@Tags			poker
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/battles/{battleId}/plans/{planId} [delete]
func (s *Service) handlePokerStoryDelete(pokerSvc *poker.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		gameID := r.PathValue("battleId")
		idErr := validate.Var(gameID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		storyID := r.PathValue("planId")
		sidErr := validate.Var(storyID, "required,uuid")
		if sidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, sidErr.Error()))
			return
		}
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		_, err := pokerSvc.APIEvent(ctx, gameID, sessionUserID, "burn_plan", storyID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handlePokerStoryDelete error", zap.Error(err),
				zap.String("poker_id", gameID), zap.String("session_user_id", sessionUserID),
				zap.String("story_id", storyID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type endGameRequestBody struct {
	EndReason string `json:"endReason" validate:"required,oneof=Completed Cancelled Abandoned"`
} //	@name	http.endGameRequestBody

// handlePokerEndGame handles ending a Planning Poker game
//
//	@Summary		End Planning Poker Game
//	@Description	Ends a Planning Poker game
//	@Param			battleId	path	string				true	"the Planning Poker game ID"
//	@Param			reason		body	endGameRequestBody	true	"reason for ending the game"
//	@Tags			poker
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/battles/{battleId}/end [post]
func (s *Service) handlePokerEndGame(pokerSvc *poker.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		gameID := r.PathValue("battleId")
		idErr := validate.Var(gameID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var bodyData endGameRequestBody
		jsonErr := json.Unmarshal(body, &bodyData)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(bodyData)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		eventData, err := json.Marshal(bodyData)
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINTERNAL, err.Error()))
			return
		}

		_, err = pokerSvc.APIEvent(ctx, gameID, sessionUserID, "end_game", string(eventData))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handlePokerGameEnd error", zap.Error(err),
				zap.String("poker_id", gameID), zap.String("session_user_id", sessionUserID),
				zap.String("end_reason", bodyData.EndReason))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handlePokerDelete handles deleting a Planning Poker game
//
//	@Summary		Delete Planning Poker Game
//	@Description	Deletes a Planning Poker game
//	@Param			battleId	path	string	true	"the Planning Poker game ID"
//	@Tags			poker
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/battles/{battleId} [delete]
func (s *Service) handlePokerDelete(pokerSvc *poker.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		gameID := r.PathValue("battleId")
		idErr := validate.Var(gameID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		_, err := pokerSvc.APIEvent(ctx, gameID, sessionUserID, "concede_battle", "")
		if err != nil {
			s.Logger.Ctx(ctx).Error("handlePokerDelete error", zap.Error(err),
				zap.String("poker_id", gameID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
