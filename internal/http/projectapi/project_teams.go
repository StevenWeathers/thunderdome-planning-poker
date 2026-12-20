package projectapi

import (
	"net/http"
	"slices"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// projectSessionScope is the scope a new session, or its scales and templates, uses. A team project always uses its
// team. For an organization or department project the optional teamId query value picks one of the project's teams
// the session user belongs to. It writes the failure response.
func (s *Service) projectSessionScope(w http.ResponseWriter, r *http.Request) (*thunderdome.ProjectScope, string, bool) {
	scope, projectID, ok := s.projectScope(w, r)
	if !ok {
		return nil, "", false
	}

	teamID := r.URL.Query().Get("teamId")
	if teamID == "" || teamID == scope.TeamID {
		return scope, projectID, true
	}

	ctx := r.Context()
	userID := ctx.Value(web.ContextKeyUserID).(string)
	teams, err := s.ProjectDataSvc.GetProjectTeams(ctx, projectID, userID)
	if err != nil {
		failure.Reporter{Logger: s.Logger}.Project(w, r, "get project teams", err, zap.String("project_id", projectID))
		return nil, "", false
	}

	isAdmin := ctx.Value(web.ContextKeyUserType).(string) == thunderdome.AdminUserType
	if !slices.ContainsFunc(teams, func(t *thunderdome.ProjectTeam) bool {
		return t.ID == teamID && (t.CanUse || isAdmin)
	}) {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_PROJECT_TEAM_USER"))
		return nil, "", false
	}

	chosen := *scope
	chosen.TeamID = teamID

	return &chosen, projectID, true
}

// handleGetProjectTeams gets the teams taking part in a project
//
//	@Summary		Get Project Teams
//	@Description	get the teams taking part in an organization or department project
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ProjectTeam}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/teams [get]
func (s *Service) handleGetProjectTeams() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		teams, err := s.ProjectDataSvc.GetProjectTeams(ctx, ids[0], ctx.Value(web.ContextKeyUserID).(string))
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "get project teams", err, zap.String("project_id", ids[0]))
			return
		}

		if ctx.Value(web.ContextKeyUserType).(string) == thunderdome.AdminUserType {
			for _, team := range teams {
				team.CanUse = true
			}
		}

		web.Success(w, http.StatusOK, teams, nil)
	}
}

// handleGetAvailableProjectTeams gets the teams that could be added to a project
//
//	@Summary		Get Available Project Teams
//	@Description	get the teams of the project's organization or department that aren't on the project
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ProjectTeam}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/available-teams [get]
func (s *Service) handleGetAvailableProjectTeams() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		teams, err := s.ProjectDataSvc.GetAvailableProjectTeams(r.Context(), ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "get available project teams", err, zap.String("project_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, teams, nil)
	}
}

// handleProjectAddTeam adds a team to a project
//
//	@Summary		Add Project Team
//	@Description	add a team of the project's organization or department to the project
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			teamId		path		string	true	"the team ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/teams/{teamId} [post]
func (s *Service) handleProjectAddTeam() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "teamId")
		if !ok {
			return
		}

		if err := s.ProjectDataSvc.ProjectAddTeam(r.Context(), ids[0], ids[1]); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "add project team", err, zap.String("project_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectRemoveTeam removes a team from a project
//
//	@Summary		Remove Project Team
//	@Description	remove a team from the project, its sessions stay on the project
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			teamId		path		string	true	"the team ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/teams/{teamId} [delete]
func (s *Service) handleProjectRemoveTeam() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "teamId")
		if !ok {
			return
		}

		if err := s.ProjectDataSvc.ProjectRemoveTeam(r.Context(), ids[0], ids[1]); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "remove project team", err, zap.String("project_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetProjectAvailableUsers gets the users who can be added to a project without an invite
//
//	@Summary		Get Available Project Users
//	@Description	get the people of the project's organization, or team, who aren't on the project. The session user
//	@Description	has to be one of them, so that invited outsiders can't list them.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ProjectUser}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/available-users [get]
func (s *Service) handleGetProjectAvailableUsers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		scope, projectID, ok := s.projectScope(w, r)
		if !ok {
			return
		}

		if ctx.Value(web.ContextKeyUserType).(string) != thunderdome.AdminUserType &&
			!s.userInProjectOwner(ctx, scope, ctx.Value(web.ContextKeyUserID).(string)) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_PROJECT_OWNER_USER"))
			return
		}

		users, err := s.ProjectDataSvc.GetProjectAvailableUsers(ctx, projectID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "get available project users", err, zap.String("project_id", projectID))
			return
		}

		web.Success(w, http.StatusOK, users, nil)
	}
}
