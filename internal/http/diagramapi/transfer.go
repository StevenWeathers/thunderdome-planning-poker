package diagramapi

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type diagramCloneRequestBody struct {
	Name string `json:"name"`
	// TargetProjectID is a project to clone into, short for the project kind and its ID
	TargetProjectID string `json:"targetProjectId"`
	// Kind is project, team, department or organization. The diagram's own owner when left out with the ID.
	Kind string `json:"kind"`
	ID   string `json:"id"`
	// Version clones a published version instead of the drawing as it is
	Version int `json:"version"`
} //	@name	http.diagramCloneRequestBody

type diagramMoveRequestBody struct {
	// TargetProjectID is a project to move to, short for the project kind and its ID
	TargetProjectID string `json:"targetProjectId"`
	// Kind is project, team, department or organization
	Kind string `json:"kind"`
	ID   string `json:"id"`
} //	@name	http.diagramMoveRequestBody

// target reads where a diagram is to go, and checks the person may draw there. It writes the failure response. Left
// unnamed it is the diagram's own owner.
func (s *Service) target(w http.ResponseWriter, r *http.Request, source thunderdome.DiagramScope, projectID string,
	kind string, id string,
) (thunderdome.DiagramScope, string, bool) {
	if projectID != "" {
		kind, id = thunderdome.WikiOwnerProject, projectID
	}
	if kind == "" && id == "" {
		return source, "", true
	}
	found := thunderdome.DiagramTarget{Kind: kind, ID: id}
	if validate.Var(id, "required,uuid") != nil ||
		validate.Var(kind, "oneof=project team department organization") != nil {
		s.diagramFailure(w, r, "validate diagram target", thunderdome.ErrDiagramTargetInvalid)
		return source, "", false
	}
	if thunderdome.DiagramScope(found.Scope()) == source {
		return source, "", true
	}
	forbidden := func() {
		code := thunderdome.ErrDiagramTargetInvalid.Error()
		if kind == thunderdome.WikiOwnerProject {
			code = "PROJECT_MEMBERSHIP_REQUIRED"
		}
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, code))
	}
	if s.Owners == nil {
		forbidden()
		return source, "", false
	}
	// what is above a team and a department, which checking them needs, is known from the list
	if kind != thunderdome.WikiOwnerProject {
		targets, err := s.Owners.Targets(r.Context(), userID(r))
		if err != nil {
			s.diagramFailure(w, r, "list diagram targets", err)
			return source, "", false
		}
		i := slices.IndexFunc(targets, func(t *thunderdome.DiagramTarget) bool { return t.Kind == kind && t.ID == id })
		if i < 0 {
			forbidden()
			return source, "", false
		}
		found = *targets[i]
	}
	if !s.Owners.CanDraw(r.Context(), userID(r), userType(r), found) {
		forbidden()
		return source, "", false
	}

	return thunderdome.DiagramScope(found.Scope()), found.OrganizationID, true
}

// targets are the owners the person can put diagrams in, leaving out projects that are without them
func (s *Service) targets(r *http.Request) ([]*thunderdome.DiagramTarget, error) {
	found := make([]*thunderdome.DiagramTarget, 0)
	if s.Owners == nil {
		return found, nil
	}
	all, err := s.Owners.Targets(r.Context(), userID(r))
	if err != nil {
		return nil, err
	}
	projects := make([]string, 0, len(all))
	for _, t := range all {
		if !s.Owners.CanDraw(r.Context(), userID(r), userType(r), *t) {
			continue
		}
		found = append(found, t)
		if t.Kind == thunderdome.WikiOwnerProject {
			projects = append(projects, t.ID)
		}
	}
	without, err := s.DiagramDataSvc.DiagramlessProjects(r.Context(), projects)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(found, func(t *thunderdome.DiagramTarget) bool { return slices.Contains(without, t.ID) }), nil
}

// handleDiagramTargets gets the owners a diagram can be copied or moved to
//
//	@Summary		Get Diagram Targets
//	@Description	gets the projects, teams, departments and organizations the person can put diagrams in
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.SketchboardTarget}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-targets [get]
//	@Router			/teams/{teamId}/diagram-targets [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagram-targets [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagram-targets [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagram-targets [get]
//	@Router			/organizations/{orgId}/diagram-targets [get]
func (s *Service) handleDiagramTargets(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.PathIDs(w, r, pathName); !ok {
			return
		}
		targets, err := s.targets(r)
		if err != nil {
			s.diagramFailure(w, r, "list diagram targets", err)
			return
		}

		web.Success(w, http.StatusOK, targets, nil)
	}
}

// copyImages puts copies of the images where another owner's are kept, and gives the ID each has there
func (s *Service) copyImages(ctx context.Context, from thunderdome.DiagramScope, to thunderdome.DiagramScope,
	orgID string, userID string, images []string,
) (map[string]string, error) {
	copies := make(map[string]string)
	if from == to || s.Images == nil {
		return copies, nil
	}
	for _, id := range images {
		if id == "" || copies[id] != "" {
			continue
		}
		image, err := s.Images.Get(ctx, from, id)
		if errors.Is(err, thunderdome.ErrImageNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		copied, err := s.Images.Add(ctx, to, orgID, userID, *image)
		if err != nil {
			return nil, err
		}
		copies[id] = copied
	}

	return copies, nil
}

// shownImages are the images of the drawing being cloned
func (s *Service) shownImages(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, version int,
) ([]string, error) {
	var data *thunderdome.DiagramData
	if version == 0 {
		diagram, err := s.DiagramDataSvc.GetDiagram(ctx, scope, diagramID)
		if err != nil {
			return nil, err
		}
		data = &diagram.Data
	} else {
		published, err := s.DiagramDataSvc.GetDiagramVersion(ctx, scope, diagramID, version)
		if err != nil {
			return nil, err
		}
		data = published.Data
	}
	images := make([]string, 0)
	if data != nil {
		for _, node := range data.Nodes {
			if node.Image != "" {
				images = append(images, node.Image)
			}
		}
	}

	return images, nil
}

// handleDiagramClone makes a copy of a diagram
//
//	@Summary		Clone Diagram
//	@Description	makes a new diagram from another's drawing, or from a published version of it, for the same owner or
//	@Description	another the user can make diagrams for. Versions, history and work item attachments are not copied. For
//	@Description	another owner the shapes' links and the labels are left off, and its images are copied along.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string					false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string					false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string					true	"the diagram ID"
//	@Param			clone			body		diagramCloneRequestBody	true	"the name, target and version"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.Diagram}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/clone [post]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/clone [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/clone [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/clone [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/clone [post]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/clone [post]
func (s *Service) handleDiagramClone(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		var body diagramCloneRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		name, err := thunderdome.NormalizeDiagramName(strings.TrimSpace(body.Name))
		if err != nil || body.Version < 0 {
			s.diagramFailure(w, r, "validate diagram clone", thunderdome.ErrDiagramInvalid)
			return
		}
		source := ownerScope(pathName, ids[0])
		target, orgID, ok := s.target(w, r, source, body.TargetProjectID, body.Kind, body.ID)
		if !ok {
			return
		}

		ctx := r.Context()
		copies := map[string]string{}
		if target != source {
			shown, err := s.shownImages(ctx, source, ids[1], body.Version)
			if err != nil {
				s.diagramFailure(w, r, "get diagram", err)
				return
			}
			if copies, err = s.copyImages(ctx, source, target, orgID, userID(r), shown); err != nil {
				s.imageFailure(w, r, "clone diagram images", err)
				return
			}
		}
		diagram, err := s.DiagramDataSvc.CloneDiagram(ctx, source, ids[1], userID(r), target, name, body.Version, copies)
		if err != nil {
			s.diagramFailure(w, r, "clone diagram", err)
			return
		}
		// only the maker is sure to be let delete it, as the request's roles are of the source
		diagram.CanDelete = true

		web.Success(w, http.StatusOK, diagram, nil)
	}
}

// handleDiagramMove gives a diagram to another owner
//
//	@Summary		Move Diagram
//	@Description	moves a diagram, its versions and history to another owner the user can make diagrams for. A project's
//	@Description	admins may move its diagrams, and for another owner whoever made the diagram and the owner's admins. The
//	@Description	shapes' links, in versions and history too, its public link and its work item attachments are removed.
//	@Description	Its labels are given by name in the target and its images are copied along.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string					false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string					false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string					true	"the diagram ID"
//	@Param			move			body		diagramMoveRequestBody	true	"the target"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/project [put]
//	@Router			/projects/{projectId}/diagrams/{diagramId}/move [post]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/move [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/move [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/move [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/move [post]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/move [post]
func (s *Service) handleDiagramMove(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		var body diagramMoveRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		source := ownerScope(pathName, ids[0])
		target, orgID, ok := s.target(w, r, source, body.TargetProjectID, body.Kind, body.ID)
		if !ok {
			return
		}
		if target == source {
			s.diagramFailure(w, r, "move diagram", thunderdome.ErrDiagramTargetInvalid)
			return
		}
		if !s.confirmOwn(w, r, pathName, source, ids[1]) {
			return
		}

		ctx := r.Context()
		// the images of its versions, history and comments go along too
		shown, err := s.DiagramDataSvc.DiagramImages(ctx, source, ids[1])
		if err != nil {
			s.diagramFailure(w, r, "list diagram images", err)
			return
		}
		copies, err := s.copyImages(ctx, source, target, orgID, userID(r), shown)
		if err != nil {
			s.imageFailure(w, r, "move diagram images", err)
			return
		}
		if err := s.DiagramDataSvc.MoveDiagram(ctx, source, ids[1], target, copies); err != nil {
			s.diagramFailure(w, r, "move diagram", err)
			return
		}
		// those who had it open connect again, and find where it is now if they can open that
		if s.DiagramLive != nil {
			s.DiagramLive.Close(ids[1])
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetDiagramLocation finds where a diagram is now
//
//	@Summary		Get Diagram Location
//	@Description	finds what owns a diagram, which links made before it was moved name the old one of. Only for diagrams
//	@Description	whose owner the user can see.
//	@Tags			diagram
//	@Produce		json
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.DiagramLocation}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/diagrams/{diagramId}/location [get]
func (s *Service) handleGetDiagramLocation() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "diagramId")
		if !ok {
			return
		}
		location, err := s.DiagramDataSvc.FindDiagram(r.Context(), web.ViewerID(r), ids[0])
		if err != nil {
			s.diagramFailure(w, r, "find diagram", err)
			return
		}

		web.Success(w, http.StatusOK, location, nil)
	}
}
