package diagramapi

import (
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sqlschema"
)

// handleDiagramSQLExport writes a diagram's table shapes as SQL
//
//	@Summary		Export Diagram To SQL
//	@Description	writes PostgreSQL or MySQL CREATE TABLE and foreign key statements for a diagram's table shapes, read as SQL
//	@Description	import writes them: the name, then a line for each column as name, type and PK, FK or UQ. What couldn't
//	@Description	be read is listed in problems and left out. Columns that aren't keys are written as optional, as the
//	@Description	drawing doesn't say. PostgreSQL types that MySQL names otherwise are changed and listed in converted.
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Param			ids				query		string	false	"the table shapes to write, separated by commas, all when left out"
//	@Param			dialect			query		string	false	"the database to write for"	Enums(postgresql, mysql)	default(postgresql)
//	@Success		200				{object}	http.standardJsonResponse{data=sqlschema.Exported}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/sql [get]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/sql [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/sql [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/sql [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/sql [get]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/sql [get]
func (s *Service) handleDiagramSQLExport(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		dialect := r.URL.Query().Get("dialect")
		if dialect != "" && !sqlschema.IsDialect(dialect) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "UNKNOWN_DIALECT"))
			return
		}
		diagram, err := s.DiagramDataSvc.GetDiagram(r.Context(), ownerScope(pathName, ids[0]), ids[1])
		if err != nil {
			s.diagramFailure(w, r, "get diagram", err)
			return
		}
		var chosen []string
		if query := r.URL.Query().Get("ids"); query != "" {
			chosen = strings.Split(query, ",")
		}

		web.Success(w, http.StatusOK, sqlschema.Export(diagram.Data, chosen, dialect), nil)
	}
}
