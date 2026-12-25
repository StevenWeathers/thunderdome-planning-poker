package projectapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/diagramlayout"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// IsDiagramSpec matches the route that makes a diagram from a description, which applies its own limit
func IsDiagramSpec(r *http.Request, prefix string) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix+"/api/projects/")
	if !ok || r.Method != http.MethodPost {
		return false
	}
	parts := strings.Split(rest, "/")

	return len(parts) == 2 && parts[0] != "" && parts[1] == "diagram-spec"
}

type diagramSpecRequestBody struct {
	Name string `json:"name"`
	thunderdome.DiagramSpec
} //	@name	http.diagramSpecRequestBody

// handleProjectDiagramSpecCreate makes a diagram from a description of it
//
//	@Summary		Create Project Diagram From Description
//	@Description	makes a diagram of the shapes and connectors described. Shapes need no positions or sizes: they are laid
//	@Description	out by how they are joined, and those given are kept. Give positions for every shape or none, as ones
//	@Description	mixed may overlap. A wrong description is refused with which shape or connector is wrong and why. The
//	@Description	request is at most 2 MB.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			diagram		body		diagramSpecRequestBody	true	"the name, shapes and connectors"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Diagram}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		413			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-spec [post]
func (s *Service) handleProjectDiagramSpecCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var body diagramSpecRequestBody
		if !decodeDiagramSQL(w, r, &body) {
			return
		}
		name, err := thunderdome.NormalizeDiagramName(body.Name)
		if err != nil {
			s.diagramFailure(w, r, "name diagram", err)
			return
		}
		data, err := diagramlayout.Build(body.DiagramSpec)
		if err != nil {
			var wrong *thunderdome.DiagramSpecError
			var undrawable *thunderdome.DiagramDataError
			switch {
			case errors.As(err, &wrong):
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, wrong.Error()))
			case errors.As(err, &undrawable):
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, undrawable.Error()))
			default:
				s.diagramFailure(w, r, "lay out diagram", err)
			}
			return
		}
		diagram, err := s.DiagramDataSvc.CreateDiagram(r.Context(), ids[0], sessionUserID(r), name, data)
		if err != nil {
			s.diagramFailure(w, r, "create diagram from description", err)
			return
		}

		web.Success(w, http.StatusOK, diagram, nil)
	}
}
