package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetProjectAutomation gets what a project does on its own
//
//	@Summary		Get Project Automation
//	@Description	gets what the project does on its own: archiving work that has been done for a number of days,
//	@Description	closing a parent once everything under it is done, and assigning new work to a default person
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectAutomation}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/automation [get]
func (s *Service) handleGetProjectAutomation() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		automation, err := s.WorkItemDataSvc.GetProjectAutomation(r.Context(), ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get project automation", err)
			return
		}

		web.Success(w, http.StatusOK, automation, nil)
	}
}

// handleSetProjectAutomation sets what a project does on its own
//
//	@Summary		Set Project Automation
//	@Description	sets what the project does on its own. archiveDoneAfterDays is 1 to 365 or null for off, and
//	@Description	defaultAssigneeId is a person who can be assigned to the project's work or empty for nobody. What the
//	@Description	automation changes is put in the history of the work items with the source automation. Project admins
//	@Description	only.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			automation	body		thunderdome.ProjectAutomation	true	"the automation"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectAutomation}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/automation [put]
func (s *Service) handleSetProjectAutomation() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var automation thunderdome.ProjectAutomation
		if !web.DecodeBody(w, r, &automation) {
			return
		}
		if err := validate.Var(automation.DefaultAssigneeID, "omitempty,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := automation.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "set project automation", err)
			return
		}

		if err := s.WorkItemDataSvc.SetProjectAutomation(r.Context(), ids[0], automation); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "set project automation", err)
			return
		}

		web.Success(w, http.StatusOK, automation, nil)
	}
}
