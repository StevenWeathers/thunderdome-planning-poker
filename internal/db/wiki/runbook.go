package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/catalog"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// catalogViewer is the viewer of the catalog's services: the reader, or nobody for the system's own work and a global
// admin, who can see all of them
func catalogViewer(ctx context.Context) string {
	access := accessOf(ctx)
	if !access.on {
		return ""
	}

	return access.viewer.UserID
}

// servicePath is the SQL for where a service of the catalog is in the app, for the service queried as cs
const servicePath = `CASE
		WHEN cs.team_id IS NOT NULL THEN '/team/' || cs.team_id
		WHEN cs.department_id IS NOT NULL THEN '/organization/' ||
			(SELECT organization_id FROM thunderdome.organization_department WHERE id = cs.department_id) ||
			'/department/' || cs.department_id
		ELSE '/organization/' || cs.organization_id END || '/services/' || cs.id`

const runbookServiceColumns = `cs.id, cs.name, cs.lifecycle, ` + servicePath

func scanRunbookService(row interface{ Scan(dest ...any) error }) (thunderdome.WikiRunbookService, error) {
	var service thunderdome.WikiRunbookService
	err := row.Scan(&service.ID, &service.Name, &service.Lifecycle, &service.Path)

	return service, err
}

// GetRunbook gets what makes a page a runbook, nil when it isn't one. The services and incidents are those the reader
// can see.
func (s *Service) GetRunbook(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiRunbook, error) {
	runbook := &thunderdome.WikiRunbook{
		Services:  make([]thunderdome.WikiRunbookService, 0),
		Incidents: make([]thunderdome.WikiRunbookIncident, 0),
	}
	err := s.DB.QueryRowContext(ctx,
		`SELECT r.severity, COALESCE(to_char(r.last_tested_on, 'YYYY-MM-DD'), '')
		FROM thunderdome.wiki_runbook r
		JOIN thunderdome.wiki_page p ON p.id = r.page_id AND p.deleted_at IS NULL
		WHERE r.wiki_id = $1 AND r.page_id = $2`, wikiID, pageID,
	).Scan(&runbook.Severity, &runbook.LastTestedOn)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get wiki runbook error: %w", err)
	}

	viewer := catalogViewer(ctx)
	services, err := s.DB.QueryContext(ctx,
		`SELECT `+runbookServiceColumns+` FROM thunderdome.catalog_service_wiki_page l
		JOIN thunderdome.catalog_service cs ON cs.id = l.service_id
		WHERE l.page_id = $1 AND `+catalog.ServiceVisibleTo("cs", "$2")+`
		ORDER BY LOWER(cs.name), cs.id`, pageID, viewer)
	if err != nil {
		return nil, fmt.Errorf("list wiki runbook services error: %w", err)
	}
	defer services.Close()
	for services.Next() {
		service, err := scanRunbookService(services)
		if err != nil {
			return nil, fmt.Errorf("scan wiki runbook service error: %w", err)
		}
		runbook.Services = append(runbook.Services, service)
	}
	if err := services.Err(); err != nil {
		return nil, fmt.Errorf("list wiki runbook services error: %w", err)
	}

	incidents, err := s.DB.QueryContext(ctx,
		`SELECT i.id, i.project_id, COALESCE(i.item_key, ''), i.title, COALESCE(n.severity, 'sev3')
		FROM thunderdome.project_item_incident_runbook u
		JOIN thunderdome.project_item i ON i.id = u.incident_id
		LEFT JOIN thunderdome.project_item_incident n ON n.item_id = i.id
		JOIN thunderdome.project ON project.id = i.project_id
		WHERE u.page_id = $1 AND `+project.VisibleTo("$2")+` AND `+project.Active+`
		ORDER BY COALESCE(n.detected_at, i.created_at) DESC, i.id LIMIT $3`, pageID, viewer, thunderdome.WikiRunbookMaxIncidents)
	if err != nil {
		return nil, fmt.Errorf("list wiki runbook incidents error: %w", err)
	}
	defer incidents.Close()
	for incidents.Next() {
		var incident thunderdome.WikiRunbookIncident
		if err := incidents.Scan(&incident.ItemID, &incident.ProjectID, &incident.Key, &incident.Title,
			&incident.Severity); err != nil {
			return nil, fmt.Errorf("scan wiki runbook incident error: %w", err)
		}
		runbook.Incidents = append(runbook.Incidents, incident)
	}
	if err := incidents.Err(); err != nil {
		return nil, fmt.Errorf("list wiki runbook incidents error: %w", err)
	}

	return runbook, nil
}

// RunbookServices lists the services of the catalog that a runbook of the wiki can be for, which the reader can see:
// those owned by the wiki's team, department or organization, or for a project's wiki those the project is linked to
func (s *Service) RunbookServices(ctx context.Context, wikiID string) ([]thunderdome.WikiRunbookService, error) {
	services := make([]thunderdome.WikiRunbookService, 0)
	if wikiID == "" {
		return services, nil
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+runbookServiceColumns+` FROM thunderdome.wiki w, thunderdome.catalog_service cs
		WHERE w.id = $1 AND `+catalog.ServiceVisibleTo("cs", "$2")+` AND `+runbookCandidate("w", "cs")+`
		ORDER BY LOWER(cs.name), cs.id`, wikiID, catalogViewer(ctx))
	if err != nil {
		return nil, fmt.Errorf("list wiki runbook service choices error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		service, err := scanRunbookService(rows)
		if err != nil {
			return nil, fmt.Errorf("scan wiki runbook service choice error: %w", err)
		}
		services = append(services, service)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki runbook service choices error: %w", err)
	}

	return services, nil
}

// runbookCandidate is the condition that the service queried as svc can be one a runbook of the wiki queried as wk is for
func runbookCandidate(wk string, svc string) string {
	return `((` + wk + `.team_id IS NOT NULL AND ` + svc + `.team_id = ` + wk + `.team_id)
		OR (` + wk + `.department_id IS NOT NULL AND ` + svc + `.department_id = ` + wk + `.department_id)
		OR (` + wk + `.organization_id IS NOT NULL AND ` + svc + `.organization_id = ` + wk + `.organization_id)
		OR (` + wk + `.project_id IS NOT NULL AND EXISTS (SELECT 1 FROM thunderdome.catalog_service_project sp
			WHERE sp.service_id = ` + svc + `.id AND sp.project_id = ` + wk + `.project_id)))`
}

// SetRunbook makes a page a runbook, or changes the runbook it is: the worst incident it is for, the day it was last
// tested and the services it is for. The services must be those the wiki can offer or that it is already for, and
// those the editor can't see are left as they are.
func (s *Service) SetRunbook(ctx context.Context, wikiID string, pageID string, userID string,
	input thunderdome.WikiRunbookInput,
) error {
	if err := input.Normalize(); err != nil {
		return err
	}

	return s.changeTree(ctx, wikiID, func(tx *sql.Tx) error {
		if err := requirePageOn(ctx, tx, wikiID, pageID, true); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.wiki_runbook (page_id, wiki_id, severity, last_tested_on)
			SELECT p.id, p.wiki_id, $3, NULLIF($4, '')::date FROM thunderdome.wiki_page p
			WHERE p.wiki_id = $1 AND p.id = $2 AND p.deleted_at IS NULL
			ON CONFLICT (page_id) DO UPDATE SET severity = EXCLUDED.severity,
				last_tested_on = EXCLUDED.last_tested_on, updated_at = CURRENT_TIMESTAMP`,
			wikiID, pageID, input.Severity, input.LastTestedOn)
		if err != nil {
			return fmt.Errorf("set wiki runbook error: %w", err)
		}
		if count, err := result.RowsAffected(); err != nil || count == 0 {
			return errors.Join(thunderdome.ErrWikiPageNotFound, err)
		}
		if input.ServiceIDs != nil {
			return setRunbookServices(ctx, tx, wikiID, pageID, userID, *input.ServiceIDs)
		}

		return nil
	})
}

func setRunbookServices(ctx context.Context, tx *sql.Tx, wikiID string, pageID string, userID string,
	serviceIDs []string,
) error {
	viewer := catalogViewer(ctx)
	for _, id := range serviceIDs {
		var allowed bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.wiki w, thunderdome.catalog_service cs
				WHERE w.id = $1 AND cs.id = $2 AND `+catalog.ServiceVisibleTo("cs", "$4")+`
					AND (`+runbookCandidate("w", "cs")+` OR EXISTS (SELECT 1 FROM thunderdome.catalog_service_wiki_page l
						WHERE l.service_id = cs.id AND l.page_id = $3)))`,
			wikiID, id, pageID, viewer,
		).Scan(&allowed); err != nil {
			return fmt.Errorf("check wiki runbook service error: %w", err)
		}
		if !allowed {
			return thunderdome.ErrWikiRunbookInvalid
		}
	}

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.catalog_service_wiki_page l USING thunderdome.catalog_service cs
		WHERE cs.id = l.service_id AND l.page_id = $1 AND NOT (l.service_id::text = ANY($2::text[]))
			AND `+catalog.ServiceVisibleTo("cs", "$3"), pageID, serviceIDs, viewer,
	); err != nil {
		return fmt.Errorf("remove wiki runbook services error: %w", err)
	}
	for _, id := range serviceIDs {
		var linked bool
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.catalog_service_wiki_page WHERE service_id = $1 AND page_id = $2),
				(SELECT COUNT(*) FROM thunderdome.catalog_service_wiki_page WHERE service_id = $1)`, id, pageID,
		).Scan(&linked, &count); err != nil {
			return fmt.Errorf("count service wiki pages error: %w", err)
		}
		if linked {
			continue
		}
		if count >= thunderdome.CatalogServiceMaxRelated {
			return thunderdome.ErrWikiRunbookLimitReached
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.catalog_service_wiki_page (service_id, page_id, created_by)
			VALUES ($1, $2, NULLIF($3, '')::uuid) ON CONFLICT DO NOTHING`, id, pageID, userID,
		); err != nil {
			return fmt.Errorf("add wiki runbook service error: %w", err)
		}
	}

	return nil
}

// RemoveRunbook makes a runbook a plain page again. The services it was linked to stay linked, as any page's are.
func (s *Service) RemoveRunbook(ctx context.Context, wikiID string, pageID string) error {
	if err := s.requirePage(ctx, wikiID, pageID, true); err != nil {
		return err
	}
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.wiki_runbook WHERE wiki_id = $1 AND page_id = $2`, wikiID, pageID); err != nil {
		return fmt.Errorf("remove wiki runbook error: %w", err)
	}

	return nil
}

// RunbookList lists the runbooks of the wiki that the reader can open, those not tested the longest first, then by
// title. A query narrows it by service, label and severity, and to those not tested for a number of days, which is the
// report of untested runbooks.
func (s *Service) RunbookList(ctx context.Context, wikiID string, query thunderdome.WikiRunbookQuery,
) ([]*thunderdome.WikiRunbookRow, error) {
	rows := make([]*thunderdome.WikiRunbookRow, 0)
	if wikiID == "" {
		return rows, nil
	}
	if err := query.Normalize(); err != nil {
		return nil, err
	}

	conditions := []string{"r.wiki_id = $1", "p.deleted_at IS NULL"}
	args := []any{wikiID}
	switch {
	case query.ServiceID == thunderdome.WikiRunbookServiceFilterNone:
		conditions = append(conditions,
			`NOT EXISTS (SELECT 1 FROM thunderdome.catalog_service_wiki_page l WHERE l.page_id = p.id)`)
	case query.ServiceID != "":
		args = append(args, query.ServiceID)
		conditions = append(conditions, fmt.Sprintf(`EXISTS (SELECT 1 FROM thunderdome.catalog_service_wiki_page l
			WHERE l.page_id = p.id AND l.service_id = $%d::uuid)`, len(args)))
	}
	if label := strings.TrimSpace(query.Label); label != "" {
		args = append(args, label)
		conditions = append(conditions, fmt.Sprintf(`EXISTS (SELECT 1 FROM thunderdome.wiki_page_label pl
			JOIN thunderdome.wiki_label l ON l.id = pl.label_id
			WHERE pl.page_id = p.id AND lower(l.name) = lower($%d))`, len(args)))
	}
	if query.Severity != "" {
		args = append(args, query.Severity)
		conditions = append(conditions, fmt.Sprintf("r.severity = $%d", len(args)))
	}
	if query.UntestedDays > 0 {
		args = append(args, query.UntestedDays)
		conditions = append(conditions,
			fmt.Sprintf("(r.last_tested_on IS NULL OR r.last_tested_on < CURRENT_DATE - $%d::int)", len(args)))
	}
	visible, visibleArgs := accessOf(ctx).can("p", false, len(args)+1)
	conditions = append(conditions, visible)
	args = append(args, visibleArgs...)
	args = append(args, catalogViewer(ctx), thunderdome.WikiRunbookMaxRows)
	viewerArg, limitArg := len(args)-1, len(args)

	found, err := s.DB.QueryContext(ctx,
		`SELECT p.id, p.title, p.icon, r.severity, COALESCE(to_char(r.last_tested_on, 'YYYY-MM-DD'), ''),
			CASE WHEN r.last_tested_on IS NULL THEN -1 ELSE GREATEST(0, CURRENT_DATE - r.last_tested_on) END,
			`+verificationStatus("p")+`, COALESCE(to_char(p.verified_until, 'YYYY-MM-DD'), ''), COALESCE(ou.name, ''),
			COALESCE((SELECT string_agg(l.name, '`+assigneeSeparator+`' ORDER BY lower(l.name), l.id)
				FROM thunderdome.wiki_page_label pl JOIN thunderdome.wiki_label l ON l.id = pl.label_id
				WHERE pl.page_id = p.id), ''),
			COALESCE((SELECT string_agg(cs.id || '`+assigneeSeparator+`' || cs.name || '`+assigneeSeparator+`' ||
					cs.lifecycle || '`+assigneeSeparator+`' || `+servicePath+`, '`+assigneeSeparator+assigneeSeparator+`'
					ORDER BY lower(cs.name), cs.id)
				FROM thunderdome.catalog_service_wiki_page sl JOIN thunderdome.catalog_service cs ON cs.id = sl.service_id
				WHERE sl.page_id = p.id AND `+catalog.ServiceVisibleTo("cs", fmt.Sprintf("$%d", viewerArg))+`), '')
		FROM thunderdome.wiki_runbook r
		JOIN thunderdome.wiki_page p ON p.id = r.page_id
		LEFT JOIN thunderdome.users ou ON ou.id = COALESCE(p.owner_id, p.created_by)
		WHERE `+strings.Join(conditions, " AND ")+
			fmt.Sprintf(` ORDER BY r.last_tested_on NULLS FIRST, lower(p.title), p.id LIMIT $%d`, limitArg), args...)
	if err != nil {
		return nil, fmt.Errorf("get wiki runbooks error: %w", err)
	}
	defer found.Close()

	for found.Next() {
		row := &thunderdome.WikiRunbookRow{}
		var labels, services string
		if err := found.Scan(&row.PageID, &row.Title, &row.Icon, &row.Severity, &row.LastTestedOn, &row.TestedDays,
			&row.Verification, &row.VerifiedUntil, &row.OwnerName, &labels, &services); err != nil {
			return nil, fmt.Errorf("scan wiki runbook row error: %w", err)
		}
		row.Labels = make([]string, 0)
		if labels != "" {
			row.Labels = strings.Split(labels, assigneeSeparator)
		}
		row.Services = make([]thunderdome.WikiRunbookService, 0)
		if services != "" {
			for entry := range strings.SplitSeq(services, assigneeSeparator+assigneeSeparator) {
				parts := strings.Split(entry, assigneeSeparator)
				if len(parts) != 4 {
					continue
				}
				row.Services = append(row.Services, thunderdome.WikiRunbookService{
					ID: parts[0], Name: parts[1], Lifecycle: parts[2], Path: parts[3],
				})
			}
		}
		rows = append(rows, row)
	}
	if err := found.Err(); err != nil {
		return nil, fmt.Errorf("get wiki runbook rows error: %w", err)
	}
	return rows, nil
}
