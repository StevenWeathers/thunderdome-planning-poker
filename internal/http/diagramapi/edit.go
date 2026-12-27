package diagramapi

import (
	"errors"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/diagramlayout"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sqlschema"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type diagramSQLMergeRequestBody struct {
	// SQL is a PostgreSQL, MySQL or SQL Server script. It is read and not kept.
	SQL string `json:"sql"`
	// Tables are those to add or update, as the tables of the script are named. All of them when left out.
	Tables []string `json:"tables"`
	// KeysOnly leaves out the columns that are not part of a key
	KeysOnly bool `json:"keysOnly"`
	// UpdateColumns replaces the columns listed on tables already drawn
	UpdateColumns bool `json:"updateColumns"`
} //	@name	http.diagramSQLMergeRequestBody

type diagramArrangeRequestBody struct {
	// IDs are the shapes to arrange, all of them when left out
	IDs []string `json:"ids" validate:"max=500,dive,max=40"`
} //	@name	http.diagramArrangeRequestBody

type diagramChanges struct {
	Ops []thunderdome.DiagramOp `json:"ops"`
} //	@name	http.diagramChanges

// handleDiagramSQLMerge says what adding a script's tables to a diagram changes
//
//	@Summary		Add SQL To Diagram
//	@Description	gives the changes that add the tables of a PostgreSQL, MySQL or SQL Server script to a diagram, without
//	@Description	moving or removing what is drawn. Nothing is saved: the changes are made over the diagram's websocket.
//	@Description	The script is neither stored nor logged, and the request is at most 2 MB.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string						false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string						false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string						true	"the diagram ID"
//	@Param			script			body		diagramSQLMergeRequestBody	true	"the script and what to add of it"
//	@Success		200				{object}	http.standardJsonResponse{data=sqlschema.Merged}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		413				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/sql [post]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/sql [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/sql [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/sql [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/sql [post]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/sql [post]
func (s *Service) handleDiagramSQLMerge(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		var body diagramSQLMergeRequestBody
		if !decodeDiagramSQL(w, r, &body) {
			return
		}
		diagram, err := s.DiagramDataSvc.GetDiagram(r.Context(), ownerScope(pathName, ids[0]), ids[1])
		if err != nil {
			s.diagramFailure(w, r, "get diagram", err)
			return
		}
		merged, err := sqlschema.Parse(body.SQL).Merge(diagram.Data, sqlschema.MergeOptions{
			Tables: body.Tables, KeysOnly: body.KeysOnly, UpdateColumns: body.UpdateColumns,
		})
		if err != nil {
			var wrong *thunderdome.DiagramSpecError
			switch {
			case errors.Is(err, sqlschema.ErrMergeFull):
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "DIAGRAM_FULL"))
			case errors.As(err, &wrong):
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, wrong.Error()))
			default:
				s.diagramFailure(w, r, "add sql to diagram", err)
			}
			return
		}

		web.Success(w, http.StatusOK, merged, nil)
	}
}

// handleDiagramArrange says how a diagram's shapes would be laid out
//
//	@Summary		Arrange Diagram
//	@Description	gives the changes that lay out a diagram's shapes by how they are connected. Nothing is saved: the
//	@Description	changes are made over the diagram's websocket.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string						false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string						false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string						true	"the diagram ID"
//	@Param			shapes			body		diagramArrangeRequestBody	true	"what to arrange"
//	@Success		200				{object}	http.standardJsonResponse{data=diagramChanges}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/arrange [post]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/arrange [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/arrange [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/arrange [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/arrange [post]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/arrange [post]
func (s *Service) handleDiagramArrange(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		var body diagramArrangeRequestBody
		if !web.DecodeValid(w, r, &body) {
			return
		}
		diagram, err := s.DiagramDataSvc.GetDiagram(r.Context(), ownerScope(pathName, ids[0]), ids[1])
		if err != nil {
			s.diagramFailure(w, r, "get diagram", err)
			return
		}

		web.Success(w, http.StatusOK, diagramChanges{Ops: diagramlayout.Arrange(diagram.Data, body.IDs)}, nil)
	}
}
