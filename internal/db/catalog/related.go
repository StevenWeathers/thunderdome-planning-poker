package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// viewerUser is the viewer as an SQL expression for a user, null for a global admin who can open everything
func viewerUser(param string) string {
	return `NULLIF(` + param + `::text, '')::uuid`
}

// kind is how a service is linked to one kind of thing: the table that holds the links, the column of what is linked,
// and what the thing is found by
type kind struct {
	table  string
	column string
	// candidates and check are the SQL over what a service may be linked to in an owner, where $1 is the owner's ID and
	// $2 the viewer's, empty for a global admin. check is the condition of one thing, which ends with its ID.
	candidates string
	// listed is the SQL over what is linked, which is shown to those who can open it, where $1 is the service's ID and
	// $2 the viewer's
	listed string
}

// the first three columns are always the thing's ID, its title and its key, then what else is worth saying of it
func kindOf(name string, column string) (kind, error) {
	owner := project.OwnerProjects(column, "$1::uuid")
	open := project.OpenTo("$2") + ` AND ` + project.Active
	visible := project.VisibleTo("$2")

	switch name {
	case thunderdome.CatalogRelatedProjects:
		return kind{
			table:  "catalog_service_project",
			column: "project_id",
			candidates: `SELECT project.id, project.name, '', '', project.id::text, '' FROM thunderdome.project
				WHERE ` + owner + ` AND ` + open + ` AND ($3::text = '' OR strpos(lower(project.name), $3::text) > 0)`,
			listed: `SELECT project.id, project.name, '', '', project.id::text, '' FROM thunderdome.catalog_service_project l
				JOIN thunderdome.project ON project.id = l.project_id
				WHERE l.service_id = $1 AND ` + visible + ` AND ` + project.Active + ` ORDER BY LOWER(project.name)`,
		}, nil
	case thunderdome.CatalogRelatedWikiPages:
		readable := access.Can("wp", false, viewerUser("$2"), "FALSE")

		return kind{
			table:  "catalog_service_wiki_page",
			column: "page_id",
			candidates: `SELECT wp.id, wp.title, '', COALESCE(project.name, ''), COALESCE(project.id::text, ''),
					` + wikiOwner + `
				FROM thunderdome.wiki_page wp JOIN thunderdome.wiki w ON w.id = wp.wiki_id
				LEFT JOIN thunderdome.project ON project.id = w.project_id
				WHERE wp.deleted_at IS NULL AND (w.` + column + ` = $1::uuid
					OR (project.id IS NOT NULL AND ` + owner + ` AND ` + open + `))
				AND ` + readable + ` AND ($3::text = '' OR strpos(lower(wp.title), $3::text) > 0)`,
			listed: `SELECT wp.id, wp.title, '', COALESCE(project.name, ''), COALESCE(project.id::text, ''),
					` + wikiOwner + `
				FROM thunderdome.catalog_service_wiki_page l
				JOIN thunderdome.wiki_page wp ON wp.id = l.page_id
				JOIN thunderdome.wiki w ON w.id = wp.wiki_id
				LEFT JOIN thunderdome.project ON project.id = w.project_id
				WHERE l.service_id = $1 AND wp.deleted_at IS NULL AND (project.id IS NULL OR (` + visible + `))
				AND ` + readable + ` ORDER BY LOWER(wp.title)`,
		}, nil
	case thunderdome.CatalogRelatedItems:
		return kind{
			table:  "catalog_service_item",
			column: "item_id",
			candidates: `SELECT i.id, i.title, COALESCE(i.item_key, ''), project.name, project.id::text, ''
				FROM thunderdome.project_item i JOIN thunderdome.project ON project.id = i.project_id
				WHERE ` + owner + ` AND ` + open + ` AND ($3::text = '' OR strpos(lower(i.item_key), $3::text) > 0
					OR strpos(lower(i.title), $3::text) > 0)`,
			listed: `SELECT i.id, i.title, COALESCE(i.item_key, ''), project.name, project.id::text, ''
				FROM thunderdome.catalog_service_item l JOIN thunderdome.project_item i ON i.id = l.item_id
				JOIN thunderdome.project ON project.id = i.project_id
				WHERE l.service_id = $1 AND ` + visible + ` AND ` + project.Active + ` ORDER BY i.item_key, i.id`,
		}, nil
	case thunderdome.CatalogRelatedReleases:
		return kind{
			table:  "catalog_service_release",
			column: "release_id",
			candidates: `SELECT rel.id, rel.name, '', project.name, project.id::text, ''
				FROM thunderdome.project_release rel JOIN thunderdome.project ON project.id = rel.project_id
				WHERE ` + owner + ` AND ` + open + ` AND ($3::text = '' OR strpos(lower(rel.name), $3::text) > 0)`,
			listed: `SELECT rel.id, rel.name, '', project.name, project.id::text, ''
				FROM thunderdome.catalog_service_release l JOIN thunderdome.project_release rel ON rel.id = l.release_id
				JOIN thunderdome.project ON project.id = rel.project_id
				WHERE l.service_id = $1 AND ` + visible + ` AND ` + project.Active + ` ORDER BY LOWER(rel.name)`,
		}, nil
	}

	return kind{}, thunderdome.ErrCatalogRelatedInvalid
}

// WikiOwnerPath is the SQL for where a wiki page's wiki is, as the part of the address before /wiki, for a wiki w
const WikiOwnerPath = wikiOwner

// wikiOwner is WikiOwnerPath
const wikiOwner = `CASE
		WHEN w.project_id IS NOT NULL THEN '/projects/' || w.project_id
		WHEN w.team_id IS NOT NULL THEN '/team/' || w.team_id
		WHEN w.department_id IS NOT NULL THEN '/organization/' ||
			(SELECT organization_id FROM thunderdome.organization_department WHERE id = w.department_id) ||
			'/department/' || w.department_id
		ELSE '/organization/' || w.organization_id END`

func scanRelated(rows *sql.Rows) (*thunderdome.CatalogRelated, error) {
	related := &thunderdome.CatalogRelated{}
	if err := rows.Scan(&related.ID, &related.Title, &related.Key, &related.Detail, &related.ProjectID,
		&related.WikiOwner); err != nil {
		return nil, err
	}

	return related, nil
}

// GetService gets a service with what it depends on, is used by and is linked to, as far as the viewer can open it
func (s *Service) GetService(ctx context.Context, scope thunderdome.CatalogScope, serviceID string,
	viewer thunderdome.ItemViewer,
) (*thunderdome.CatalogServiceDetail, error) {
	column, _, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	service, err := s.getService(ctx, scope, serviceID)
	if err != nil {
		return nil, err
	}
	detail := &thunderdome.CatalogServiceDetail{
		CatalogService: *service,
		Links:          make([]thunderdome.CatalogLink, 0),
		Projects:       make([]thunderdome.CatalogRelated, 0),
		WikiPages:      make([]thunderdome.CatalogRelated, 0),
		Runbooks:       make([]thunderdome.CatalogRunbook, 0),
		Items:          make([]thunderdome.CatalogRelated, 0),
		Releases:       make([]thunderdome.CatalogRelated, 0),
	}

	linkRows, err := s.DB.QueryContext(ctx,
		`SELECT kind, name, url FROM thunderdome.catalog_service_link WHERE service_id = $1 ORDER BY position`, serviceID)
	if err != nil {
		return nil, fmt.Errorf("list catalog service links error: %w", err)
	}
	defer linkRows.Close()
	for linkRows.Next() {
		var link thunderdome.CatalogLink
		if err := linkRows.Scan(&link.Kind, &link.Name, &link.URL); err != nil {
			return nil, fmt.Errorf("scan catalog service link error: %w", err)
		}
		detail.Links = append(detail.Links, link)
	}
	if err := linkRows.Err(); err != nil {
		return nil, fmt.Errorf("list catalog service links error: %w", err)
	}

	if detail.DependsOn, err = s.refs(ctx, serviceID, true); err != nil {
		return nil, err
	}
	if detail.UsedBy, err = s.refs(ctx, serviceID, false); err != nil {
		return nil, err
	}

	for name, into := range map[string]*[]thunderdome.CatalogRelated{
		thunderdome.CatalogRelatedProjects:  &detail.Projects,
		thunderdome.CatalogRelatedWikiPages: &detail.WikiPages,
		thunderdome.CatalogRelatedItems:     &detail.Items,
		thunderdome.CatalogRelatedReleases:  &detail.Releases,
	} {
		listed, err := s.listRelated(ctx, column, name, serviceID, viewer)
		if err != nil {
			return nil, err
		}
		*into = listed
	}

	runbooks, err := s.listRunbooks(ctx, serviceID, viewer)
	if err != nil {
		return nil, err
	}
	detail.Runbooks = runbooks

	return detail, nil
}

// listRunbooks gets the linked wiki pages that are runbooks, which the viewer can read, the ones not tested the longest first
func (s *Service) listRunbooks(ctx context.Context, serviceID string, viewer thunderdome.ItemViewer,
) ([]thunderdome.CatalogRunbook, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT wp.id, wp.title, r.severity, COALESCE(to_char(r.last_tested_on, 'YYYY-MM-DD'), ''),
			`+access.VerificationStatus("wp")+`, `+wikiOwner+`
		FROM thunderdome.catalog_service_wiki_page l
		JOIN thunderdome.wiki_runbook r ON r.page_id = l.page_id
		JOIN thunderdome.wiki_page wp ON wp.id = l.page_id AND wp.deleted_at IS NULL
		JOIN thunderdome.wiki w ON w.id = wp.wiki_id
		LEFT JOIN thunderdome.project ON project.id = w.project_id
		WHERE l.service_id = $1 AND (project.id IS NULL OR (`+project.VisibleTo("$2")+`))
			AND `+access.Can("wp", false, viewerUser("$2"), "FALSE")+`
		ORDER BY r.last_tested_on NULLS FIRST, LOWER(wp.title), wp.id`, serviceID, viewerParam(viewer))
	if err != nil {
		return nil, fmt.Errorf("list catalog service runbooks error: %w", err)
	}
	defer rows.Close()

	runbooks := make([]thunderdome.CatalogRunbook, 0)
	for rows.Next() {
		var runbook thunderdome.CatalogRunbook
		if err := rows.Scan(&runbook.ID, &runbook.Title, &runbook.Severity, &runbook.LastTestedOn, &runbook.Verification,
			&runbook.WikiOwner); err != nil {
			return nil, fmt.Errorf("scan catalog service runbook error: %w", err)
		}
		runbooks = append(runbooks, runbook)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list catalog service runbooks error: %w", err)
	}

	return runbooks, nil
}

func (s *Service) listRelated(ctx context.Context, column string, name string, serviceID string,
	viewer thunderdome.ItemViewer,
) ([]thunderdome.CatalogRelated, error) {
	k, err := kindOf(name, column)
	if err != nil {
		return nil, err
	}
	// the query names the owner as $1 for what can be linked, and the service for what is
	rows, err := s.DB.QueryContext(ctx, k.listed, serviceID, viewerParam(viewer))
	if err != nil {
		return nil, fmt.Errorf("list catalog service %s error: %w", name, err)
	}
	defer rows.Close()

	listed := make([]thunderdome.CatalogRelated, 0)
	for rows.Next() {
		related, err := scanRelated(rows)
		if err != nil {
			return nil, fmt.Errorf("scan catalog service %s error: %w", name, err)
		}
		listed = append(listed, *related)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list catalog service %s error: %w", name, err)
	}

	return listed, nil
}

// refs are the services the service depends on, or those that depend on it
func (s *Service) refs(ctx context.Context, serviceID string, dependsOn bool) ([]thunderdome.CatalogServiceRef, error) {
	own, other := "service_id", "depends_on_id"
	if !dependsOn {
		own, other = other, own
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT o.id, o.name, o.lifecycle FROM thunderdome.catalog_service_dependency d
		JOIN thunderdome.catalog_service o ON o.id = d.`+other+`
		WHERE d.`+own+` = $1 ORDER BY LOWER(o.name), o.id`, serviceID)
	if err != nil {
		return nil, fmt.Errorf("list catalog service dependencies error: %w", err)
	}
	defer rows.Close()

	refs := make([]thunderdome.CatalogServiceRef, 0)
	for rows.Next() {
		var ref thunderdome.CatalogServiceRef
		if err := rows.Scan(&ref.ID, &ref.Name, &ref.Lifecycle); err != nil {
			return nil, fmt.Errorf("scan catalog service dependency error: %w", err)
		}
		refs = append(refs, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list catalog service dependencies error: %w", err)
	}

	return refs, nil
}

// ListCandidates finds what a service may be linked to that isn't yet: of the kind, in what the owner has, and that the
// viewer can open
func (s *Service) ListCandidates(ctx context.Context, scope thunderdome.CatalogScope, serviceID string,
	viewer thunderdome.ItemViewer, name string, text string,
) ([]thunderdome.CatalogRelated, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	k, err := kindOf(name, column)
	if err != nil {
		return nil, err
	}
	if _, err := s.getService(ctx, scope, serviceID); err != nil {
		return nil, err
	}
	text = strings.ToLower(strings.TrimSpace(strings.ToValidUTF8(text, "")))
	if len([]rune(text)) > thunderdome.CatalogSearchMaxLength {
		return nil, thunderdome.ErrCatalogRelatedInvalid
	}

	query := `SELECT c.id, c.title, c.key, c.detail, c.project_id, c.wiki_owner FROM (` + k.candidates +
		`) AS c(id, title, key, detail, project_id, wiki_owner)
		WHERE NOT EXISTS (SELECT 1 FROM thunderdome.` + k.table + ` l WHERE l.service_id = $4 AND l.` + k.column + ` = c.id)
		ORDER BY LOWER(c.title), c.id LIMIT ` + fmt.Sprint(thunderdome.CatalogCandidatesLimit)
	rows, err := s.DB.QueryContext(ctx, query, ownerID, viewerParam(viewer), text, serviceID)
	if err != nil {
		return nil, fmt.Errorf("list catalog service candidates error: %w", err)
	}
	defer rows.Close()

	candidates := make([]thunderdome.CatalogRelated, 0)
	for rows.Next() {
		related, err := scanRelated(rows)
		if err != nil {
			return nil, fmt.Errorf("scan catalog service candidate error: %w", err)
		}
		candidates = append(candidates, *related)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list catalog service candidates error: %w", err)
	}

	return candidates, nil
}

// AddRelated links a service to a project, wiki page, work item or release the viewer can open and the owner has
func (s *Service) AddRelated(ctx context.Context, scope thunderdome.CatalogScope, serviceID string, userID string,
	viewer thunderdome.ItemViewer, name string, targetID string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	k, err := kindOf(name, column)
	if err != nil {
		return err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("add catalog service %s error: %w", name, err)
	}
	defer func() { _ = tx.Rollback() }()

	// the service row is locked so that the limit holds for requests at the same time
	var locked string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.catalog_service WHERE `+column+` = $1 AND id = $2 FOR UPDATE`, ownerID, serviceID,
	).Scan(&locked); errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrCatalogServiceNotFound
	} else if err != nil {
		return fmt.Errorf("add catalog service %s error: %w", name, err)
	}

	query := `SELECT EXISTS (SELECT 1 FROM (` + k.candidates +
		`) AS c(id, title, key, detail, project_id, wiki_owner) WHERE c.id = $4)`
	var allowed bool
	if err := tx.QueryRowContext(ctx, query, ownerID, viewerParam(viewer), "", targetID).Scan(&allowed); err != nil {
		return fmt.Errorf("check catalog service %s error: %w", name, err)
	}
	if !allowed {
		return thunderdome.ErrCatalogRelatedInvalid
	}

	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.`+k.table+` WHERE service_id = $1`, serviceID).Scan(&count); err != nil {
		return fmt.Errorf("count catalog service %s error: %w", name, err)
	}
	if count >= thunderdome.CatalogServiceMaxRelated {
		return thunderdome.ErrCatalogRelatedFull
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.`+k.table+` (service_id, `+k.column+`, created_by) VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING`, serviceID, targetID, userID); err != nil {
		return fmt.Errorf("add catalog service %s error: %w", name, err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.catalog_service SET updated_at = NOW() WHERE id = $1`, serviceID); err != nil {
		return fmt.Errorf("add catalog service %s error: %w", name, err)
	}

	return tx.Commit()
}

// RemoveRelated takes a project, wiki page, work item or release off a service
func (s *Service) RemoveRelated(ctx context.Context, scope thunderdome.CatalogScope, serviceID string, name string,
	targetID string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	k, err := kindOf(name, column)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.`+k.table+` l USING thunderdome.catalog_service s
		WHERE s.id = l.service_id AND s.`+column+` = $1 AND l.service_id = $2 AND l.`+k.column+` = $3`,
		ownerID, serviceID, targetID)
	if err != nil {
		return fmt.Errorf("remove catalog service %s error: %w", name, err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrCatalogServiceNotFound, err)
	}

	return nil
}

// ServiceVisibleTo is the condition that the viewer, an SQL expression giving their ID or an empty text for a global
// admin, is in the owner of the service queried as the alias
func ServiceVisibleTo(alias string, viewer string) string {
	s := alias
	member := `NULLIF(` + viewer + `::text, '')::uuid`

	return `(` + viewer + `::text = '' OR EXISTS (
			SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.team_id = ` + s + `.team_id AND tu.user_id = ` + member + `)
		OR EXISTS (SELECT 1 FROM thunderdome.active_department_user du WHERE du.user_id = ` + member + `
			AND (du.department_id = ` + s + `.department_id
				OR (du.role = 'ADMIN' AND du.department_id = (SELECT department_id FROM thunderdome.team WHERE id = ` + s + `.team_id))))
		OR EXISTS (SELECT 1 FROM thunderdome.active_organization_user ou WHERE ou.user_id = ` + member + `
			AND (ou.organization_id = ` + s + `.organization_id
				OR (ou.role = 'ADMIN' AND ou.organization_id = COALESCE(
					(SELECT COALESCE(t.organization_id, od.organization_id) FROM thunderdome.team t
						LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id WHERE t.id = ` + s + `.team_id),
					(SELECT organization_id FROM thunderdome.organization_department WHERE id = ` + s + `.department_id))))))`
}

// ListProjectServices gets the services that a project is linked to, those whose owner the viewer is in, which is all
// of them for a global admin
func (s *Service) ListProjectServices(ctx context.Context, projectID string, viewer thunderdome.ItemViewer,
) ([]*thunderdome.CatalogService, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+serviceColumns+` FROM `+serviceFrom+`
		JOIN thunderdome.catalog_service_project sp ON sp.service_id = s.id
		WHERE sp.project_id = $1 AND `+ServiceVisibleTo("s", "$2")+`
		ORDER BY LOWER(s.name), s.id`, projectID, viewerParam(viewer))
	if err != nil {
		return nil, fmt.Errorf("list project catalog services error: %w", err)
	}
	defer rows.Close()

	services := make([]*thunderdome.CatalogService, 0)
	for rows.Next() {
		service, err := scanService(rows)
		if err != nil {
			return nil, fmt.Errorf("scan project catalog service error: %w", err)
		}
		services = append(services, service)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list project catalog services error: %w", err)
	}

	return services, nil
}
