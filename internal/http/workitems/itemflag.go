package workitems

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleItemFlagSet flags a work item
//
//	@Summary		Flag Item
//	@Description	flags a work item as needing attention, with a reason of up to 500 characters, which may be left
//	@Description	empty. Flagging an item that is flagged changes the reason. An archived item can't be flagged.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			itemId		path		string						true	"the item ID"
//	@Param			flag		body		thunderdome.ItemFlagInput	true	"the reason"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemFlag}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/flag [put]
func (s *Service) handleItemFlagSet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body thunderdome.ItemFlagInput
		if !web.DecodeBody(w, r, &body) {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		flag, err := s.WorkItemDataSvc.SetItemFlag(r.Context(), ids[0], ids[1], userID, body.Reason)
		if err != nil {
			s.failures().WorkItem(w, r, "flag item", err)
			return
		}

		web.Success(w, http.StatusOK, flag, nil)
	}
}

// handleItemFlagClear takes the flag off a work item
//
//	@Summary		Clear Item Flag
//	@Description	takes the flag off a work item. The body may give the reason for clearing it, up to 500 characters,
//	@Description	which is written to the item's history. An item that isn't flagged is left as it is.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			itemId		path		string							true	"the item ID"
//	@Param			flag		body		thunderdome.ItemFlagClearInput	false	"the reason"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/flag [delete]
func (s *Service) handleItemFlagClear() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		// the reason can be left out altogether, as it was before reasons were asked for
		var body thunderdome.ItemFlagClearInput
		raw, err := io.ReadAll(r.Body)
		if err == nil && len(bytes.TrimSpace(raw)) > 0 {
			err = json.Unmarshal(raw, &body)
		}
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.WorkItemDataSvc.ClearItemFlag(r.Context(), ids[0], ids[1], userID, body.Reason); err != nil {
			s.failures().WorkItem(w, r, "clear item flag", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
