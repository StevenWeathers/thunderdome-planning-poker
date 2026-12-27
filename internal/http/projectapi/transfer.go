package projectapi

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// writes reports whether the user may make things in the project
func (s *Service) writes(r *http.Request, projectID string) bool {
	ctx := r.Context()
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	userType, _ := ctx.Value(web.ContextKeyUserType).(string)
	standing, err := access.ProjectStandingOf(ctx, s.ProjectDataSvc, userID, userType, projectID)

	return err == nil && standing.Edit
}

// handleGetProjectTransferTargets gets the other projects something of this one can be copied or moved to
//
//	@Summary		Get Project Transfer Targets
//	@Description	gets the other projects the user can make things in, to clone or move to: not archived, not as a
//	@Description	viewer, and with the feature on when one is named
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			feature		query		string	false	"a project feature the target needs, such as diagrams"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ProjectChoice}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/transfer-targets [get]
func (s *Service) handleGetProjectTransferTargets() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		projects, err := s.ProjectDataSvc.ListOpenProjects(r.Context(), web.ViewerID(r), ids[0],
			r.URL.Query().Get("feature"))
		if err != nil {
			s.Logger.Ctx(r.Context()).Error("list transfer targets error", zap.Error(err))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		writable := make([]*thunderdome.ProjectChoice, 0, len(projects))
		for _, p := range projects {
			if s.writes(r, p.ID) {
				writable = append(writable, p)
			}
		}

		web.Success(w, http.StatusOK, writable, nil)
	}
}
