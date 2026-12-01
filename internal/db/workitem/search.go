package workitem

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// termIn is whether the term being matched is in an item's key, title, external reference, description or comments
const termIn = `(strpos(lower(i.item_key), term) > 0 OR strpos(lower(i.title), term) > 0
	OR strpos(lower(COALESCE(i.external_reference_id, '')), term) > 0 OR strpos(lower(i.search_text), term) > 0
	OR EXISTS (SELECT 1 FROM thunderdome.project_item_comment c
		WHERE c.item_id = i.id AND c.deleted_at IS NULL AND strpos(lower(c.search_text), term) > 0))`

// searchCondition matches items i holding every one of the lowercased terms of the parameter, wherever each is
func searchCondition(param int) string {
	return fmt.Sprintf(`NOT EXISTS (SELECT 1 FROM unnest($%d::text[]) AS term WHERE NOT `+termIn+`)`, param)
}

// reachable limits projects to those the viewer of the parameters can open and, where required, are subscribed
func reachable(viewer string, subscribedOnly string) string {
	return project.OpenTo(viewer) + ` AND (NOT ` + subscribedOnly + `::boolean OR ` + project.Subscribed() + `)`
}

const foundColumns = `i.id, i.project_id, project.name, i.item_key, i.title,
	t.name, t.type_key, t.organization_id IS NULL AND t.team_id IS NULL, COALESCE(t.color::text, ''),
	s.name, s.status_key, s.organization_id IS NULL AND s.team_id IS NULL, COALESCE(s.color::text, ''), s.category,
	p.name, p.priority_key, p.organization_id IS NULL AND p.team_id IS NULL, p.color::text,
	COALESCE(sprint.name, ''), COALESCE(to_char(i.end_date, 'YYYY-MM-DD'), ''), i.archived_at IS NOT NULL,
	i.updated_at`

const foundTables = `FROM thunderdome.project_item i
	JOIN thunderdome.project ON project.id = i.project_id
	JOIN thunderdome.item_type t ON t.id = i.type_id
	JOIN thunderdome.item_status s ON s.id = i.status_id
	LEFT JOIN thunderdome.item_priority p ON p.id = i.priority_id
	LEFT JOIN thunderdome.project_sprint sprint ON sprint.id = i.sprint_id`

func scanFound(row interface{ Scan(dest ...any) error }, item *thunderdome.FoundItem, extra ...any) error {
	var priorityName, priorityKey, priorityColor sql.NullString
	var priorityGlobal sql.NullBool
	if err := row.Scan(append([]any{
		&item.ID, &item.ProjectID, &item.ProjectName, &item.ItemKey, &item.Title,
		&item.Type.Name, &item.Type.Key, &item.Type.IsGlobal, &item.Type.Color,
		&item.Status.Name, &item.Status.Key, &item.Status.IsGlobal, &item.Status.Color, &item.Status.Category,
		&priorityName, &priorityKey, &priorityGlobal, &priorityColor,
		&item.SprintName, &item.EndDate, &item.Archived, &item.UpdatedAt,
	}, extra...)...); err != nil {
		return err
	}
	if priorityName.Valid {
		item.Priority = &thunderdome.LookupSummary{
			Name: priorityName.String, Key: priorityKey.String, IsGlobal: priorityGlobal.Bool,
			Color: priorityColor.String,
		}
	}

	return nil
}

// ListWork gets a page of the active items that are the viewer's work, in the projects they can open: what is in
// progress first, then by priority and how lately it changed
func (s *Service) ListWork(ctx context.Context, viewer thunderdome.ItemViewer, view string, includeDone bool,
	limit int, offset int,
) ([]*thunderdome.FoundItem, int, error) {
	mine := map[string]string{
		thunderdome.WorkViewAssigned: `EXISTS (SELECT 1 FROM thunderdome.project_item_assignee a
			WHERE a.item_id = i.id AND a.user_id = $1)`,
		thunderdome.WorkViewReported: `i.reporter_id = $1`,
		thunderdome.WorkViewWatching: `EXISTS (SELECT 1 FROM thunderdome.project_item_watcher w
			WHERE w.item_id = i.id AND w.user_id = $1 AND w.watching)`,
	}[view]
	if mine == "" {
		return nil, 0, thunderdome.ErrItemInvalid
	}
	where := ` WHERE ` + mine + ` AND i.archived_at IS NULL AND ($4::boolean OR s.category <> 'done') AND ` +
		reachable("$2", "$3")
	args := []any{viewer.UserID, viewerParam(viewer), viewer.SubscribedOnly, includeDone}

	var count int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) `+foundTables+where, args...).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count work error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+foundColumns+` `+foundTables+where+`
		ORDER BY array_position(ARRAY['in_progress', 'todo', 'done'], s.category::text), p.priority_level NULLS LAST,
			i.updated_at DESC, i.id
		LIMIT $5 OFFSET $6`,
		append(args, limit, offset)...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list work error: %w", err)
	}
	defer rows.Close()

	items := make([]*thunderdome.FoundItem, 0)
	for rows.Next() {
		item := &thunderdome.FoundItem{}
		if err := scanFound(rows, item); err != nil {
			return nil, 0, fmt.Errorf("scan work error: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list work error: %w", err)
	}

	return items, count, nil
}

// excerpt is the text around the first of the terms found in it, empty when none are
func excerpt(text string, terms []string) string {
	runes := []rune(text)
	lowered := make([]rune, len(runes))
	for index, r := range runes {
		lowered[index] = unicode.ToLower(r)
	}
	haystack := string(lowered)

	at := -1
	for _, term := range terms {
		if found := strings.Index(haystack, term); found >= 0 {
			if position := utf8.RuneCountInString(haystack[:found]); at < 0 || position < at {
				at = position
			}
		}
	}
	if at < 0 {
		return ""
	}

	start, end := max(0, at-40), min(len(runes), at+100)
	result := strings.TrimSpace(string(runes[start:end]))
	if start > 0 {
		result = "…" + result
	}
	if end < len(runes) {
		result += "…"
	}

	return result
}

// matched works out why an item matched: its title and key alone, or the external reference,
// the description or a comment
func matched(result *thunderdome.ItemSearchResult, terms []string, reference string,
	description string, comment string,
) {
	named := strings.ToLower(result.ItemKey + " " + result.Title)
	var elsewhere []string
	for _, term := range terms {
		if !strings.Contains(named, term) {
			elsewhere = append(elsewhere, term)
		}
	}

	result.MatchedIn = thunderdome.MatchedTitle
	if len(elsewhere) == 0 {
		return
	}
	// the whole reference, as a part of one says little
	if excerpt(reference, elsewhere) != "" {
		result.MatchedIn, result.Snippet = thunderdome.MatchedReference, reference
		return
	}
	if found := excerpt(description, elsewhere); found != "" {
		result.MatchedIn, result.Snippet = thunderdome.MatchedDescription, found
		return
	}
	if found := excerpt(comment, elsewhere); found != "" {
		result.MatchedIn, result.Snippet = thunderdome.MatchedComment, found
	}
}

// SearchItems gets a page of the items, in every project the viewer can open, holding all the words searched for.
// Matches of the key or whole external reference and then the title come first, and archived items last among equals.
func (s *Service) SearchItems(ctx context.Context, viewer thunderdome.ItemViewer, search string, limit int,
	offset int,
) ([]*thunderdome.ItemSearchResult, int, error) {
	results := make([]*thunderdome.ItemSearchResult, 0)
	terms := thunderdome.SearchTerms(search)
	if len(terms) == 0 {
		return results, 0, nil
	}

	where := ` WHERE ` + searchCondition(1) + ` AND ` + reachable("$2", "$3")
	args := []any{terms, viewerParam(viewer), viewer.SubscribedOnly}

	var count int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) `+foundTables+where, args...).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count search results error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+foundColumns+`, COALESCE(i.external_reference_id, ''), i.search_text, COALESCE((SELECT c.search_text
				FROM thunderdome.project_item_comment c
				WHERE c.item_id = i.id AND c.deleted_at IS NULL
					AND EXISTS (SELECT 1 FROM unnest($1::text[]) AS term WHERE strpos(lower(c.search_text), term) > 0)
				ORDER BY c.created_at, c.id LIMIT 1), '')
		`+foundTables+where+`
		ORDER BY CASE
				WHEN lower(i.item_key) = $4 THEN 0
				WHEN strpos(lower(i.item_key), $4) = 1 OR lower(i.external_reference_id) = $4 THEN 1
				WHEN NOT EXISTS (SELECT 1 FROM unnest($1::text[]) AS term WHERE strpos(lower(i.title), term) = 0) THEN 2
				WHEN EXISTS (SELECT 1 FROM unnest($1::text[]) AS term WHERE strpos(lower(i.title), term) > 0) THEN 3
				ELSE 4
			END, i.archived_at IS NOT NULL, i.updated_at DESC, i.id
		LIMIT $5 OFFSET $6`,
		append(args, strings.Join(terms, " "), limit, offset)...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("search items error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		result := &thunderdome.ItemSearchResult{}
		var reference, description, comment string
		if err := scanFound(rows, &result.FoundItem, &reference, &description, &comment); err != nil {
			return nil, 0, fmt.Errorf("scan search result error: %w", err)
		}
		matched(result, terms, reference, description, comment)
		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("search items error: %w", err)
	}

	return results, count, nil
}
