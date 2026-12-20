package storyboardapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// StoryboardTemplateRequestBody is a storyboard to save as a template
type StoryboardTemplateRequestBody struct {
	StoryboardID string `json:"storyboardId" validate:"required,uuid"`
	Name         string `json:"name" validate:"required,max=255"`
	Description  string `json:"description" validate:"max=2000"`
} //	@name	http.storyboardTemplateRequestBody

func (s *Service) storyboardTemplateFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	if errors.Is(err, thunderdome.ErrStoryboardTemplateNotFound) {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
		return
	}
	if errors.Is(err, thunderdome.ErrStoryboardTemplateTooLarge) {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return
	}

	s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
		zap.String("organization_id", r.PathValue("orgId")),
		zap.String("team_id", r.PathValue("teamId")),
		zap.String("template_id", r.PathValue("templateId")))
	web.Failure(w, http.StatusInternalServerError, err)
}

func (s *Service) listStoryboardTemplates(pathParam string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		organizationID, teamID, err := web.TemplateScope(r, pathParam)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		templates, err := s.StoryboardTemplateDataSvc.GetStoryboardTemplates(r.Context(), organizationID, teamID)
		if err != nil {
			s.storyboardTemplateFailure(w, r, "listStoryboardTemplates", err)
			return
		}

		web.Success(w, http.StatusOK, templates, nil)
	}
}

// listAvailableStoryboardTemplates lists what a new storyboard can start from, which for a team includes its own
// templates and those of its organization
func (s *Service) listAvailableStoryboardTemplates(withTeam bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		teamID := ""
		if withTeam {
			teamID = r.PathValue("teamId")
			if err := validate.Var(teamID, "required,uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}

		templates, err := s.StoryboardTemplateDataSvc.GetAvailableStoryboardTemplates(r.Context(), teamID, s.Config.SubscriptionsEnabled)
		if err != nil {
			s.storyboardTemplateFailure(w, r, "listAvailableStoryboardTemplates", err)
			return
		}

		web.Success(w, http.StatusOK, templates, nil)
	}
}

// saveStoryboardTemplate saves the structure of a storyboard the person facilitates as a template of the scope
func (s *Service) saveStoryboardTemplate(pathParam string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		organizationID, teamID, err := web.TemplateScope(r, pathParam)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		var request StoryboardTemplateRequestBody
		if err := json.Unmarshal(body, &request); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		request.Name = strings.TrimSpace(request.Name)
		request.Description = strings.TrimSpace(request.Description)
		if err := validate.Struct(request); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.StoryboardDataSvc.ConfirmStoryboardFacilitator(request.StoryboardID, sessionUserID); err != nil {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_STORYBOARD_FACILITATOR"))
			return
		}

		template := &thunderdome.StoryboardTemplate{
			Name:        request.Name,
			Description: request.Description,
			CreatedBy:   sessionUserID,
		}
		if organizationID != "" {
			template.OrganizationID = &organizationID
		}
		if teamID != "" {
			template.TeamID = &teamID
		}

		if err := s.StoryboardTemplateDataSvc.CreateStoryboardTemplateFromStoryboard(ctx, request.StoryboardID, template); err != nil {
			s.storyboardTemplateFailure(w, r, "saveStoryboardTemplate", err)
			return
		}

		web.Success(w, http.StatusOK, template, nil)
	}
}

func (s *Service) deleteStoryboardTemplate(pathParam string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		organizationID, teamID, err := web.TemplateScope(r, pathParam)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		templateID := r.PathValue("templateId")
		if err := validate.Var(templateID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.StoryboardTemplateDataSvc.DeleteStoryboardTemplate(r.Context(), organizationID, teamID, templateID); err != nil {
			s.storyboardTemplateFailure(w, r, "deleteStoryboardTemplate", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetPublicStoryboardTemplates gets the built in storyboard templates
//
//	@Summary		Get Built In Storyboard Templates
//	@Description	get the storyboard templates everyone can start a storyboard from
//	@Tags			storyboardTemplate
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.StoryboardTemplate}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboard-templates [get]
func (s *Service) handleGetPublicStoryboardTemplates() http.HandlerFunc {
	return s.listAvailableStoryboardTemplates(false)
}

// handleGetAvailableTeamStoryboardTemplates gets the storyboard templates a team can start a storyboard from
//
//	@Summary		Get Available Team Storyboard Templates
//	@Description	get the built in templates plus those of the team and its organization
//	@Tags			storyboardTemplate
//	@Produce		json
//	@Param			teamId	path		string	true	"Team ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.StoryboardTemplate}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/storyboard-templates/available [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/storyboard-templates/available [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboard-templates/available [get]
func (s *Service) handleGetAvailableTeamStoryboardTemplates() http.HandlerFunc {
	return s.listAvailableStoryboardTemplates(true)
}

// handleGetAdminStoryboardTemplates gets the built in storyboard templates to manage
//
//	@Summary		Get Global Storyboard Templates
//	@Description	get list of global default storyboard templates
//	@Tags			storyboardTemplate
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.StoryboardTemplate}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/storyboard-templates [get]
func (s *Service) handleGetAdminStoryboardTemplates() http.HandlerFunc {
	return s.listStoryboardTemplates("")
}

// handleAdminStoryboardTemplateCreate saves a storyboard as a global default template
//
//	@Summary		Create Global Storyboard Template
//	@Description	Saves the structure of a storyboard the admin facilitates as a global default template
//	@Tags			storyboardTemplate
//	@Produce		json
//	@Param			template	body		StoryboardTemplateRequestBody	true	"the storyboard to save"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.StoryboardTemplate}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/storyboard-templates [post]
func (s *Service) handleAdminStoryboardTemplateCreate() http.HandlerFunc {
	return s.saveStoryboardTemplate("")
}

// handleAdminStoryboardTemplateDelete deletes a global default storyboard template
//
//	@Summary		Delete Global Storyboard Template
//	@Description	Deletes a global default storyboard template
//	@Tags			storyboardTemplate
//	@Produce		json
//	@Param			templateId	path		string	true	"the storyboard template ID to delete"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/storyboard-templates/{templateId} [delete]
func (s *Service) handleAdminStoryboardTemplateDelete() http.HandlerFunc {
	return s.deleteStoryboardTemplate("")
}

// handleGetOrganizationStoryboardTemplates gets the storyboard templates of an organization
//
//	@Summary		Get Organization Storyboard Templates
//	@Description	get list of storyboard templates for an organization
//	@Tags			storyboardTemplate
//	@Produce		json
//	@Param			orgId	path		string	true	"Organization ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.StoryboardTemplate}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/storyboard-templates [get]
func (s *Service) handleGetOrganizationStoryboardTemplates() http.HandlerFunc {
	return s.listStoryboardTemplates("orgId")
}

// handleOrganizationStoryboardTemplateCreate saves a storyboard as an organization template
//
//	@Summary		Create Organization Storyboard Template
//	@Description	Saves the structure of a storyboard the person facilitates as an organization template
//	@Tags			storyboardTemplate
//	@Produce		json
//	@Param			orgId		path		string							true	"the organization ID"
//	@Param			template	body		StoryboardTemplateRequestBody	true	"the storyboard to save"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.StoryboardTemplate}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/storyboard-templates [post]
func (s *Service) handleOrganizationStoryboardTemplateCreate() http.HandlerFunc {
	return s.saveStoryboardTemplate("orgId")
}

// handleOrganizationStoryboardTemplateDelete deletes an organization storyboard template
//
//	@Summary		Delete Organization Storyboard Template
//	@Description	Deletes an organization storyboard template
//	@Tags			storyboardTemplate
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			templateId	path		string	true	"the storyboard template ID to delete"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/storyboard-templates/{templateId} [delete]
func (s *Service) handleOrganizationStoryboardTemplateDelete() http.HandlerFunc {
	return s.deleteStoryboardTemplate("orgId")
}

// handleGetTeamStoryboardTemplates gets the storyboard templates of a team
//
//	@Summary		Get Team Storyboard Templates
//	@Description	get list of storyboard templates for a team
//	@Tags			storyboardTemplate
//	@Produce		json
//	@Param			teamId	path		string	true	"Team ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.StoryboardTemplate}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/storyboard-templates [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/storyboard-templates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboard-templates [get]
func (s *Service) handleGetTeamStoryboardTemplates() http.HandlerFunc {
	return s.listStoryboardTemplates("teamId")
}

// handleTeamStoryboardTemplateCreate saves a storyboard as a team template
//
//	@Summary		Create Team Storyboard Template
//	@Description	Saves the structure of a storyboard the person facilitates as a team template
//	@Tags			storyboardTemplate
//	@Produce		json
//	@Param			teamId		path		string							true	"the team ID"
//	@Param			template	body		StoryboardTemplateRequestBody	true	"the storyboard to save"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.StoryboardTemplate}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/storyboard-templates [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/storyboard-templates [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboard-templates [post]
func (s *Service) handleTeamStoryboardTemplateCreate() http.HandlerFunc {
	return s.saveStoryboardTemplate("teamId")
}

// handleTeamStoryboardTemplateDelete deletes a team storyboard template
//
//	@Summary		Delete Team Storyboard Template
//	@Description	Deletes a team storyboard template
//	@Tags			storyboardTemplate
//	@Produce		json
//	@Param			teamId		path		string	true	"the team ID"
//	@Param			templateId	path		string	true	"the storyboard template ID to delete"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/storyboard-templates/{templateId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/storyboard-templates/{templateId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboard-templates/{templateId} [delete]
func (s *Service) handleTeamStoryboardTemplateDelete() http.HandlerFunc {
	return s.deleteStoryboardTemplate("teamId")
}

// ConfirmStoryboardTemplate confirms a new storyboard of the team can start from the template. It writes the failure
// itself and reports whether the template can be used.
func (s *Service) ConfirmStoryboardTemplate(w http.ResponseWriter, r *http.Request, teamID string, templateID string) bool {
	templates, err := s.StoryboardTemplateDataSvc.GetAvailableStoryboardTemplates(r.Context(), teamID, s.Config.SubscriptionsEnabled)
	if err != nil {
		s.storyboardTemplateFailure(w, r, "ConfirmStoryboardTemplate", err)
		return false
	}
	for _, t := range templates {
		if t.ID == templateID {
			return true
		}
	}
	web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrStoryboardTemplateNotFound.Error()))

	return false
}

// ApplyStoryboardTemplateOnCreate starts a new storyboard from the template, and takes the storyboard away again when
// that fails. It writes the failure itself and reports whether it went well, which it does when there is no template.
func (s *Service) ApplyStoryboardTemplateOnCreate(w http.ResponseWriter, r *http.Request, storyboardID string,
	teamID string, templateID string, useLegend bool,
) bool {
	if templateID == "" {
		return true
	}

	ctx := r.Context()
	sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
	err := s.StoryboardTemplateDataSvc.ApplyStoryboardTemplate(ctx, storyboardID, teamID, templateID, s.Config.SubscriptionsEnabled, useLegend)
	if err == nil {
		return true
	}

	s.Logger.Ctx(ctx).Error("apply storyboard template error", zap.Error(err),
		zap.String("storyboard_id", storyboardID), zap.String("template_id", templateID),
		zap.String("session_user_id", sessionUserID))
	if delErr := s.StoryboardDataSvc.DeleteStoryboard(storyboardID, sessionUserID); delErr != nil {
		s.Logger.Ctx(ctx).Error("delete storyboard after template error", zap.Error(delErr),
			zap.String("storyboard_id", storyboardID))
	}
	s.storyboardTemplateFailure(w, r, "ApplyStoryboardTemplateOnCreate", err)

	return false
}
