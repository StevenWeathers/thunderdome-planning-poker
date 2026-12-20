package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetDepartmentProjects gets a list of projects for a department
//
//	@Summary		Get Department Projects
//	@Description	get list of projects for a department
//	@Tags			project
//	@Produce		json
//	@Param			orgId			path		string	true	"Organization ID"
//	@Param			departmentId	path		string	true	"Department ID"
//	@Param			limit			query		int		false	"Max number of results to return"
//	@Param			offset			query		int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.Project}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/projects [get]
func (s *Service) handleGetDepartmentProjects() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.listProjectsFor(w, r, "departmentId",
			func(id string, viewerID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error) {
				return s.ProjectDataSvc.GetProjectsByDepartment(r.Context(), id, viewerID, limit, offset, opts)
			})
	}
}

// handleDepartmentProjectCreate creates a new department project
//
//	@Summary		Create Department Project
//	@Description	Creates a Department project
//	@Tags			project
//	@Produce		json
//	@Param			orgId			path		string						true	"the organization ID"
//	@Param			departmentId	path		string						true	"the department ID"
//	@Param			project			body		scopedProjectRequestBody	true	"new project object"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.Project}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/projects [post]
func (s *Service) handleDepartmentProjectCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.createScopedProject(w, r, "departmentId", func(p *thunderdome.Project, id *string) { p.DepartmentID = id })
	}
}

// handleDepartmentProjectUpdate updates a department project
//
//	@Summary		Update Department Project
//	@Description	Updates a Department Project
//	@Tags			project
//	@Produce		json
//	@Param			orgId			path		string						true	"the organization ID"
//	@Param			departmentId	path		string						true	"the department ID"
//	@Param			projectId		path		string						true	"the project ID to update"
//	@Param			project			body		scopedProjectRequestBody	true	"project object to update"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.Project}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/projects/{projectId} [put]
func (s *Service) handleDepartmentProjectUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.updateScopedProject(w, r, "departmentId", func(id *string, p *thunderdome.Project) error {
			p.DepartmentID = id

			return s.ProjectDataSvc.UpdateDepartmentProject(r.Context(), p)
		})
	}
}

// handleDepartmentProjectDelete handles deleting a department project
//
//	@Summary		Delete Department Project
//	@Description	Deletes a Department Project
//	@Tags			project
//	@Produce		json
//	@Param			orgId			path		string	true	"the organization ID"
//	@Param			departmentId	path		string	true	"the department ID"
//	@Param			projectId		path		string	true	"the project ID to delete"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/projects/{projectId} [delete]
func (s *Service) handleDepartmentProjectDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.deleteScopedProject(w, r, "departmentId", func(id string, projectID string) error {
			return s.ProjectDataSvc.DeleteDepartmentProject(r.Context(), id, projectID)
		})
	}
}
