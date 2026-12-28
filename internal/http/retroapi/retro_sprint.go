package retroapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type retroSprintRequestBody struct {
	// SprintID is the sprint the retro is of, empty to clear it
	SprintID string `json:"sprintId" validate:"omitempty,uuid"`
} //	@name	http.retroSprintRequestBody

// sprintChanged tells those in the retro to read its sprint again. The sprint itself isn't broadcast, as not everyone in
// the retro may have access to its project.
func sprintChanged(logger *otelzap.Logger, retroSvc *retro.Service) func(ctx context.Context, retroID string, userID string) {
	return func(ctx context.Context, retroID string, userID string) {
		// the sprint is set either way, those in the retro see it when they next join
		if _, err := retroSvc.APIEvent(ctx, retroID, userID, "sprint_refresh", ""); err != nil {
			logger.Ctx(ctx).Warn("broadcast retro sprint change error", zap.Error(err), zap.String("retro_id", retroID))
		}
	}
}

// sprintFailure writes the response for a failure to read or set a sprint
func (s *Service) sprintFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	if errors.Is(err, thunderdome.ErrSprintInvalid) {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return
	}

	s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err), zap.String("retro_id", r.PathValue("retroId")))
	web.Failure(w, http.StatusInternalServerError, err)
}

// confirmSprint gets the sprint the session user may link a retro to, which takes changing its project. It writes the
// failure response.
func (s *Service) confirmSprint(w http.ResponseWriter, r *http.Request, sprintID string) (*thunderdome.SprintChoice, bool) {
	if !s.ProjectsEnabled {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrSprintInvalid.Error()))
		return nil, false
	}

	sprint, err := s.ProjectDataSvc.GetSprintChoice(r.Context(), sprintID)
	if err != nil {
		s.sprintFailure(w, r, "get sprint", err)
		return nil, false
	}
	if !s.Guard.ConfirmProjectAccess(w, r, []string{sprint.ProjectID}) {
		return nil, false
	}

	return sprint, true
}

// handleSprintChoices gets the sprints the user can link a retro to
//
//	@Summary		Get Sprint Choices
//	@Description	get the sprints a retro can be linked to, of the projects the user can change: the active ones, then
//	@Description	those completed, newest first, then those planned
//	@Tags			retro
//	@Produce		json
//	@Param			userId		path	string	true	"the user ID"
//	@Param			teamId		query	string	false	"only the sprints of this team"
//	@Param			projectId	query	string	false	"only the sprints of this project"
//	@Success		200			object	http.standardJsonResponse{data=[]thunderdome.SprintChoice}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/sprint-choices [get]
func (s *Service) handleSprintChoices() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)
		userID := r.PathValue("userId")
		teamID := r.URL.Query().Get("teamId")
		projectID := r.URL.Query().Get("projectId")
		for value, rule := range map[string]string{userID: "required,uuid", teamID: "omitempty,uuid", projectID: "omitempty,uuid"} {
			if err := validate.Var(value, rule); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}

		// a global admin can open every project
		viewerID := userID
		if userType == thunderdome.AdminUserType && userID == sessionUserID {
			viewerID = ""
		}
		choices, err := s.ProjectDataSvc.ListSprintChoices(ctx, viewerID, teamID, projectID)
		if err != nil {
			s.sprintFailure(w, r, "list sprint choices", err)
			return
		}

		writable := make(map[string]bool)
		offered := make([]*thunderdome.SprintChoice, 0, len(choices))
		for _, choice := range choices {
			edit, known := writable[choice.ProjectID]
			if !known {
				standing, err := access.ProjectStandingOf(ctx, s.Guard.Projects, sessionUserID, userType, choice.ProjectID)
				if err != nil {
					s.sprintFailure(w, r, "get project standing", err)
					return
				}
				edit = standing.Edit
				writable[choice.ProjectID] = edit
			}
			if edit {
				offered = append(offered, choice)
			}
		}

		web.Success(w, http.StatusOK, offered, nil)
	}
}

// handleRetroSprintGet gets the sprint of a retro
//
//	@Summary		Get Retro Sprint
//	@Description	get the sprint a retro is linked to, which is only told to those with access to its project. The data is
//	@Description	empty when there is none to tell of.
//	@Tags			retro
//	@Produce		json
//	@Param			retroId	path	string	true	"the retro ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.SprintChoice}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/sprint [get]
func (s *Service) handleRetroSprintGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)
		retroID := r.PathValue("retroId")
		if err := validate.Var(retroID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		sprint, shown, err := s.ProjectDataSvc.GetRetroSprint(ctx, retroID)
		if err != nil {
			s.sprintFailure(w, r, "get retro sprint", err)
			return
		}
		if sprint == nil || !shown {
			web.Success(w, http.StatusOK, nil, nil)
			return
		}
		standing, err := access.ProjectStandingOf(ctx, s.Guard.Projects, sessionUserID, userType, sprint.ProjectID)
		if err != nil {
			s.sprintFailure(w, r, "get project standing", err)
			return
		}
		if !standing.Open {
			web.Success(w, http.StatusOK, nil, nil)
			return
		}

		web.Success(w, http.StatusOK, sprint, nil)
	}
}

// handleRetroSprintSet sets or clears the sprint of a retro
//
//	@Summary		Set Retro Sprint
//	@Description	for facilitators with write access to the project, sets the sprint a retro is of, which also links the
//	@Description	retro to the sprint's project. An empty sprintId clears it, keeping the project.
//	@Tags			retro
//	@Produce		json
//	@Param			retroId	path	string					true	"the retro ID"
//	@Param			sprint	body	retroSprintRequestBody	true	"the sprint"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.SprintChoice}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/sprint [put]
func (s *Service) handleRetroSprintSet(changed func(ctx context.Context, retroID string, userID string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)
		retroID := r.PathValue("retroId")
		if err := validate.Var(retroID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		var input retroSprintRequestBody
		if err := json.Unmarshal(body, &input); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Struct(input); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if userType != thunderdome.AdminUserType {
			if err := s.RetroDataSvc.RetroConfirmFacilitator(retroID, sessionUserID); err != nil {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_FACILITATOR"))
				return
			}
		}
		if !s.Guard.ConfirmParticipantRequest(w, r, thunderdome.SessionTypeRetro, retroID) {
			return
		}

		current, _, err := s.ProjectDataSvc.GetRetroSprint(ctx, retroID)
		if err != nil {
			s.sprintFailure(w, r, "get retro sprint", err)
			return
		}
		if current != nil && current.ID == input.SprintID {
			web.Success(w, http.StatusOK, nil, nil)
			return
		}
		// moving off a sprint changes its project too
		if current != nil && !s.Guard.ConfirmProjectChange(w, r, current.ProjectID) {
			return
		}

		var sprint *thunderdome.SprintChoice
		var projectID string
		if input.SprintID != "" {
			var ok bool
			if sprint, ok = s.confirmSprint(w, r, input.SprintID); !ok {
				return
			}
			projectID = sprint.ProjectID
		}
		if err := s.ProjectDataSvc.SetRetroSprint(ctx, retroID, projectID, input.SprintID); err != nil {
			s.sprintFailure(w, r, "set retro sprint", err)
			return
		}
		changed(ctx, retroID, sessionUserID)

		if sprint == nil {
			web.Success(w, http.StatusOK, nil, nil)
			return
		}
		web.Success(w, http.StatusOK, sprint, nil)
	}
}
