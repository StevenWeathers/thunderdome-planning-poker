// Package riskref is what other records need to tie risks to themselves and show them: which risks an owner holds, and
// which of them a person may view.
package riskref

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Querier is what a query is run on, the database or a transaction
type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Holds is the condition that the risk `r` is registered with what the column names, the ID being the SQL expression
// owner, or with a department, team or project below it
func Holds(column string, owner string) string {
	switch column {
	case "project_id":
		return `r.project_id = ` + owner
	case "team_id":
		// those of a project another team owns are not below this one
		return `(r.team_id = ` + owner + ` OR r.project_id IN (
			SELECT id FROM thunderdome.project WHERE project.team_id = ` + owner + `))`
	case "department_id":
		return `(r.department_id = ` + owner + `
			OR r.team_id IN (SELECT id FROM thunderdome.team WHERE department_id = ` + owner + `)
			OR r.project_id IN (SELECT id FROM thunderdome.project WHERE ` + project.OwnerProjects(column, owner) + `))`
	}

	return `(r.organization_id = ` + owner + `
		OR r.department_id IN (SELECT id FROM thunderdome.organization_department WHERE organization_id = ` + owner + `)
		OR r.team_id IN (SELECT id FROM thunderdome.team WHERE organization_id = ` + owner + `
			OR department_id IN (SELECT id FROM thunderdome.organization_department WHERE organization_id = ` + owner + `))
		OR r.project_id IN (SELECT id FROM thunderdome.project WHERE ` + project.OwnerProjects(column, owner) + `))`
}

// HeldBy is the condition that the owner of `alias`, a row with team, department and organization columns, holds the
// risk `r`
func HeldBy(alias string) string {
	return `((` + alias + `.team_id IS NOT NULL AND ` + Holds("team_id", alias+".team_id") + `)
		OR (` + alias + `.department_id IS NOT NULL AND ` + Holds("department_id", alias+".department_id") + `)
		OR (` + alias + `.organization_id IS NOT NULL AND ` + Holds("organization_id", alias+".organization_id") + `))`
}

// Viewable is the condition that the user named by the parameter can view the risk `r`, an empty one being an
// application admin, who can view them all
func Viewable(param string) string {
	return `(` + param + `::text = '' OR ` + notification.OwnerReader("NULLIF("+param+"::text, '')::uuid") + `)`
}

// ViewerFilter is the filter of what a person may view
func ViewerFilter(viewer thunderdome.ItemViewer, projectsOff bool) Filter {
	if viewer.IsAdmin {
		return Filter{ProjectsOff: projectsOff}
	}

	return Filter{Viewer: viewer.UserID, ProjectsOff: projectsOff}
}

// Filter narrows the risks tied to records
type Filter struct {
	// Viewer is whose permissions apply, empty for an application admin
	Viewer string
	// ProjectsOff leaves out the risks of projects, on an instance without Projects
	ProjectsOff bool
}

// List gets the risks each of the records is tied to in the link table, whose owner column names the record, that the
// viewer can view, highest score first
func List(ctx context.Context, q Querier, table string, column string, ids []string, filter Filter,
) (map[string][]*thunderdome.RiskRef, error) {
	found := make(map[string][]*thunderdome.RiskRef, len(ids))
	if len(ids) == 0 {
		return found, nil
	}

	rows, err := q.QueryContext(ctx,
		`SELECT l.`+column+`, r.id, r.title, r.likelihood, r.impact, r.closed_at IS NOT NULL,
			COALESCE(r.organization_id::text, ''), COALESCE(r.department_id::text, ''),
			COALESCE(r.team_id::text, ''), COALESCE(r.project_id::text, ''),
			COALESCE(o.name, d.name, t.name, p.name, ''),
			COALESCE(d.organization_id::text, t.organization_id::text, td.organization_id::text, ''),
			COALESCE(t.department_id::text, '')
		FROM thunderdome.`+table+` l
		JOIN thunderdome.risk r ON r.id = l.risk_id
		LEFT JOIN thunderdome.organization o ON o.id = r.organization_id
		LEFT JOIN thunderdome.organization_department d ON d.id = r.department_id
		LEFT JOIN thunderdome.team t ON t.id = r.team_id
		LEFT JOIN thunderdome.organization_department td ON td.id = t.department_id
		LEFT JOIN thunderdome.project p ON p.id = r.project_id
		WHERE l.`+column+` = ANY($1::text[]::uuid[]) AND `+Viewable("$2")+` AND (NOT $3 OR r.project_id IS NULL)
		ORDER BY r.likelihood * r.impact DESC, r.impact DESC, r.created_at, r.id`,
		ids, filter.Viewer, filter.ProjectsOff)
	if err != nil {
		return nil, fmt.Errorf("list linked risks error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var recordID, organizationID, departmentID, teamID, projectID string
		r := &thunderdome.RiskRef{}
		if err := rows.Scan(&recordID, &r.ID, &r.Title, &r.Likelihood, &r.Impact, &r.Closed, &organizationID,
			&departmentID, &teamID, &projectID, &r.Source.Name, &r.Source.OrganizationID, &r.Source.DepartmentID,
		); err != nil {
			return nil, fmt.Errorf("scan linked risk error: %w", err)
		}
		r.Score = r.Likelihood * r.Impact
		r.Band = thunderdome.RiskBand(r.Likelihood, r.Impact)
		switch {
		case projectID != "":
			r.Source.Kind, r.Source.ID = thunderdome.RiskScopeProject, projectID
		case teamID != "":
			r.Source.Kind, r.Source.ID = thunderdome.RiskScopeTeam, teamID
		case departmentID != "":
			r.Source.Kind, r.Source.ID = thunderdome.RiskScopeDepartment, departmentID
		default:
			r.Source.Kind, r.Source.ID = thunderdome.RiskScopeOrganization, organizationID
		}
		found[recordID] = append(found[recordID], r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list linked risks error: %w", err)
	}

	return found, nil
}

// Link ties a risk to a record in the link table. The risk must be one the owner in column holds, the viewer can view
// and, with openOnly, not closed. Tying it again changes nothing.
func Link(ctx context.Context, q Querier, table string, recordColumn string, recordID string, ownerColumn string,
	ownerID string, riskID string, openOnly bool, filter Filter) error {
	result, err := q.ExecContext(ctx, strings.TrimSpace(
		`INSERT INTO thunderdome.`+table+` (`+recordColumn+`, risk_id)
		SELECT $1, r.id FROM thunderdome.risk r
		WHERE r.id = $2 AND `+Holds(ownerColumn, "$3::uuid")+` AND `+Viewable("$4")+`
			AND (NOT $5 OR r.project_id IS NULL) AND (NOT $6 OR r.closed_at IS NULL)
		ON CONFLICT (`+recordColumn+`, risk_id) DO UPDATE SET risk_id = EXCLUDED.risk_id`),
		recordID, riskID, ownerID, filter.Viewer, filter.ProjectsOff, openOnly)
	if err != nil {
		return fmt.Errorf("link risk error: %w", err)
	}
	linked, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("link risk rows affected error: %w", err)
	}
	if linked == 0 {
		return thunderdome.ErrRiskLinkInvalid
	}

	return nil
}

// TieUpdate keeps the open risks named behind an At risk update, held by the owner in ownerColumn, and returns them
func TieUpdate(ctx context.Context, q Querier, table string, updateID string, ownerColumn string, ownerID string,
	riskIDs []string, filter Filter) ([]*thunderdome.RiskRef, error) {
	for _, riskID := range riskIDs {
		if err := Link(ctx, q, table, "update_id", updateID, ownerColumn, ownerID, riskID, true, filter); err != nil {
			return nil, err
		}
	}
	linked, err := List(ctx, q, table, "update_id", []string{updateID}, filter)
	if err != nil {
		return nil, err
	}

	return linked[updateID], nil
}
