package projectapi

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// includeArchived reads whether a project listing asks for the archived projects too, which it leaves out by default
func includeArchived(r *http.Request) bool {
	return r.URL.Query().Get("archived") == "true"
}

// setProjectArchived archives or restores a project, the one in the path, which must belong to the owner the filter
// names when it names one
func (s *Service) setProjectArchived(w http.ResponseWriter, r *http.Request, archive bool,
	owner func(id string) thunderdome.ProjectOwnerFilter, ownerPath string,
) {
	names := []string{"projectId"}
	if ownerPath != "" {
		names = []string{ownerPath, "projectId"}
	}
	ids, ok := web.PathIDs(w, r, names...)
	if !ok {
		return
	}

	var filter thunderdome.ProjectOwnerFilter
	projectID := ids[len(ids)-1]
	if ownerPath != "" {
		filter = owner(ids[0])
	}

	var err error
	if archive {
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		err = s.ProjectDataSvc.ArchiveProject(r.Context(), filter, projectID, userID)
	} else {
		err = s.ProjectDataSvc.RestoreProject(r.Context(), filter, projectID)
	}
	if err != nil {
		failure.Reporter{Logger: s.Logger}.Project(w, r, "archive project", err, zap.String("project_id", projectID))
		return
	}

	web.Success(w, http.StatusOK, nil, nil)
}

func organizationOwner(id string) thunderdome.ProjectOwnerFilter {
	return thunderdome.ProjectOwnerFilter{OrganizationID: id}
}

func departmentOwner(id string) thunderdome.ProjectOwnerFilter {
	return thunderdome.ProjectOwnerFilter{DepartmentID: id}
}

func teamOwner(id string) thunderdome.ProjectOwnerFilter {
	return thunderdome.ProjectOwnerFilter{TeamID: id}
}

// handleProjectArchive archives a project
//
//	@Summary		Archive Project
//	@Description	archives a project, which makes it read only and leaves it out of project lists, search, notifications
//	@Description	and the work across projects until it is restored. Nothing is deleted. Archiving an archived project
//	@Description	changes nothing. For project admins, and the admins of its owner.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/archive [put]
func (s *Service) handleProjectArchive() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { s.setProjectArchived(w, r, true, nil, "") }
}

// handleProjectRestore restores an archived project
//
//	@Summary		Restore Project
//	@Description	makes an archived project editable again, with everything it held. For project admins, and the admins of
//	@Description	its owner.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/archive [delete]
func (s *Service) handleProjectRestore() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { s.setProjectArchived(w, r, false, nil, "") }
}

// handleOrganizationProjectArchive archives a project of an organization
//
//	@Summary		Archive Organization Project
//	@Description	archives a project the organization owns, see Archive Project
//	@Tags			project
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/projects/{projectId}/archive [put]
func (s *Service) handleOrganizationProjectArchive() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.setProjectArchived(w, r, true, organizationOwner, "orgId")
	}
}

// handleOrganizationProjectRestore restores an archived project of an organization
//
//	@Summary		Restore Organization Project
//	@Description	restores a project the organization owns, see Restore Project
//	@Tags			project
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/projects/{projectId}/archive [delete]
func (s *Service) handleOrganizationProjectRestore() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.setProjectArchived(w, r, false, organizationOwner, "orgId")
	}
}

// handleDepartmentProjectArchive archives a project of a department
//
//	@Summary		Archive Department Project
//	@Description	archives a project the department owns, see Archive Project
//	@Tags			project
//	@Produce		json
//	@Param			orgId			path		string	true	"the organization ID"
//	@Param			departmentId	path		string	true	"the department ID"
//	@Param			projectId		path		string	true	"the project ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/projects/{projectId}/archive [put]
func (s *Service) handleDepartmentProjectArchive() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.setProjectArchived(w, r, true, departmentOwner, "departmentId")
	}
}

// handleDepartmentProjectRestore restores an archived project of a department
//
//	@Summary		Restore Department Project
//	@Description	restores a project the department owns, see Restore Project
//	@Tags			project
//	@Produce		json
//	@Param			orgId			path		string	true	"the organization ID"
//	@Param			departmentId	path		string	true	"the department ID"
//	@Param			projectId		path		string	true	"the project ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/projects/{projectId}/archive [delete]
func (s *Service) handleDepartmentProjectRestore() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.setProjectArchived(w, r, false, departmentOwner, "departmentId")
	}
}

// handleTeamProjectArchive archives a project of a team
//
//	@Summary		Archive Team Project
//	@Description	archives a project the team owns, see Archive Project
//	@Tags			project
//	@Produce		json
//	@Param			teamId		path		string	true	"the team ID"
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/projects/{projectId}/archive [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/projects/{projectId}/archive [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/projects/{projectId}/archive [put]
func (s *Service) handleTeamProjectArchive() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.setProjectArchived(w, r, true, teamOwner, "teamId")
	}
}

// handleTeamProjectRestore restores an archived project of a team
//
//	@Summary		Restore Team Project
//	@Description	restores a project the team owns, see Restore Project
//	@Tags			project
//	@Produce		json
//	@Param			teamId		path		string	true	"the team ID"
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/projects/{projectId}/archive [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/projects/{projectId}/archive [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/projects/{projectId}/archive [delete]
func (s *Service) handleTeamProjectRestore() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.setProjectArchived(w, r, false, teamOwner, "teamId")
	}
}
