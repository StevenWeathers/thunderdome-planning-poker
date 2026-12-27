package diagramapi

import (
	"errors"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/diagramlayout"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/mermaid"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type diagramMermaidRequestBody struct {
	// Mermaid is a flowchart, entity relationship, class or state diagram. It is read and not kept.
	Mermaid string `json:"mermaid"`
	// Name is the diagram's, not needed to preview
	Name string `json:"name"`
	// Preview says what would be drawn without making a diagram
	Preview bool `json:"preview"`
} //	@name	http.diagramMermaidRequestBody

type diagramMermaidResult struct {
	// Diagram is left out of a preview
	Diagram *thunderdome.Diagram `json:"diagram,omitempty"`
	// Shapes and Connectors are how many there are to draw
	Shapes     int `json:"shapes"`
	Connectors int `json:"connectors"`
	// Skipped are the lines that aren't in the drawing
	Skipped []mermaid.Skipped `json:"skipped"`
} //	@name	http.diagramMermaidResult

type diagramMermaidMergeRequestBody struct {
	// Mermaid is a flowchart, entity relationship, class or state diagram. It is read and not kept.
	Mermaid string `json:"mermaid"`
} //	@name	http.diagramMermaidMergeRequestBody

type diagramMermaidMerge struct {
	diagramlayout.Added
	Skipped []mermaid.Skipped `json:"skipped"`
} //	@name	http.diagramMermaidMerge

// readMermaid reads the text, answering for itself when it can't be drawn
func (s *Service) readMermaid(w http.ResponseWriter, r *http.Request,
	text string) (thunderdome.DiagramSpec, []mermaid.Skipped, bool) {
	spec, skipped, err := mermaid.Parse(text)
	switch {
	case errors.Is(err, mermaid.ErrType):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, mermaid.ErrType.Error()))
	case errors.Is(err, mermaid.ErrTooLarge):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, mermaid.ErrTooLarge.Error()))
	case err != nil:
		s.diagramFailure(w, r, "read mermaid", err)
	case len(spec.Nodes) == 0:
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "MERMAID_EMPTY"))
	default:
		return spec, skipped, true
	}

	return spec, skipped, false
}

// mermaidFailure says what of the text can't be drawn, which is the person's own to be told
func (s *Service) mermaidFailure(w http.ResponseWriter, r *http.Request, err error) {
	var wrong *thunderdome.DiagramSpecError
	switch {
	case errors.Is(err, diagramlayout.ErrFull):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, diagramlayout.ErrFull.Error()))
	case errors.As(err, &wrong):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, wrong.Error()))
	default:
		s.diagramFailure(w, r, "draw mermaid", err)
	}
}

// handleDiagramMermaidCreate makes a diagram of Mermaid text
//
//	@Summary		Create Diagram From Mermaid
//	@Description	makes a diagram of a Mermaid flowchart, entity relationship, class or state diagram, laid out by how its shapes are
//	@Description	joined, and says which lines it left out. With preview it only says what would be drawn. Other types are
//	@Description	refused with MERMAID_UNSUPPORTED_TYPE. The text is neither stored nor logged, only the drawing is.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string						false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string						false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's diagrams"
//	@Param			mermaid			body		diagramMermaidRequestBody	true	"the text"
//	@Success		200				{object}	http.standardJsonResponse{data=diagramMermaidResult}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-mermaid [post]
//	@Router			/teams/{teamId}/diagram-mermaid [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagram-mermaid [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagram-mermaid [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagram-mermaid [post]
//	@Router			/organizations/{orgId}/diagram-mermaid [post]
func (s *Service) handleDiagramMermaidCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName)
		if !ok {
			return
		}
		var body diagramMermaidRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		spec, skipped, ok := s.readMermaid(w, r, body.Mermaid)
		if !ok {
			return
		}
		data, err := diagramlayout.Build(spec)
		if err != nil {
			s.mermaidFailure(w, r, err)
			return
		}
		result := diagramMermaidResult{Shapes: len(data.Nodes), Connectors: len(data.Edges), Skipped: skipped}
		if !body.Preview {
			name, err := thunderdome.NormalizeDiagramName(body.Name)
			if err != nil {
				s.diagramFailure(w, r, "name diagram", err)
				return
			}
			result.Diagram, err = s.DiagramDataSvc.CreateDiagram(r.Context(), ownerScope(pathName, ids[0]), userID(r), name, data)
			if err != nil {
				s.diagramFailure(w, r, "create diagram from mermaid", err)
				return
			}
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleDiagramMermaidMerge says what adding Mermaid text to a diagram changes
//
//	@Summary		Add Mermaid To Diagram
//	@Description	gives the changes that add a Mermaid flowchart, entity relationship, class or state diagram to a diagram. Shapes
//	@Description	already drawn, known by their first line, are joined to and left as they are, and nothing is moved or
//	@Description	removed. Nothing is saved: the changes are made over the diagram's websocket. The text is neither stored
//	@Description	nor logged.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string							false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string							false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string							false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string							false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string							true	"the diagram ID"
//	@Param			mermaid			body		diagramMermaidMergeRequestBody	true	"the text"
//	@Success		200				{object}	http.standardJsonResponse{data=diagramMermaidMerge}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/mermaid [post]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/mermaid [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/mermaid [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/mermaid [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/mermaid [post]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/mermaid [post]
func (s *Service) handleDiagramMermaidMerge(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		var body diagramMermaidMergeRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		spec, skipped, ok := s.readMermaid(w, r, body.Mermaid)
		if !ok {
			return
		}
		diagram, err := s.DiagramDataSvc.GetDiagram(r.Context(), ownerScope(pathName, ids[0]), ids[1])
		if err != nil {
			s.diagramFailure(w, r, "get diagram", err)
			return
		}
		added, err := diagramlayout.Add(diagram.Data, spec)
		if err != nil {
			s.mermaidFailure(w, r, err)
			return
		}

		web.Success(w, http.StatusOK, diagramMermaidMerge{Added: added, Skipped: skipped}, nil)
	}
}
