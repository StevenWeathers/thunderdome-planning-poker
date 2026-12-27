package diagramapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

type diagramWatchResponse struct {
	Watching bool `json:"watching"`
} //	@name	http.diagramWatchResponse

// handleGetDiagramWatch get project diagram watch
//
//	@Summary		Get Diagram Watch
//	@Description	get whether you are told of new versions of a diagram
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Success		200				{object}	http.standardJsonResponse{data=diagramWatchResponse}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/watch [get]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/watch [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/watch [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/watch [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/watch [get]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/watch [get]
func (s *Service) handleGetDiagramWatch(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		watching, err := s.DiagramDataSvc.IsDiagramWatched(r.Context(), ownerScope(pathName, ids[0]), ids[1], userID)
		if err != nil {
			s.diagramFailure(w, r, "get diagram watch", err)
			return
		}

		web.Success(w, http.StatusOK, diagramWatchResponse{Watching: watching}, nil)
	}
}

// handleDiagramWatch watch or stop watching a project diagram
//
//	@Summary		Watch Diagram
//	@Description	be told of new versions of a diagram, or stop being told
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/watch [put]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/watch [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/watch [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/watch [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/watch [put]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/watch [put]
//	@Router			/projects/{projectId}/diagrams/{diagramId}/watch [delete]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/watch [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/watch [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/watch [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/watch [delete]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/watch [delete]
func (s *Service) handleDiagramWatch(pathName string, watching bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.SetDiagramWatch(r.Context(), ownerScope(pathName, ids[0]), ids[1], userID, watching); err != nil {
			s.diagramFailure(w, r, "set diagram watch", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
