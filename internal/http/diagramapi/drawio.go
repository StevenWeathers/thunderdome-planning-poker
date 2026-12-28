package diagramapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/drawio"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// a page with nothing on it, or one the file doesn't have
const drawioEmpty = "DRAWIO_EMPTY"

type diagramDrawioRequestBody struct {
	// Drawio is the text of a .drawio file, of up to 5 MB. It is read and not kept.
	Drawio string `json:"drawio"`
	// Preview says what each page would draw without making a diagram
	Preview bool `json:"preview"`
	// Page is the one to make a diagram of, counting from 0
	Page int `json:"page"`
	// Name is the diagram's, not needed to preview
	Name string `json:"name"`
} //	@name	http.diagramDrawioRequestBody

type diagramDrawioPage struct {
	Name string `json:"name"`
	// Shapes and Connectors are how many there are to draw
	Shapes     int `json:"shapes"`
	Connectors int `json:"connectors"`
	// TooLarge is a page of more than a diagram holds, which can't be imported
	TooLarge bool `json:"tooLarge"`
	// Skipped is what of the page is left out or simplified
	Skipped []drawio.Skipped `json:"skipped"`
} //	@name	http.diagramDrawioPage

type diagramDrawioResult struct {
	// Diagram is left out of a preview
	Diagram *thunderdome.Diagram `json:"diagram,omitempty"`
	// Pages are those of the file, only sent with a preview
	Pages []diagramDrawioPage `json:"pages,omitempty"`
} //	@name	http.diagramDrawioResult

// handleDiagramDrawio makes a diagram of a page of a draw.io file
//
//	@Summary		Create Diagram From draw.io
//	@Description	makes a diagram of one page of a draw.io (diagrams.net) file, compressed or not. With preview it says what
//	@Description	each page would draw and what would be left out. A file that can't be read is refused with
//	@Description	DRAWIO_UNREADABLE, one of more than 5 MB or 50 pages, or a page of more than a diagram holds, with
//	@Description	DRAWIO_TOO_LARGE, and a page with no shapes with DRAWIO_EMPTY. The file is neither stored nor logged.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string						false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string						false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's diagrams"
//	@Param			drawio			body		diagramDrawioRequestBody	true	"the file"
//	@Success		200				{object}	http.standardJsonResponse{data=diagramDrawioResult}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		413				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-drawio [post]
//	@Router			/teams/{teamId}/diagram-drawio [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagram-drawio [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagram-drawio [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagram-drawio [post]
//	@Router			/organizations/{orgId}/diagram-drawio [post]
func (s *Service) handleDiagramDrawio(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName)
		if !ok {
			return
		}
		refuse := func(status int, message string) {
			web.Failure(w, status, web.Errorf(web.EINVALID, message))
		}

		var body diagramDrawioRequestBody
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, diagramImportLimit)).Decode(&body); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				refuse(http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE")
				return
			}
			refuse(http.StatusBadRequest, drawio.ErrUnreadable.Error())
			return
		}
		pages, err := drawio.Parse([]byte(body.Drawio))
		switch {
		case errors.Is(err, drawio.ErrTooLarge):
			refuse(http.StatusBadRequest, drawio.ErrTooLarge.Error())
			return
		case err != nil:
			refuse(http.StatusBadRequest, drawio.ErrUnreadable.Error())
			return
		}

		if body.Preview {
			result := diagramDrawioResult{Pages: make([]diagramDrawioPage, len(pages))}
			for i, page := range pages {
				result.Pages[i] = diagramDrawioPage{
					Name: page.Name, Shapes: len(page.Data.Nodes), Connectors: len(page.Data.Edges),
					TooLarge: page.TooLarge, Skipped: page.Skipped,
				}
			}
			web.Success(w, http.StatusOK, result, nil)
			return
		}

		if body.Page < 0 || body.Page >= len(pages) {
			refuse(http.StatusBadRequest, drawioEmpty)
			return
		}
		page := pages[body.Page]
		switch {
		case page.TooLarge:
			refuse(http.StatusBadRequest, drawio.ErrTooLarge.Error())
			return
		case len(page.Data.Nodes) == 0:
			refuse(http.StatusBadRequest, drawioEmpty)
			return
		}
		name, err := thunderdome.NormalizeDiagramName(body.Name)
		if err == nil {
			err = page.Data.Validate()
		}
		if err != nil {
			s.diagramFailure(w, r, "validate drawio diagram", err)
			return
		}
		diagram, err := s.DiagramDataSvc.CreateDiagram(r.Context(), ownerScope(pathName, ids[0]), userID(r), name, page.Data)
		if err != nil {
			s.diagramFailure(w, r, "create diagram from drawio", err)
			return
		}
		markDeletable(r, pathName, diagram)

		web.Success(w, http.StatusOK, diagramDrawioResult{Diagram: diagram}, nil)
	}
}
