package pokerapi

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

	"go.uber.org/zap"
)

type estimationScaleRequestBody struct {
	Name         string   `json:"name" validate:"required"`
	Description  string   `json:"description"`
	ScaleType    string   `json:"scaleType" validate:"required,oneof=modified_fibonacci fibonacci t_shirt powers_of_two custom"`
	Values       []string `json:"values" validate:"required,min=2"`
	IsPublic     bool     `json:"isPublic"`
	DefaultScale bool     `json:"defaultScale"`
} //	@name	http.estimationScaleRequestBody

// handleGetEstimationScales gets a list of estimation scales
//
//	@Summary		Get Estimation Scales
//	@Description	get list of estimation scales
//	@Tags			estimation-scale
//	@Produce		json
//	@Param			limit	query	int	false	"Max number of results to return"
//	@Param			offset	query	int	false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.EstimationScale}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/estimation-scales [get]
func (s *Service) handleGetEstimationScales() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)
		limit, offset := web.LimitOffset(r)
		scales, count, err := s.PokerDataSvc.GetEstimationScales(ctx, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetEstimationScales error", zap.Error(err),
				zap.Int("limit", limit), zap.Int("offset", offset),
				zap.Stringp("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, scales, meta)
	}
}

// handleEstimationScaleCreate creates a new estimation scale
//
//	@Summary		Create Estimation Scale
//	@Description	Creates an estimation scale
//	@Tags			estimation-scale
//	@Produce		json
//	@Param			scale	body	estimationScaleRequestBody									true	"new estimation scale object"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.EstimationScale}	"returns created estimation scale"
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/estimation-scales [post]
func (s *Service) handleEstimationScaleCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		var scale = estimationScaleRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &scale)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(scale)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		es := thunderdome.EstimationScale{
			Name:         scale.Name,
			Description:  scale.Description,
			ScaleType:    scale.ScaleType,
			Values:       scale.Values,
			DefaultScale: scale.DefaultScale,
			IsPublic:     scale.IsPublic,
			CreatedBy:    sessionUserID,
		}

		createdScale, err := s.PokerDataSvc.CreateEstimationScale(ctx, &es)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleEstimationScaleCreate error", zap.Error(err),
				zap.String("scale_name", scale.Name), zap.String("scale_type", scale.ScaleType),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, createdScale, nil)
	}
}

// handleEstimationScaleUpdate updates an estimation scale
//
//	@Summary		Update Estimation Scale
//	@Description	Updates an Estimation Scale
//	@Tags			estimation-scale
//	@Produce		json
//	@Param			scaleId	path	string														true	"the estimation scale ID to update"
//	@Param			scale	body	estimationScaleRequestBody									true	"estimation scale object to update"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.EstimationScale}	"returns updated estimation scale"
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/estimation-scales/{scaleId} [put]
func (s *Service) handleEstimationScaleUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		scaleID := r.PathValue("scaleId")
		idErr := validate.Var(scaleID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		var scale = estimationScaleRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &scale)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(scale)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		es := thunderdome.EstimationScale{
			ID:           scaleID,
			Name:         scale.Name,
			Description:  scale.Description,
			ScaleType:    scale.ScaleType,
			Values:       scale.Values,
			DefaultScale: scale.DefaultScale,
			IsPublic:     scale.IsPublic,
		}

		updatedScale, err := s.PokerDataSvc.UpdateEstimationScale(ctx, &es)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleEstimationScaleUpdate error", zap.Error(err), zap.String("scale_id", scaleID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, updatedScale, nil)
	}
}

// handleEstimationScaleDelete handles deleting an estimation scale
//
//	@Summary		Delete Estimation Scale
//	@Description	Deletes an Estimation Scale
//	@Tags			estimation-scale
//	@Produce		json
//	@Param			scaleId	path	string						true	"the estimation scale ID to delete"
//	@Success		200		object	http.standardJsonResponse{}	"returns success message"
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/estimation-scales/{scaleId} [delete]
func (s *Service) handleEstimationScaleDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		scaleID := r.PathValue("scaleId")
		idErr := validate.Var(scaleID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		err := s.PokerDataSvc.DeleteEstimationScale(ctx, scaleID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleEstimationScaleDelete error", zap.Error(err), zap.String("scale_id", scaleID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, "Estimation scale deleted successfully", nil)
	}
}

// handleGetOrganizationEstimationScales gets a list of estimation scales for a specific organization
//
//	@Summary		Get Organization Estimation Scales
//	@Description	get list of estimation scales for a specific organization
//	@Tags			estimation-scale
//	@Produce		json
//	@Param			orgId	path	string	true	"Organization ID"
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.EstimationScale}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/estimation-scales [get]
func (s *Service) handleGetOrganizationEstimationScales() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)

		orgID := r.PathValue("orgId")
		orgIDErr := validate.Var(orgID, "required,uuid")
		if orgIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, orgIDErr.Error()))
			return
		}
		limit, offset := web.LimitOffset(r)

		scales, count, err := s.PokerDataSvc.GetOrganizationEstimationScales(ctx, orgID, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetOrganizationEstimationScales error", zap.Error(err),
				zap.String("org_id", orgID), zap.Int("limit", limit), zap.Int("offset", offset),
				zap.Stringp("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, scales, meta)
	}
}

type privateEstimationScaleRequestBody struct {
	Name         string   `json:"name" validate:"required"`
	Description  string   `json:"description"`
	Values       []string `json:"values" validate:"required,min=2"`
	DefaultScale bool     `json:"defaultScale"`
} //	@name	http.privateEstimationScaleRequestBody

// handleOrganizationEstimationScaleCreate creates a new estimation scale for a specific organization
//
//	@Summary		Create Organization Estimation Scale
//	@Description	Creates an estimation scale for a specific organization
//	@Tags			estimation-scale
//	@Produce		json
//	@Param			orgId	path	string														true	"Organization ID"
//	@Param			scale	body	privateEstimationScaleRequestBody							true	"new estimation scale object"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.EstimationScale}	"returns created estimation scale"
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/estimation-scales [post]
func (s *Service) handleOrganizationEstimationScaleCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		orgID := r.PathValue("orgId")
		orgIDErr := validate.Var(orgID, "required,uuid")
		if orgIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, orgIDErr.Error()))
			return
		}

		var scale = privateEstimationScaleRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &scale)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(scale)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		es := thunderdome.EstimationScale{
			Name:           scale.Name,
			Description:    scale.Description,
			ScaleType:      "custom",
			Values:         scale.Values,
			DefaultScale:   scale.DefaultScale,
			OrganizationID: orgID,
			CreatedBy:      sessionUserID,
			IsPublic:       false,
		}

		createdScale, err := s.PokerDataSvc.CreateEstimationScale(ctx, &es)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleOrganizationEstimationScaleCreate error", zap.Error(err),
				zap.String("org_id", orgID), zap.String("scale_name", scale.Name),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, createdScale, nil)
	}
}

// handleGetTeamEstimationScales gets a list of estimation scales for a specific team
//
//	@Summary		Get Team Estimation Scales
//	@Description	get list of estimation scales for a specific team
//	@Tags			estimation-scale
//	@Produce		json
//	@Param			teamId	path	string	true	"Team ID"
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.EstimationScale}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/estimation-scales [get]
func (s *Service) handleGetTeamEstimationScales() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)

		teamID := r.PathValue("teamId")
		teamIDErr := validate.Var(teamID, "required,uuid")
		if teamIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, teamIDErr.Error()))
			return
		}
		limit, offset := web.LimitOffset(r)

		scales, count, err := s.PokerDataSvc.GetTeamEstimationScales(ctx, teamID, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetTeamEstimationScales error", zap.Error(err),
				zap.String("team_id", teamID), zap.Int("limit", limit), zap.Int("offset", offset),
				zap.Stringp("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, scales, meta)
	}
}

// handleTeamEstimationScaleCreate creates a new estimation scale for a specific team
//
//	@Summary		Create Team Estimation Scale
//	@Description	Creates an estimation scale for a specific team
//	@Tags			estimation-scale
//	@Produce		json
//	@Param			teamId	path	string														true	"Team ID"
//	@Param			scale	body	privateEstimationScaleRequestBody							true	"new estimation scale object"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.EstimationScale}	"returns created estimation scale"
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/estimation-scales [post]
func (s *Service) handleTeamEstimationScaleCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		teamID := r.PathValue("teamId")
		teamIDErr := validate.Var(teamID, "required,uuid")
		if teamIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, teamIDErr.Error()))
			return
		}

		var scale = privateEstimationScaleRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &scale)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(scale)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		es := thunderdome.EstimationScale{
			Name:         scale.Name,
			Description:  scale.Description,
			ScaleType:    "custom",
			Values:       scale.Values,
			DefaultScale: scale.DefaultScale,
			TeamID:       teamID,
			CreatedBy:    sessionUserID,
			IsPublic:     false,
		}

		createdScale, err := s.PokerDataSvc.CreateEstimationScale(ctx, &es)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleTeamEstimationScaleCreate error", zap.Error(err),
				zap.String("team_id", teamID), zap.String("scale_name", scale.Name),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, createdScale, nil)
	}
}

// handleGetPublicEstimationScales gets a list of all public estimation scales
//
//	@Summary		Get Public Estimation Scales
//	@Description	get list of all public estimation scales
//	@Tags			estimation-scale
//	@Produce		json
//	@Param			limit	query	int	false	"Max number of results to return"
//	@Param			offset	query	int	false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.EstimationScale}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Router			/estimation-scales/public [get]
func (s *Service) handleGetPublicEstimationScales() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		limit, offset := web.LimitOffset(r)

		scales, count, err := s.PokerDataSvc.GetPublicEstimationScales(ctx, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetPublicEstimationScales error", zap.Error(err),
				zap.Int("limit", limit), zap.Int("offset", offset))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, scales, meta)
	}
}

// handleGetPublicEstimationScale gets a specific public estimation scale by ID
//
//	@Summary		Get Public Estimation Scale
//	@Description	get a specific public estimation scale by ID
//	@Tags			estimation-scale
//	@Produce		json
//	@Param			scaleId	path	string	true	"Estimation Scale ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.EstimationScale}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Router			/estimation-scales/public/{scaleId} [get]
func (s *Service) handleGetPublicEstimationScale() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		scaleID := r.PathValue("scaleId")
		scaleIDErr := validate.Var(scaleID, "required,uuid")
		if scaleIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, scaleIDErr.Error()))
			return
		}

		scale, err := s.PokerDataSvc.GetPublicEstimationScale(ctx, scaleID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetPublicEstimationScale error", zap.Error(err),
				zap.String("scale_id", scaleID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, scale, nil)
	}
}

// handleOrganizationEstimationScaleDelete handles deleting an organization's estimation scale
//
//	@Summary		Delete Organization Estimation Scale
//	@Description	Deletes an Organization Estimation Scale
//	@Tags			estimation-scale
//	@Produce		json
//	@Param			scaleId	path	string						true	"the estimation scale ID to delete"
//	@Success		200		object	http.standardJsonResponse{}	"returns success message"
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organization/{orgId}/estimation-scales/{scaleId} [delete]
func (s *Service) handleOrganizationEstimationScaleDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		scaleID := r.PathValue("scaleId")
		scaleIDErr := validate.Var(scaleID, "required,uuid")
		if scaleIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, scaleIDErr.Error()))
			return
		}
		orgID := r.PathValue("orgId")
		orgIDErr := validate.Var(orgID, "required,uuid")
		if orgIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, orgIDErr.Error()))
			return
		}

		err := s.PokerDataSvc.DeleteOrganizationEstimationScale(ctx, orgID, scaleID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleOrganizationEstimationScaleDelete error", zap.Error(err), zap.String("scale_id", scaleID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, "Estimation scale deleted successfully", nil)
	}
}

// handleTeamEstimationScaleDelete handles deleting a team's estimation scale
//
//	@Summary		Delete Team Estimation Scale
//	@Description	Deletes an Team Estimation Scale
//	@Tags			estimation-scale
//	@Produce		json
//	@Param			scaleId	path	string						true	"the estimation scale ID to delete"
//	@Success		200		object	http.standardJsonResponse{}	"returns success message"
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/team/{teamId}/estimation-scales/{scaleId} [delete]
func (s *Service) handleTeamEstimationScaleDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		scaleID := r.PathValue("scaleId")
		scaleIDErr := validate.Var(scaleID, "required,uuid")
		if scaleIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, scaleIDErr.Error()))
			return
		}
		teamID := r.PathValue("teamId")
		teamIDErr := validate.Var(teamID, "required,uuid")
		if teamIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, teamIDErr.Error()))
			return
		}

		err := s.PokerDataSvc.DeleteTeamEstimationScale(ctx, teamID, scaleID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleTeamEstimationScaleDelete error", zap.Error(err), zap.String("scale_id", scaleID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, "Estimation scale deleted successfully", nil)
	}
}

// handleTeamEstimationScaleUpdate updates a team estimation scale
//
//	@Summary		Update Team Estimation Scale
//	@Description	Updates a Team Estimation Scale
//	@Tags			estimation-scale
//	@Produce		json
//	@Param			teamId	path	string														true	"Team ID"
//	@Param			scaleId	path	string														true	"the estimation scale ID to update"
//	@Param			scale	body	privateEstimationScaleRequestBody							true	"estimation scale object to update"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.EstimationScale}	"returns updated estimation scale"
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/estimation-scales/{scaleId} [put]
func (s *Service) handleTeamEstimationScaleUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		scaleID := r.PathValue("scaleId")
		scaleIDErr := validate.Var(scaleID, "required,uuid")
		if scaleIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, scaleIDErr.Error()))
			return
		}
		teamID := r.PathValue("teamId")
		teamIDErr := validate.Var(teamID, "required,uuid")
		if teamIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, teamIDErr.Error()))
			return
		}

		var scale = privateEstimationScaleRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &scale)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(scale)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		es := thunderdome.EstimationScale{
			ID:           scaleID,
			Name:         scale.Name,
			Description:  scale.Description,
			ScaleType:    "custom",
			Values:       scale.Values,
			DefaultScale: scale.DefaultScale,
			TeamID:       teamID,
			IsPublic:     false,
		}

		updatedScale, err := s.PokerDataSvc.UpdateTeamEstimationScale(ctx, &es)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleEstimationScaleUpdate error", zap.Error(err),
				zap.String("scale_id", scaleID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, updatedScale, nil)
	}
}

// handleOrganizationEstimationScaleUpdate updates an organization estimation scale
//
//	@Summary		Update Organization Estimation Scale
//	@Description	Updates an Organization Estimation Scale
//	@Tags			estimation-scale
//	@Produce		json
//	@Param			orgId	path	string														true	"Organization ID"
//	@Param			scaleId	path	string														true	"the estimation scale ID to update"
//	@Param			scale	body	privateEstimationScaleRequestBody							true	"estimation scale object to update"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.EstimationScale}	"returns updated estimation scale"
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{orgId}/estimation-scales/{scaleId} [put]
func (s *Service) handleOrganizationEstimationScaleUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		scaleID := r.PathValue("scaleId")
		scaleIDErr := validate.Var(scaleID, "required,uuid")
		if scaleIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, scaleIDErr.Error()))
			return
		}
		orgID := r.PathValue("orgId")
		orgIDErr := validate.Var(orgID, "required,uuid")
		if orgIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, orgIDErr.Error()))
			return
		}

		var scale = privateEstimationScaleRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &scale)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(scale)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		es := thunderdome.EstimationScale{
			ID:             scaleID,
			Name:           scale.Name,
			Description:    scale.Description,
			ScaleType:      "custom",
			Values:         scale.Values,
			DefaultScale:   scale.DefaultScale,
			OrganizationID: orgID,
			IsPublic:       false,
		}

		updatedScale, err := s.PokerDataSvc.UpdateOrganizationEstimationScale(ctx, &es)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleEstimationScaleUpdate error", zap.Error(err),
				zap.String("scale_id", scaleID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, updatedScale, nil)
	}
}
