package http

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleItemFlagSet flags a work item
//
//	@Summary		Flag Item
//	@Description	flags a work item as needing attention, with the reason, which is up to 500 characters. Flagging an
//	@Description	item that is flagged changes the reason. An archived item can't be flagged.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			itemId		path		string						true	"the item ID"
//	@Param			flag		body		thunderdome.ItemFlagInput	true	"the reason"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.ItemFlag}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/flag [put]
func (s *Service) handleItemFlagSet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body thunderdome.ItemFlagInput
		if !s.decodeBody(w, r, &body) {
			return
		}

		userID, _ := r.Context().Value(contextKeyUserID).(string)
		flag, err := s.WorkItemDataSvc.SetItemFlag(r.Context(), ids[0], ids[1], userID, body.Reason)
		if err != nil {
			s.workItemFailure(w, r, "flag item", err)
			return
		}

		s.Success(w, r, http.StatusOK, flag, nil)
	}
}

// handleItemFlagClear takes the flag off a work item
//
//	@Summary		Clear Item Flag
//	@Description	takes the flag off a work item. An item that isn't flagged is left as it is.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/flag [delete]
func (s *Service) handleItemFlagClear() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		userID, _ := r.Context().Value(contextKeyUserID).(string)
		if err := s.WorkItemDataSvc.ClearItemFlag(r.Context(), ids[0], ids[1], userID); err != nil {
			s.workItemFailure(w, r, "clear item flag", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}
