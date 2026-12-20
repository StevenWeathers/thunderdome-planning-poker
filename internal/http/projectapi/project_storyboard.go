package projectapi

import (
	"encoding/json"
	"io"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboardapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetProjectStoryboards retrieves storyboards for a specific project
//
//	@Summary		Get Project Storyboards
//	@Description	Retrieve storyboards for a specific project
//	@Tags			storyboards
//	@Produce		json
//	@Param			teamId		query	string	false	"a project team the new session belongs to"
//	@Param			projectId	path	string	true	"the project ID to get storyboards for"
//	@Param			limit		query	int		false	"Max number of results to return"
//	@Param			offset		query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200			object	http.standardJsonResponse{data=[]thunderdome.Storyboard}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/storyboards [get]
func (s *Service) handleGetProjectStoryboards() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		projectID := r.PathValue("projectId")
		idErr := validate.Var(projectID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		limit, offset := web.LimitOffset(r)

		storyboards, err := s.ProjectDataSvc.ListStoryboards(ctx, projectID, limit, offset)
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINTERNAL, err.Error()))
			return
		}

		web.Success(w, http.StatusOK, storyboards, nil)
	}
}

// handleCreateProjectStoryboard handles creating a storyboard associated to a project
//
//	@Summary		Create Storyboard
//	@Description	Create a storyboard associated to the project
//	@Tags			storyboard
//	@Produce		json
//	@Param			projectId	path	string										true	"the project ID"
//	@Param			storyboard	body	storyboardapi.StoryboardCreateRequestBody	false	"new storyboard object"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.Storyboard}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/storyboards [post]
func (s *Service) handleCreateProjectStoryboard() http.HandlerFunc {
	storyboards := s.StoryboardAPI()

	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		projectID := r.PathValue("projectId")
		idErr := validate.Var(projectID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		body, bodyErr := io.ReadAll(r.Body) // check for errors
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var sb = storyboardapi.StoryboardCreateRequestBody{}
		jsonErr := json.Unmarshal(body, &sb)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(sb)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		scope, _, ok := s.projectSessionScope(w, r)
		if !ok {
			return
		}
		if !storyboards.ConfirmStoryboardEstimationScale(w, r, scope.TeamID, scope.OrganizationID, sb.EstimationScaleID) {
			return
		}

		if sb.TemplateID != "" && !storyboards.ConfirmStoryboardTemplate(w, r, scope.TeamID, sb.TemplateID) {
			return
		}

		legend := storyboardapi.StoryboardBuildLegendFromRequest(sb.ColorLegend)
		var newStoryboard *thunderdome.Storyboard
		var err error
		// a team's storyboards belong to the team
		if scope.TeamID != "" {
			newStoryboard, err = s.StoryboardDataSvc.TeamCreateStoryboard(ctx, scope.TeamID, sessionUserID,
				sb.StoryboardName, sb.JoinCode, sb.FacilitatorCode, sb.EstimationScaleID, legend)
		} else {
			newStoryboard, err = s.StoryboardDataSvc.CreateStoryboard(ctx, sessionUserID, sb.StoryboardName,
				sb.JoinCode, sb.FacilitatorCode, sb.EstimationScaleID, legend)
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleStoryboardCreate error", zap.Error(err),
				zap.String("entity_user_id", sessionUserID), zap.String("session_user_id", sessionUserID),
				zap.String("storyboard_name", sb.StoryboardName))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		if !storyboards.ApplyStoryboardTemplateOnCreate(w, r, newStoryboard.ID, scope.TeamID, sb.TemplateID, len(legend) == 0) {
			return
		}

		err = s.ProjectDataSvc.AssociateStoryboard(ctx, projectID, newStoryboard.ID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleStoryboardCreate associate storyboard with project error", zap.Error(err),
				zap.String("storyboard_id", newStoryboard.ID),
				zap.String("project_id", projectID),
				zap.String("session_user_id", sessionUserID))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		web.Success(w, http.StatusOK, newStoryboard, nil)
	}
}

// handleProjectStoryboardRemove handles removing storyboard from a project
//
//	@Summary		Remove Project Storyboard
//	@Description	Remove a storyboard from the project
//	@Tags			projects,storyboard
//	@Produce		json
//	@Param			projectId		path	string	true	"the project ID"
//	@Param			storyboardId	path	string	true	"the storyboard ID"
//	@Success		200				object	http.standardJsonResponse{}
//	@Success		403				object	http.standardJsonResponse{}
//	@Success		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/storyboards/{storyboardId} [delete]
func (s *Service) handleProjectStoryboardRemove() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		projectID := r.PathValue("projectId")
		idErr := validate.Var(projectID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		storyboardID := r.PathValue("storyboardId")
		idErr = validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		err := s.ProjectDataSvc.RemoveStoryboard(ctx, projectID, storyboardID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleProjectStoryboardRemove error", zap.Error(err), zap.String("project_id", projectID),
				zap.String("storyboard_id", storyboardID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleLinkProjectStoryboard links an existing storyboard to a project
//
//	@Summary		Link Project Storyboard
//	@Description	Link a storyboard the session user facilitates to the project
//	@Tags			projects,storyboard
//	@Produce		json
//	@Param			projectId		path		string	true	"the project ID"
//	@Param			storyboardId	path		string	true	"the storyboard ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/storyboards/{storyboardId} [post]
func (s *Service) handleLinkProjectStoryboard() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.linkProjectSession(w, r, "storyboardId", thunderdome.SessionTypeStoryboard, s.StoryboardDataSvc.ConfirmStoryboardFacilitator,
			func(projectID string, storyboardID string) error {
				return s.ProjectDataSvc.AssociateStoryboard(r.Context(), projectID, storyboardID)
			})
	}
}
