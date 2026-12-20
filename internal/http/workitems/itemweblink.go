package workitems

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type itemWebLinkRequestBody struct {
	URL   string `json:"url"`
	Title string `json:"title"`
} //	@name	http.itemWebLinkRequestBody

// handleGetItemWebLinks gets a work item's web links
//
//	@Summary		Get Item Web Links
//	@Description	get the web links of a work item, oldest first
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ItemWebLink}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/web-links [get]
func (s *Service) handleGetItemWebLinks() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		links, err := s.WorkItemDataSvc.ListItemWebLinks(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failures().WorkItem(w, r, "list item web links", err)
			return
		}

		web.Success(w, http.StatusOK, links, nil)
	}
}

// handleItemWebLinkCreate adds a web link to a work item
//
//	@Summary		Create Item Web Link
//	@Description	adds a link to a page on the web to a work item. Only http and https addresses are kept. Without a
//	@Description	title the address's host is used. An item has at most 50 web links, and never the same address twice.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			itemId		path		string					true	"the item ID"
//	@Param			webLink		body		itemWebLinkRequestBody	true	"the address and title"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemWebLink}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/web-links [post]
func (s *Service) handleItemWebLinkCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body itemWebLinkRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		input, err := thunderdome.NewItemWebLinkInput(body.URL, body.Title)
		if err != nil {
			s.failures().WorkItem(w, r, "create item web link", err)
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		link, err := s.WorkItemDataSvc.CreateItemWebLink(r.Context(), ids[0], ids[1], userID, input)
		if err != nil {
			s.failures().WorkItem(w, r, "create item web link", err)
			return
		}

		web.Success(w, http.StatusOK, link, nil)
	}
}

// handleItemWebLinkDelete removes a web link from a work item
//
//	@Summary		Delete Item Web Link
//	@Description	removes a web link from a work item
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Param			webLinkId	path		string	true	"the web link ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/web-links/{webLinkId} [delete]
func (s *Service) handleItemWebLinkDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "webLinkId")
		if !ok {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.WorkItemDataSvc.DeleteItemWebLink(r.Context(), ids[0], ids[1], ids[2], userID); err != nil {
			s.failures().WorkItem(w, r, "delete item web link", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
