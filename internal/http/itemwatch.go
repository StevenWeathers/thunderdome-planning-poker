package http

import (
	"net/http"
)

type itemWatchResponse struct {
	Watching bool `json:"watching"`
}

// handleGetProjectItemWatch gets whether the session user watches a work item
//
//	@Summary		Get Project Item Watch
//	@Description	get whether the session user watches a work item
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	standardJsonResponse{data=itemWatchResponse}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/watch [get]
func (s *Service) handleGetProjectItemWatch() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(contextKeyUserID).(string)

		watching, err := s.WorkItemDataSvc.IsItemWatched(r.Context(), ids[0], ids[1], userID)
		if err != nil {
			s.workItemFailure(w, r, "get item watch", err)
			return
		}

		s.Success(w, r, http.StatusOK, itemWatchResponse{Watching: watching}, nil)
	}
}

// handleProjectItemWatch starts or stops the session user watching a work item
//
//	@Summary		Watch Project Item
//	@Description	starts the session user watching a work item, to be notified of its comments, status changes and
//	@Description	archiving. DELETE stops watching.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/watch [put]
//	@Router			/projects/{projectId}/items/{itemId}/watch [delete]
func (s *Service) handleProjectItemWatch(watching bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(contextKeyUserID).(string)

		if err := s.WorkItemDataSvc.SetItemWatch(r.Context(), ids[0], ids[1], userID, watching); err != nil {
			s.workItemFailure(w, r, "set item watch", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}
