package projectapi

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type projectRequestBody struct {
	ProjectKey     string  `json:"projectKey"`
	Name           string  `json:"name" validate:"required,max=255"`
	Description    string  `json:"description"`
	Color          string  `json:"color"`
	OrganizationID *string `json:"organizationId"`
	DepartmentID   *string `json:"departmentId"`
	TeamID         *string `json:"teamId"`
	IsPublic       *bool   `json:"isPublic"`
	// DisabledFeatures starts a new project with these features turned off, leaving it out turns none off
	DisabledFeatures []string `json:"disabledFeatures"`
	// EnabledFeatures starts a new project with these opt in features turned on
	EnabledFeatures []string `json:"enabledFeatures"`
	// TemplateID starts a new project from a project template its owner has
	TemplateID string `json:"templateId"`
} //	@name	http.projectRequestBody

// toProject validates the request, which must name at least one entity the project belongs to
func (b projectRequestBody) toProject(isUpdate bool) (*thunderdome.Project, error) {
	project, err := scopedProjectRequestBody{
		ProjectKey: b.ProjectKey, Name: b.Name, Color: b.Color, Description: b.Description, IsPublic: b.IsPublic,
		DisabledFeatures: b.DisabledFeatures, TemplateID: b.TemplateID,
		EnabledFeatures: b.EnabledFeatures,
	}.toProject(isUpdate)
	if err != nil {
		return nil, err
	}

	owned := false
	for _, id := range []*string{b.OrganizationID, b.DepartmentID, b.TeamID} {
		if id == nil || *id == "" {
			continue
		}
		if err := validate.Var(*id, "uuid"); err != nil {
			return nil, web.Errorf(web.EINVALID, err.Error())
		}
		owned = true
	}
	if !owned {
		return nil, web.Errorf(web.EINVALID, "project must be associated with at least one organization, department, or team")
	}

	project.OrganizationID = b.OrganizationID
	project.DepartmentID = b.DepartmentID
	project.TeamID = b.TeamID

	return project, nil
}

// writeAdminProject decodes and validates the project in the request body, then stores it. The project ID is the one
// being updated, empty when creating.
func (s *Service) writeAdminProject(w http.ResponseWriter, r *http.Request, projectID string, write func(*thunderdome.Project) error) {
	var body projectRequestBody
	if !web.DecodeBody(w, r, &body) {
		return
	}
	if body.IsPublic == nil && projectID != "" {
		current, err := s.currentVisibility(r.Context(), projectID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "admin get project", err, zap.String("project_id", projectID))
			return
		}
		body.IsPublic = current
	}
	project, err := body.toProject(projectID != "")
	if err != nil {
		web.Failure(w, http.StatusBadRequest, err)
		return
	}

	if err := write(project); err != nil {
		failure.Reporter{Logger: s.Logger}.Project(w, r, "admin write project", err, zap.String("project_name", project.Name))
		return
	}

	web.Success(w, http.StatusOK, project, nil)
}

// handleAdminGetProjects gets a list of projects
//
//	@Summary		Get Projects
//	@Description	get list of projects
//	@Tags			project, admin
//	@Produce		json
//	@Param			limit	query		int	false	"Max number of results to return"
//	@Param			offset	query		int	false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.Project}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/projects [get]
func (s *Service) handleAdminGetProjects() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, offset := web.LimitOffset(r)

		projects, count, err := s.ProjectDataSvc.ListProjects(r.Context(), limit, offset)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "admin list projects", err)
			return
		}

		web.Success(w, http.StatusOK, projects, &web.Pagination{Count: count, Offset: offset, Limit: limit})
	}
}

// handleAdminProjectCreate creates a new project
//
//	@Summary		Create Project
//	@Description	Creates a project
//	@Tags			project, admin
//	@Produce		json
//	@Param			project	body		projectRequestBody	true	"new project object"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.Project}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/projects [post]
func (s *Service) handleAdminProjectCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.writeAdminProject(w, r, "", func(p *thunderdome.Project) error {
			return s.createProject(r.Context(), p)
		})
	}
}

// handleAdminProjectUpdate updates a project
//
//	@Summary		Update Project
//	@Description	Updates a Project
//	@Tags			project, admin
//	@Produce		json
//	@Param			projectId	path		string				true	"the project ID to update"
//	@Param			project		body		projectRequestBody	true	"project object to update"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Project}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/projects/{projectId} [put]
func (s *Service) handleAdminProjectUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		s.writeAdminProject(w, r, ids[0], func(p *thunderdome.Project) error {
			p.ID = ids[0]

			return s.ProjectDataSvc.UpdateProject(r.Context(), p)
		})
	}
}

// handleAdminProjectDelete handles deleting a project
//
//	@Summary		Delete Project
//	@Description	Deletes a Project
//	@Tags			project, admin
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID to delete"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/projects/{projectId} [delete]
func (s *Service) handleAdminProjectDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		if err := s.ProjectDataSvc.DeleteProject(r.Context(), ids[0]); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "admin delete project", err, zap.String("project_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleAdminGetProjectByID gets a specific project by ID
//
//	@Summary		Get Project by ID
//	@Description	get a specific project by its ID
//	@Tags			project, admin
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Project}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/projects/{projectId} [get]
func (s *Service) handleAdminGetProjectByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		project, err := s.ProjectDataSvc.GetProjectByID(r.Context(), ids[0])
		if err == nil && project == nil {
			err = thunderdome.ErrProjectNotFound
		}
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "admin get project", err, zap.String("project_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, project, nil)
	}
}
