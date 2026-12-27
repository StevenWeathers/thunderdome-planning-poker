package diagramapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

type diagramFavoriteResponse struct {
	Favorite bool `json:"favorite"`
} //	@name	http.diagramFavoriteResponse

// handleGetDiagramFavorite gets whether the session user marked a diagram as a favorite
//
//	@Summary		Get Diagram Favorite
//	@Description	gets whether the session user marked a diagram as a favorite
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Success		200				{object}	http.standardJsonResponse{data=diagramFavoriteResponse}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/favorite [get]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/favorite [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/favorite [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/favorite [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/favorite [get]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/favorite [get]
func (s *Service) handleGetDiagramFavorite(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		favorite, err := s.DiagramDataSvc.IsDiagramFavorite(r.Context(), ownerScope(pathName, ids[0]), ids[1], sessionUserID(r))
		if err != nil {
			s.diagramFailure(w, r, "get diagram favorite", err)
			return
		}

		web.Success(w, http.StatusOK, diagramFavoriteResponse{Favorite: favorite}, nil)
	}
}

// handleDiagramFavorite marks a diagram as a favorite of the session user, or takes the mark back
//
//	@Summary		Favorite Diagram
//	@Description	marks a diagram as a favorite of the session user, which only they see and which is put first in the project's diagrams. DELETE takes it back. Viewers can.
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
//	@Router			/projects/{projectId}/diagrams/{diagramId}/favorite [put]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/favorite [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/favorite [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/favorite [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/favorite [put]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/favorite [put]
//	@Router			/projects/{projectId}/diagrams/{diagramId}/favorite [delete]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/favorite [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/favorite [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/favorite [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/favorite [delete]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/favorite [delete]
func (s *Service) handleDiagramFavorite(pathName string, favorite bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		if err := s.DiagramDataSvc.SetDiagramFavorite(r.Context(), ownerScope(pathName, ids[0]), ids[1], sessionUserID(r), favorite); err != nil {
			s.diagramFailure(w, r, "set diagram favorite", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
