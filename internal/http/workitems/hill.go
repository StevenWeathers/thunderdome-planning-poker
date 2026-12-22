package workitems

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleMoveItemOnHill moves an item's dot on the hill chart
//
//	@Summary		Move Item On Hill
//	@Description	moves a standard item's dot on the hill chart, from 0, where nothing is figured out, over the top
//	@Description	at 50 to 100, done. The move and its note are kept, and the item's status is left as it is. Done
//	@Description	items stay at the far end and can't be moved. The project must have hill charts turned on. Any project
//	@Description	member may.
//	@Tags			item
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			itemId		path		string						true	"the item ID"
//	@Param			move		body		thunderdome.HillMoveInput	true	"where to, and why"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Item}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/hill-position [put]
func (s *Service) handleMoveItemOnHill() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body thunderdome.HillMoveInput
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := body.Normalize(); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		item, err := s.WorkItemDataSvc.MoveItemOnHill(r.Context(), ids[0], ids[1], userID, body)
		if err != nil {
			s.failures().WorkItem(w, r, "move item on the hill", err)
			return
		}

		web.Success(w, http.StatusOK, item, nil)
	}
}

// handleGetItemHillMoves gets the history of an item's dot
//
//	@Summary		Get Item Hill Moves
//	@Description	get the moves of an item's dot on the hill chart, the latest first
//	@Tags			item
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.HillMove}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/hill-moves [get]
func (s *Service) handleGetItemHillMoves() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		moves, err := s.WorkItemDataSvc.ListHillMoves(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failures().WorkItem(w, r, "get item hill moves", err)
			return
		}

		web.Success(w, http.StatusOK, moves, nil)
	}
}
