package risk

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// linkSearchMax is how many work items a search for one to link gives
const linkSearchMax = 50

// heldProjects is the condition over thunderdome.project that what owns the risk column, with the ID `owner`, holds or
// takes part in it
func heldProjects(column string, owner string) string {
	if column == "project_id" {
		return `project.id = ` + owner
	}

	return project.OwnerProjects(column, owner)
}

// viewerParam is the viewer as project.VisibleTo takes them, empty for an application admin, who can open everything
func viewerParam(actor thunderdome.RiskActor) string {
	if actor.Global {
		return ""
	}

	return actor.UserID
}

// linkable selects from the work items the scope's risks may link for the viewer $2, $1 being the scope's ID: the
// unarchived ones of the projects it holds that the viewer can open
func linkable(column string) string {
	return ` FROM thunderdome.project_item i
		JOIN thunderdome.project ON project.id = i.project_id
		WHERE i.archived_at IS NULL AND ` + project.Active + ` AND ` + heldProjects(column, "$1") + `
			AND ` + project.VisibleTo("$2")
}

// ListRiskItems gets the work items a risk links that the actor can open, and how many more it links
func (s *Service) ListRiskItems(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string) (*thunderdome.RiskItems, error) {
	r, err := s.GetRisk(ctx, scope, actor, riskID)
	if err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT i.id, COALESCE(i.item_key, ''), i.title, project.name, project.id,
			`+project.VisibleTo("$2")+`
		FROM thunderdome.risk_item ri
		JOIN thunderdome.project_item i ON i.id = ri.item_id
		JOIN thunderdome.project ON project.id = i.project_id
		WHERE ri.risk_id = $1
		ORDER BY i.item_key, i.id`,
		riskID, viewerParam(actor))
	if err != nil {
		return nil, fmt.Errorf("list risk items error: %w", err)
	}
	defer rows.Close()

	links := &thunderdome.RiskItems{Items: make([]*thunderdome.RiskItem, 0), CanLink: r.CanEdit}
	for rows.Next() {
		i := &thunderdome.RiskItem{}
		var visible bool
		if err := rows.Scan(&i.ID, &i.Key, &i.Title, &i.Project, &i.ProjectID, &visible); err != nil {
			return nil, fmt.Errorf("scan risk item error: %w", err)
		}
		if !visible {
			links.HiddenCount++
			continue
		}
		links.Items = append(links.Items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list risk items error: %w", err)
	}

	return links, nil
}

// ListRiskItemCandidates searches the work items the actor may link to a risk, by key or title
func (s *Service) ListRiskItemCandidates(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, search string) ([]*thunderdome.RiskItem, error) {
	r, err := s.GetRisk(ctx, scope, actor, riskID)
	if err != nil {
		return nil, err
	}
	if !r.CanEdit {
		return nil, thunderdome.ErrRiskForbidden
	}
	column, scopeID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	search = strings.TrimSpace(strings.ToValidUTF8(search, ""))
	if len([]rune(search)) > thunderdome.RiskTitleMaxLength {
		return nil, thunderdome.ErrRiskItemInvalid
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT i.id, COALESCE(i.item_key, ''), i.title, project.name, project.id`+linkable(column)+`
			AND ($3 = '' OR strpos(lower(i.title), lower($3)) > 0 OR strpos(lower(i.item_key), lower($3)) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.risk_item ri WHERE ri.risk_id = $4 AND ri.item_id = i.id)
		ORDER BY lower(i.title), i.id LIMIT $5`,
		scopeID, viewerParam(actor), search, riskID, linkSearchMax)
	if err != nil {
		return nil, fmt.Errorf("list risk item candidates error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.RiskItem, 0)
	for rows.Next() {
		i := &thunderdome.RiskItem{}
		if err := rows.Scan(&i.ID, &i.Key, &i.Title, &i.Project, &i.ProjectID); err != nil {
			return nil, fmt.Errorf("scan risk item candidate error: %w", err)
		}
		found = append(found, i)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list risk item candidates error: %w", err)
	}

	return found, nil
}

// LinkRiskItem links a work item to a risk. Linking it again changes nothing.
func (s *Service) LinkRiskItem(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, itemID string) error {
	return s.change(ctx, scope, actor, riskID, func(tx *sql.Tx, r *thunderdome.Risk) error {
		if !r.CanEdit {
			return thunderdome.ErrRiskForbidden
		}
		column, scopeID, err := scopeColumn(scope)
		if err != nil {
			return err
		}
		var found string
		err = tx.QueryRowContext(ctx, `SELECT i.id`+linkable(column)+` AND i.id = $3`,
			scopeID, viewerParam(actor), itemID).Scan(&found)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrRiskItemInvalid
		}
		if err != nil {
			return fmt.Errorf("check risk item error: %w", err)
		}
		var linked int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.risk_item WHERE risk_id = $1 AND item_id <> $2`, r.ID, found,
		).Scan(&linked); err != nil {
			return fmt.Errorf("count risk items error: %w", err)
		}
		if linked >= thunderdome.RiskItemsMax {
			return thunderdome.ErrRiskLimitReached
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.risk_item (risk_id, item_id, created_by) VALUES ($1, $2, $3)
			ON CONFLICT DO NOTHING`, r.ID, found, actor.UserID,
		); err != nil {
			return fmt.Errorf("link risk item error: %w", err)
		}

		return nil
	})
}

// UnlinkRiskItem removes a work item from a risk
func (s *Service) UnlinkRiskItem(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, itemID string) error {
	return s.change(ctx, scope, actor, riskID, func(tx *sql.Tx, r *thunderdome.Risk) error {
		if !r.CanEdit {
			return thunderdome.ErrRiskForbidden
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.risk_item WHERE risk_id = $1 AND item_id = $2`, r.ID, itemID,
		); err != nil {
			return fmt.Errorf("unlink risk item error: %w", err)
		}

		return nil
	})
}

// ListItemRisks gets the risks a project's work item reduces that the actor can read, highest score first
func (s *Service) ListItemRisks(ctx context.Context, projectID string, itemID string, actor thunderdome.RiskActor,
) ([]*thunderdome.Risk, error) {
	rows, err := s.DB.QueryContext(ctx,
		selectRisks()+` WHERE EXISTS (SELECT 1 FROM thunderdome.risk_item ri
				JOIN thunderdome.project_item i ON i.id = ri.item_id
				WHERE ri.risk_id = r.id AND i.id = $1 AND i.project_id = $2)
			AND `+readable()+`
		ORDER BY r.closed_at IS NOT NULL, r.likelihood * r.impact DESC, r.impact DESC, r.created_at, r.id`,
		itemID, projectID, viewerParam(actor))
	if err != nil {
		return nil, fmt.Errorf("list item risks error: %w", err)
	}
	defer rows.Close()

	risks := make([]*thunderdome.Risk, 0)
	for rows.Next() {
		// listed outside its register, so nothing is offered to change it
		r, err := scanRisk(rows, thunderdome.RiskScope{}, actor)
		if err != nil {
			return nil, fmt.Errorf("scan item risk error: %w", err)
		}
		risks = append(risks, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item risks error: %w", err)
	}

	return risks, nil
}

// disallowedLinks is the condition over the work items `i` that what owns the risk column, with the ID $2, may not link
func disallowedLinks(column string) string {
	return `i.project_id NOT IN (SELECT project.id FROM thunderdome.project WHERE ` + heldProjects(column, "$2") + `)`
}

// removeDisallowedLinks unlinks the work items that the risk may not link where it has moved to
func removeDisallowedLinks(ctx context.Context, tx *sql.Tx, riskID string, column string, ownerID string) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.risk_item ri USING thunderdome.project_item i
		WHERE ri.risk_id = $1 AND i.id = ri.item_id AND `+disallowedLinks(column),
		riskID, ownerID,
	); err != nil {
		return fmt.Errorf("remove risk links error: %w", err)
	}

	return nil
}

// countRemovedLinks sets on each target how many linked work items moving the risk there would remove
func (s *Service) countRemovedLinks(ctx context.Context, riskID string, targets []*thunderdome.RiskSource) error {
	var linked bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.risk_item WHERE risk_id = $1)`, riskID,
	).Scan(&linked); err != nil {
		return fmt.Errorf("check risk links error: %w", err)
	}
	if !linked {
		return nil
	}
	for _, t := range targets {
		if err := s.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.risk_item ri JOIN thunderdome.project_item i ON i.id = ri.item_id
			WHERE ri.risk_id = $1 AND `+disallowedLinks(t.Kind+"_id"),
			riskID, t.ID,
		).Scan(&t.LinksRemoved); err != nil {
			return fmt.Errorf("count removed risk links error: %w", err)
		}
	}

	return nil
}

// readable is the condition over `r` that the user $3 can read the risk, empty being an application admin
func readable() string {
	departmentOrg := `(SELECT organization_id FROM thunderdome.organization_department WHERE id = r.department_id)`
	teamDepartment := `(SELECT department_id FROM thunderdome.team WHERE id = r.team_id)`
	teamOrg := `(SELECT COALESCE(t.organization_id, od.organization_id) FROM thunderdome.team t
		LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id WHERE t.id = r.team_id)`
	anyRole := func(table string, column string, id string) string {
		return `EXISTS (SELECT 1 FROM thunderdome.` + table + ` x
			WHERE x.` + column + ` = ` + id + ` AND x.user_id = {user})`
	}

	return strings.ReplaceAll(`($3::text = '' OR CASE
		WHEN r.organization_id IS NOT NULL THEN `+
		anyRole("active_organization_user", "organization_id", "r.organization_id")+`
		WHEN r.department_id IS NOT NULL THEN `+
		anyRole("active_department_user", "department_id", "r.department_id")+` OR `+orgAdmin(departmentOrg)+`
		WHEN r.team_id IS NOT NULL THEN `+anyRole("active_team_user", "team_id", "r.team_id")+`
			OR `+departmentAdmin(teamDepartment)+` OR `+orgAdmin(teamOrg)+`
		ELSE r.project_id IN (SELECT project.id FROM thunderdome.project
			WHERE project.id = r.project_id AND `+project.VisibleTo("$3")+`)
		END)`, "{user}", "NULLIF($3::text, '')::uuid")
}
