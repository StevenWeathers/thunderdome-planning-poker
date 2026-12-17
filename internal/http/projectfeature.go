package http

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleSetProjectFeatures sets which features a project has turned off
//
//	@Summary		Set Project Features
//	@Description	sets which features are turned off for the project: board, backlog, sprints, releases, timeline,
//	@Description	roadmaps, reports, timeTracking, poker, retros, storyboards, wiki, traceability, incidents, services, feedback
//	@Description	and dependencies. Turning off backlog turns off sprints, and turning off reports turns off
//	@Description	traceability and incidents.
//	@Description	This only hides them from the app, their data is kept and their endpoints keep working. The current
//	@Description	list is in meta.disabledFeatures of the project. Project admins only.
//	@Tags			project
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			features	body		thunderdome.ProjectFeatures	true	"the features turned off"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.ProjectFeatures}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/features [put]
func (s *Service) handleSetProjectFeatures() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}
		features := thunderdome.ProjectFeatures{}
		if !s.decodeBody(w, r, &features) {
			return
		}
		if err := features.Normalize(); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		if err := s.ProjectDataSvc.SetProjectFeatures(r.Context(), ids[0], features.Disabled); err != nil {
			s.projectFailure(w, r, "set project features", err, zap.String("project_id", ids[0]))
			return
		}

		s.Success(w, r, http.StatusOK, features, nil)
	}
}
