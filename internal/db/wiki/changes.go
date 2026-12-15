package wiki

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// pageChanges is a query of the last change of each page of the wiki $1, as id, title, icon, version, kind, user_id and
// at. With $2 it has the pages in the trash as well, those deleted along with one above them left to it.
const pageChanges = `(SELECT p.id, p.title, p.icon, p.version,
		CASE WHEN p.deleted_at IS NULL THEN p.change_kind ELSE '` + thunderdome.WikiChangeDeleted + `' END AS kind,
		CASE WHEN p.deleted_at IS NOT NULL THEN p.deleted_by
			WHEN p.change_kind = '` + thunderdome.WikiChangeCreated + `' THEN p.created_by
			ELSE p.changed_by END AS user_id,
		COALESCE(p.deleted_at, p.changed_at) AS at
	FROM thunderdome.wiki_page p
	LEFT JOIN thunderdome.wiki_page parent ON parent.id = p.parent_id
	WHERE p.wiki_id = $1
		AND (p.deleted_at IS NULL OR ($2::boolean AND parent.deleted_at IS DISTINCT FROM p.deleted_at))) c`

// ListChanges gets the wiki's pages by their last change, newest first, and how many there are with the filter
func (s *Service) ListChanges(ctx context.Context, wikiID string, filter thunderdome.WikiChangeFilter,
) ([]*thunderdome.WikiChange, int, error) {
	const from = `FROM ` + pageChanges + `
		WHERE ($3::text = '' OR c.user_id = NULLIF($3::text, '')::uuid)
			AND ($4::timestamptz IS NULL OR c.at >= $4)
			AND ($5::timestamptz IS NULL OR c.at < $5)`

	var count int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) `+from,
		wikiID, filter.Deleted, filter.UserID, filter.From, filter.To,
	).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count wiki changes error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT c.id, c.title, c.icon, c.kind, c.version,
			COALESCE((SELECT u.name FROM thunderdome.users u WHERE u.id = c.user_id), ''), c.at
		`+from+`
		ORDER BY c.at DESC, c.title, c.id
		LIMIT $6 OFFSET $7`,
		wikiID, filter.Deleted, filter.UserID, filter.From, filter.To, filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list wiki changes error: %w", err)
	}
	defer rows.Close()

	changes := make([]*thunderdome.WikiChange, 0)
	for rows.Next() {
		change := &thunderdome.WikiChange{}
		if err := rows.Scan(&change.ID, &change.Title, &change.Icon, &change.Kind, &change.Version,
			&change.UserName, &change.ChangedAt); err != nil {
			return nil, 0, fmt.Errorf("scan wiki change error: %w", err)
		}
		changes = append(changes, change)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list wiki changes error: %w", err)
	}

	return changes, count, nil
}

// ChangeAuthors gets those who made the last change of any of the wiki's pages, by name
func (s *Service) ChangeAuthors(ctx context.Context, wikiID string, deleted bool,
) ([]*thunderdome.WikiChangeAuthor, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT u.id, u.name FROM thunderdome.users u
		WHERE u.id IN (SELECT c.user_id FROM `+pageChanges+`)
		ORDER BY u.name, u.id`, wikiID, deleted)
	if err != nil {
		return nil, fmt.Errorf("list wiki change authors error: %w", err)
	}
	defer rows.Close()

	authors := make([]*thunderdome.WikiChangeAuthor, 0)
	for rows.Next() {
		author := &thunderdome.WikiChangeAuthor{}
		if err := rows.Scan(&author.ID, &author.Name); err != nil {
			return nil, fmt.Errorf("scan wiki change author error: %w", err)
		}
		authors = append(authors, author)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki change authors error: %w", err)
	}

	return authors, nil
}
