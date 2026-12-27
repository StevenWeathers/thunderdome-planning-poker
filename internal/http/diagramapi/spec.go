package diagramapi

import (
	"errors"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/diagramlayout"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type diagramSpecRequestBody struct {
	Name string `json:"name"`
	thunderdome.DiagramSpec
} //	@name	http.diagramSpecRequestBody

// handleDiagramSpecCreate makes a diagram from a description of it
//
//	@Summary		Create Diagram From Description
//	@Description	makes a diagram of the shapes and connectors described. Shapes need no positions or sizes: they are laid
//	@Description	out by how they are joined, and those given are kept. Give positions for every shape or none, as ones
//	@Description	mixed may overlap. A wrong description is refused with which shape or connector is wrong and why. The
//	@Description	request is at most 2 MB.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string					false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string					false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's diagrams"
//	@Param			diagram			body		diagramSpecRequestBody	true	"the name, shapes and connectors"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.Diagram}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		413				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-spec [post]
//	@Router			/teams/{teamId}/diagram-spec [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagram-spec [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagram-spec [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagram-spec [post]
//	@Router			/organizations/{orgId}/diagram-spec [post]
func (s *Service) handleDiagramSpecCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName)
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
		diagram, err := s.DiagramDataSvc.CreateDiagram(r.Context(), ownerScope(pathName, ids[0]), sessionUserID(r), name, data)
		if err != nil {
			s.diagramFailure(w, r, "create diagram from description", err)
			return
		}

		web.Success(w, http.StatusOK, diagram, nil)
	}
}
