package wiki

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// readablePages is a query's FROM and WHERE for the pages, as wp, that can be read by the viewer the parameter names,
// who is a global admin when it is empty. Pages in the trash, of archived projects, and of projects with the wiki
// turned off, are left out, and so are those restricted to others.
func readablePages(viewer string) string {
	return `FROM thunderdome.wiki_page wp
		JOIN thunderdome.wiki r ON r.id = wp.wiki_id
		LEFT JOIN thunderdome.project ON project.id = r.project_id
		LEFT JOIN thunderdome.team tm ON tm.id = r.team_id
		LEFT JOIN thunderdome.organization_department dep ON dep.id = r.department_id
		LEFT JOIN thunderdome.organization org ON org.id = r.organization_id
		LEFT JOIN thunderdome.organization_department tmdep ON tmdep.id = tm.department_id
		WHERE wp.deleted_at IS NULL
			AND (` + viewer + `::text = '' OR ` + notification.OwnerReader("NULLIF("+viewer+"::text, '')::uuid") + `)
			AND ` + canAs("wp", false, "NULLIF("+viewer+"::text, '')::uuid", "FALSE") + `
			AND ` + project.Active + `
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
				WHERE f.project_id = r.project_id AND f.feature = '` + thunderdome.ProjectFeatureWiki + `')`
}

// termQuery is the search for one word, which finds it as written or by its stem, and finds a word that begins with
// it. The words are only letters and digits, so they can't change what the query means.
const termQuery = `(to_tsquery('simple', term || ':*') || to_tsquery('english', term || ':*'))`

// headlineOptions mark the words found in a snippet, which is a few words around the first of them
const headlineOptions = "StartSel=" + thunderdome.WikiSearchMarkStart + ", StopSel=" + thunderdome.WikiSearchMarkEnd +
	", MaxFragments=1, MaxWords=25, MinWords=10, ShortWord=2"

// searchWords are the words of a search that are matched, which are letters and digits whatever else they are
// written with, so "TD-12" is "td" and "12"
func searchWords(search string) []string {
	words := make([]string, 0)
	for _, term := range thunderdome.SearchTerms(search) {
		for _, word := range strings.FieldsFunc(term, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r)
		}) {
			if len(words) < thunderdome.ItemSearchMaxTerms && !slices.Contains(words, word) {
				words = append(words, word)
			}
		}
	}

	return words
}

// SearchPages gets a page of the wiki pages, of every wiki the viewer can read, holding all the words searched for,
// each as written, by its stem or by its start. Those with the words in their title come first, then the best match
// by how often and where the words are. A word that starts with # is a label instead, and the pages found have every
// label named, whatever the case. The search can be narrowed to one wiki, to the pages a person owns and to those
// saved within some days. Pages of archived projects, and of projects with the wiki turned off, are left out. An empty
// viewer is a global admin.
func (s *Service) SearchPages(ctx context.Context, viewerID string, params thunderdome.WikiSearchParams,
) ([]*thunderdome.WikiSearchResult, int, error) {
	results := make([]*thunderdome.WikiSearchResult, 0)
	labels, words := labelTerms(params.Search)
	terms := searchWords(words)
	narrowed := params.OwnerID != "" || params.ApprovalStatus != "" || params.ChangedFrom != "" || params.ChangedTo != ""
	if len(terms) == 0 && len(labels) == 0 && !narrowed {
		return results, 0, nil
	}

	from := readablePages("$2") + `
			AND ($4::text = '' OR wp.wiki_id = NULLIF($4, '')::uuid)
			AND ($5::text = '' OR COALESCE(wp.owner_id, wp.created_by) = NULLIF($5, '')::uuid)
			AND ($6::text = '' OR wp.updated_at >= $6::date)
			AND ($7::text = '' OR wp.updated_at < $7::date + 1)
			AND ($8::text = '' OR wp.approval_status = $8)
			AND NOT EXISTS (SELECT 1 FROM unnest($1::text[]) AS term WHERE NOT (wp.search_vector @@ ` + termQuery + `))
			AND NOT EXISTS (SELECT 1 FROM unnest($3::text[]) AS label
				WHERE NOT EXISTS (SELECT 1 FROM thunderdome.wiki_page_label pl
					JOIN thunderdome.wiki_label l ON l.id = pl.label_id
					WHERE pl.page_id = wp.id AND lower(replace(l.name, ' ', '-')) = label))`
	args := []any{terms, viewerID, labels, params.WikiID, params.OwnerID, params.ChangedFrom, params.ChangedTo, params.ApprovalStatus}

	var count int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) `+from, args...).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count wiki search results error: %w", err)
	}

	// each word is a possible match for the ranking, which the pages already hold all of
	var rank string
	if len(terms) > 0 {
		rank = strings.Join(terms, ":* | ") + ":*"
	}
	title := `(to_tsvector('simple', wp.title) || to_tsvector('english', wp.title))`
	rows, err := s.DB.QueryContext(ctx,
		`SELECT wp.id, wp.title, COALESCE(project.name, tm.name, dep.name, org.name, ''),
			COALESCE(r.project_id::text, ''), COALESCE(r.team_id::text, ''),
			COALESCE(r.department_id::text, tm.department_id::text, ''),
			COALESCE(r.organization_id::text, dep.organization_id::text, tm.organization_id::text,
				tmdep.organization_id::text, ''), `+verificationStatus("wp")+`
		`+from+`
		ORDER BY CASE
				WHEN NOT EXISTS (SELECT 1 FROM unnest($1::text[]) AS term WHERE NOT (`+title+` @@ `+termQuery+`)) THEN 0
				WHEN EXISTS (SELECT 1 FROM unnest($1::text[]) AS term WHERE `+title+` @@ `+termQuery+`) THEN 1
				ELSE 2
			END,
			CASE WHEN $9::text = '' THEN 0 ELSE
				ts_rank_cd(wp.search_vector, to_tsquery('simple', $9)) +
				ts_rank_cd(wp.search_vector, to_tsquery('english', $9)) END DESC,
			wp.updated_at DESC, wp.id
		LIMIT $10 OFFSET $11`, append(args, rank, params.Limit, params.Offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("search wiki pages error: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		result := &thunderdome.WikiSearchResult{}
		if err := rows.Scan(&result.ID, &result.Title, &result.OwnerName, &result.ProjectID, &result.TeamID,
			&result.DepartmentID, &result.OrganizationID, &result.Verification); err != nil {
			return nil, 0, fmt.Errorf("scan wiki search result error: %w", err)
		}
		ids = append(ids, result.ID)
		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("search wiki pages rows error: %w", err)
	}

	if err := s.addSnippets(ctx, results, ids, rank); err != nil {
		return nil, 0, err
	}

	return results, count, nil
}

// addSnippets gives each page found the words around the first of those searched for, with them marked, for the few
// pages being shown and not for all that matched
func (s *Service) addSnippets(ctx context.Context, results []*thunderdome.WikiSearchResult, ids []string,
	rank string,
) error {
	if rank == "" || len(ids) == 0 {
		return nil
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, ts_headline('english', left(search_text, 100000), to_tsquery('english', $2), $3)
		FROM thunderdome.wiki_page WHERE id = ANY($1::uuid[])`, ids, rank, headlineOptions)
	if err != nil {
		return fmt.Errorf("get wiki search snippets error: %w", err)
	}
	defer rows.Close()

	snippets := make(map[string]string, len(ids))
	for rows.Next() {
		var id, snippet string
		if err := rows.Scan(&id, &snippet); err != nil {
			return fmt.Errorf("scan wiki search snippet error: %w", err)
		}
		// words found only in the title leave the start of the text, which says nothing of why it was found
		if strings.Contains(snippet, thunderdome.WikiSearchMarkStart) {
			snippets[id] = strings.Join(strings.Fields(snippet), " ")
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("get wiki search snippets error: %w", err)
	}
	for _, result := range results {
		result.Snippet = snippets[result.ID]
	}

	return nil
}

// labelTerms takes the labels out of what is searched for, which are the words that start with # and have more after
// it, lower case and each once, and gives them with what is left
func labelTerms(search string) ([]string, string) {
	labels := make([]string, 0)
	var rest []string
	for _, word := range strings.Fields(search) {
		name := strings.ToLower(strings.TrimPrefix(word, "#"))
		if strings.HasPrefix(word, "#") && name != "" {
			if !slices.Contains(labels, name) {
				labels = append(labels, name)
			}
			continue
		}
		rest = append(rest, word)
	}

	return labels, strings.Join(rest, " ")
}
