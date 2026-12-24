package projectapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/diagramlayout"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sqlschema"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// diagramSQLMaxBytes is the largest request holding a script, which is far more than schema alone needs
const diagramSQLMaxBytes = int64(2 << 20)

// IsDiagramSQL reports whether a request sends a script to make a diagram of, which has its own limit
func IsDiagramSQL(r *http.Request, prefix string) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix+"/api/projects/")
	if !ok || r.Method != http.MethodPost {
		return false
	}
	parts := strings.Split(rest, "/")

	return parts[0] != "" && (len(parts) == 2 && parts[1] == "diagram-sql" ||
		len(parts) == 4 && parts[1] == "diagrams" && parts[3] == "sql" ||
		len(parts) == 3 && parts[1] == "diagram-sql" && parts[2] == "tables")
}

type diagramSQLTablesRequestBody struct {
	// SQL is a PostgreSQL, MySQL or SQL Server script. It is read and not kept.
	SQL string `json:"sql"`
} //	@name	http.diagramSQLTablesRequestBody

type diagramSQLRequestBody struct {
	// SQL is a PostgreSQL, MySQL or SQL Server script. It is read and not kept.
	SQL string `json:"sql"`
	// Name is the diagram's
	Name string `json:"name"`
	// Tables are those to draw, as the tables of the script are named. All of them when left out.
	Tables []string `json:"tables"`
	// KeysOnly leaves out the columns that are not part of a key
	KeysOnly bool `json:"keysOnly"`
} //	@name	http.diagramSQLRequestBody

type diagramSQLTable struct {
	Name    string `json:"name"`
	Columns int    `json:"columns"`
	// References are the tables its foreign keys point at
	References []string `json:"references"`
} //	@name	http.diagramSQLTable

type diagramSQLTables struct {
	Tables []diagramSQLTable `json:"tables"`
	// Skipped is what of the script says nothing about tables, couldn't be read or can't be drawn
	Skipped []sqlschema.Skipped `json:"skipped"`
} //	@name	http.diagramSQLTables

type diagramSQLResult struct {
	Diagram *thunderdome.Diagram `json:"diagram"`
	Skipped []sqlschema.Skipped  `json:"skipped"`
} //	@name	http.diagramSQLResult

// decodeDiagramSQL reads a request holding a script. What is wrong with it is said without repeating any of it.
func decodeDiagramSQL(w http.ResponseWriter, r *http.Request, into any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, diagramSQLMaxBytes))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		web.Failure(w, http.StatusRequestEntityTooLarge, web.Errorf(web.EINVALID, "REQUEST_TOO_LARGE"))
		return false
	}
	if err != nil || json.Unmarshal(body, into) != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "REQUEST_INVALID"))
		return false
	}

	return true
}

// handleProjectDiagramSQLTables lists the tables of a script
//
//	@Summary		List SQL Tables
//	@Description	reads the tables of a PostgreSQL, MySQL or SQL Server script, to choose which to draw. The script is
//	@Description	neither stored nor logged, and the request is at most 2 MB.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			script		body		diagramSQLTablesRequestBody	true	"the script"
//	@Success		200			{object}	http.standardJsonResponse{data=diagramSQLTables}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		413			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-sql/tables [post]
func (s *Service) handleProjectDiagramSQLTables() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.PathIDs(w, r, "projectId"); !ok {
			return
		}
		var body diagramSQLTablesRequestBody
		if !decodeDiagramSQL(w, r, &body) {
			return
		}
		schema := sqlschema.Parse(body.SQL)
		// what drawing them would leave out is said before choosing
		_, notes := schema.Diagram(nil, false)
		result := diagramSQLTables{
			Tables: make([]diagramSQLTable, 0, len(schema.Tables)), Skipped: append(schema.Skipped, notes...),
		}
		for _, t := range schema.Tables {
			result.Tables = append(result.Tables, diagramSQLTable{
				Name: t.Name, Columns: len(t.Columns), References: schema.References(t),
			})
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleProjectDiagramSQLCreate makes a diagram of a script's tables
//
//	@Summary		Create Project Diagram From SQL
//	@Description	makes a diagram of the tables of a PostgreSQL, MySQL or SQL Server script, a connector for each foreign
//	@Description	key, laid out by how they are related. The script is neither stored nor logged, only the drawing is.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			script		body		diagramSQLRequestBody	true	"the script and what to draw of it"
//	@Success		200			{object}	http.standardJsonResponse{data=diagramSQLResult}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		413			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-sql [post]
func (s *Service) handleProjectDiagramSQLCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var body diagramSQLRequestBody
		if !decodeDiagramSQL(w, r, &body) {
			return
		}
		name, err := thunderdome.NormalizeDiagramName(body.Name)
		if err != nil {
			s.diagramFailure(w, r, "name diagram", err)
			return
		}
		schema := sqlschema.Parse(body.SQL)
		spec, notes := schema.Diagram(body.Tables, body.KeysOnly)
		if len(spec.Nodes) == 0 {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "DIAGRAM_SQL_NO_TABLES"))
			return
		}
		data, err := diagramlayout.Build(spec)
		if err != nil {
			// what is wrong names tables, which are the person's own to be told
			var wrong *thunderdome.DiagramSpecError
			if errors.As(err, &wrong) {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, wrong.Error()))
				return
			}
			s.diagramFailure(w, r, "lay out diagram", err)
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		diagram, err := s.DiagramDataSvc.CreateDiagram(r.Context(), ids[0], userID, name, data)
		if err != nil {
			s.diagramFailure(w, r, "create diagram from sql", err)
			return
		}

		web.Success(w, http.StatusOK, diagramSQLResult{Diagram: diagram, Skipped: append(schema.Skipped, notes...)}, nil)
	}
}
