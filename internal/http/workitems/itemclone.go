package workitems

import (
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

type itemCloneRequestBody struct {
	// Title names the clone, "Clone of" and the original's title when left out
	Title string `json:"title" validate:"max=255"`
} //	@name	http.itemCloneRequestBody

// handleProjectItemClone makes a copy of a work item
//
//	@Summary		Clone Project Item
//	@Description	makes a new work item from an existing one, in the same project. It gets the title, description,
//	@Description	type, priority, story points, labels, assignees and parent of the original. The person cloning is its
//	@Description	reporter, it takes the first status offered and goes to the end of the project's order. Sub-items,
//	@Description	comments, attachments, links, web links, history, sprint, release and dates are not copied.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			itemId		path		string					true	"the item ID"
//	@Param			clone		body		itemCloneRequestBody	false	"a title for the clone"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Item}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/clone [post]
func (s *Service) handleProjectItemClone() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body itemCloneRequestBody
		// the body is optional
		if r.ContentLength != 0 && !web.DecodeBody(w, r, &body) {
			return
		}
		body.Title = strings.TrimSpace(body.Title)
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		item, err := s.WorkItemDataSvc.CloneItem(r.Context(), ids[0], ids[1], userID, body.Title)
		if err != nil {
			s.failures().WorkItem(w, r, "clone item", err)
			return
		}

		web.Success(w, http.StatusOK, item, nil)
	}
}
