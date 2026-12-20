package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetTeamProjects gets a list of projects for a team
//
//	@Summary		Get Team Projects
//	@Description	get list of projects for a team
//	@Tags			project
//	@Produce		json
//	@Param			teamId		path		string	true	"Team ID"
//	@Param			limit		query		int		false	"Max number of results to return"
//	@Param			offset		query		int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Param			archived	query		bool	false	"include the archived projects, which are left out by default"
//	@Param			favorites	query		bool	false	"list only the session user's favorites, which come first when not"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.Project}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/projects [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/projects [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/projects [get]
func (s *Service) handleGetTeamProjects() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.listProjectsFor(w, r, "teamId", func(id string, viewerID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error) {
			return s.ProjectDataSvc.GetProjectsByTeam(r.Context(), id, viewerID, limit, offset, opts)
		})
	}
}

// handleTeamProjectCreate creates a new team project
//
//	@Summary		Create Team Project
//	@Description	Creates a Team project
//	@Tags			project
//	@Produce		json
//	@Param			teamId	path		string						true	"the team ID"
//	@Param			project	body		scopedProjectRequestBody	true	"new project object"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.Project}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/projects [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/projects [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/projects [post]
func (s *Service) handleTeamProjectCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.createScopedProject(w, r, "teamId", func(p *thunderdome.Project, id *string) { p.TeamID = id })
	}
}

// handleTeamProjectUpdate updates a team project
//
//	@Summary		Update Team Project
//	@Description	Updates a Team Project
//	@Tags			project
//	@Produce		json
//	@Param			teamId		path		string						true	"the team ID"
//	@Param			projectId	path		string						true	"the project ID to update"
//	@Param			project		body		scopedProjectRequestBody	true	"project object to update"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Project}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/projects/{projectId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/projects/{projectId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/projects/{projectId} [put]
func (s *Service) handleTeamProjectUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.updateScopedProject(w, r, "teamId", func(id *string, p *thunderdome.Project) error {
			p.TeamID = id

			return s.ProjectDataSvc.UpdateTeamProject(r.Context(), p)
		})
	}
}

// handleTeamProjectDelete handles deleting a team project
//
//	@Summary		Delete Team Project
//	@Description	Deletes a Team Project
//	@Tags			project
//	@Produce		json
//	@Param			teamId		path		string	true	"the team ID"
//	@Param			projectId	path		string	true	"the project ID to delete"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/projects/{projectId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/projects/{projectId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/projects/{projectId} [delete]
func (s *Service) handleTeamProjectDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.deleteScopedProject(w, r, "teamId", func(id string, projectID string) error {
			return s.ProjectDataSvc.DeleteTeamProject(r.Context(), id, projectID)
		})
	}
}
