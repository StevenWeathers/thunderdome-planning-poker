package http

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type itemWorkflowRequestBody struct {
	Transitions  []*thunderdome.ItemWorkflowTransition  `json:"transitions"`
	Requirements []*thunderdome.ItemWorkflowRequirement `json:"requirements"`
}

func (s *Service) listItemWorkflows(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.itemScope(w, r, pathName)
		if !ok {
			return
		}

		workflows, err := s.WorkItemDataSvc.GetItemWorkflows(r.Context(), scope)
		if err != nil {
			s.workItemFailure(w, r, "list item workflows", err)
			return
		}

		s.Success(w, r, http.StatusOK, workflows, nil)
	}
}

// saveItemWorkflow replaces the rules the scope sets for an item type, none at all giving the type its parent's
func (s *Service) saveItemWorkflow(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.itemScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := s.pathIDs(w, r, "typeId")
		if !ok {
			return
		}

		var body itemWorkflowRequestBody
		if !s.decodeBody(w, r, &body) {
			return
		}
		workflow := thunderdome.ItemWorkflow{
			TypeID: ids[0], Transitions: body.Transitions, Requirements: body.Requirements,
		}
		if err := workflow.Normalize(); err != nil {
			s.workItemFailure(w, r, "save item workflow", err)
			return
		}

		if err := s.WorkItemDataSvc.SetItemWorkflow(r.Context(), scope, workflow); err != nil {
			s.workItemFailure(w, r, "save item workflow", err)
			return
		}

		s.Success(w, r, http.StatusOK, workflow, nil)
	}
}

// handleGetOrganizationItemWorkflows gets the work item workflows in effect for an organization
//
//	@Summary		Get Organization Item Workflows
//	@Description	get which statuses work items of each type can move between, and what they need filled in to enter one
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Success		200		{object}	standardJsonResponse{data=[]thunderdome.ItemWorkflow}
//	@Failure		500		{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/item-workflow [get]
func (s *Service) handleGetOrganizationItemWorkflows() http.HandlerFunc {
	return s.listItemWorkflows("orgId")
}

// handleOrganizationItemWorkflowSave sets the workflow of an item type for an organization
//
//	@Summary		Save Organization Item Workflow
//	@Description	replaces the workflow of an item type, sending none removes it so that the type has no rules
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId		path		string					true	"the organization ID"
//	@Param			typeId		path		string					true	"the item type ID"
//	@Param			workflow	body		itemWorkflowRequestBody	true	"the workflow"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.ItemWorkflow}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/item-workflow/{typeId} [put]
func (s *Service) handleOrganizationItemWorkflowSave() http.HandlerFunc {
	return s.saveItemWorkflow("orgId")
}

// handleGetDepartmentItemWorkflows gets the work item workflows in effect for a department
//
//	@Summary		Get Department Item Workflows
//	@Description	get which statuses work items of each type can move between, and what they need filled in to enter one
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId			path		string	true	"the organization ID"
//	@Param			departmentId	path		string	true	"the department ID"
//	@Success		200				{object}	standardJsonResponse{data=[]thunderdome.ItemWorkflow}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/item-workflow [get]
func (s *Service) handleGetDepartmentItemWorkflows() http.HandlerFunc {
	return s.listItemWorkflows("departmentId")
}

// handleDepartmentItemWorkflowSave sets the workflow of an item type for a department
//
//	@Summary		Save Department Item Workflow
//	@Description	replaces the workflow of an item type, sending none removes it so that the organization's applies
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId			path		string					true	"the organization ID"
//	@Param			departmentId	path		string					true	"the department ID"
//	@Param			typeId			path		string					true	"the item type ID"
//	@Param			workflow		body		itemWorkflowRequestBody	true	"the workflow"
//	@Success		200				{object}	standardJsonResponse{data=thunderdome.ItemWorkflow}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/item-workflow/{typeId} [put]
func (s *Service) handleDepartmentItemWorkflowSave() http.HandlerFunc {
	return s.saveItemWorkflow("departmentId")
}

// handleGetTeamItemWorkflows gets the work item workflows in effect for a team
//
//	@Summary		Get Team Item Workflows
//	@Description	get which statuses work items of each type can move between, and what they need filled in to enter one
//	@Tags			workItem
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Success		200		{object}	standardJsonResponse{data=[]thunderdome.ItemWorkflow}
//	@Failure		500		{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/item-workflow [get]
func (s *Service) handleGetTeamItemWorkflows() http.HandlerFunc {
	return s.listItemWorkflows("teamId")
}

// handleTeamItemWorkflowSave sets the workflow of an item type for a team
//
//	@Summary		Save Team Item Workflow
//	@Description	replaces the workflow of an item type, sending none removes it so that its parents' applies
//	@Tags			workItem
//	@Produce		json
//	@Param			teamId		path		string					true	"the team ID"
//	@Param			typeId		path		string					true	"the item type ID"
//	@Param			workflow	body		itemWorkflowRequestBody	true	"the workflow"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.ItemWorkflow}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/item-workflow/{typeId} [put]
func (s *Service) handleTeamItemWorkflowSave() http.HandlerFunc {
	return s.saveItemWorkflow("teamId")
}

// handleGetProjectItemWorkflows gets the workflows a project's work items follow
//
//	@Summary		Get Project Item Workflows
//	@Description	get the workflows of the project's work item types, none without a subscription where one is required
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	standardJsonResponse{data=[]thunderdome.ItemWorkflow}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-workflow [get]
func (s *Service) handleGetProjectItemWorkflows() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		workflows, err := s.WorkItemDataSvc.GetProjectItemWorkflows(r.Context(), ids[0])
		if err != nil {
			s.workItemFailure(w, r, "get project item workflows", err)
			return
		}

		s.Success(w, r, http.StatusOK, workflows, nil)
	}
}
