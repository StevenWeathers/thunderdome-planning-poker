package projectapi

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/retroapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// handleGetProjectRetros retrieves retros for a specific project
//
//	@Summary		Get Project Retros
//	@Description	Retrieve retros for a specific project
//	@Tags			projects,retros
//	@Produce		json
//	@Param			teamId		query	string	false	"a project team the new session belongs to"
//	@Param			projectId	path	string	true	"the project ID to get retros for"
//	@Param			limit		query	int		false	"Max number of results to return"
//	@Param			offset		query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Param			sprintId	query	string	false	"only the retros of this sprint"
//	@Success		200			object	http.standardJsonResponse{data=[]thunderdome.Retro}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/retros [get]
func (s *Service) handleGetProjectRetros() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		projectID := r.PathValue("projectId")
		idErr := validate.Var(projectID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		limit, offset := web.LimitOffset(r)
		sprintID := r.URL.Query().Get("sprintId")
		if err := validate.Var(sprintID, "omitempty,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		retros, err := s.ProjectDataSvc.ListRetros(ctx, projectID, sprintID, limit, offset)
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINTERNAL, err.Error()))
			return
		}

		web.Success(w, http.StatusOK, retros, nil)
	}
}

// handleCreateProjectRetro handles creating a retro associated with a project
//
//	@Summary		Create Retro
//	@Description	Create a retro associated with a project
//	@Tags			project,retro
//	@Produce		json
//	@Param			projectId	path	string						true	"the project ID"
//	@Param			retro		body	retroapi.CreateRequestBody	false	"new retro object"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.Retro}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/retros [post]
func (s *Service) handleCreateProjectRetro() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		projectID := r.PathValue("projectId")
		idErr := validate.Var(projectID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var nr = retroCreateRequestBody{}
		jsonErr := json.Unmarshal(body, &nr)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(nr)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		chosenTemplate := nr.TemplateID != nil
		if nr.TemplateID == nil {
			// get default template
			template, err := s.RetroTemplateDataSvc.GetDefaultPublicTemplate(ctx)
			if err != nil {
				s.Logger.Ctx(ctx).Error("handleRetroCreate get default template by id error", zap.Error(err),
					zap.String("session_user_id", sessionUserID))
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			nr.TemplateID = &template.ID
		}

		scope, _, ok := s.projectSessionScope(w, r)
		if !ok {
			return
		}
		if chosenTemplate && !s.confirmProjectRetroTemplate(w, r, scope, *nr.TemplateID) {
			return
		}
		if nr.SprintID != "" && !s.confirmProjectSprint(w, r, projectID, nr.SprintID) {
			return
		}

		// a team's retros belong to the team
		newRetro, err := s.RetroDataSvc.CreateRetro(ctx, sessionUserID, scope.TeamID, nr.RetroName, nr.JoinCode, nr.FacilitatorCode, nr.MaxVotes, nr.BrainstormVisibility, nr.PhaseAutoAdvance, nr.AllowCumulativeVoting, nr.HideVotesDuringVoting, nr.SkipPrimeDirective, *nr.TemplateID, nr.FlowSettings())
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRetroCreate error", zap.Error(err),
				zap.String("entity_user_id", sessionUserID),
				zap.String("retro_name", nr.RetroName),
				zap.String("session_user_id", sessionUserID),
				zap.String("project_id", projectID))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		err = s.ProjectDataSvc.AssociateRetro(ctx, projectID, newRetro.ID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRetroCreate associate retro with project error", zap.Error(err),
				zap.String("retro_id", newRetro.ID),
				zap.String("project_id", projectID),
				zap.String("session_user_id", sessionUserID))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if nr.SprintID != "" {
			if err := s.ProjectDataSvc.SetRetroSprint(ctx, newRetro.ID, projectID, nr.SprintID); err != nil {
				failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "set new retro sprint", err)
				return
			}
		}

		web.Success(w, http.StatusOK, newRetro, nil)
	}
}

// confirmProjectSprint rejects a sprint a retro can't be linked to through this project: one of another, or one of a
// project that has sprints or retros off. It writes the failure response.
func (s *Service) confirmProjectSprint(w http.ResponseWriter, r *http.Request, projectID string, sprintID string) bool {
	sprint, err := s.ProjectDataSvc.GetSprintChoice(r.Context(), sprintID)
	if err == nil && sprint.ProjectID != projectID {
		err = thunderdome.ErrSprintInvalid
	}
	if err != nil {
		failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get sprint", err)
		return false
	}

	return true
}

// handleProjectRetroRemove handles removing retro from a project
//
//	@Summary		Remove Project Retro
//	@Description	Remove a retro from the project
//	@Tags			projects,retro
//	@Produce		json
//	@Param			projectId	path	string	true	"the project ID"
//	@Param			retroId		path	string	true	"the retro ID"
//	@Success		200			object	http.standardJsonResponse{}
//	@Success		403			object	http.standardJsonResponse{}
//	@Success		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/retros/{retroId} [delete]
func (s *Service) handleProjectRetroRemove() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		projectID := r.PathValue("projectId")
		idErr := validate.Var(projectID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		retroID := r.PathValue("retroId")
		idErr = validate.Var(retroID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		err := s.ProjectDataSvc.RemoveRetro(ctx, projectID, retroID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleProjectRetroRemove error", zap.Error(err), zap.String("project_id", projectID),
				zap.String("retro_id", retroID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// confirmProjectRetroTemplate rejects the request unless the project's retros may use the template.
// It writes the failure response.
func (s *Service) confirmProjectRetroTemplate(w http.ResponseWriter, r *http.Request, scope *thunderdome.ProjectScope, templateID string) bool {
	ctx := r.Context()
	template, err := s.RetroTemplateDataSvc.GetTemplateByID(ctx, templateID)
	if err != nil {
		s.Logger.Ctx(ctx).Warn("confirmProjectRetroTemplate error", zap.Error(err), zap.String("template_id", templateID))
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "RETRO_TEMPLATE_NOT_FOUND"))
		return false
	}

	var organizationID, teamID string
	if template.OrganizationID != nil {
		organizationID = *template.OrganizationID
	}
	if template.TeamID != nil {
		teamID = *template.TeamID
	}
	if !projectCanUse(scope, template.IsPublic, organizationID, teamID) {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "RETRO_TEMPLATE_NOT_FOUND"))
		return false
	}

	return true
}

// handleLinkProjectRetro links an existing retro to a project
//
//	@Summary		Link Project Retro
//	@Description	Link a retro the session user facilitates to the project
//	@Tags			projects,retro
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			retroId		path		string					true	"the retro ID"
//	@Param			link		body		retroLinkRequestBody	false	"the sprint of the project the retro is of"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/retros/{retroId} [post]
func (s *Service) handleLinkProjectRetro() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "retroId")
		if !ok {
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		var link retroLinkRequestBody
		if len(body) > 0 {
			if err := json.Unmarshal(body, &link); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}
		if err := validate.Struct(link); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if link.SprintID != "" {
			if !s.confirmProjectSprint(w, r, ids[0], link.SprintID) {
				return
			}
			// nothing of the retro's sprint is told to someone who doesn't facilitate it
			userID := r.Context().Value(web.ContextKeyUserID).(string)
			if r.Context().Value(web.ContextKeyUserType).(string) != thunderdome.AdminUserType {
				if err := s.RetroDataSvc.RetroConfirmFacilitator(ids[1], userID); err != nil {
					web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_FACILITATOR"))
					return
				}
			}
			// moving the retro off a sprint of another project changes that project too
			current, _, err := s.ProjectDataSvc.GetRetroSprint(r.Context(), ids[1])
			if err != nil {
				failure.Reporter{Logger: s.Logger}.Project(w, r, "get retro sprint", err, zap.String("retro_id", ids[1]))
				return
			}
			if current != nil && current.ProjectID != ids[0] && !s.Guard.ConfirmProjectChange(w, r, current.ProjectID) {
				return
			}
		}

		s.linkProjectSession(w, r, "retroId", thunderdome.SessionTypeRetro, s.RetroDataSvc.RetroConfirmFacilitator,
			func(projectID string, retroID string) error {
				if link.SprintID != "" {
					return s.ProjectDataSvc.SetRetroSprint(r.Context(), retroID, projectID, link.SprintID)
				}
				return s.ProjectDataSvc.AssociateRetro(r.Context(), projectID, retroID)
			})
	}
}

type retroLinkRequestBody struct {
	SprintID string `json:"sprintId" validate:"omitempty,uuid"`
} //	@name	http.retroLinkRequestBody

// retroCreateRequestBody is declared beside the retro handlers
type retroCreateRequestBody = retroapi.CreateRequestBody
