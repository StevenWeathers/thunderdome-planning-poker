package projectapi

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleSetProjectFeatures sets which features a project has turned off
//
//	@Summary		Set Project Features
//	@Description	sets which features are turned off for the project: board, backlog, sprints, releases, timeline,
//	@Description	roadmaps, reports, timeTracking, poker, retros, storyboards, wiki, traceability, incidents, services, feedback,
//	@Description	dependencies, cycles, cooldown and tests. Turning off backlog turns off sprints, turning off sprints turns off
//	@Description	cycles and cooldown, and turning off reports turns off traceability and incidents.
//	@Description	This only hides them from the app, their data is kept and their endpoints keep working. The current
//	@Description	list is in meta.disabledFeatures of the project. Project admins only.
//	@Tags			project
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			features	body		thunderdome.ProjectFeatures	true	"the features turned off"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectFeatures}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/features [put]
func (s *Service) handleSetProjectFeatures() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		features := thunderdome.ProjectFeatures{}
		if !web.DecodeBody(w, r, &features) {
			return
		}
		if err := features.Normalize(); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.ProjectDataSvc.SetProjectFeatures(r.Context(), ids[0], features.Disabled); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "set project features", err, zap.String("project_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, features, nil)
	}
}
