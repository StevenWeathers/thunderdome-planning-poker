package http

import (
	"net/http"
	"strings"
)

type itemCloneRequestBody struct {
	// Title names the clone, "Clone of" and the original's title when left out
	Title string `json:"title" validate:"max=255"`
}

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
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.Item}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/clone [post]
func (s *Service) handleProjectItemClone() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body itemCloneRequestBody
		// the body is optional
		if r.ContentLength != 0 && !s.decodeBody(w, r, &body) {
			return
		}
		body.Title = strings.TrimSpace(body.Title)
		if err := validate.Struct(body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		userID, _ := r.Context().Value(contextKeyUserID).(string)
		item, err := s.WorkItemDataSvc.CloneItem(r.Context(), ids[0], ids[1], userID, body.Title)
		if err != nil {
			s.workItemFailure(w, r, "clone item", err)
			return
		}

		s.Success(w, r, http.StatusOK, item, nil)
	}
}
