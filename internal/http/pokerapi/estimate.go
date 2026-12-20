package pokerapi

import (
	"context"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/connection"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// gameFacilitation is what changing a game's estimate sending needs of the poker websocket service
type gameFacilitation interface {
	CanAddStories(ctx context.Context, pokerID string, userID string) error
}

type connectionAccessRequestBody struct {
	AllowWrite bool `json:"allowWrite"`
} //	@name	http.connectionAccessRequestBody

type estimateSyncRequestBody struct {
	Enabled bool `json:"enabled"`
} //	@name	http.estimateSyncRequestBody

type estimateFieldRequestBody struct {
	FieldID string `json:"fieldId" validate:"required,max=100"`
} //	@name	http.estimateFieldRequestBody

type estimateFieldsResponse struct {
	Fields []thunderdome.EstimateField `json:"fields"`
	// Chosen is the field the game writes to, empty when none has been chosen
	Chosen string `json:"chosen"`
} //	@name	http.estimateFieldsResponse

// handleSetUserConnectionAccess changes whether a connection may change things in the tool
//
//	@Summary		Set User Connection Access
//	@Description	allow or stop a connection changing things in the other tool. API keys can't be used.
//	@Tags			integration
//	@Produce		json
//	@Param			userId			path	string						true	"the user ID"
//	@Param			connectionId	path	string						true	"the connection ID"
//	@Param			access			body	connectionAccessRequestBody	true	"access"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.Connection}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/access [put]
func (s *Service) handleSetUserConnectionAccess() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body connectionAccessRequestBody
		if _, ok := web.PathIDs(w, r, "userId", "connectionId"); !ok || !connection.ReadBody(w, r, &body) {
			return
		}
		conn, err := s.IntegrationSvc.SetAllowWrite(r.Context(), connection.Actor(r.Context()),
			r.PathValue("connectionId"), body.AllowWrite)
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleSetUserConnectionAccess", err)
			return
		}

		web.Success(w, http.StatusOK, conn, nil)
	}
}

// facilitatorOnly confirms the signed in user facilitates the game in the path, writing the failure response
func (s *Service) facilitatorOnly(w http.ResponseWriter, r *http.Request, games gameFacilitation, ids ...string) bool {
	if _, ok := web.PathIDs(w, r, append([]string{"battleId"}, ids...)...); !ok {
		return false
	}
	ctx := r.Context()
	userID := connection.Actor(ctx).UserID
	if err := games.CanAddStories(ctx, r.PathValue("battleId"), userID); err != nil {
		s.Logger.Ctx(ctx).Warn("estimate request refused", zap.Error(err),
			zap.String("poker_id", r.PathValue("battleId")), zap.String("session_user_id", userID))
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_FACILITATOR"))
		return false
	}

	return true
}

// handleGetPokerEstimates returns what a game has sent to the tools its stories came from
//
//	@Summary		Get Planning Poker Estimate Sending
//	@Description	for facilitators, whether the game sends estimates back and how each imported story's has gone
//	@Tags			poker
//	@Produce		json
//	@Param			battleId	path	string	true	"the Planning Poker game ID"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.GameEstimates}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Router			/battles/{battleId}/estimate-sync [get]
func (s *Service) handleGetPokerEstimates(games gameFacilitation) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.facilitatorOnly(w, r, games) {
			return
		}
		estimates, err := s.IntegrationSvc.GameEstimates(r.Context(), r.PathValue("battleId"))
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleGetPokerEstimates", err)
			return
		}

		web.Success(w, http.StatusOK, estimates, nil)
	}
}

// handleSetPokerEstimates turns a game's sending of estimates on or off
//
//	@Summary		Set Planning Poker Estimate Sending
//	@Description	for facilitators, send final estimates back to the issues stories were imported from
//	@Tags			poker
//	@Produce		json
//	@Param			battleId	path	string					true	"the Planning Poker game ID"
//	@Param			setting		body	estimateSyncRequestBody	true	"setting"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Router			/battles/{battleId}/estimate-sync [put]
func (s *Service) handleSetPokerEstimates(games gameFacilitation) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body estimateSyncRequestBody
		if !s.facilitatorOnly(w, r, games) || !connection.ReadBody(w, r, &body) {
			return
		}
		if err := s.IntegrationSvc.SetSendEstimates(r.Context(), r.PathValue("battleId"), body.Enabled); err != nil {
			connection.Failure(s.Logger, w, r, "handleSetPokerEstimates", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetPokerEstimateFields lists the fields a story's estimate could be written to
//
//	@Summary		Get Planning Poker Estimate Fields
//	@Description	for facilitators, the fields of a story's issue that their own connection can write
//	@Tags			poker
//	@Produce		json
//	@Param			battleId	path	string	true	"the Planning Poker game ID"
//	@Param			planId		path	string	true	"the story ID"
//	@Success		200			object	http.standardJsonResponse{data=estimateFieldsResponse}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Router			/battles/{battleId}/estimate-sync/stories/{planId}/fields [get]
func (s *Service) handleGetPokerEstimateFields(games gameFacilitation) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.facilitatorOnly(w, r, games, "planId") {
			return
		}
		connection.AllowSlowCall(w)

		fields, chosen, err := s.IntegrationSvc.EstimateFields(r.Context(), connection.Actor(r.Context()),
			r.PathValue("battleId"), r.PathValue("planId"))
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleGetPokerEstimateFields", err)
			return
		}

		web.Success(w, http.StatusOK, estimateFieldsResponse{Fields: fields, Chosen: chosen}, nil)
	}
}

// handleSetPokerEstimateField chooses where the game writes estimates for a story's project
//
//	@Summary		Set Planning Poker Estimate Field
//	@Description	for facilitators, choose the field written for stories of the same project
//	@Tags			poker
//	@Produce		json
//	@Param			battleId	path	string						true	"the Planning Poker game ID"
//	@Param			planId		path	string						true	"the story ID"
//	@Param			field		body	estimateFieldRequestBody	true	"field"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Router			/battles/{battleId}/estimate-sync/stories/{planId}/field [put]
func (s *Service) handleSetPokerEstimateField(games gameFacilitation) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body estimateFieldRequestBody
		if !s.facilitatorOnly(w, r, games, "planId") || !connection.ReadBody(w, r, &body) {
			return
		}
		connection.AllowSlowCall(w)

		err := s.IntegrationSvc.SetEstimateField(r.Context(), connection.Actor(r.Context()), r.PathValue("battleId"),
			r.PathValue("planId"), body.FieldID)
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleSetPokerEstimateField", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleSendPokerEstimate sends a story's current points again, with the signed in facilitator's connection
//
//	@Summary		Send Planning Poker Estimate
//	@Description	for facilitators, queue a story's current points to be sent again, with their own connection
//	@Tags			poker
//	@Produce		json
//	@Param			battleId	path	string	true	"the Planning Poker game ID"
//	@Param			planId		path	string	true	"the story ID"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Router			/battles/{battleId}/estimate-sync/stories/{planId}/send [post]
func (s *Service) handleSendPokerEstimate(games gameFacilitation) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.facilitatorOnly(w, r, games, "planId") {
			return
		}
		err := s.IntegrationSvc.QueueEstimate(r.Context(), r.PathValue("battleId"),
			connection.Actor(r.Context()).UserID, r.PathValue("planId"))
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleSendPokerEstimate", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
