package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// projectTemplateInput reads and validates the work items to keep from a request, and the name when it is needed
func (s *Service) projectTemplateInput(w http.ResponseWriter, r *http.Request, named bool,
) (thunderdome.ProjectTemplateInput, bool) {
	var input thunderdome.ProjectTemplateInput
	if !web.DecodeBody(w, r, &input) {
		return input, false
	}
	for _, id := range input.ItemIDs {
		if err := validate.Var(id, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return input, false
		}
	}
	normalize := input.NormalizeItems
	if named {
		normalize = input.Normalize
	}
	if err := normalize(); err != nil {
		failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "validate project template", err)
		return input, false
	}

	return input, true
}

// listProjectTemplates gets the templates available to the organization, department or team in the route
func (s *Service) listProjectTemplates(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.WorkItems().ItemScope(w, r, pathName)
		if !ok {
			return
		}

		templates, err := s.WorkItemDataSvc.ListProjectTemplates(r.Context(), scope)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list project templates", err)
			return
		}

		web.Success(w, http.StatusOK, templates, nil)
	}
}

// renameProjectTemplate renames a template of the organization, department or team in the route
func (s *Service) renameProjectTemplate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.WorkItems().ItemScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "templateId")
		if !ok {
			return
		}
		input, ok := s.projectTemplateInput(w, r, true)
		if !ok {
			return
		}

		template, err := s.WorkItemDataSvc.UpdateProjectTemplate(r.Context(), scope, ids[0], input.Name)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update project template", err)
			return
		}

		web.Success(w, http.StatusOK, template, nil)
	}
}

// deleteProjectTemplate removes a template of the organization, department or team in the route
func (s *Service) deleteProjectTemplate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.WorkItems().ItemScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "templateId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteProjectTemplate(r.Context(), scope, ids[0]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "delete project template", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetOrganizationProjectTemplates gets the project templates an organization's projects can start from
//
//	@Summary		Get Organization Project Templates
//	@Description	gets the project templates available to a new project of the organization
//	@Tags			project
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.ProjectTemplate}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/project-templates [get]
func (s *Service) handleGetOrganizationProjectTemplates() http.HandlerFunc {
	return s.listProjectTemplates("orgId")
}

// handleOrganizationProjectTemplateUpdate renames an organization's project template
//
//	@Summary		Rename Organization Project Template
//	@Description	renames a project template the organization owns
//	@Tags			project
//	@Produce		json
//	@Param			orgId		path		string								true	"the organization ID"
//	@Param			templateId	path		string								true	"the template ID"
//	@Param			template	body		thunderdome.ProjectTemplateInput	true	"the new name"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectTemplate}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/project-templates/{templateId} [put]
func (s *Service) handleOrganizationProjectTemplateUpdate() http.HandlerFunc {
	return s.renameProjectTemplate("orgId")
}

// handleOrganizationProjectTemplateDelete deletes an organization's project template
//
//	@Summary		Delete Organization Project Template
//	@Description	deletes a project template the organization owns, the projects made from it are left as they are
//	@Tags			project
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			templateId	path		string	true	"the template ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/project-templates/{templateId} [delete]
func (s *Service) handleOrganizationProjectTemplateDelete() http.HandlerFunc {
	return s.deleteProjectTemplate("orgId")
}

// handleGetDepartmentProjectTemplates gets the project templates a department's projects can start from
//
//	@Summary		Get Department Project Templates
//	@Description	gets the project templates available to a new project of the department, including its organization's
//	@Tags			project
//	@Produce		json
//	@Param			orgId			path		string	true	"the organization ID"
//	@Param			departmentId	path		string	true	"the department ID"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.ProjectTemplate}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/project-templates [get]
func (s *Service) handleGetDepartmentProjectTemplates() http.HandlerFunc {
	return s.listProjectTemplates("departmentId")
}

// handleDepartmentProjectTemplateUpdate renames a department's project template
//
//	@Summary		Rename Department Project Template
//	@Description	renames a project template the department owns
//	@Tags			project
//	@Produce		json
//	@Param			orgId			path		string								true	"the organization ID"
//	@Param			departmentId	path		string								true	"the department ID"
//	@Param			templateId		path		string								true	"the template ID"
//	@Param			template		body		thunderdome.ProjectTemplateInput	true	"the new name"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.ProjectTemplate}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/project-templates/{templateId} [put]
func (s *Service) handleDepartmentProjectTemplateUpdate() http.HandlerFunc {
	return s.renameProjectTemplate("departmentId")
}

// handleDepartmentProjectTemplateDelete deletes a department's project template
//
//	@Summary		Delete Department Project Template
//	@Description	deletes a project template the department owns, the projects made from it are left as they are
//	@Tags			project
//	@Produce		json
//	@Param			orgId			path		string	true	"the organization ID"
//	@Param			departmentId	path		string	true	"the department ID"
//	@Param			templateId		path		string	true	"the template ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/project-templates/{templateId} [delete]
func (s *Service) handleDepartmentProjectTemplateDelete() http.HandlerFunc {
	return s.deleteProjectTemplate("departmentId")
}

// handleGetTeamProjectTemplates gets the project templates a team's projects can start from
//
//	@Summary		Get Team Project Templates
//	@Description	gets the project templates available to a new project of the team, including those of its department and organization
//	@Tags			project
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.ProjectTemplate}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/project-templates [get]
func (s *Service) handleGetTeamProjectTemplates() http.HandlerFunc {
	return s.listProjectTemplates("teamId")
}

// handleTeamProjectTemplateUpdate renames a team's project template
//
//	@Summary		Rename Team Project Template
//	@Description	renames a project template the team owns
//	@Tags			project
//	@Produce		json
//	@Param			teamId		path		string								true	"the team ID"
//	@Param			templateId	path		string								true	"the template ID"
//	@Param			template	body		thunderdome.ProjectTemplateInput	true	"the new name"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectTemplate}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/project-templates/{templateId} [put]
func (s *Service) handleTeamProjectTemplateUpdate() http.HandlerFunc {
	return s.renameProjectTemplate("teamId")
}

// handleTeamProjectTemplateDelete deletes a team's project template
//
//	@Summary		Delete Team Project Template
//	@Description	deletes a project template the team owns, the projects made from it are left as they are
//	@Tags			project
//	@Produce		json
//	@Param			teamId		path		string	true	"the team ID"
//	@Param			templateId	path		string	true	"the template ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/project-templates/{templateId} [delete]
func (s *Service) handleTeamProjectTemplateDelete() http.HandlerFunc {
	return s.deleteProjectTemplate("teamId")
}

// handleProjectTemplateCreate saves the setup of a project as a template
//
//	@Summary		Save Project as Template
//	@Description	saves what the project is set up with as a template of the organization, department or team that owns it. It is
//	@Description	a premium feature. A project with more than 100 work items needs itemIds to pick the ones to keep.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string								true	"the project ID"
//	@Param			template	body		thunderdome.ProjectTemplateInput	true	"the template name and the work items to keep"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectTemplate}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/project-templates [post]
func (s *Service) handleProjectTemplateCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok || !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}
		input, ok := s.projectTemplateInput(w, r, true)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		template, err := s.WorkItemDataSvc.CreateProjectTemplate(r.Context(), ids[0], userID, input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create project template", err)
			return
		}

		web.Success(w, http.StatusOK, template, nil)
	}
}

// handleProjectTemplateReplace saves the setup of a project over a template its owner has
//
//	@Summary		Replace Project Template
//	@Description	saves what the project is set up with over a template of the organization, department or team that owns it, which
//	@Description	keeps its name. It is a premium feature.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string								true	"the project ID"
//	@Param			templateId	path		string								true	"the template ID"
//	@Param			template	body		thunderdome.ProjectTemplateInput	true	"the work items to keep"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectTemplate}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/project-templates/{templateId} [put]
func (s *Service) handleProjectTemplateReplace() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "templateId")
		if !ok || !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}
		input, ok := s.projectTemplateInput(w, r, false)
		if !ok {
			return
		}

		template, err := s.WorkItemDataSvc.ReplaceProjectTemplate(r.Context(), ids[0], ids[1], input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "replace project template", err)
			return
		}

		web.Success(w, http.StatusOK, template, nil)
	}
}
