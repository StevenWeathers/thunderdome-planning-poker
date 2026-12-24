package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

type diagramWatchResponse struct {
	Watching bool `json:"watching"`
} //	@name	http.diagramWatchResponse

// handleGetProjectDiagramWatch get project diagram watch
//
//	@Summary		Get Project Diagram Watch
//	@Description	get whether you are told of new versions of a diagram
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Success		200			{object}	http.standardJsonResponse{data=diagramWatchResponse}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/watch [get]
func (s *Service) handleGetProjectDiagramWatch() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		watching, err := s.DiagramDataSvc.IsDiagramWatched(r.Context(), ids[0], ids[1], userID)
		if err != nil {
			s.diagramFailure(w, r, "get diagram watch", err)
			return
		}

		web.Success(w, http.StatusOK, diagramWatchResponse{Watching: watching}, nil)
	}
}

// handleProjectDiagramWatch watch or stop watching a project diagram
//
//	@Summary		Watch Project Diagram
//	@Description	be told of new versions of a diagram, or stop being told
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/watch [put]
//	@Router			/projects/{projectId}/diagrams/{diagramId}/watch [delete]
func (s *Service) handleProjectDiagramWatch(watching bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.SetDiagramWatch(r.Context(), ids[0], ids[1], userID, watching); err != nil {
			s.diagramFailure(w, r, "set diagram watch", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
