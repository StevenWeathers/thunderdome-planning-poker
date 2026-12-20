package wiki

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// sessionReader is the condition that the viewer, an SQL expression that is empty for a global admin, may open a
// retro, storyboard or Planning Poker game queried as `e`, which is by being in it, owning it or running it, or being on its
// team. A storyboard or game without a join code is open to anyone, as it is to those who follow its address. One
// with a join code is closed to those disabled where it belongs.
func sessionReader(kind string, viewer string) string {
	user := "NULLIF(" + viewer + "::text, '')::uuid"
	table, joined, open := kind, kind+"_user", ""
	if kind != "retro" {
		open = "COALESCE(e.join_code, '') = '' OR "
	}

	return `(` + viewer + `::text = '' OR ` + open + `(NOT (COALESCE(e.join_code, '') <> ''
			AND ` + db.SessionDisabled(kind, "e", user) + `) AND (e.owner_id = ` + user + `
		OR EXISTS (SELECT 1 FROM thunderdome.` + joined + ` j WHERE j.` + table + `_id = e.id AND j.user_id = ` + user + `)
		OR EXISTS (SELECT 1 FROM thunderdome.` + kind + `_facilitator f WHERE f.` + table + `_id = e.id AND f.user_id = ` + user + `)
		OR EXISTS (SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.team_id = e.team_id AND tu.user_id = ` + user + `)
		OR COALESCE(` + db.TeamAdminCondition("e.team_id", user) + `, FALSE))))`
}

// sessionTables are the tables of the kinds of session, which are the retros, storyboards and Planning Poker games
var sessionTables = map[string]string{
	thunderdome.WikiLinkRetro:      "retro",
	thunderdome.WikiLinkStoryboard: "storyboard",
	thunderdome.WikiLinkGame:       "poker",
}

// linkFound is what is known of a target, which is whether the viewer can open it and, if so, its title
type linkFound struct {
	title string
	open  bool
}

// ResolveLinks tells how each link reads to the viewer, which is open with the target's title, restricted without
// it, or deleted when there is nothing there. An empty viewer is a global admin.
func (s *Service) ResolveLinks(ctx context.Context, refs []thunderdome.WikiLinkRef, viewerID string,
) ([]*thunderdome.WikiResolvedLink, error) {
	ids := make(map[string][]string)
	for _, ref := range refs {
		ids[ref.Kind] = append(ids[ref.Kind], ref.ID)
	}
	// found maps a kind and ID to the title when the viewer can open it, and to nothing when it is only there
	found := make(map[string]map[string]linkFound, len(ids))
	for kind, list := range ids {
		var err error
		if found[kind], err = s.findLinked(ctx, kind, list, viewerID); err != nil {
			return nil, err
		}
	}

	links := make([]*thunderdome.WikiResolvedLink, 0, len(refs))
	for _, ref := range refs {
		link := &thunderdome.WikiResolvedLink{WikiLinkRef: ref, State: thunderdome.WikiLinkDeleted}
		if there, ok := found[ref.Kind][ref.ID]; ok {
			link.State = thunderdome.WikiLinkRestricted
			if there.open {
				link.State, link.Title = thunderdome.WikiLinkOK, there.title
			}
		}
		links = append(links, link)
	}

	return links, nil
}

// findLinked looks up the targets of a kind that exist, with the title of those the viewer can open. A page in the
// trash isn't there.
func (s *Service) findLinked(ctx context.Context, kind string, ids []string, viewerID string,
) (map[string]linkFound, error) {
	found := make(map[string]linkFound, len(ids))
	var exists, readable string
	args := []any{ids}
	switch kind {
	case thunderdome.WikiLinkPage:
		exists = `SELECT wp.id, '' FROM thunderdome.wiki_page wp WHERE wp.id = ANY($1::uuid[]) AND wp.deleted_at IS NULL`
		readable = `SELECT wp.id, wp.title ` + readablePages("$2") + ` AND wp.id = ANY($1::uuid[])`
	case thunderdome.WikiLinkItem:
		exists = `SELECT i.id, '' FROM thunderdome.project_item i WHERE i.id = ANY($1::uuid[])`
		readable = `SELECT i.id, i.item_key || ' ' || i.title FROM thunderdome.project_item i
			JOIN thunderdome.project ON project.id = i.project_id
			WHERE i.id = ANY($1::uuid[]) AND ` + project.OpenTo("$2")
	default:
		table, ok := sessionTables[kind]
		if !ok {
			return found, nil
		}
		exists = `SELECT e.id, '' FROM thunderdome.` + table + ` e WHERE e.id = ANY($1::uuid[])`
		readable = `SELECT e.id, COALESCE(e.name, '') FROM thunderdome.` + table + ` e
			WHERE e.id = ANY($1::uuid[]) AND ` + sessionReader(table, "$2")
	}

	if err := s.scanLinked(ctx, exists, args, false, found); err != nil {
		return nil, fmt.Errorf("find wiki linked %s error: %w", kind, err)
	}
	if err := s.scanLinked(ctx, readable, append(args, viewerID), true, found); err != nil {
		return nil, fmt.Errorf("find wiki readable %s error: %w", kind, err)
	}

	return found, nil
}

// scanLinked puts the rows of an ID and a title into found, as targets that can be opened when open
func (s *Service) scanLinked(ctx context.Context, query string, args []any, open bool, found map[string]linkFound,
) error {
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, title string
		if err := rows.Scan(&id, &title); err != nil {
			return err
		}
		found[id] = linkFound{title: title, open: open}
	}

	return rows.Err()
}

// PageLinks gets how the links of a page read to the viewer. An empty viewer is a global admin.
func (s *Service) PageLinks(ctx context.Context, wikiID string, pageID string, viewerID string,
) ([]*thunderdome.WikiResolvedLink, error) {
	body, err := s.pageBody(ctx, wikiID, pageID)
	if err != nil {
		return nil, err
	}

	return s.ResolveLinks(ctx, thunderdome.PageLinkRefs(body), viewerID)
}

// pageBody gets the HTML of a page in the wiki that isn't in the trash
func (s *Service) pageBody(ctx context.Context, wikiID string, pageID string) (string, error) {
	var body string
	err := s.DB.QueryRowContext(ctx,
		`SELECT body_html FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`,
		wikiID, pageID).Scan(&body)
	if err != nil {
		return "", thunderdome.ErrWikiPageNotFound
	}

	return body, nil
}

// BrokenLinks gets the links of the wiki's pages that the context's viewer can read whose target is gone, with what
// the page calls each of them. A link the viewer can't open but that is there isn't broken, and nothing is told of
// it. No more than limit are given.
func (s *Service) BrokenLinks(ctx context.Context, wikiID string, limit int,
) ([]*thunderdome.WikiBrokenLink, error) {
	visible, visibleArgs := accessOf(ctx).can("wp", false, 2)
	rows, err := s.DB.QueryContext(ctx,
		`SELECT wp.id, wp.title, wp.body_html FROM thunderdome.wiki_page wp
		WHERE wp.wiki_id = $1 AND wp.deleted_at IS NULL AND wp.body_html LIKE '%<a %' AND `+visible+`
		ORDER BY wp.title, wp.id`, append([]any{wikiID}, visibleArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("get wiki broken links pages error: %w", err)
	}
	defer rows.Close()

	type page struct {
		id, title string
		refs      []thunderdome.WikiLinkRef
	}
	pages := make([]page, 0)
	byKind := make(map[string][]string)
	for rows.Next() {
		var p page
		var body string
		if err := rows.Scan(&p.id, &p.title, &body); err != nil {
			return nil, fmt.Errorf("scan wiki broken links page error: %w", err)
		}
		p.refs = thunderdome.PageLinkRefs(body)
		// a page doesn't break by naming itself
		p.refs = slices.DeleteFunc(p.refs, func(ref thunderdome.WikiLinkRef) bool {
			return ref.Kind == thunderdome.WikiLinkPage && ref.ID == p.id
		})
		for _, ref := range p.refs {
			byKind[ref.Kind] = append(byKind[ref.Kind], ref.ID)
		}
		pages = append(pages, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get wiki broken links rows error: %w", err)
	}

	found := make(map[string]map[string]linkFound, len(byKind))
	for kind, list := range byKind {
		// only whether it is there is asked, so every target is looked for as a global admin would
		if found[kind], err = s.findLinked(ctx, kind, list, ""); err != nil {
			return nil, err
		}
	}

	broken := make([]*thunderdome.WikiBrokenLink, 0)
	for _, p := range pages {
		for _, ref := range p.refs {
			if _, there := found[ref.Kind][ref.ID]; !there && len(broken) < limit {
				broken = append(broken, &thunderdome.WikiBrokenLink{
					PageID: p.id, PageTitle: p.title, Kind: ref.Kind, ID: ref.ID, Text: ref.Text,
				})
			}
		}
	}

	return broken, nil
}

// LinkTargets gets what the viewer can open that a title or a work item key has the words of, to link to, of the kinds
// asked for. Pages aren't given, as the editor holds those of the wiki. An empty viewer is a global admin.
func (s *Service) LinkTargets(ctx context.Context, viewerID string, kinds []string, search string,
) ([]*thunderdome.WikiLinkTarget, error) {
	targets := make([]*thunderdome.WikiLinkTarget, 0)
	words := searchWords(search)
	if len(words) == 0 {
		return targets, nil
	}
	pattern := "%" + strings.Join(words, "%") + "%"

	if slices.Contains(kinds, thunderdome.WikiLinkItem) {
		rows, err := s.DB.QueryContext(ctx,
			`SELECT i.id, i.project_id, i.item_key, i.title FROM thunderdome.project_item i
			JOIN thunderdome.project ON project.id = i.project_id
			WHERE (i.item_key || ' ' || i.title) ILIKE $1 AND `+project.OpenTo("$2")+`
			ORDER BY (i.item_key ILIKE $3) DESC, i.updated_at DESC, i.id LIMIT $4`,
			pattern, viewerID, strings.Join(words, "-")+"%", thunderdome.WikiLinkTargetsMax)
		if err != nil {
			return nil, fmt.Errorf("get wiki link work items error: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			target := &thunderdome.WikiLinkTarget{Kind: thunderdome.WikiLinkItem}
			if err := rows.Scan(&target.ID, &target.ProjectID, &target.Key, &target.Title); err != nil {
				return nil, fmt.Errorf("scan wiki link work item error: %w", err)
			}
			targets = append(targets, target)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("get wiki link work items rows error: %w", err)
		}
	}

	for _, sessionKind := range []string{thunderdome.WikiLinkRetro, thunderdome.WikiLinkStoryboard, thunderdome.WikiLinkGame} {
		if !slices.Contains(kinds, sessionKind) {
			continue
		}
		table := sessionTables[sessionKind]
		rows, err := s.DB.QueryContext(ctx,
			`SELECT e.id, e.name FROM thunderdome.`+table+` e
			WHERE e.name ILIKE $1 AND `+sessionReader(table, "$2")+`
			ORDER BY e.updated_date DESC, e.id LIMIT $3`, pattern, viewerID, thunderdome.WikiLinkTargetsMax)
		if err != nil {
			return nil, fmt.Errorf("get wiki link %s error: %w", sessionKind, err)
		}
		for rows.Next() {
			target := &thunderdome.WikiLinkTarget{Kind: sessionKind}
			if err := rows.Scan(&target.ID, &target.Title); err != nil {
				rows.Close()
				return nil, fmt.Errorf("scan wiki link %s error: %w", sessionKind, err)
			}
			targets = append(targets, target)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, fmt.Errorf("get wiki link %s rows error: %w", sessionKind, err)
		}
	}

	return targets, nil
}

// pagesLinking gets the pages the viewer can read whose HTML matches the expression, which has the ID as $1 and
// the arguments after the viewer's from $3
func (s *Service) pagesLinking(ctx context.Context, match string, id string, viewerID string, more ...any,
) ([]*thunderdome.WikiItemPage, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT wp.id, wp.title, COALESCE(r.project_id::text, ''), COALESCE(r.team_id::text, ''),
			COALESCE(r.department_id::text, tm.department_id::text, ''),
			COALESCE(r.organization_id::text, dep.organization_id::text, tm.organization_id::text,
				tmdep.organization_id::text, '')
		`+readablePages("$2")+` AND wp.body_html ~ (`+match+`)
		ORDER BY wp.title, wp.id LIMIT 100`, append([]any{id, viewerID}, more...)...)
	if err != nil {
		return nil, fmt.Errorf("get linking wiki pages error: %w", err)
	}
	defer rows.Close()

	pages := make([]*thunderdome.WikiItemPage, 0)
	for rows.Next() {
		page := &thunderdome.WikiItemPage{}
		if err := rows.Scan(&page.ID, &page.Title, &page.ProjectID, &page.TeamID, &page.DepartmentID,
			&page.OrganizationID); err != nil {
			return nil, fmt.Errorf("scan linking wiki page error: %w", err)
		}
		pages = append(pages, page)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get linking wiki pages rows error: %w", err)
	}

	return pages, nil
}
