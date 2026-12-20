package http

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// projectListOptions are what a request for a list of projects asks to leave out, or to show first. The favorites
// are those of the person the list is for.
func projectListOptions(r *http.Request, favoriteOf string) thunderdome.ProjectListOptions {
	return thunderdome.ProjectListOptions{
		IncludeArchived: includeArchived(r),
		FavoritesOnly:   r.URL.Query().Get("favorites") == "true",
		FavoriteOf:      favoriteOf,
	}
}

// sessionUserID is the ID of the person making the request, whether or not they are a global admin
func sessionUserID(r *http.Request) string {
	return web.SessionUserID(r)
}

type projectFavoriteResponse struct {
	Favorite bool `json:"favorite"`
}

// handleGetProjectFavorite gets whether the session user marked a project as a favorite
//
//	@Summary		Get Project Favorite
//	@Description	gets whether the session user marked a project as a favorite
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	standardJsonResponse{data=projectFavoriteResponse}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/favorite [get]
func (s *Service) handleGetProjectFavorite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		favorite, err := s.ProjectDataSvc.IsProjectFavorite(r.Context(), ids[0], sessionUserID(r))
		if err != nil {
			s.projectFailure(w, r, "get project favorite", err, zap.String("project_id", ids[0]))
			return
		}

		s.Success(w, r, http.StatusOK, projectFavoriteResponse{Favorite: favorite}, nil)
	}
}

// handleProjectFavorite marks a project as a favorite of the session user, or takes the mark back
//
//	@Summary		Favorite Project
//	@Description	marks a project as a favorite of the session user, which only they see and which is put first in their lists. DELETE takes it back. Viewers can, and so can anyone for an archived project.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/favorite [put]
//	@Router			/projects/{projectId}/favorite [delete]
func (s *Service) handleProjectFavorite(favorite bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		if err := s.ProjectDataSvc.SetProjectFavorite(r.Context(), ids[0], sessionUserID(r), favorite); err != nil {
			s.projectFailure(w, r, "set project favorite", err, zap.String("project_id", ids[0]))
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}
