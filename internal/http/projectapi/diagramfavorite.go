package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// handleGetProjectDiagramFavorite gets whether the session user marked a diagram as a favorite
//
//	@Summary		Get Project Diagram Favorite
//	@Description	gets whether the session user marked a diagram as a favorite
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Success		200			{object}	http.standardJsonResponse{data=projectFavoriteResponse}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/favorite [get]
func (s *Service) handleGetProjectDiagramFavorite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
		if !ok {
			return
		}
		favorite, err := s.DiagramDataSvc.IsDiagramFavorite(r.Context(), ids[0], ids[1], sessionUserID(r))
		if err != nil {
			s.diagramFailure(w, r, "get diagram favorite", err)
			return
		}

		web.Success(w, http.StatusOK, projectFavoriteResponse{Favorite: favorite}, nil)
	}
}

// handleProjectDiagramFavorite marks a diagram as a favorite of the session user, or takes the mark back
//
//	@Summary		Favorite Project Diagram
//	@Description	marks a diagram as a favorite of the session user, which only they see and which is put first in the project's diagrams. DELETE takes it back. Viewers can.
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/favorite [put]
//	@Router			/projects/{projectId}/diagrams/{diagramId}/favorite [delete]
func (s *Service) handleProjectDiagramFavorite(favorite bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
		if !ok {
			return
		}
		if err := s.DiagramDataSvc.SetDiagramFavorite(r.Context(), ids[0], ids[1], sessionUserID(r), favorite); err != nil {
			s.diagramFailure(w, r, "set diagram favorite", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
