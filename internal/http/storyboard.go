package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type storyboardCreateRequestBody struct {
	StoryboardName  string                       `json:"storyboardName" validate:"required"`
	JoinCode        string                       `json:"joinCode"`
	FacilitatorCode string                       `json:"facilitatorCode"`
	ProjectIds      []string                     `json:"projectIds"`
	ColorLegend     []storyboardColorRequestBody `json:"colorLegend" validate:"omitempty,max=32,dive"`
	// EstimationScaleID is the point scale for story points, empty for free text
	EstimationScaleID string `json:"estimationScaleId" validate:"omitempty,uuid"`
	// TemplateID is a storyboard template to start the storyboard from, empty for a blank storyboard
	TemplateID string `json:"templateId" validate:"omitempty,uuid"`
}

type storyboardColorRequestBody struct {
	Color  string `json:"color" validate:"required,lowercase,min=1,max=32"`
	Legend string `json:"legend" validate:"max=255"`
}

func storyboardBuildLegendFromRequest(requestColors []storyboardColorRequestBody) []*thunderdome.Color {
	colors := make([]*thunderdome.Color, 0, len(requestColors))
	for _, color := range requestColors {
		colors = append(colors, &thunderdome.Color{
			Color:  color.Color,
			Legend: color.Legend,
		})
	}

	return colors
}

// confirmStoryboardEstimationScale reports whether a storyboard can be created with the point scale,
// writing the error response when it can't
func (s *Service) confirmStoryboardEstimationScale(w http.ResponseWriter, r *http.Request, teamID string, organizationID string, scaleID string) bool {
	if scaleID == "" {
		return true
	}

	ctx := r.Context()
	err := s.StoryboardDataSvc.ConfirmStoryboardEstimationScale(ctx, teamID, organizationID, scaleID, s.Config.SubscriptionsEnabled)
	if errors.Is(err, thunderdome.ErrStoryboardEstimationScaleNotFound) {
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
		return false
	}
	if err != nil {
		s.Logger.Ctx(ctx).Error("confirmStoryboardEstimationScale error", zap.Error(err),
			zap.String("team_id", teamID), zap.String("organization_id", organizationID),
			zap.String("estimation_scale_id", scaleID))
		s.Failure(w, r, http.StatusInternalServerError, err)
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
//	@Success		200				{object}	standardJsonResponse{data=[]thunderdome.EstimationScale}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/estimation-scales [get]
func (s *Service) handleGetStoryboardEstimationScales() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(contextKeyUserID).(string)

		storyboardID := r.PathValue("storyboardId")
		if err := validate.Var(storyboardID, "required,uuid"); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		if err := s.StoryboardDataSvc.ConfirmStoryboardFacilitator(storyboardID, sessionUserID); err != nil {
			s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "REQUIRES_STORYBOARD_FACILITATOR"))
			return
		}

		scales, err := s.StoryboardDataSvc.GetStoryboardEstimationScales(ctx, storyboardID, s.Config.SubscriptionsEnabled)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetStoryboardEstimationScales error", zap.Error(err),
				zap.String("storyboard_id", storyboardID), zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, scales, nil)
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
//	@Param			storyboard		body	storyboardCreateRequestBody	false	"new storyboard object"
//	@Success		200				object	standardJsonResponse{data=thunderdome.Storyboard}
//	@Failure		403				object	standardJsonResponse{}
//	@Failure		500				object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/storyboards [post]
//	@Router			/teams/{teamId}/users/{userId}/storyboards [post]
//	@Router			/{orgId}/teams/{teamId}/users/{userId}/storyboards [post]
//	@Router			/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/storyboards [post]
func (s *Service) handleStoryboardCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(contextKeyUserID).(string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, idErr.Error()))
			return
		}
		teamID := r.PathValue("teamId")
		if teamID == "" && s.Config.RequireTeams {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "STORYBOARD_CREATION_REQUIRES_TEAM"))
			return
		}

		body, bodyErr := io.ReadAll(r.Body) // check for errors
		if bodyErr != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, bodyErr.Error()))
			return
		}

		var sb = storyboardCreateRequestBody{}
		jsonErr := json.Unmarshal(body, &sb)
		if jsonErr != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(sb)
		if inputErr != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, inputErr.Error()))
			return
		}

		if !s.confirmProjectAccess(w, r, sb.ProjectIds) {
			return
		}

		if sb.TemplateID != "" && !s.confirmStoryboardTemplate(w, r, teamID, sb.TemplateID) {
			return
		}

		var newStoryboard *thunderdome.Storyboard
		var err error
		colorLegend := storyboardBuildLegendFromRequest(sb.ColorLegend)
		// if storyboard created with team association
		if teamID != "" {
			if isTeamUserOrAnAdmin(r) {
				if !s.confirmStoryboardEstimationScale(w, r, teamID, "", sb.EstimationScaleID) {
					return
				}
				newStoryboard, err = s.StoryboardDataSvc.TeamCreateStoryboard(ctx, teamID, userID, sb.StoryboardName, sb.JoinCode, sb.FacilitatorCode, sb.EstimationScaleID, colorLegend)

				if err != nil {
					s.Logger.Ctx(ctx).Error("handleStoryboardCreate error", zap.Error(err),
						zap.String("entity_user_id", userID), zap.String("team_id", teamID),
						zap.String("storyboard_name", sb.StoryboardName), zap.String("session_user_id", sessionUserID))
					s.Failure(w, r, http.StatusInternalServerError, err)
					return
				}
			} else {
				s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "REQUIRES_TEAM_USER"))
				return
			}
		} else {
			if !s.confirmStoryboardEstimationScale(w, r, "", "", sb.EstimationScaleID) {
				return
			}
			newStoryboard, err = s.StoryboardDataSvc.CreateStoryboard(ctx, userID, sb.StoryboardName, sb.JoinCode, sb.FacilitatorCode, sb.EstimationScaleID, colorLegend)
			if err != nil {
				s.Logger.Ctx(ctx).Error("handleStoryboardCreate error", zap.Error(err),
					zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID),
					zap.String("storyboard_name", sb.StoryboardName))
				s.Failure(w, r, http.StatusInternalServerError, err)
				return
			}
		}

		if !s.applyStoryboardTemplateOnCreate(w, r, newStoryboard.ID, teamID, sb.TemplateID, len(colorLegend) == 0) {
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

		s.Success(w, r, http.StatusOK, newStoryboard, nil)
	}
}

// handleStoryboardGet gets the storyboard by ID
//
//	@Summary		Get Storyboard
//	@Description	get storyboard by ID
//	@Tags			storyboard
//	@Produce		json
//	@Param			storyboardId	path	string	true	"the storyboard ID to get"
//	@Success		200				object	standardJsonResponse{data=thunderdome.Storyboard}
//	@Failure		403				object	standardJsonResponse{}
//	@Failure		404				object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId} [get]
func (s *Service) handleStoryboardGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(contextKeyUserID).(string)
		userType := r.Context().Value(contextKeyUserType).(string)

		if !s.confirmSessionReader(w, r, thunderdome.SessionTypeStoryboard, storyboardID) {
			return
		}

		sb, err := s.StoryboardDataSvc.GetStoryboardByID(storyboardID, sessionUserID)
		if err != nil {
			s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, "STORYBOARD_NOT_FOUND"))
			return
		}

		// don't allow retrieving storyboard details if storyboard has JoinCode and user hasn't joined yet
		if sb.JoinCode != "" {
			UserErr := s.StoryboardDataSvc.GetStoryboardUserActiveStatus(storyboardID, sessionUserID)
			if UserErr != nil && userType != thunderdome.AdminUserType {
				s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "USER_MUST_JOIN_STORYBOARD"))
				return
			}
		}

		s.Success(w, r, http.StatusOK, sb, nil)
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
//	@Success		200		object	standardJsonResponse{data=[]thunderdome.Storyboard}
//	@Failure		403		object	standardJsonResponse{}
//	@Failure		404		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/storyboards [get]
func (s *Service) handleGetUserStoryboards() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(contextKeyUserID).(string)
		limit, offset := getLimitOffsetFromRequest(r)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, idErr.Error()))
			return
		}

		storyboards, count, err := s.StoryboardDataSvc.GetStoryboardsByUser(userID, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetUserStoryboards error", zap.Error(err), zap.Int("limit", limit),
				zap.Int("offset", offset), zap.String("entity_user_id", userID),
				zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, "STORYBOARDS_NOT_FOUND"))
			return
		}

		meta := &pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		s.Success(w, r, http.StatusOK, storyboards, meta)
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
//	@Success		200		object	standardJsonResponse{data=[]thunderdome.Storyboard}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards [get]
func (s *Service) handleGetStoryboards() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(contextKeyUserID).(string)
		limit, offset := getLimitOffsetFromRequest(r)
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
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		meta := &pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		s.Success(w, r, http.StatusOK, storyboards, meta)
	}
}

// handleStoryboardDelete handles deleting a storyboard
//
//	@Summary		Storyboard Delete
//	@Description	Delete a storyboard
//	@Param			storyboardId	path	string	true	"the storyboard ID"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	standardJsonResponse{}
//	@Success		403	object	standardJsonResponse{}
//	@Success		500	object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId} [delete]
func (s *Service) handleStoryboardDelete(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(contextKeyUserID).(string)

		_, err := sb.APIEvent(ctx, storyboardID, sessionUserID, "concede_storyboard", "")
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleStoryboardDelete error", zap.Error(err), zap.String("storyboard_id", storyboardID),
				zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}
