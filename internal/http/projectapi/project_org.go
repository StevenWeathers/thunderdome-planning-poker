package projectapi

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetOrganizationProjects gets a list of projects for an organization
//
//	@Summary		Get Organization Projects
//	@Description	get list of projects for an organization
//	@Tags			project
//	@Produce		json
//	@Param			orgId		path		string	true	"Organization ID"
//	@Param			limit		query		int		false	"Max number of results to return"
//	@Param			offset		query		int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Param			archived	query		bool	false	"include the archived projects, which are left out by default"
//	@Param			favorites	query		bool	false	"list only the session user's favorites, which come first when not"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.Project}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/projects [get]
func (s *Service) handleGetOrganizationProjects() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.listProjectsFor(w, r, "orgId", func(id string, viewerID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error) {
			return s.ProjectDataSvc.GetProjectsByOrganization(r.Context(), id, viewerID, limit, offset, opts)
		})
	}
}

// handleGetOrganizationProjectsInTrouble gets the projects of an organization that are at risk or off track
//
//	@Summary		Get Organization Projects In Trouble
//	@Description	get the active projects of an organization, its departments and teams, that the session user can open
//	@Description	and whose latest status update is at risk or off track, the worst first and then the newest, at most 50
//	@Tags			project
//	@Produce		json
//	@Param			orgId	path		string	true	"Organization ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.TroubledProject}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/projects-in-trouble [get]
func (s *Service) handleGetOrganizationProjectsInTrouble() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}

		projects, err := s.ProjectDataSvc.GetOrganizationProjectsInTrouble(r.Context(), ids[0], viewerID(r))
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "list projects in trouble", err, zap.String("orgId", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, projects, nil)
	}
}

// handleOrganizationProjectCreate creates a new organization project
//
//	@Summary		Create Organization Project
//	@Description	Creates an Organization project
//	@Tags			project
//	@Produce		json
//	@Param			orgId	path		string						true	"the organization ID"
//	@Param			project	body		scopedProjectRequestBody	true	"new project object"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.Project}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/projects [post]
func (s *Service) handleOrganizationProjectCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.createScopedProject(w, r, "orgId", func(p *thunderdome.Project, id *string) { p.OrganizationID = id })
	}
}

// handleOrganizationProjectUpdate updates an organization project
//
//	@Summary		Update Organization Project
//	@Description	Updates an Organization Project
//	@Tags			project
//	@Produce		json
//	@Param			orgId		path		string						true	"the organization ID"
//	@Param			projectId	path		string						true	"the project ID to update"
//	@Param			project		body		scopedProjectRequestBody	true	"project object to update"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Project}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/projects/{projectId} [put]
func (s *Service) handleOrganizationProjectUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.updateScopedProject(w, r, "orgId", func(id *string, p *thunderdome.Project) error {
			p.OrganizationID = id

			return s.ProjectDataSvc.UpdateOrganizationProject(r.Context(), p)
		})
	}
}

// handleOrganizationProjectDelete handles deleting an organization project
//
//	@Summary		Delete Organization Project
//	@Description	Deletes an Organization Project
//	@Tags			project
//	@Produce		json
//	@Param			orgId		path		string	true	"the Organization ID"
//	@Param			projectId	path		string	true	"the project ID to delete"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/projects/{projectId} [delete]
func (s *Service) handleOrganizationProjectDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.deleteScopedProject(w, r, "orgId", func(id string, projectID string) error {
			return s.ProjectDataSvc.DeleteOrganizationProject(r.Context(), id, projectID)
		})
	}
}
