package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"go.uber.org/zap"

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
	// TemplateID starts a new project from a project template its owner has. Without disabledFeatures, the project
	// gets the template's. Only used when creating.
	TemplateID string `json:"templateId" validate:"omitempty,uuid"`
}

// toProject validates the trimmed request values and returns them as a project
func (b scopedProjectRequestBody) toProject(isUpdate bool) (*thunderdome.Project, error) {
	b.Name = strings.TrimSpace(b.Name)
	b.Description = strings.TrimSpace(b.Description)
	if err := validate.Struct(b); err != nil {
		return nil, Errorf(EINVALID, err.Error())
	}
	color, err := thunderdome.NormalizeEntityColor(b.Color)
	if err != nil {
		return nil, Errorf(EINVALID, err.Error())
	}

	var key string
	if !isUpdate || strings.TrimSpace(b.ProjectKey) != "" {
		if key, err = thunderdome.NormalizeProjectKey(b.ProjectKey); err != nil {
			return nil, Errorf(EINVALID, err.Error())
		}
	}

	var disabled []string
	if !isUpdate && len(b.DisabledFeatures) > 0 {
		features := thunderdome.ProjectFeatures{Disabled: b.DisabledFeatures}
		if err := features.Normalize(); err != nil {
			return nil, Errorf(EINVALID, err.Error())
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
	}

	return project, nil
}

// decodeBody reads a JSON request body, writing the failure response when it can't
func (s *Service) decodeBody(w http.ResponseWriter, r *http.Request, into any) bool {
	body, err := io.ReadAll(r.Body)
	if err == nil {
		err = json.Unmarshal(body, into)
	}
	if err != nil {
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
		return false
	}

	return true
}

// pathIDs returns the named path values once they are all confirmed to be IDs
func (s *Service) pathIDs(w http.ResponseWriter, r *http.Request, names ...string) ([]string, bool) {
	ids := make([]string, 0, len(names))
	for _, name := range names {
		id := r.PathValue(name)
		if err := validate.Var(id, "required,uuid"); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return nil, false
		}
		ids = append(ids, id)
	}

	return ids, true
}

// projectFailure writes the response matching a project data service error, logging unexpected ones
func (s *Service) projectFailure(w http.ResponseWriter, r *http.Request, action string, err error, fields ...zap.Field) {
	switch {
	case errors.Is(err, thunderdome.ErrMemberDisabled):
		s.memberFailure(w, r, err)
	case errors.Is(err, thunderdome.ErrProjectNotFound):
		s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, thunderdome.ErrProjectNotFound.Error()))
	case errors.Is(err, thunderdome.ErrProjectUserNotFound):
		s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, thunderdome.ErrProjectUserNotFound.Error()))
	case errors.Is(err, thunderdome.ErrProjectTeamNotFound):
		s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, thunderdome.ErrProjectTeamNotFound.Error()))
	case errors.Is(err, thunderdome.ErrProjectTeamNotEligible):
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrProjectTeamNotEligible.Error()))
	case errors.Is(err, thunderdome.ErrProjectInviteNotFound):
		s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, thunderdome.ErrProjectInviteNotFound.Error()))
	case errors.Is(err, thunderdome.ErrProjectKeyImmutable):
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrProjectKeyImmutable.Error()))
	case errors.Is(err, thunderdome.ErrProjectUpdateInvalid):
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrProjectUpdateInvalid.Error()))
	case errors.Is(err, thunderdome.ErrProjectUpdateNotFound):
		s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, thunderdome.ErrProjectUpdateNotFound.Error()))
	case errors.Is(err, thunderdome.ErrProjectExportBusy):
		s.Failure(w, r, http.StatusTooManyRequests, Errorf(ECONFLICT, thunderdome.ErrProjectExportBusy.Error()))
	case errors.Is(err, thunderdome.ErrProjectArchived):
		s.Failure(w, r, http.StatusConflict, Errorf(ECONFLICT, thunderdome.ErrProjectArchived.Error()))
	case errors.Is(err, thunderdome.ErrProjectKeyExists):
		s.Failure(w, r, http.StatusConflict, Errorf(ECONFLICT, thunderdome.ErrProjectKeyExists.Error()))
	case errors.Is(err, thunderdome.ErrProjectItemLookupsUnavailable):
		s.Failure(w, r, http.StatusConflict, Errorf(ECONFLICT, thunderdome.ErrProjectItemLookupsUnavailable.Error()))
	default:
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(contextKeyUserID).(string)
		fields = append(fields, zap.Error(err), zap.String("session_user_id", sessionUserID))
		s.Logger.Ctx(ctx).Error(action+" error", fields...)
		s.Failure(w, r, http.StatusInternalServerError, err)
	}
}

// listProjectsFor responds with a page of the projects of the entity named in the path. The viewer ID limits them to
// what the session user can open, it is empty for global admins.
func (s *Service) listProjectsFor(w http.ResponseWriter, r *http.Request, pathName string,
	list func(entityID string, viewerID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error),
) {
	ids, ok := s.pathIDs(w, r, pathName)
	if !ok {
		return
	}
	limit, offset := getLimitOffsetFromRequest(r)

	viewerID, _ := r.Context().Value(contextKeyUserID).(string)
	if userType, _ := r.Context().Value(contextKeyUserType).(string); userType == thunderdome.AdminUserType {
		viewerID = ""
	}

	projects, count, err := list(ids[0], viewerID, limit, offset, projectListOptions(r, sessionUserID(r)))
	if err != nil {
		s.projectFailure(w, r, "list projects", err, zap.String(pathName, ids[0]))
		return
	}

	s.Success(w, r, http.StatusOK, projects, &pagination{Count: count, Offset: offset, Limit: limit})
}

// createScopedProject creates a project belonging to the entity named in the path
func (s *Service) createScopedProject(w http.ResponseWriter, r *http.Request, pathName string,
	setOwner func(project *thunderdome.Project, entityID *string),
) {
	ids, ok := s.pathIDs(w, r, pathName)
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

	userID, _ := ctx.Value(contextKeyUserID).(string)
	// global admins may use templates wherever they make a project, as they may use the other paid features
	userType, _ := ctx.Value(contextKeyUserType).(string)

	return s.WorkItemDataSvc.CreateProjectFromTemplate(ctx, project, project.TemplateID, userID,
		userType == thunderdome.AdminUserType)
}

// updateScopedProject updates a project belonging to the entity named in the path
func (s *Service) updateScopedProject(w http.ResponseWriter, r *http.Request, pathName string,
	update func(entityID *string, project *thunderdome.Project) error,
) {
	ids, ok := s.pathIDs(w, r, pathName, "projectId")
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
	if !s.decodeBody(w, r, &body) {
		return
	}
	if body.IsPublic == nil && projectID != "" {
		current, err := s.currentVisibility(r.Context(), projectID)
		if err != nil {
			s.projectFailure(w, r, "get project", err, zap.String("project_id", projectID))
			return
		}
		body.IsPublic = current
	}
	project, err := body.toProject(projectID != "")
	if err != nil {
		s.Failure(w, r, http.StatusBadRequest, err)
		return
	}

	if err := write(project); err != nil {
		if errors.Is(err, thunderdome.ErrProjectTemplateNotFound) ||
			errors.Is(err, thunderdome.ErrProjectTemplateSubscriptionRequired) {
			s.workItemFailure(w, r, "write project", err)
			return
		}
		s.projectFailure(w, r, "write project", err, zap.String("project_name", project.Name))
		return
	}

	s.Success(w, r, http.StatusOK, project, nil)
}

// deleteScopedProject deletes a project belonging to the entity named in the path
func (s *Service) deleteScopedProject(w http.ResponseWriter, r *http.Request, pathName string,
	remove func(entityID string, projectID string) error,
) {
	ids, ok := s.pathIDs(w, r, pathName, "projectId")
	if !ok {
		return
	}

	if err := remove(ids[0], ids[1]); err != nil {
		s.projectFailure(w, r, "delete project", err, zap.String("project_id", ids[1]))
		return
	}

	s.Success(w, r, http.StatusOK, nil, nil)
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
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.Project}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId} [get]
func (s *Service) handleGetProjectByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		role, _ := ctx.Value(contextKeyUserProjectRole).(string)

		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		project, err := s.ProjectDataSvc.GetProjectByID(ctx, ids[0])
		if err == nil && project == nil {
			err = thunderdome.ErrProjectNotFound
		}
		if err != nil {
			s.projectFailure(w, r, "get project", err, zap.String("project_id", ids[0]))
			return
		}

		userID, _ := ctx.Value(contextKeyUserID).(string)
		details, err := s.ProjectDataSvc.GetProjectContext(ctx, ids[0], userID)
		if err != nil {
			s.projectFailure(w, r, "get project context", err, zap.String("project_id", ids[0]))
			return
		}
		if details.IsDirectMember {
			scope, err := s.ProjectDataSvc.GetProjectScope(ctx, ids[0])
			if err != nil {
				s.projectFailure(w, r, "get project scope", err, zap.String("project_id", ids[0]))
				return
			}
			details.CanLeave = !s.userInProjectOwner(ctx, scope, userID)
		}
		if userType, _ := ctx.Value(contextKeyUserType).(string); userType == thunderdome.AdminUserType {
			details.CanManage = true
			for _, owner := range []*thunderdome.ProjectOwner{details.Organization, details.Department, details.Team} {
				if owner != nil {
					owner.CanView = true
				}
			}
		}

		paid := false
		if userType, _ := ctx.Value(contextKeyUserType).(string); userType == thunderdome.AdminUserType {
			paid = true
		} else if paid, err = s.projectIsPaid(ctx, ids[0]); err != nil {
			s.projectFailure(w, r, "get project subscription", err, zap.String("project_id", ids[0]))
			return
		}

		s.Success(w, r, http.StatusOK, project, projectMeta{Role: role, Paid: paid, ProjectContext: *details})
	}
}
