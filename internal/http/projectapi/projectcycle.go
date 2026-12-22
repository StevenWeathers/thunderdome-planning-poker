package projectapi

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleSetSprintSettings sets how a project runs its sprints
//
//	@Summary		Set Project Sprint Settings
//	@Description	sets how long a new sprint is suggested to be, in weeks. The current length is in meta.sprintWeeks of
//	@Description	the project. Project admins only.
//	@Tags			project
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			settings	body		thunderdome.SprintSettings	true	"the sprint settings"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.SprintSettings}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprint-settings [put]
func (s *Service) handleSetSprintSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		settings := thunderdome.SprintSettings{}
		if !web.DecodeBody(w, r, &settings) {
			return
		}
		if !thunderdome.ValidSprintWeeks(settings.SprintWeeks) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrSprintSettingsInvalid.Error()))
			return
		}

		if err := s.ProjectDataSvc.SetSprintSettings(r.Context(), ids[0], settings); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "set project sprint settings", err,
				zap.String("project_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, settings, nil)
	}
}

// handleSetCycleSettings sets how a project runs its cycles
//
//	@Summary		Set Project Cycle Settings
//	@Description	sets how long a new cycle is suggested to be, in weeks. The current length is in meta.cycleWeeks of the
//	@Description	project. Project admins only.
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

// handleSetCooldownSettings sets the gap a project leaves after each sprint
//
//	@Summary		Set Project Cooldown Settings
//	@Description	sets how long the cooldown after each sprint is, in weeks. The current length is in
//	@Description	meta.cooldownWeeks of the project. Project admins only.
//	@Tags			project
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			settings	body		thunderdome.CooldownSettings	true	"the cooldown settings"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CooldownSettings}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/cooldown-settings [put]
func (s *Service) handleSetCooldownSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		settings := thunderdome.CooldownSettings{}
		if !web.DecodeBody(w, r, &settings) {
			return
		}
		if !thunderdome.ValidCooldownWeeks(settings.CooldownWeeks) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrCooldownSettingsInvalid.Error()))
			return
		}

		if err := s.ProjectDataSvc.SetCooldownSettings(r.Context(), ids[0], settings); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "set project cooldown settings", err,
				zap.String("project_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, settings, nil)
	}
}

// handleSetAppetiteSettings sets how long the appetites of a project's pitches are
//
//	@Summary		Set Project Appetite Settings
//	@Description	sets how many weeks the big and small batch appetites of pitches are, keeping one that is left out. The
//	@Description	current lengths are in meta.bigAppetiteWeeks and meta.smallAppetiteWeeks of the project. Project admins
//	@Description	only.
//	@Tags			project
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			settings	body		thunderdome.AppetiteSettings	true	"the appetite lengths"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.AppetiteSettings}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/appetite-settings [put]
func (s *Service) handleSetAppetiteSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		settings := thunderdome.AppetiteSettings{}
		if !web.DecodeBody(w, r, &settings) {
			return
		}
		if !settings.Valid() {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrAppetiteSettingsInvalid.Error()))
			return
		}

		saved, err := s.ProjectDataSvc.SetAppetiteSettings(r.Context(), ids[0], settings)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "set project appetite settings", err,
				zap.String("project_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, saved, nil)
	}
}
