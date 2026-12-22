package projectapi

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleSetCycleSettings sets how a project runs its cycles
//
//	@Summary		Set Project Cycle Settings
//	@Description	sets how long a cycle is suggested to be, in weeks, when there is none before it. The current length
//	@Description	is in meta.cycleWeeks of the project. Project admins only.
//	@Tags			project
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			settings	body		thunderdome.CycleSettings	true	"the cycle settings"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CycleSettings}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/cycle-settings [put]
func (s *Service) handleSetCycleSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		settings := thunderdome.CycleSettings{}
		if !web.DecodeBody(w, r, &settings) {
			return
		}
		if !thunderdome.ValidCycleWeeks(settings.CycleWeeks) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrCycleSettingsInvalid.Error()))
			return
		}

		if err := s.ProjectDataSvc.SetCycleSettings(r.Context(), ids[0], settings); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "set project cycle settings", err,
				zap.String("project_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, settings, nil)
	}
}
