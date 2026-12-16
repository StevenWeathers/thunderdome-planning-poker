package wiki

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ClonePage copies a page of the wiki to just after it, with the title given or, when that is empty, "Copy of" and its
// own. The copy has the page's body, format, icon, cover, labels and review date, and starts its own history. Its owner is
// whoever cloned it. Comments, favorites, the public link and mentions aren't copied, so no one is notified again. With withChildren the pages below it are copied too,
// in the same order. Files stay as they are, as the copy is in the same wiki.
func (s *Service) ClonePage(ctx context.Context, wikiID string, pageID string, userID string, title string,
	withChildren bool,
) (string, error) {
	var cloneID string
	var copied []string

	err := s.changeTree(ctx, wikiID, func(tx *sql.Tx) error {
		if err := requirePageOn(ctx, tx, wikiID, pageID, false); err != nil {
			return err
		}
		type source struct {
			id       string
			parentID *string
		}
		visible, visibleArgs := accessOf(ctx).can("c", false, 4)
		rows, err := tx.QueryContext(ctx,
			`WITH RECURSIVE tree AS (
				SELECT id, parent_id, position, title, 0 AS depth FROM thunderdome.wiki_page
				WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL
				UNION ALL
				SELECT c.id, c.parent_id, c.position, c.title, t.depth + 1 FROM thunderdome.wiki_page c
				JOIN tree t ON c.parent_id = t.id WHERE $3 AND c.wiki_id = $1 AND c.deleted_at IS NULL
					AND `+visible+`
			)
			SELECT id, parent_id, title FROM tree ORDER BY depth, position, id`,
			append([]any{wikiID, pageID, withChildren}, visibleArgs...)...)
		if err != nil {
			return fmt.Errorf("get wiki subtree error: %w", err)
		}
		defer rows.Close()

		var sources []source
		var sourceTitle string
		for rows.Next() {
			var found source
			var foundTitle string
			if err := rows.Scan(&found.id, &found.parentID, &foundTitle); err != nil {
				return fmt.Errorf("scan wiki subtree error: %w", err)
			}
			if len(sources) == 0 {
				sourceTitle = foundTitle
			}
			sources = append(sources, found)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("get wiki subtree error: %w", err)
		}
		rows.Close()
		if len(sources) == 0 {
			return thunderdome.ErrWikiPageNotFound
		}
		// the copy is a new page under the same parent
		if sources[0].parentID != nil {
			if err := requirePageOn(ctx, tx, wikiID, *sources[0].parentID, true); err != nil {
				return err
			}
		}
		if err := requireShareWritable(ctx, tx, wikiID, sources[0].parentID, nil); err != nil {
			return err
		}

		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.wiki_page WHERE wiki_id = $1`, wikiID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count wiki pages error: %w", err)
		}
		if count+len(sources) > thunderdome.WikiPagesMax {
			return thunderdome.ErrWikiFull
		}

		title = strings.TrimSpace(strings.ToValidUTF8(title, ""))
		if title == "" {
			title = "Copy of " + sourceTitle
		}
		if utf8.RuneCountInString(title) > thunderdome.WikiPageTitleMaxLength {
			title = string([]rune(title)[:thunderdome.WikiPageTitleMaxLength])
		}

		// parents come before their children, so each copy's parent is known when it is made
		newIDs := make(map[string]string, len(sources))
		for i, from := range sources {
			id := uuid.NewString()
			newIDs[from.id] = id
			var parent *string
			position := `p.position`
			if i == 0 {
				parent = from.parentID
				position = `p.position + 1`
			} else if mapped, found := newIDs[*from.parentID]; found {
				parent = &mapped
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.wiki_page
					(id, wiki_id, parent_id, position, title, body_html, created_by, updated_by, format, markdown, icon, cover,
						review_by)
				SELECT $3::uuid, p.wiki_id, $4::uuid, `+position+`, CASE WHEN $5 THEN $6 ELSE p.title END, p.body_html,
					NULLIF($7, '')::uuid, NULLIF($7, '')::uuid, p.format, p.markdown, p.icon, p.cover, p.review_by
				FROM thunderdome.wiki_page p WHERE p.wiki_id = $1 AND p.id = $2`,
				wikiID, from.id, id, parent, i == 0, title, userID,
			); err != nil {
				return fmt.Errorf("clone wiki page error: %w", err)
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.wiki_page_version (page_id, version, title, body_html, created_by, format, markdown)
				SELECT id, 1, title, body_html, created_by, format, markdown FROM thunderdome.wiki_page WHERE id = $1`, id,
			); err != nil {
				return fmt.Errorf("clone wiki page version error: %w", err)
			}
			if err := s.copyLabels(ctx, tx, wikiID, from.id, wikiID, id); err != nil {
				return err
			}
			if err := copyRestriction(ctx, tx, from.id, id, wikiID, userID); err != nil {
				return err
			}
			copied = append(copied, id)
		}

		// the copy goes right after the page, whatever its position was among those that follow
		cloneID = copied[0]
		ids, err := siblings(ctx, tx, wikiID, sources[0].parentID)
		if err != nil {
			return err
		}
		ids = slices.DeleteFunc(ids, func(id string) bool { return id == cloneID })
		at := slices.Index(ids, pageID)

		return setOrder(ctx, tx, wikiID, slices.Insert(ids, at+1, cloneID))
	})
	if err != nil {
		return "", err
	}
	for _, id := range copied {
		var body string
		if err := s.DB.QueryRowContext(ctx,
			`SELECT body_html FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2`, wikiID, id,
		).Scan(&body); err == nil {
			s.saveItemLinks(ctx, id, body)
		}
	}

	s.tellWebhooks(ctx, thunderdome.WebhookEventWikiPageCreated, cloneID, userID)

	return cloneID, nil
}
