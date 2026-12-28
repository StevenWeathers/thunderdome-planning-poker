package retroapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// CreateRequestBody is a new retro, which a project creates too
type CreateRequestBody struct {
	RetroName            string `json:"retroName" example:"sprint 10 retro" validate:"required"`
	JoinCode             string `json:"joinCode" example:"iammadmax"`
	FacilitatorCode      string `json:"facilitatorCode" example:"likeaboss"`
	MaxVotes             int    `json:"maxVotes" validate:"required,min=1,max=9"`
	BrainstormVisibility string `json:"brainstormVisibility" validate:"required,oneof=visible concealed hidden"`
	PhaseTimeLimitMin    int    `json:"phaseTimeLimitMin" validate:"min=0,max=59" example:"10"`
	// PhaseTimeLimits sets every phase, the older PhaseTimeLimitMin only the brainstorm and is used when it is left out
	PhaseTimeLimits       *thunderdome.RetroPhaseLimits `json:"phaseTimeLimits"`
	PhaseAutoAdvance      bool                          `json:"phaseAutoAdvance"`
	AllowCumulativeVoting bool                          `json:"allowCumulativeVoting"`
	AnonymousItems        *bool                         `json:"anonymousItems"`
	DiscussionPhase       *bool                         `json:"discussionPhase"`
	HideVotesDuringVoting bool                          `json:"hideVotesDuringVoting"`
	SkipPrimeDirective    bool                          `json:"skipPrimeDirective"`
	TemplateID            *string                       `json:"templateId"`
	ProjectIds            []string                      `json:"projectIds"`
	// SprintID is the sprint the retro is of, which links it to the sprint's project
	SprintID string `json:"sprintId,omitempty" validate:"omitempty,uuid"`
} //	@name	http.retroCreateRequestBody

// FlowSettings gathers the per phase time limits and whether items are anonymous
func (nr CreateRequestBody) FlowSettings() thunderdome.RetroFlowSettings {
	return thunderdome.RetroFlowSettings{
		PhaseLimits:     thunderdome.LimitsOrLegacy(nr.PhaseTimeLimits, nr.PhaseTimeLimitMin),
		AnonymousItems:  nr.AnonymousItems,
		DiscussionPhase: nr.DiscussionPhase,
	}
}

// handleRetroCreate handles creating a retro
//
//	@Summary		Create Retro
//	@Description	Create a retro associated to the user
//	@Tags			retro
//	@Produce		json
//	@Param			userId			path	string						true	"the user ID"
//	@Param			orgId			path	string						false	"the organization ID"
//	@Param			departmentId	path	string						false	"the department ID"
//	@Param			teamId			path	string						false	"the team ID"
//	@Param			retro			body	retroapi.CreateRequestBody	false	"new retro object"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.Retro}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/retros [post]
//	@Router			/teams/{teamId}/users/{userId}/retros [post]
//	@Router			/{orgId}/teams/{teamId}/users/{userId}/retros [post]
//	@Router			/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/retros [post]
func (s *Service) handleRetroCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		teamID := r.PathValue("teamId")
		if teamID == "" && s.RequireTeams {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "RETRO_CREATION_REQUIRES_TEAM"))
			return
		}

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var nr = CreateRequestBody{}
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

		if !s.Guard.ConfirmProjectAccess(w, r, nr.ProjectIds) {
			return
		}
		var sprint *thunderdome.SprintChoice
		if nr.SprintID != "" {
			var ok bool
			if sprint, ok = s.confirmSprint(w, r, nr.SprintID); !ok {
				return
			}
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

		var newRetro *thunderdome.Retro
		var err error

		// if retro created with team association and user is not a team user or admin, return 403
		if teamID != "" && !access.IsTeamUserOrAnAdmin(r) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_TEAM_USER"))
			return
		}

		if chosenTemplate && !s.confirmRetroTemplate(w, r, *nr.TemplateID) {
			return
		}

		newRetro, err = s.RetroDataSvc.CreateRetro(ctx, userID, teamID, nr.RetroName, nr.JoinCode, nr.FacilitatorCode, nr.MaxVotes, thunderdome.NormalizeBrainstormVisibility(nr.BrainstormVisibility), nr.PhaseAutoAdvance, nr.AllowCumulativeVoting, nr.HideVotesDuringVoting, nr.SkipPrimeDirective, *nr.TemplateID, nr.FlowSettings())
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRetroCreate error", zap.Error(err),
				zap.String("entity_user_id", userID),
				zap.String("retro_name", nr.RetroName),
				zap.String("session_user_id", sessionUserID),
				zap.String("team_id", teamID))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		// Associate the retro with projects if provided
		if len(nr.ProjectIds) > 0 {
			for _, projectID := range nr.ProjectIds {
				err := s.ProjectDataSvc.AssociateRetro(ctx, projectID, newRetro.ID)
				if err != nil {
					s.Logger.Ctx(ctx).Error("handleRetroCreate associate retro with project error", zap.Error(err),
						zap.String("retro_id", newRetro.ID),
						zap.String("project_id", projectID),
						zap.String("session_user_id", sessionUserID))
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
			}
		}
		if sprint != nil {
			if err := s.ProjectDataSvc.SetRetroSprint(ctx, newRetro.ID, sprint.ProjectID, sprint.ID); err != nil {
				s.sprintFailure(w, r, "set new retro sprint", err)
				return
			}
		}

		web.Success(w, http.StatusOK, newRetro, nil)
	}
}

// handleRetroMentionable handles getting the people who can be mentioned in the comments of a retro
//
//	@Summary		Get Retro Mentionable People
//	@Description	Gets the people who can be mentioned in a retro comment: everyone who joined the retro, whether they are there now or not, and the members of its team
//	@Tags			retro
//	@Produce		json
//	@Param			retroId	path	string	true	"the retro ID"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.RetroMentionable}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/mentionable [get]
func (s *Service) handleRetroMentionable() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		retroID := r.PathValue("retroId")
		if err := validate.Var(retroID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		people, err := s.RetroDataSvc.GetRetroMentionable(ctx, retroID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRetroMentionable error", zap.Error(err), zap.String("retro_id", retroID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, people, nil)
	}
}

// handleRetroGet looks up retro or returns notfound status
//
//	@Summary		Get Retro
//	@Description	get retro by ID
//	@Tags			retro
//	@Produce		json
//	@Param			retroId	path	string	true	"the retro ID to get"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.Retro}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId} [get]
func (s *Service) handleRetroGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		retroID := r.PathValue("retroId")
		idErr := validate.Var(retroID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(web.ContextKeyUserID).(string)
		userType := r.Context().Value(web.ContextKeyUserType).(string)

		if !s.Guard.ConfirmSessionReader(w, r, thunderdome.SessionTypeRetro, retroID) {
			return
		}

		re, err := s.RetroDataSvc.RetroGetByID(retroID, sessionUserID)

		if err != nil {
			http.NotFound(w, r)
			return
		}

		// don't allow retrieving retro details if retro has JoinCode and user hasn't joined yet
		if re.JoinCode != "" {
			userErr := s.RetroDataSvc.GetRetroUserActiveStatus(retroID, sessionUserID)
			if userErr != nil && userErr.Error() != "DUPLICATE_RETRO_USER" && userType != thunderdome.AdminUserType {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "USER_MUST_JOIN_RETRO"))
				return
			}
		}

		// the same as over the websocket, no one is shown what the retro keeps from them
		web.Success(w, http.StatusOK, re.View().RedactRetro(re, sessionUserID), nil)
	}
}

// handleRetrosGetByUser looks up retros associated with userID
//
//	@Summary		Get Retros by User
//	@Description	get list of retros for the user
//	@Tags			retro
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID to get retros for"
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.Retro}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/retros [get]
func (s *Service) handleRetrosGetByUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, offset := web.LimitOffset(r)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		retros, count, err := s.RetroDataSvc.RetroGetByUser(userID, limit, offset)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, retros, meta)
	}
}

// handleGetUserRetroActions looks up retro actions assigned to userID
//
//	@Summary		Get Retro Actions by User
//	@Description	get list of retro actions assigned to the user
//	@Tags			retro
//	@Produce		json
//	@Param			userId		path	string	true	"the user ID to get retro actions for"
//	@Param			teamId		query	string	false	"filter retro actions to a single team"
//	@Param			limit		query	int		false	"Max number of results to return"
//	@Param			offset		query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Param			completed	query	boolean	false	"Only completed retro actions"
//	@Success		200			object	http.standardJsonResponse{data=[]thunderdome.RetroAction}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/retro-actions [get]
func (s *Service) handleGetUserRetroActions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		limit, offset := web.LimitOffset(r)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		query := r.URL.Query()
		teamID := query.Get("teamId")
		if teamID != "" {
			idErr = validate.Var(teamID, "uuid")
			if idErr != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
				return
			}
		}
		completed, _ := strconv.ParseBool(query.Get("completed"))

		actions, count, err := s.RetroDataSvc.GetUserRetroActions(userID, teamID, limit, offset, completed)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetUserRetroActions error", zap.Error(err),
				zap.Int("limit", limit), zap.Int("offset", offset), zap.Bool("completed", completed),
				zap.String("entity_user_id", userID), zap.String("team_id", teamID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, actions, meta)
	}
}

// handleGetRetros gets a list of retros
//
//	@Summary		Get Retros
//	@Description	get list of retros
//	@Tags			retro
//	@Produce		json
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Param			active	query	boolean	false	"Only active retros"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.Retro}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros [get]
func (s *Service) handleGetRetros() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		limit, offset := web.LimitOffset(r)
		query := r.URL.Query()
		var err error
		var count int
		var retros []*thunderdome.Retro
		active, _ := strconv.ParseBool(query.Get("active"))

		if active {
			retros, count, err = s.RetroDataSvc.GetActiveRetros(limit, offset)
		} else {
			retros, count, err = s.RetroDataSvc.GetRetros(limit, offset)
		}

		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetRetros error", zap.Error(err),
				zap.Int("limit", limit), zap.Int("offset", offset), zap.Bool("retro_active", active),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, retros, meta)
	}
}

type actionUpdateRequestBody struct {
	ActionID  string  `json:"id" swaggerignore:"true" validate:"required,uuid"`
	Completed bool    `json:"completed" example:"false"`
	Content   string  `json:"content" example:"update documentation" validate:"required"`
	DueDate   *string `json:"dueDate" example:"2027-03-01"`
} //	@name	http.actionUpdateRequestBody

// handleRetroActionUpdate handles updating a retro action item
//
//	@Summary		Retro Action Item Update
//	@Description	Update a retro action item
//	@Param			retroId		path	string					true	"the retro ID"
//	@Param			actionId	path	string					true	"the action ID"
//	@Param			actionItem	body	actionUpdateRequestBody	true	"updated action item"
//	@Tags			retro
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/actions/{actionId} [put]
func (s *Service) handleRetroActionUpdate(retroSvc *retro.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		var ra = actionUpdateRequestBody{}

		retroID := r.PathValue("retroId")
		idErr := validate.Var(retroID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		actionID := r.PathValue("actionId")
		idErr = validate.Var(actionID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(web.ContextKeyUserID).(string)

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}
		jsonErr := json.Unmarshal(body, &ra)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		ra.ActionID = actionID
		inputErr := validate.Struct(ra)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}
		updatedActionJson, _ := json.Marshal(ra)

		_, err := retroSvc.APIEvent(ctx, retroID, sessionUserID, "update_action", string(updatedActionJson))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRetroActionUpdate error", zap.Error(err),
				zap.String("retro_id", retroID), zap.String("session_user_id", sessionUserID),
				zap.String("action_id", actionID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleRetroActionDelete handles deleting a retro action item
//
//	@Summary		Retro Action Item Delete
//	@Description	Delete a retro action item
//	@Param			retroId		path	string	true	"the retro ID"
//	@Param			actionId	path	string	true	"the action ID"
//	@Tags			retro
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/actions/{actionId} [delete]
func (s *Service) handleRetroActionDelete(retroSvc *retro.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		retroID := r.PathValue("retroId")
		idErr := validate.Var(retroID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		actionID := r.PathValue("actionId")
		idErr = validate.Var(actionID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(web.ContextKeyUserID).(string)

		type actionItem struct {
			ActionID string `json:"id"`
		}
		deleteItem, _ := json.Marshal(actionItem{ActionID: actionID})

		_, err := retroSvc.APIEvent(ctx, retroID, sessionUserID, "delete_action", string(deleteItem))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRetroActionDelete error", zap.Error(err),
				zap.String("retro_id", retroID), zap.String("session_user_id", sessionUserID),
				zap.String("action_id", actionID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type actionAddAssigneeRequestBody struct {
	ActionID string `json:"id" swaggerignore:"true" validate:"required,uuid"`
	UserID   string `json:"user_id" validate:"required,uuid"`
} //	@name	http.actionAddAssigneeRequestBody

// handleRetroActionAssigneeAdd handles adding a retro action assignee
//
//	@Summary		Retro Action Add Assignee
//	@Description	Add a retro action assignee
//	@Param			retroId		path	string							true	"the retro ID"
//	@Param			actionId	path	string							true	"the action ID"
//	@Param			actionItem	body	actionAddAssigneeRequestBody	true	"updated action item"
//	@Tags			retro
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/actions/{actionId}/assignees [post]
func (s *Service) handleRetroActionAssigneeAdd(retroSvc *retro.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var ra = actionAddAssigneeRequestBody{}
		ctx := r.Context()

		retroID := r.PathValue("retroId")
		idErr := validate.Var(retroID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		actionID := r.PathValue("actionId")
		idErr = validate.Var(actionID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(web.ContextKeyUserID).(string)

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}
		jsonErr := json.Unmarshal(body, &ra)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		ra.ActionID = actionID
		inputErr := validate.Struct(ra)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}
		updatedActionJson, _ := json.Marshal(ra)

		_, err := retroSvc.APIEvent(ctx, retroID, sessionUserID, "action_assignee_add", string(updatedActionJson))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRetroActionAssigneeAdd error", zap.Error(err),
				zap.String("retro_id", retroID), zap.String("session_user_id", sessionUserID),
				zap.String("action_id", actionID), zap.String("action_user_id", ra.UserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type actionRemoveAssigneeRequestBody struct {
	ActionID string `json:"id" swaggerignore:"true" validate:"required,uuid"`
	UserID   string `json:"user_id" validate:"required,uuid"`
} //	@name	http.actionRemoveAssigneeRequestBody

// handleRetroActionAssigneeRemove handles removing a retro action assignee
//
//	@Summary		Retro Action Remove Assignee
//	@Description	Remove an assignee from a retro action
//	@Param			retroId		path	string							true	"the retro ID"
//	@Param			actionId	path	string							true	"the action ID"
//	@Param			actionItem	body	actionRemoveAssigneeRequestBody	true	"updated action item"
//	@Tags			retro
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/actions/{actionId}/assignees [delete]
func (s *Service) handleRetroActionAssigneeRemove(retroSvc *retro.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var ra = actionRemoveAssigneeRequestBody{}
		ctx := r.Context()

		retroID := r.PathValue("retroId")
		idErr := validate.Var(retroID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		actionID := r.PathValue("actionId")
		idErr = validate.Var(actionID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(web.ContextKeyUserID).(string)

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}
		jsonErr := json.Unmarshal(body, &ra)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		ra.ActionID = actionID
		inputErr := validate.Struct(ra)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}
		updatedActionJson, _ := json.Marshal(ra)

		_, err := retroSvc.APIEvent(ctx, retroID, sessionUserID, "action_assignee_remove", string(updatedActionJson))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRetroActionAssigneeRemove error", zap.Error(err),
				zap.String("retro_id", retroID), zap.String("session_user_id", sessionUserID),
				zap.String("action_id", actionID), zap.String("action_user_id", ra.UserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type actionCommentRequestBody struct {
	Comment string `json:"comment" validate:"required"`
	// ParentID is the comment this replies to, left out for one that starts a thread
	ParentID string `json:"parentId" validate:"omitempty,uuid"`
} //	@name	http.actionCommentRequestBody

// handleRetroActionCommentAdd handles adding a comment to a retro action item
//
//	@Summary		Retro Action Item Comment
//	@Description	Add a comment to a retro action item
//	@Param			retroId		path	string						true	"the retro ID"
//	@Param			actionId	path	string						true	"the action ID"
//	@Param			actionItem	body	actionCommentRequestBody	true	"action comment"
//	@Tags			retro
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/actions/{actionId}/comments [post]
func (s *Service) handleRetroActionCommentAdd(retroSvc *retro.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var ra = actionCommentRequestBody{}
		ctx := r.Context()

		retroID := r.PathValue("retroId")
		idErr := validate.Var(retroID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		actionID := r.PathValue("actionId")
		idErr = validate.Var(actionID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(web.ContextKeyUserID).(string)

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}
		jsonErr := json.Unmarshal(body, &ra)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(ra)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		action, err := s.RetroDataSvc.RetroActionCommentAdd(retroID, actionID, sessionUserID, ra.Comment, ra.ParentID)
		if err != nil {
			if s.retroCommentFailure(w, r, err) || failure.Ownership(w, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleRetroActionCommentAdd error", zap.Error(err),
				zap.String("retro_id", retroID), zap.String("session_user_id", sessionUserID),
				zap.String("action_id", actionID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		s.refreshRetroActions(ctx, retroSvc, retroID, sessionUserID)
		web.Success(w, http.StatusOK, action, nil)
	}
}

// handleRetroActionCommentEdit handles editing a retro action item comment
//
//	@Summary		Retro Action Item Comment Edit
//	@Description	Edit a retro action item comment
//	@Param			retroId		path	string						true	"the retro ID"
//	@Param			actionId	path	string						true	"the action ID"
//	@Param			commentId	path	string						true	"the comment ID"
//	@Param			actionItem	body	actionCommentRequestBody	true	"action comment"
//	@Tags			retro
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/actions/{actionId}/comments/{commentId} [put]
func (s *Service) handleRetroActionCommentEdit(retroSvc *retro.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var ra = actionCommentRequestBody{}
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		retroID := r.PathValue("retroId")
		idErr := validate.Var(retroID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		actionID := r.PathValue("actionId")
		idErr = validate.Var(actionID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		commentID := r.PathValue("commentId")
		idErr = validate.Var(commentID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}
		jsonErr := json.Unmarshal(body, &ra)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(ra)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		action, err := s.RetroDataSvc.RetroActionCommentEdit(retroID, actionID, commentID, sessionUserID, ra.Comment)
		if err != nil {
			if s.retroCommentFailure(w, r, err) || failure.Ownership(w, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleRetroActionCommentEdit error", zap.Error(err),
				zap.String("retro_id", retroID), zap.String("action_id", actionID),
				zap.String("comment_id", commentID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		s.refreshRetroActions(ctx, retroSvc, retroID, sessionUserID)
		web.Success(w, http.StatusOK, action, nil)
	}
}

// handleRetroActionCommentDelete handles delete a comment from a retro action item
//
//	@Summary		Retro Action Item Comment Delete
//	@Description	Delete a comment from a retro action item
//	@Param			retroId		path	string	true	"the retro ID"
//	@Param			actionId	path	string	true	"the action ID"
//	@Param			commentId	path	string	true	"the comment ID"
//	@Tags			retro
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/actions/{actionId}/comments/{commentId} [post]
func (s *Service) handleRetroActionCommentDelete(retroSvc *retro.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		retroID := r.PathValue("retroId")
		idErr := validate.Var(retroID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		actionID := r.PathValue("actionId")
		idErr = validate.Var(actionID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		commentID := r.PathValue("commentId")
		idErr = validate.Var(commentID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		action, err := s.RetroDataSvc.RetroActionCommentDelete(retroID, actionID, commentID, sessionUserID)
		if err != nil {
			if failure.Ownership(w, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleRetroActionCommentDelete error", zap.Error(err),
				zap.String("retro_id", retroID), zap.String("action_id", actionID),
				zap.String("comment_id", commentID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		s.refreshRetroActions(ctx, retroSvc, retroID, sessionUserID)
		web.Success(w, http.StatusOK, action, nil)
	}
}

// retroCommentFailure writes the response when a comment was refused for what it said or what it replied to,
// reporting whether it did
func (s *Service) retroCommentFailure(w http.ResponseWriter, r *http.Request, err error) bool {
	if errors.Is(err, thunderdome.ErrRetroCommentInvalid) || errors.Is(err, thunderdome.ErrRetroCommentParentInvalid) {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))

		return true
	}

	return false
}

type actionCommentReactionRequestBody struct {
	Reaction string `json:"reaction" validate:"required,max=32"`
} //	@name	http.actionCommentReactionRequestBody

// handleRetroActionCommentReactionAdd handles adding the user's reaction to a retro action item comment
//
//	@Summary		Retro Action Item Comment Reaction
//	@Description	Add a reaction to a retro action item comment
//	@Param			retroId		path	string								true	"the retro ID"
//	@Param			actionId	path	string								true	"the action ID"
//	@Param			commentId	path	string								true	"the comment ID"
//	@Param			reaction	body	actionCommentReactionRequestBody	true	"comment reaction"
//	@Tags			retro
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		404	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/actions/{actionId}/comments/{commentId}/reactions [post]
func (s *Service) handleRetroActionCommentReactionAdd(retroSvc *retro.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var rb = actionCommentReactionRequestBody{}
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		retroID := r.PathValue("retroId")
		idErr := validate.Var(retroID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		actionID := r.PathValue("actionId")
		idErr = validate.Var(actionID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		commentID := r.PathValue("commentId")
		idErr = validate.Var(commentID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}
		jsonErr := json.Unmarshal(body, &rb)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}
		rb.Reaction = strings.TrimSpace(rb.Reaction)

		inputErr := validate.Struct(rb)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		actions, err := s.RetroDataSvc.RetroActionCommentReactionAdd(retroID, actionID, commentID, sessionUserID, rb.Reaction)
		if err != nil {
			if s.retroCommentFailure(w, r, err) || failure.Ownership(w, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleRetroActionCommentReactionAdd error", zap.Error(err),
				zap.String("retro_id", retroID), zap.String("action_id", actionID),
				zap.String("comment_id", commentID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		s.refreshRetroActions(ctx, retroSvc, retroID, sessionUserID)
		web.Success(w, http.StatusOK, actions, nil)
	}
}

// handleRetroActionCommentReactionDelete handles removing the user's reaction from a retro action item comment
//
//	@Summary		Retro Action Item Comment Reaction Delete
//	@Description	Remove the user's reaction from a retro action item comment
//	@Param			retroId		path	string	true	"the retro ID"
//	@Param			actionId	path	string	true	"the action ID"
//	@Param			commentId	path	string	true	"the comment ID"
//	@Param			reactionId	path	string	true	"the reaction ID"
//	@Tags			retro
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/actions/{actionId}/comments/{commentId}/reactions/{reactionId} [delete]
func (s *Service) handleRetroActionCommentReactionDelete(retroSvc *retro.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		retroID := r.PathValue("retroId")
		idErr := validate.Var(retroID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		actionID := r.PathValue("actionId")
		idErr = validate.Var(actionID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		commentID := r.PathValue("commentId")
		idErr = validate.Var(commentID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		reactionID := r.PathValue("reactionId")
		idErr = validate.Var(reactionID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		actions, err := s.RetroDataSvc.RetroActionCommentReactionDelete(retroID, actionID, commentID, reactionID, sessionUserID)
		if err != nil {
			if failure.Ownership(w, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleRetroActionCommentReactionDelete error", zap.Error(err),
				zap.String("retro_id", retroID), zap.String("action_id", actionID),
				zap.String("comment_id", commentID), zap.String("reaction_id", reactionID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		s.refreshRetroActions(ctx, retroSvc, retroID, sessionUserID)
		web.Success(w, http.StatusOK, actions, nil)
	}
}

// handleRetroDelete handles deleting a retro
//
//	@Summary		Retro Delete
//	@Description	Delete a retro
//	@Param			retroId	path	string	true	"the retro ID"
//	@Tags			retro
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId} [delete]
func (s *Service) handleRetroDelete(retroSvc *retro.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		retroID := r.PathValue("retroId")
		idErr := validate.Var(retroID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		_, err := retroSvc.APIEvent(ctx, retroID, sessionUserID, "concede_retro", "")
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRetroDelete error", zap.Error(err),
				zap.String("retro_id", retroID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// refreshRetroActions has everyone in the retro reload its actions after a change made over REST, such as a
// comment; the change itself is already saved so a failure is only logged
func (s *Service) refreshRetroActions(ctx context.Context, retroSvc *retro.Service, retroID string, userID string) {
	if retroSvc == nil {
		return
	}
	if _, err := retroSvc.APIEvent(ctx, retroID, userID, "actions_refresh", ""); err != nil {
		s.Logger.Ctx(ctx).Warn("refreshRetroActions error", zap.Error(err), zap.String("retro_id", retroID))
	}
}
