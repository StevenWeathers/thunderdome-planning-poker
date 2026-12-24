package projectapi

import (
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type diagramCloneRequestBody struct {
	Name string `json:"name"`
	// TargetProjectID is the project to clone into, the diagram's own when left out
	TargetProjectID string `json:"targetProjectId"`
	// Version clones a published version instead of the drawing as it is
	Version int `json:"version"`
} //	@name	http.diagramCloneRequestBody

type diagramMoveRequestBody struct {
	TargetProjectID string `json:"targetProjectId"`
} //	@name	http.diagramMoveRequestBody

// writes reports whether the user may make things in the project
func (s *Service) writes(r *http.Request, projectID string) bool {
	ctx := r.Context()
	if userType, _ := ctx.Value(web.ContextKeyUserType).(string); userType == thunderdome.AdminUserType {
		return true
	}
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	member, role, err := s.ProjectDataSvc.IsUserProjectMember(ctx, userID, projectID)

	return err == nil && member && role != thunderdome.EntityViewerUserType
}

// confirmDiagramTarget checks the target project named is one the user may put diagrams in. It writes the failure
// response.
func (s *Service) confirmDiagramTarget(w http.ResponseWriter, r *http.Request, targetID string) bool {
	if validate.Var(targetID, "required,uuid") != nil {
		s.diagramFailure(w, r, "validate diagram target", thunderdome.ErrDiagramTargetInvalid)
		return false
	}
	if !s.writes(r, targetID) {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "PROJECT_MEMBERSHIP_REQUIRED"))
		return false
	}

	return true
}

// handleGetProjectTransferTargets gets the other projects something of this one can be copied or moved to
//
//	@Summary		Get Project Transfer Targets
//	@Description	gets the other projects the user can make things in, to clone or move to: not archived, not as a
//	@Description	viewer, and with the feature on when one is named
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			feature		query		string	false	"a project feature the target needs, such as diagrams"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ProjectChoice}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/transfer-targets [get]
func (s *Service) handleGetProjectTransferTargets() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		projects, err := s.ProjectDataSvc.ListOpenProjects(r.Context(), web.ViewerID(r), ids[0],
			r.URL.Query().Get("feature"))
		if err != nil {
			s.diagramFailure(w, r, "list transfer targets", err)
			return
		}
		writable := make([]*thunderdome.ProjectChoice, 0, len(projects))
		for _, p := range projects {
			if s.writes(r, p.ID) {
				writable = append(writable, p)
			}
		}

		web.Success(w, http.StatusOK, writable, nil)
	}
}

// handleProjectDiagramClone makes a copy of a diagram
//
//	@Summary		Clone Project Diagram
//	@Description	makes a new diagram from another's drawing, or from a published version of it, in the same project or
//	@Description	another the user can make diagrams in. Versions, history and work item attachments are not copied. In
//	@Description	another project the shapes' links and the labels are left off.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			diagramId	path		string					true	"the diagram ID"
//	@Param			clone		body		diagramCloneRequestBody	true	"the name, target project and version"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Diagram}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/clone [post]
func (s *Service) handleProjectDiagramClone() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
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
		target := body.TargetProjectID
		if target == "" {
			target = ids[0]
		} else if target != ids[0] && !s.confirmDiagramTarget(w, r, target) {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		diagram, err := s.DiagramDataSvc.CloneDiagram(r.Context(), ids[0], ids[1], userID, target, name, body.Version)
		if err != nil {
			s.diagramFailure(w, r, "clone diagram", err)
			return
		}

		web.Success(w, http.StatusOK, diagram, nil)
	}
}

// handleProjectDiagramMove moves a diagram to another project
//
//	@Summary		Move Project Diagram
//	@Description	moves a diagram, its versions and history to another project, project admins only. The shapes' links,
//	@Description	in versions and history too, and its work item attachments are removed. Its labels are given by name in
//	@Description	the target.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			diagramId	path		string					true	"the diagram ID"
//	@Param			move		body		diagramMoveRequestBody	true	"the target project"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/project [put]
func (s *Service) handleProjectDiagramMove() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
		if !ok {
			return
		}
		var body diagramMoveRequestBody
		if !web.DecodeBody(w, r, &body) || !s.confirmDiagramTarget(w, r, body.TargetProjectID) {
			return
		}
		if err := s.DiagramDataSvc.MoveDiagram(r.Context(), ids[0], ids[1], body.TargetProjectID); err != nil {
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
//	@Description	finds the project holding a diagram, which links made before it was moved name the old one of. Only for
//	@Description	diagrams of projects the user can open.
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
		projectID, err := s.DiagramDataSvc.FindDiagram(r.Context(), web.ViewerID(r), ids[0])
		if err != nil {
			s.diagramFailure(w, r, "find diagram", err)
			return
		}

		web.Success(w, http.StatusOK, thunderdome.DiagramLocation{ProjectID: projectID}, nil)
	}
}
