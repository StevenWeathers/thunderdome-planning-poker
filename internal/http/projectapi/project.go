package projectapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type scopedProjectRequestBody struct {
	// Required to create. It can't be changed afterwards, so an update may leave it out
	ProjectKey  string `json:"projectKey"`
	Name        string `json:"name" validate:"required,max=255"`
	Description string `json:"description"`
	// Color is the color of the key tag, one of the label colors. Leaving it out makes a new project gray and keeps
	// what an updated one has.
	Color string `json:"color"`
	// IsPublic opens an organization or department project to everyone in it, projects are private by default
	// An update that leaves it out keeps the current setting
	IsPublic *bool `json:"isPublic"`
	// DisabledFeatures starts a new project with these features turned off, leaving it out turns none off. Only used
	// when creating.
	DisabledFeatures []string `json:"disabledFeatures"`
	// EnabledFeatures starts a new project with these opt in features turned on: cycles, cooldown, pitches, hillCharts and tests. They are off otherwise,
	// unless a template the project starts from has them on and disabledFeatures is left out. Only used when creating.
	EnabledFeatures []string `json:"enabledFeatures"`
	// TemplateID starts a new project from a project template its owner has. Without disabledFeatures, the project
	// gets the template's. Only used when creating.
	TemplateID string `json:"templateId" validate:"omitempty,uuid"`
} //	@name	http.scopedProjectRequestBody

// toProject validates the trimmed request values and returns them as a project
func (b scopedProjectRequestBody) toProject(isUpdate bool) (*thunderdome.Project, error) {
	b.Name = strings.TrimSpace(b.Name)
	b.Description = strings.TrimSpace(b.Description)
	if err := validate.Struct(b); err != nil {
		return nil, web.Errorf(web.EINVALID, err.Error())
	}
	color, err := thunderdome.NormalizeEntityColor(b.Color)
	if err != nil {
		return nil, web.Errorf(web.EINVALID, err.Error())
	}

	var key string
	if !isUpdate || strings.TrimSpace(b.ProjectKey) != "" {
		if key, err = thunderdome.NormalizeProjectKey(b.ProjectKey); err != nil {
			return nil, web.Errorf(web.EINVALID, err.Error())
		}
	}

	var disabled []string
	if !isUpdate && len(b.DisabledFeatures) > 0 {
		features := thunderdome.ProjectFeatures{Disabled: b.DisabledFeatures}
		if err := features.Normalize(); err != nil {
			return nil, web.Errorf(web.EINVALID, err.Error())
		}
		disabled = features.Disabled
	} else if !isUpdate && b.DisabledFeatures != nil {
		// an empty list is a choice to turn none off, which a template's own list must not override
		disabled = []string{}
	}

	project := &thunderdome.Project{
		ProjectKey: key, Name: b.Name, Color: color, Description: b.Description, IsPublic: b.IsPublic != nil && *b.IsPublic,
		DisabledFeatures: disabled,
	}
	if !isUpdate {
		project.TemplateID = b.TemplateID
		project.EnabledFeatures = b.EnabledFeatures
	}

	return project, nil
}

// viewerID is whose access narrows a listing of projects, empty for a global admin who can open them all
func viewerID(r *http.Request) string {
	if userType, _ := r.Context().Value(web.ContextKeyUserType).(string); userType == thunderdome.AdminUserType {
		return ""
	}

	return sessionUserID(r)
}

// listProjectsFor responds with a page of the projects of the entity named in the path. The viewer ID limits them to
// what the session user can open, it is empty for global admins.
func (s *Service) listProjectsFor(w http.ResponseWriter, r *http.Request, pathName string,
	list func(entityID string, viewerID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error),
) {
	ids, ok := web.PathIDs(w, r, pathName)
	if !ok {
		return
	}
	limit, offset := web.LimitOffset(r)

	projects, count, err := list(ids[0], viewerID(r), limit, offset, projectListOptions(r, sessionUserID(r)))
	if err != nil {
		failure.Reporter{Logger: s.Logger}.Project(w, r, "list projects", err, zap.String(pathName, ids[0]))
		return
	}

	web.Success(w, http.StatusOK, projects, &web.Pagination{Count: count, Offset: offset, Limit: limit})
}

// createScopedProject creates a project belonging to the entity named in the path
func (s *Service) createScopedProject(w http.ResponseWriter, r *http.Request, pathName string,
	setOwner func(project *thunderdome.Project, entityID *string),
) {
	ids, ok := web.PathIDs(w, r, pathName)
	if !ok {
		return
	}

	s.writeScopedProject(w, r, "", func(project *thunderdome.Project) error {
		setOwner(project, &ids[0])

		return s.createProject(r.Context(), project)
	})
}

// createProject stores a new project, with the content of its template when it names one
func (s *Service) createProject(ctx context.Context, project *thunderdome.Project) error {
	if project.TemplateID == "" {
		return s.ProjectDataSvc.CreateProject(ctx, project)
	}

	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	// global admins may use templates wherever they make a project, as they may use the other paid features
	userType, _ := ctx.Value(web.ContextKeyUserType).(string)

	return s.WorkItemDataSvc.CreateProjectFromTemplate(ctx, project, project.TemplateID, userID,
		userType == thunderdome.AdminUserType)
}

// updateScopedProject updates a project belonging to the entity named in the path
func (s *Service) updateScopedProject(w http.ResponseWriter, r *http.Request, pathName string,
	update func(entityID *string, project *thunderdome.Project) error,
) {
	ids, ok := web.PathIDs(w, r, pathName, "projectId")
	if !ok {
		return
	}

	s.writeScopedProject(w, r, ids[1], func(project *thunderdome.Project) error {
		project.ID = ids[1]

		return update(&ids[0], project)
	})
}

// currentVisibility is the setting of the project being updated, for requests that leave it out
func (s *Service) currentVisibility(ctx context.Context, projectID string) (*bool, error) {
	current, err := s.ProjectDataSvc.GetProjectByID(ctx, projectID)
	if err == nil && current == nil {
		err = thunderdome.ErrProjectNotFound
	}
	if err != nil {
		return nil, err
	}

	return &current.IsPublic, nil
}

// writeScopedProject decodes and validates the project in the request body, then stores it. The project ID is the one
// being updated, empty when creating.
func (s *Service) writeScopedProject(w http.ResponseWriter, r *http.Request, projectID string, write func(*thunderdome.Project) error) {
	var body scopedProjectRequestBody
	if !web.DecodeBody(w, r, &body) {
		return
	}
	if body.IsPublic == nil && projectID != "" {
		current, err := s.currentVisibility(r.Context(), projectID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "get project", err, zap.String("project_id", projectID))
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
		if errors.Is(err, thunderdome.ErrProjectTemplateNotFound) ||
			errors.Is(err, thunderdome.ErrProjectTemplateSubscriptionRequired) {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "write project", err)
			return
		}
		failure.Reporter{Logger: s.Logger}.Project(w, r, "write project", err, zap.String("project_name", project.Name))
		return
	}

	web.Success(w, http.StatusOK, project, nil)
}

// deleteScopedProject deletes a project belonging to the entity named in the path
func (s *Service) deleteScopedProject(w http.ResponseWriter, r *http.Request, pathName string,
	remove func(entityID string, projectID string) error,
) {
	ids, ok := web.PathIDs(w, r, pathName, "projectId")
	if !ok {
		return
	}

	if err := remove(ids[0], ids[1]); err != nil {
		failure.Reporter{Logger: s.Logger}.Project(w, r, "delete project", err, zap.String("project_id", ids[1]))
		return
	}

	web.Success(w, http.StatusOK, nil, nil)
}

type projectMeta struct {
	Role string `json:"role"`
	// Paid says the project gets the features that need its owner to be subscribed, such as importing issues from
	// another tool. Global admins always do, and so does every project of an instance without subscriptions.
	Paid bool `json:"paid"`
	thunderdome.ProjectContext
}

// handleGetProjectByID gets a specific project by ID
//
//	@Summary		Get Project by ID
//	@Description	get a specific project by its ID, the meta includes the session user's role in it, what they may do with it
//	@Description	and the entities it sits under
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Project}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId} [get]
func (s *Service) handleGetProjectByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		role, _ := ctx.Value(web.ContextKeyUserProjectRole).(string)

		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		project, err := s.ProjectDataSvc.GetProjectByID(ctx, ids[0])
		if err == nil && project == nil {
			err = thunderdome.ErrProjectNotFound
		}
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "get project", err, zap.String("project_id", ids[0]))
			return
		}

		userID, _ := ctx.Value(web.ContextKeyUserID).(string)
		details, err := s.ProjectDataSvc.GetProjectContext(ctx, ids[0], userID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "get project context", err, zap.String("project_id", ids[0]))
			return
		}
		if details.IsDirectMember {
			scope, err := s.ProjectDataSvc.GetProjectScope(ctx, ids[0])
			if err != nil {
				failure.Reporter{Logger: s.Logger}.Project(w, r, "get project scope", err, zap.String("project_id", ids[0]))
				return
			}
			details.CanLeave = !s.userInProjectOwner(ctx, scope, userID)
		}
		if userType, _ := ctx.Value(web.ContextKeyUserType).(string); userType == thunderdome.AdminUserType {
			details.CanManage = true
			for _, owner := range []*thunderdome.ProjectOwner{details.Organization, details.Department, details.Team} {
				if owner != nil {
					owner.CanView = true
				}
			}
		}

		paid := false
		if userType, _ := ctx.Value(web.ContextKeyUserType).(string); userType == thunderdome.AdminUserType {
			paid = true
		} else if paid, err = s.Guard.ProjectIsPaid(ctx, ids[0]); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "get project subscription", err, zap.String("project_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, project, projectMeta{Role: role, Paid: paid, ProjectContext: *details})
	}
}
