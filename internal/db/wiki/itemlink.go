package wiki

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ownerProjects is the condition that a project, queried as `project`, belongs to the owner of the wiki `w` or to
// something within it. Keys are only read as these projects', as other owners may use the same ones.
// OwnerProjects is the condition that a project, queried as `project`, is the owner of the wiki or whatever else
// queried as `w` has owner columns, or belongs to it
const OwnerProjects = ownerProjects

const ownerProjects = `(project.id = w.project_id OR project.team_id = w.team_id
	OR project.department_id = w.department_id OR project.organization_id = w.organization_id
	OR EXISTS (SELECT 1 FROM thunderdome.team t
		LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
		WHERE t.id = project.team_id
			AND (t.department_id = w.department_id OR t.organization_id = w.organization_id
				OR od.organization_id = w.organization_id))
	OR EXISTS (SELECT 1 FROM thunderdome.organization_department od
		WHERE od.id = project.department_id AND od.organization_id = w.organization_id))`

// saveItemLinks keeps which work items a page names by their key. A key two of the owner's projects share names
// neither. The page is saved by then, so a failure is logged rather than returned.
func (s *Service) saveItemLinks(ctx context.Context, pageID string, body string) {
	keys := thunderdome.MentionedItemKeys(body, thunderdome.WikiMaxItemLinks)
	if _, err := s.DB.ExecContext(ctx,
		`WITH named AS (
			SELECT MIN(i.id::text)::uuid AS item_id
			FROM thunderdome.wiki_page p
			JOIN thunderdome.wiki w ON w.id = p.wiki_id
			JOIN thunderdome.project ON `+ownerProjects+`
			JOIN thunderdome.project_item i ON i.project_id = project.id
			WHERE p.id = $1 AND i.item_key = ANY($2::text[])
			GROUP BY i.item_key HAVING COUNT(*) = 1
		), dropped AS (
			DELETE FROM thunderdome.wiki_page_item_link
			WHERE page_id = $1 AND item_id NOT IN (SELECT item_id FROM named)
		)
		INSERT INTO thunderdome.wiki_page_item_link (page_id, item_id)
		SELECT $1, item_id FROM named
		ON CONFLICT DO NOTHING`, pageID, keys,
	); err != nil {
		s.Logger.Ctx(ctx).Error("save wiki item links error", zap.Error(err), zap.String("wiki_page_id", pageID))
	}
}

// LinkedItems gets the work items a page names that the viewer can open. An empty viewer is a global admin.
func (s *Service) LinkedItems(ctx context.Context, pageID string, viewerID string,
) ([]*thunderdome.WikiLinkedItem, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+embedColumns+`
		`+embedTables+`
		JOIN thunderdome.wiki_page_item_link l ON l.item_id = i.id
		JOIN thunderdome.project ON project.id = i.project_id
		WHERE l.page_id = $1 AND `+project.VisibleTo("$2")+`
		ORDER BY i.item_key`, pageID, viewerID)
	if err != nil {
		return nil, fmt.Errorf("get wiki linked items error: %w", err)
	}
	defer rows.Close()

	items := make([]*thunderdome.WikiLinkedItem, 0)
	for rows.Next() {
		found, err := scanEmbedded(rows)
		if err != nil {
			return nil, fmt.Errorf("scan wiki linked item error: %w", err)
		}
		items = append(items, &thunderdome.WikiLinkedItem{
			ID: found.ID, Key: found.Key, Title: found.Title, ProjectID: found.ProjectID, Status: found.Status,
			StatusCategory: found.StatusCategory, StatusKey: found.StatusKey, StatusGlobal: found.StatusGlobal,
			Type: found.Type, TypeKey: found.TypeKey, TypeGlobal: found.TypeGlobal, Priority: found.Priority,
			PriorityKey: found.PriorityKey, PriorityGlobal: found.PriorityGlobal, Assignees: found.Assignees,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get wiki linked items rows error: %w", err)
	}

	return items, nil
}

// ItemPages gets the wiki pages that name a work item of the project, of those the viewer can read. An empty viewer
// is a global admin.
func (s *Service) ItemPages(ctx context.Context, projectID string, itemID string, viewerID string,
) ([]*thunderdome.WikiItemPage, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT wp.id, wp.title, COALESCE(r.project_id::text, ''), COALESCE(r.team_id::text, ''),
			COALESCE(r.department_id::text, tm.department_id::text, ''),
			COALESCE(r.organization_id::text, dep.organization_id::text, tm.organization_id::text,
				tmdep.organization_id::text, '')
		FROM thunderdome.wiki_page_item_link l
		JOIN thunderdome.project_item i ON i.id = l.item_id
		JOIN thunderdome.wiki_page wp ON wp.id = l.page_id AND wp.deleted_at IS NULL
		JOIN thunderdome.wiki r ON r.id = wp.wiki_id
		LEFT JOIN thunderdome.team tm ON tm.id = r.team_id
		LEFT JOIN thunderdome.organization_department dep ON dep.id = r.department_id
		LEFT JOIN thunderdome.organization_department tmdep ON tmdep.id = tm.department_id
		WHERE i.project_id = $1 AND i.id = $2
			AND ($3::text = '' OR `+notification.OwnerReader("NULLIF($3::text, '')::uuid")+`)
			AND `+canAs("wp", false, "NULLIF($3::text, '')::uuid", "FALSE")+`
		ORDER BY wp.title, wp.id`, projectID, itemID, viewerID)
	if err != nil {
		return nil, fmt.Errorf("get item wiki pages error: %w", err)
	}
	defer rows.Close()

	pages := make([]*thunderdome.WikiItemPage, 0)
	for rows.Next() {
		page := &thunderdome.WikiItemPage{}
		if err := rows.Scan(&page.ID, &page.Title, &page.ProjectID, &page.TeamID, &page.DepartmentID,
			&page.OrganizationID); err != nil {
			return nil, fmt.Errorf("scan item wiki page error: %w", err)
		}
		pages = append(pages, page)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get item wiki pages rows error: %w", err)
	}

	// pages that link to it with an address, which the picker writes, name it as well as those with its key
	linking, err := s.pagesLinking(ctx, `('href="[^"]*/projects/' || $3::text || '/items/' || $1::uuid::text || '["#?/]')`,
		itemID, viewerID, projectID)
	if err != nil {
		return nil, err
	}
	for _, page := range linking {
		if !slices.ContainsFunc(pages, func(other *thunderdome.WikiItemPage) bool { return other.ID == page.ID }) {
			pages = append(pages, page)
		}
	}
	slices.SortFunc(pages, func(a, b *thunderdome.WikiItemPage) int {
		return cmp.Or(strings.Compare(a.Title, b.Title), strings.Compare(a.ID, b.ID))
	})

	return pages, nil
}
