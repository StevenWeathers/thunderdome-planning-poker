package workitems

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type itemChecklistAddRequestBody struct {
	// Text is the entry to add, or one for each of its lines
	Text string `json:"text"`
} //	@name	http.itemChecklistAddRequestBody

type itemChecklistUpdateRequestBody struct {
	Text     *string `json:"text"`
	Checked  *bool   `json:"checked"`
	Position *int    `json:"position"`
} //	@name	http.itemChecklistUpdateRequestBody

// handleGetItemChecklist gets a work item's checklist
//
//	@Summary		Get Item Checklist
//	@Description	get the checklist of a work item in order
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ItemChecklistEntry}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/checklist [get]
func (s *Service) handleGetItemChecklist() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		entries, err := s.WorkItemDataSvc.ListItemChecklist(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failures().WorkItem(w, r, "list item checklist", err)
			return
		}

		web.Success(w, http.StatusOK, entries, nil)
	}
}

// handleItemChecklistAdd adds entries to a work item's checklist
//
//	@Summary		Add Item Checklist Entries
//	@Description	adds an entry to the end of a work item's checklist, or one for each line of the text. An entry is up
//	@Description	to 255 characters, and an item has at most 100. Checking entries tells nobody.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			itemId		path		string						true	"the item ID"
//	@Param			entry		body		itemChecklistAddRequestBody	true	"the text"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ItemChecklistEntry}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/checklist [post]
func (s *Service) handleItemChecklistAdd() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body itemChecklistAddRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		texts, err := thunderdome.NormalizeItemChecklistTexts(body.Text)
		if err != nil {
			s.failures().WorkItem(w, r, "add item checklist entries", err)
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		entries, err := s.WorkItemDataSvc.AddItemChecklistEntries(r.Context(), ids[0], ids[1], userID, texts)
		if err != nil {
			s.failures().WorkItem(w, r, "add item checklist entries", err)
			return
		}

		web.Success(w, http.StatusOK, entries, nil)
	}
}

// handleItemChecklistUpdate changes an entry of a work item's checklist
//
//	@Summary		Update Item Checklist Entry
//	@Description	changes the text of a checklist entry, checks or unchecks it, or moves it to a position, counting
//	@Description	from 0. What isn't sent stays as it is.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			itemId		path		string							true	"the item ID"
//	@Param			entryId		path		string							true	"the checklist entry ID"
//	@Param			entry		body		itemChecklistUpdateRequestBody	true	"what to change"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemChecklistEntry}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/checklist/{entryId} [put]
func (s *Service) handleItemChecklistUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "entryId")
		if !ok {
			return
		}
		var body itemChecklistUpdateRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		patch := thunderdome.ItemChecklistEntryPatch{Checked: body.Checked, Position: body.Position}
		if body.Text != nil {
			text, err := thunderdome.NormalizeItemChecklistText(*body.Text)
			if err != nil {
				s.failures().WorkItem(w, r, "update item checklist entry", err)
				return
			}
			patch.Text = &text
		}
		if body.Position != nil && *body.Position < 0 {
			s.failures().WorkItem(w, r, "update item checklist entry", thunderdome.ErrChecklistEntryInvalid)
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		entry, err := s.WorkItemDataSvc.UpdateItemChecklistEntry(r.Context(), ids[0], ids[1], ids[2], userID, patch)
		if err != nil {
			s.failures().WorkItem(w, r, "update item checklist entry", err)
			return
		}

		web.Success(w, http.StatusOK, entry, nil)
	}
}

// handleItemChecklistDelete removes an entry from a work item's checklist
//
//	@Summary		Delete Item Checklist Entry
//	@Description	removes an entry from a work item's checklist
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Param			entryId		path		string	true	"the checklist entry ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/checklist/{entryId} [delete]
func (s *Service) handleItemChecklistDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "entryId")
		if !ok {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.WorkItemDataSvc.DeleteItemChecklistEntry(r.Context(), ids[0], ids[1], ids[2], userID); err != nil {
			s.failures().WorkItem(w, r, "delete item checklist entry", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleItemChecklistConvert turns an entry into a sub-item
//
//	@Summary		Convert Item Checklist Entry
//	@Description	turns a checklist entry into a sub-item with its text as title, of the first type offered one level
//	@Description	below the item, and removes the entry. Fails when the item's type has no level below it.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Param			entryId		path		string	true	"the checklist entry ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Item}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/checklist/{entryId}/convert [post]
func (s *Service) handleItemChecklistConvert() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "entryId")
		if !ok {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		item, err := s.WorkItemDataSvc.ConvertItemChecklistEntry(r.Context(), ids[0], ids[1], ids[2], userID)
		if err != nil {
			s.failures().WorkItem(w, r, "convert item checklist entry", err)
			return
		}

		web.Success(w, http.StatusOK, item, nil)
	}
}
