package pokerapi

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

	"go.uber.org/zap"
)

type pokerSettingsRequestBody struct {
	AutoFinishVoting     bool    `json:"autoFinishVoting"`
	PointAverageRounding string  `json:"pointAverageRounding" validate:"oneof=ceil floor round"`
	HideVoterIdentity    bool    `json:"hideVoterIdentity"`
	VotingMode           string  `json:"votingMode" validate:"omitempty,oneof=sync async affinity"`
	AffinitySortStyle    string  `json:"affinitySortStyle" validate:"omitempty,oneof=free turns"`
	EstimationScaleID    *string `json:"estimationScaleId" validate:"omitempty,uuid"`
	JoinCode             string  `json:"joinCode"`
	FacilitatorCode      string  `json:"facilitatorCode"`
	VoteTimeLimitSec     int     `json:"voteTimeLimitSec" validate:"min=0,max=3600"`
	VoteTimeAutoEnd      bool    `json:"voteTimeAutoEnd"`
} //	@name	http.pokerSettingsRequestBody

// handleCreateOrganizationPokerSettings creates new poker settings for an organization
//
//	@Summary		Create Organization Planning Poker Settings
//	@Description	Creates new Planning Poker settings for an organization
//	@Tags			poker-settings
//	@Produce		json
//	@Param			orgId		path	string														true	"Organization ID"
//	@Param			settings	body	pokerSettingsRequestBody									true	"Planning Poker settings object to create"
//	@Success		201			object	http.standardJsonResponse{data=thunderdome.PokerSettings}	"returns created Planning Poker settings"
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/poker-settings [post]
func (s *Service) handleCreateOrganizationPokerSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		orgID := r.PathValue("orgId")
		orgIDErr := validate.Var(orgID, "required,uuid")
		if orgIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, orgIDErr.Error()))
			return
		}

		var settingsReq pokerSettingsRequestBody
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &settingsReq)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(settingsReq)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}
		if !s.confirmSettingsScale(w, r, settingsReq.EstimationScaleID) {
			return
		}

		settings := &thunderdome.PokerSettings{
			OrganizationID:       &orgID,
			AutoFinishVoting:     settingsReq.AutoFinishVoting,
			PointAverageRounding: settingsReq.PointAverageRounding,
			HideVoterIdentity:    settingsReq.HideVoterIdentity,
			VotingMode:           settingsReq.VotingMode,
			AffinitySortStyle:    settingsReq.AffinitySortStyle,
			EstimationScaleID:    settingsReq.EstimationScaleID,
			JoinCode:             settingsReq.JoinCode,
			FacilitatorCode:      settingsReq.FacilitatorCode,
			PokerVoteTimer: thunderdome.PokerVoteTimer{
				VoteTimeLimitSec: settingsReq.VoteTimeLimitSec,
				VoteTimeAutoEnd:  settingsReq.VoteTimeAutoEnd,
			},
		}

		createdSettings, err := s.PokerDataSvc.CreateSettings(ctx, settings)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleCreateOrganizationPokerSettings error", zap.Error(err),
				zap.String("org_id", orgID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusCreated, createdSettings, nil)
	}
}

// handleCreateTeamPokerSettings creates new poker settings for a team
//
//	@Summary		Create Team Planning Poker Settings
//	@Description	Creates new Planning Poker settings for a team
//	@Tags			poker-settings
//	@Produce		json
//	@Param			teamId		path	string														true	"Team ID"
//	@Param			settings	body	pokerSettingsRequestBody									true	"Planning Poker settings object to create"
//	@Success		201			object	http.standardJsonResponse{data=thunderdome.PokerSettings}	"returns created Planning Poker settings"
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/poker-settings [post]
func (s *Service) handleCreateTeamPokerSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		teamID := r.PathValue("teamId")
		teamIDErr := validate.Var(teamID, "required,uuid")
		if teamIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, teamIDErr.Error()))
			return
		}

		var settingsReq pokerSettingsRequestBody
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &settingsReq)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(settingsReq)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}
		if !s.confirmSettingsScale(w, r, settingsReq.EstimationScaleID) {
			return
		}

		settings := &thunderdome.PokerSettings{
			TeamID:               &teamID,
			AutoFinishVoting:     settingsReq.AutoFinishVoting,
			PointAverageRounding: settingsReq.PointAverageRounding,
			HideVoterIdentity:    settingsReq.HideVoterIdentity,
			VotingMode:           settingsReq.VotingMode,
			AffinitySortStyle:    settingsReq.AffinitySortStyle,
			EstimationScaleID:    settingsReq.EstimationScaleID,
			JoinCode:             settingsReq.JoinCode,
			FacilitatorCode:      settingsReq.FacilitatorCode,
			PokerVoteTimer: thunderdome.PokerVoteTimer{
				VoteTimeLimitSec: settingsReq.VoteTimeLimitSec,
				VoteTimeAutoEnd:  settingsReq.VoteTimeAutoEnd,
			},
		}

		createdSettings, err := s.PokerDataSvc.CreateSettings(ctx, settings)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleCreateTeamPokerSettings error", zap.Error(err),
				zap.String("team_id", teamID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusCreated, createdSettings, nil)
	}
}

// handleCreateDepartmentPokerSettings creates new poker settings for a department
//
//	@Summary		Create Department Planning Poker Settings
//	@Description	Creates new Planning Poker settings for a department
//	@Tags			poker-settings
//	@Produce		json
//	@Param			deptId		path	string														true	"Department ID"
//	@Param			settings	body	pokerSettingsRequestBody									true	"Planning Poker settings object to create"
//	@Success		201			object	http.standardJsonResponse{data=thunderdome.PokerSettings}	"returns created Planning Poker settings"
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/departments/{deptId}/poker-settings [post]
func (s *Service) handleCreateDepartmentPokerSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		deptID := r.PathValue("departmentId")
		deptIDErr := validate.Var(deptID, "required,uuid")
		if deptIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, deptIDErr.Error()))
			return
		}

		var settingsReq pokerSettingsRequestBody
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &settingsReq)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(settingsReq)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}
		if !s.confirmSettingsScale(w, r, settingsReq.EstimationScaleID) {
			return
		}

		settings := &thunderdome.PokerSettings{
			DepartmentID:         &deptID,
			AutoFinishVoting:     settingsReq.AutoFinishVoting,
			PointAverageRounding: settingsReq.PointAverageRounding,
			HideVoterIdentity:    settingsReq.HideVoterIdentity,
			VotingMode:           settingsReq.VotingMode,
			AffinitySortStyle:    settingsReq.AffinitySortStyle,
			EstimationScaleID:    settingsReq.EstimationScaleID,
			JoinCode:             settingsReq.JoinCode,
			FacilitatorCode:      settingsReq.FacilitatorCode,
			PokerVoteTimer: thunderdome.PokerVoteTimer{
				VoteTimeLimitSec: settingsReq.VoteTimeLimitSec,
				VoteTimeAutoEnd:  settingsReq.VoteTimeAutoEnd,
			},
		}

		createdSettings, err := s.PokerDataSvc.CreateSettings(ctx, settings)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleCreateDepartmentPokerSettings error", zap.Error(err),
				zap.String("dept_id", deptID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusCreated, createdSettings, nil)
	}
}

// handleGetOrganizationPokerSettings gets poker settings for a specific organization
//
//	@Summary		Get Organization Planning Poker Settings
//	@Description	get Planning Poker settings for a specific organization
//	@Tags			poker-settings
//	@Produce		json
//	@Param			orgId	path	string	true	"Organization ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.PokerSettings}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/poker-settings [get]
func (s *Service) handleGetOrganizationPokerSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)

		orgID := r.PathValue("orgId")
		orgIDErr := validate.Var(orgID, "required,uuid")
		if orgIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, orgIDErr.Error()))
			return
		}

		settings, err := s.PokerDataSvc.GetSettingsByOrganization(ctx, orgID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetOrganizationPokerSettings error", zap.Error(err),
				zap.String("org_id", orgID), zap.Stringp("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, settings, nil)
	}
}

// handleOrganizationPokerSettingsUpdate updates poker settings for a specific organization
//
//	@Summary		Update Organization Planning Poker Settings
//	@Description	Updates Planning Poker settings for a specific organization
//	@Tags			poker-settings
//	@Produce		json
//	@Param			orgId		path	string														true	"Organization ID"
//	@Param			settings	body	pokerSettingsRequestBody									true	"Planning Poker settings object to update"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.PokerSettings}	"returns updated Planning Poker settings"
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/poker-settings [put]
func (s *Service) handleOrganizationPokerSettingsUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		orgID := r.PathValue("orgId")
		orgIDErr := validate.Var(orgID, "required,uuid")
		if orgIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, orgIDErr.Error()))
			return
		}

		var settingsReq pokerSettingsRequestBody
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &settingsReq)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(settingsReq)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}
		if !s.confirmSettingsScale(w, r, settingsReq.EstimationScaleID) {
			return
		}

		settings := &thunderdome.PokerSettings{
			OrganizationID:       &orgID,
			AutoFinishVoting:     settingsReq.AutoFinishVoting,
			PointAverageRounding: settingsReq.PointAverageRounding,
			HideVoterIdentity:    settingsReq.HideVoterIdentity,
			VotingMode:           settingsReq.VotingMode,
			AffinitySortStyle:    settingsReq.AffinitySortStyle,
			EstimationScaleID:    settingsReq.EstimationScaleID,
			JoinCode:             settingsReq.JoinCode,
			FacilitatorCode:      settingsReq.FacilitatorCode,
			PokerVoteTimer: thunderdome.PokerVoteTimer{
				VoteTimeLimitSec: settingsReq.VoteTimeLimitSec,
				VoteTimeAutoEnd:  settingsReq.VoteTimeAutoEnd,
			},
		}

		updatedSettings, err := s.PokerDataSvc.UpdateOrganizationSettings(ctx, settings)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleOrganizationPokerSettingsUpdate error", zap.Error(err),
				zap.String("org_id", orgID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, updatedSettings, nil)
	}
}

// handleGetTeamPokerSettings gets poker settings for a specific team
//
//	@Summary		Get Team Planning Poker Settings
//	@Description	get Planning Poker settings for a specific team
//	@Tags			poker-settings
//	@Produce		json
//	@Param			teamId	path	string	true	"Team ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.PokerSettings}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/poker-settings [get]
func (s *Service) handleGetTeamPokerSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)

		teamID := r.PathValue("teamId")
		teamIDErr := validate.Var(teamID, "required,uuid")
		if teamIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, teamIDErr.Error()))
			return
		}

		settings, err := s.PokerDataSvc.GetSettingsByTeam(ctx, teamID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetTeamPokerSettings error", zap.Error(err),
				zap.String("team_id", teamID), zap.Stringp("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, settings, nil)
	}
}

// handleTeamPokerSettingsUpdate updates poker settings for a specific team
//
//	@Summary		Update Team Planning Poker Settings
//	@Description	Updates Planning Poker settings for a specific team
//	@Tags			poker-settings
//	@Produce		json
//	@Param			teamId		path	string														true	"Team ID"
//	@Param			settings	body	pokerSettingsRequestBody									true	"Planning Poker settings object to update"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.PokerSettings}	"returns updated Planning Poker settings"
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/poker-settings [put]
func (s *Service) handleTeamPokerSettingsUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		teamID := r.PathValue("teamId")
		teamIDErr := validate.Var(teamID, "required,uuid")
		if teamIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, teamIDErr.Error()))
			return
		}

		var settingsReq pokerSettingsRequestBody
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &settingsReq)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(settingsReq)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}
		if !s.confirmSettingsScale(w, r, settingsReq.EstimationScaleID) {
			return
		}

		settings := &thunderdome.PokerSettings{
			TeamID:               &teamID,
			AutoFinishVoting:     settingsReq.AutoFinishVoting,
			PointAverageRounding: settingsReq.PointAverageRounding,
			HideVoterIdentity:    settingsReq.HideVoterIdentity,
			VotingMode:           settingsReq.VotingMode,
			AffinitySortStyle:    settingsReq.AffinitySortStyle,
			EstimationScaleID:    settingsReq.EstimationScaleID,
			JoinCode:             settingsReq.JoinCode,
			FacilitatorCode:      settingsReq.FacilitatorCode,
			PokerVoteTimer: thunderdome.PokerVoteTimer{
				VoteTimeLimitSec: settingsReq.VoteTimeLimitSec,
				VoteTimeAutoEnd:  settingsReq.VoteTimeAutoEnd,
			},
		}

		updatedSettings, err := s.PokerDataSvc.UpdateTeamSettings(ctx, settings)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleTeamPokerSettingsUpdate error", zap.Error(err),
				zap.String("team_id", teamID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, updatedSettings, nil)
	}
}

// handleGetDepartmentPokerSettings gets poker settings for a specific department
//
//	@Summary		Get Department Planning Poker Settings
//	@Description	get Planning Poker settings for a specific department
//	@Tags			poker-settings
//	@Produce		json
//	@Param			orgId	path	string	true	"Organization ID"
//	@Param			deptId	path	string	true	"Department ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.PokerSettings}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{deptId}/poker-settings [get]
func (s *Service) handleGetDepartmentPokerSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)

		deptID := r.PathValue("departmentId")
		deptIDErr := validate.Var(deptID, "required,uuid")
		if deptIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, deptIDErr.Error()))
			return
		}

		settings, err := s.PokerDataSvc.GetSettingsByDepartment(ctx, deptID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetDepartmentPokerSettings error", zap.Error(err),
				zap.String("dept_id", deptID), zap.Stringp("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, settings, nil)
	}
}

// handleDepartmentPokerSettingsUpdate updates poker settings for a specific department
//
//	@Summary		Update Department Planning Poker Settings
//	@Description	Updates Planning Poker settings for a specific department
//	@Tags			poker-settings
//	@Produce		json
//	@Param			orgId		path	string														true	"Organization ID"
//	@Param			deptId		path	string														true	"Department ID"
//	@Param			settings	body	pokerSettingsRequestBody									true	"Planning Poker settings object to update"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.PokerSettings}	"returns updated Planning Poker settings"
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{deptId}/poker-settings [put]
func (s *Service) handleDepartmentPokerSettingsUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		deptID := r.PathValue("departmentId")
		deptIDErr := validate.Var(deptID, "required,uuid")
		if deptIDErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, deptIDErr.Error()))
			return
		}

		var settingsReq pokerSettingsRequestBody
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &settingsReq)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(settingsReq)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}
		if !s.confirmSettingsScale(w, r, settingsReq.EstimationScaleID) {
			return
		}

		settings := &thunderdome.PokerSettings{
			DepartmentID:         &deptID,
			AutoFinishVoting:     settingsReq.AutoFinishVoting,
			PointAverageRounding: settingsReq.PointAverageRounding,
			HideVoterIdentity:    settingsReq.HideVoterIdentity,
			VotingMode:           settingsReq.VotingMode,
			AffinitySortStyle:    settingsReq.AffinitySortStyle,
			EstimationScaleID:    settingsReq.EstimationScaleID,
			JoinCode:             settingsReq.JoinCode,
			FacilitatorCode:      settingsReq.FacilitatorCode,
			PokerVoteTimer: thunderdome.PokerVoteTimer{
				VoteTimeLimitSec: settingsReq.VoteTimeLimitSec,
				VoteTimeAutoEnd:  settingsReq.VoteTimeAutoEnd,
			},
		}

		updatedSettings, err := s.PokerDataSvc.UpdateDepartmentSettings(ctx, settings)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleDepartmentPokerSettingsUpdate error", zap.Error(err),
				zap.String("dept_id", deptID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, updatedSettings, nil)
	}
}

// handleDeletePokerSettings deletes poker settings
//
//	@Summary		Delete Planning Poker Settings
//	@Description	Deletes Planning Poker settings for an organization, department, or team
//	@Tags			admin, poker-settings
//	@Produce		json
//	@Param			id	path	string						true	"Settings ID"
//	@Success		200	object	http.standardJsonResponse{}	"returns success message"
//	@Failure		400	object	http.standardJsonResponse{}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/poker-settings/{id} [delete]
func (s *Service) handleDeletePokerSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		settingsID := r.PathValue("id")
		idErr := validate.Var(settingsID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		err := s.PokerDataSvc.DeleteSettings(ctx, settingsID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleDeletePokerSettings error", zap.Error(err),
				zap.String("settings_id", settingsID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, "Poker settings deleted successfully", nil)
	}
}

// handleGetPokerSettingsByID gets poker settings by ID
//
//	@Summary		Get Planning Poker Settings by ID
//	@Description	get Planning Poker settings by ID
//	@Tags			admin, poker-settings
//	@Produce		json
//	@Param			id	path	string	true	"Settings ID"
//	@Success		200	object	http.standardJsonResponse{data=thunderdome.PokerSettings}
//	@Failure		404	object	http.standardJsonResponse{}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/poker-settings/{id} [get]
func (s *Service) handleGetPokerSettingsByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)

		settingsID := r.PathValue("id")
		idErr := validate.Var(settingsID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		settings, err := s.PokerDataSvc.GetSettingsByID(ctx, settingsID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetPokerSettingsByID error", zap.Error(err),
				zap.String("settings_id", settingsID), zap.Stringp("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		if settings == nil {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "Poker settings not found"))
			return
		}

		web.Success(w, http.StatusOK, settings, nil)
	}
}
