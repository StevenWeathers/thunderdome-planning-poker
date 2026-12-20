package storyboardapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type StoryboardCreateRequestBody struct {
	StoryboardName  string                       `json:"storyboardName" validate:"required"`
	JoinCode        string                       `json:"joinCode"`
	FacilitatorCode string                       `json:"facilitatorCode"`
	ProjectIds      []string                     `json:"projectIds"`
	ColorLegend     []storyboardColorRequestBody `json:"colorLegend" validate:"omitempty,max=32,dive"`
	// EstimationScaleID is the point scale for story points, empty for free text
	EstimationScaleID string `json:"estimationScaleId" validate:"omitempty,uuid"`
	// TemplateID is a storyboard template to start the storyboard from, empty for a blank storyboard
	TemplateID string `json:"templateId" validate:"omitempty,uuid"`
} //	@name	http.storyboardCreateRequestBody

type storyboardColorRequestBody struct {
	Color  string `json:"color" validate:"required,lowercase,min=1,max=32"`
	Legend string `json:"legend" validate:"max=255"`
} //	@name	http.storyboardColorRequestBody

func StoryboardBuildLegendFromRequest(requestColors []storyboardColorRequestBody) []*thunderdome.Color {
	colors := make([]*thunderdome.Color, 0, len(requestColors))
	for _, color := range requestColors {
		colors = append(colors, &thunderdome.Color{
			Color:  color.Color,
			Legend: color.Legend,
		})
	}

	return colors
}

// ConfirmStoryboardEstimationScale reports whether a storyboard can be created with the point scale,
// writing the error response when it can't
func (s *Service) ConfirmStoryboardEstimationScale(w http.ResponseWriter, r *http.Request, teamID string, organizationID string, scaleID string) bool {
	if scaleID == "" {
		return true
	}

	ctx := r.Context()
	err := s.StoryboardDataSvc.ConfirmStoryboardEstimationScale(ctx, teamID, organizationID, scaleID, s.Config.SubscriptionsEnabled)
	if errors.Is(err, thunderdome.ErrStoryboardEstimationScaleNotFound) {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}
	if err != nil {
		s.Logger.Ctx(ctx).Error("ConfirmStoryboardEstimationScale error", zap.Error(err),
			zap.String("team_id", teamID), zap.String("organization_id", organizationID),
			zap.String("estimation_scale_id", scaleID))
		web.Failure(w, http.StatusInternalServerError, err)
		return false
	}

	return true
}

// handleGetStoryboardEstimationScales gets the point scales a facilitator can assign to a storyboard
//
//	@Summary		Get Storyboard Estimation Scales
//	@Description	get the estimation scales that can be assigned to a storyboard (facilitator only)
//	@Tags			storyboard
//	@Produce		json
//	@Param			storyboardId	path		string	true	"Storyboard ID"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.EstimationScale}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/estimation-scales [get]
func (s *Service) handleGetStoryboardEstimationScales() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		storyboardID := r.PathValue("storyboardId")
		if err := validate.Var(storyboardID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.StoryboardDataSvc.ConfirmStoryboardFacilitator(storyboardID, sessionUserID); err != nil {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_STORYBOARD_FACILITATOR"))
			return
		}

		scales, err := s.StoryboardDataSvc.GetStoryboardEstimationScales(ctx, storyboardID, s.Config.SubscriptionsEnabled)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetStoryboardEstimationScales error", zap.Error(err),
				zap.String("storyboard_id", storyboardID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, scales, nil)
	}
}

// handleStoryboardCreate handles creating a storyboard (arena)
//
//	@Summary		Create Storyboard
//	@Description	Create a storyboard associated to the user
//	@Tags			storyboard
//	@Produce		json
//	@Param			userId			path	string						true	"the user ID"
//	@Param			orgId			path	string						false	"the organization ID"
//	@Param			departmentId	path	string						false	"the department ID"
//	@Param			teamId			path	string						false	"the team ID"
//	@Param			storyboard		body	StoryboardCreateRequestBody	false	"new storyboard object"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.Storyboard}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/storyboards [post]
//	@Router			/teams/{teamId}/users/{userId}/storyboards [post]
//	@Router			/{orgId}/teams/{teamId}/users/{userId}/storyboards [post]
//	@Router			/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/storyboards [post]
func (s *Service) handleStoryboardCreate() http.HandlerFunc {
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
		if teamID == "" && s.Config.RequireTeams {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "STORYBOARD_CREATION_REQUIRES_TEAM"))
			return
		}

		body, bodyErr := io.ReadAll(r.Body) // check for errors
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var sb = StoryboardCreateRequestBody{}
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

		if !s.Guard.ConfirmProjectAccess(w, r, sb.ProjectIds) {
			return
		}

		if sb.TemplateID != "" && !s.ConfirmStoryboardTemplate(w, r, teamID, sb.TemplateID) {
			return
		}

		var newStoryboard *thunderdome.Storyboard
		var err error
		colorLegend := StoryboardBuildLegendFromRequest(sb.ColorLegend)
		// if storyboard created with team association
		if teamID != "" {
			if access.IsTeamUserOrAnAdmin(r) {
				if !s.ConfirmStoryboardEstimationScale(w, r, teamID, "", sb.EstimationScaleID) {
					return
				}
				newStoryboard, err = s.StoryboardDataSvc.TeamCreateStoryboard(ctx, teamID, userID, sb.StoryboardName, sb.JoinCode, sb.FacilitatorCode, sb.EstimationScaleID, colorLegend)

				if err != nil {
					s.Logger.Ctx(ctx).Error("handleStoryboardCreate error", zap.Error(err),
						zap.String("entity_user_id", userID), zap.String("team_id", teamID),
						zap.String("storyboard_name", sb.StoryboardName), zap.String("session_user_id", sessionUserID))
					web.Failure(w, http.StatusInternalServerError, err)
					return
				}
			} else {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_TEAM_USER"))
				return
			}
		} else {
			if !s.ConfirmStoryboardEstimationScale(w, r, "", "", sb.EstimationScaleID) {
				return
			}
			newStoryboard, err = s.StoryboardDataSvc.CreateStoryboard(ctx, userID, sb.StoryboardName, sb.JoinCode, sb.FacilitatorCode, sb.EstimationScaleID, colorLegend)
			if err != nil {
				s.Logger.Ctx(ctx).Error("handleStoryboardCreate error", zap.Error(err),
					zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID),
					zap.String("storyboard_name", sb.StoryboardName))
				web.Failure(w, http.StatusInternalServerError, err)
				return
			}
		}

		if !s.ApplyStoryboardTemplateOnCreate(w, r, newStoryboard.ID, teamID, sb.TemplateID, len(colorLegend) == 0) {
			return
		}

		// Associate the storyboard with projects if provided
		if len(sb.ProjectIds) > 0 {
			for _, projectID := range sb.ProjectIds {
				err := s.ProjectDataSvc.AssociateStoryboard(ctx, projectID, newStoryboard.ID)
				if err != nil {
					s.Logger.Ctx(ctx).Error("handleStoryboardCreate associate storyboard with project error", zap.Error(err),
						zap.String("storyboard_id", newStoryboard.ID),
						zap.String("project_id", projectID),
						zap.String("session_user_id", sessionUserID))
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
			}
		}

		web.Success(w, http.StatusOK, newStoryboard, nil)
	}
}

// handleStoryboardGet gets the storyboard by ID
//
//	@Summary		Get Storyboard
//	@Description	get storyboard by ID
//	@Tags			storyboard
//	@Produce		json
//	@Param			storyboardId	path	string	true	"the storyboard ID to get"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.Storyboard}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId} [get]
func (s *Service) handleStoryboardGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(web.ContextKeyUserID).(string)
		userType := r.Context().Value(web.ContextKeyUserType).(string)

		if !s.Guard.ConfirmSessionReader(w, r, thunderdome.SessionTypeStoryboard, storyboardID) {
			return
		}

		sb, err := s.StoryboardDataSvc.GetStoryboardByID(storyboardID, sessionUserID)
		if err != nil {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "STORYBOARD_NOT_FOUND"))
			return
		}

		// don't allow retrieving storyboard details if storyboard has JoinCode and user hasn't joined yet
		if sb.JoinCode != "" {
			UserErr := s.StoryboardDataSvc.GetStoryboardUserActiveStatus(storyboardID, sessionUserID)
			if UserErr != nil && userType != thunderdome.AdminUserType {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "USER_MUST_JOIN_STORYBOARD"))
				return
			}
		}

		web.Success(w, http.StatusOK, sb, nil)
	}
}

// handleGetUserStoryboards looks up storyboards associated with UserID
//
//	@Summary		Get Storyboards
//	@Description	get list of storyboards for the user
//	@Tags			storyboard
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID to get storyboards for"
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.Storyboard}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/storyboards [get]
func (s *Service) handleGetUserStoryboards() http.HandlerFunc {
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

		storyboards, count, err := s.StoryboardDataSvc.GetStoryboardsByUser(userID, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetUserStoryboards error", zap.Error(err), zap.Int("limit", limit),
				zap.Int("offset", offset), zap.String("entity_user_id", userID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "STORYBOARDS_NOT_FOUND"))
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, storyboards, meta)
	}
}

// handleGetStoryboards gets a list of storyboards
//
//	@Summary		Get Storyboards
//	@Description	get list of storyboards
//	@Tags			storyboard
//	@Produce		json
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Param			active	query	boolean	false	"Only active storyboards"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.Storyboard}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards [get]
func (s *Service) handleGetStoryboards() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		limit, offset := web.LimitOffset(r)
		query := r.URL.Query()
		var err error
		var count int
		var storyboards []*thunderdome.Storyboard
		active, _ := strconv.ParseBool(query.Get("active"))

		if active {
			storyboards, count, err = s.StoryboardDataSvc.GetActiveStoryboards(limit, offset)
		} else {
			storyboards, count, err = s.StoryboardDataSvc.GetStoryboards(limit, offset)
		}

		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetStoryboards error", zap.Error(err), zap.Int("limit", limit),
				zap.Int("offset", offset), zap.Bool("storyboard_active", active),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, storyboards, meta)
	}
}

// handleStoryboardDelete handles deleting a storyboard
//
//	@Summary		Storyboard Delete
//	@Description	Delete a storyboard
//	@Param			storyboardId	path	string	true	"the storyboard ID"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId} [delete]
func (s *Service) handleStoryboardDelete(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(web.ContextKeyUserID).(string)

		_, err := sb.APIEvent(ctx, storyboardID, sessionUserID, "concede_storyboard", "")
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleStoryboardDelete error", zap.Error(err), zap.String("storyboard_id", storyboardID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
