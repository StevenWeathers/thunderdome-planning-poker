package diagramapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// what a diagram export file says it is, and the version of its shape written now
	diagramFileFormat  = "thunderdome-diagram"
	diagramFileVersion = 1
	// a little over the largest drawing that is valid, every label full of characters of four bytes
	diagramImportLimit = 16 << 20
)

// diagramFile is a diagram as downloaded from Thunderdome
type diagramFile struct {
	Format      string                  `json:"format"`
	Version     int                     `json:"version"`
	Name        string                  `json:"name"`
	Description string                  `json:"description"`
	Data        thunderdome.DiagramData `json:"data"`
} //	@name	http.diagramFile

// handleDiagramImport creates a diagram from an exported file
//
//	@Summary		Import Diagram
//	@Description	creates a diagram from a diagram JSON file. Links to what the project doesn't have are dropped. The reason a file is refused follows DIAGRAM_INVALID.
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string		false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string		false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string		false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string		false	"the organization ID, for an organization's diagrams"
//	@Param			diagram			body		diagramFile	true	"the file"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.Diagram}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		413				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-import [post]
//	@Router			/teams/{teamId}/diagram-import [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagram-import [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagram-import [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagram-import [post]
//	@Router			/organizations/{orgId}/diagram-import [post]
func (s *Service) handleDiagramImport(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName)
		if !ok {
			return
		}
		refuse := func(status int, message string) {
			web.Failure(w, status, web.Errorf(web.EINVALID, message))
		}

		var file diagramFile
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, diagramImportLimit)).Decode(&file); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				refuse(http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE")
				return
			}
			refuse(http.StatusBadRequest, "DIAGRAM_FILE_UNREADABLE")
			return
		}
		switch {
		case file.Format != diagramFileFormat || file.Version < 1:
			refuse(http.StatusBadRequest, "DIAGRAM_FILE_UNREADABLE")
			return
		case file.Version > diagramFileVersion:
			refuse(http.StatusBadRequest, "DIAGRAM_FILE_NEWER")
			return
		}

		name, err := thunderdome.NormalizeDiagramName(file.Name)
		if err != nil {
			refuse(http.StatusBadRequest, "DIAGRAM_INVALID: it needs a name of up to 200 characters")
			return
		}
		description := strings.TrimSpace(file.Description)
		if utf8.RuneCountInString(description) > thunderdome.DiagramDescriptionMaxLength {
			refuse(http.StatusBadRequest, "DIAGRAM_INVALID: its description is too long")
			return
		}
		if err := file.Data.Validate(); err != nil {
			refuse(http.StatusBadRequest, err.Error())
			return
		}
		if err := s.DiagramDataSvc.DropForeignDiagramLinks(r.Context(), ownerScope(pathName, ids[0]), &file.Data); err != nil {
			s.diagramFailure(w, r, "drop diagram links", err)
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		diagram, err := s.DiagramDataSvc.CreateDiagram(r.Context(), ownerScope(pathName, ids[0]), userID, name, file.Data)
		if err != nil {
			s.diagramFailure(w, r, "import diagram", err)
			return
		}
		if description != "" {
			if err := s.DiagramDataSvc.SetDiagramDetails(r.Context(), ownerScope(pathName, ids[0]), diagram.ID, description, nil); err != nil {
				s.diagramFailure(w, r, "describe imported diagram", err)
				return
			}
			diagram.Description = description
		}

		web.Success(w, http.StatusOK, diagram, nil)
	}
}
