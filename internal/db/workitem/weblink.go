package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const webLinkColumns = `w.id, w.item_id, w.url, w.title, w.created_at, u.id, COALESCE(u.name, ''), COALESCE(u.email, ''),
	COALESCE(u.avatar, ''), COALESCE(u.picture, '')`

const webLinkTables = `FROM thunderdome.project_item_web_link w
	LEFT JOIN thunderdome.users u ON u.id = w.created_by`

func scanWebLink(row interface{ Scan(dest ...any) error }) (*thunderdome.ItemWebLink, error) {
	w := &thunderdome.ItemWebLink{}
	var authorID sql.NullString
	var author thunderdome.ItemAssignee
	var email string
	if err := row.Scan(&w.ID, &w.ItemID, &w.URL, &w.Title, &w.CreatedAt, &authorID, &author.Name, &email,
		&author.Avatar, &author.PictureURL); err != nil {
		return nil, err
	}
	if authorID.Valid {
		author.ID = authorID.String
		author.GravatarHash = db.CreateGravatarHash(email)
		w.CreatedBy = &author
	}

	return w, nil
}

// recordWebLink adds to an item's history a web link added or removed, and marks the item changed
func recordWebLink(ctx context.Context, tx *sql.Tx, itemID string, userID string, id string, title string,
	added bool,
) error {
	value := []thunderdome.ItemHistoryValue{{ID: id, Name: title}}
	var from, to []thunderdome.ItemHistoryValue
	if added {
		to = value
	} else {
		from = value
	}
	if err := addHistory(ctx, tx, itemID, userID, thunderdome.ItemHistoryWebLinks, from, to); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET updated_at = NOW() WHERE id = $1`, itemID,
	); err != nil {
		return fmt.Errorf("mark item changed error: %w", err)
	}

	return nil
}

// ListItemWebLinks gets an item's web links, oldest first
func (s *Service) ListItemWebLinks(ctx context.Context, projectID string, itemID string,
) ([]*thunderdome.ItemWebLink, error) {
	if err := ensureItem(ctx, s.DB, projectID, itemID); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+webLinkColumns+` `+webLinkTables+` WHERE w.item_id = $1 ORDER BY w.created_at, w.id`, itemID)
	if err != nil {
		return nil, fmt.Errorf("list item web links error: %w", err)
	}
	defer rows.Close()

	links := make([]*thunderdome.ItemWebLink, 0)
	for rows.Next() {
		w, err := scanWebLink(rows)
		if err != nil {
			return nil, fmt.Errorf("scan item web link error: %w", err)
		}
		links = append(links, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item web links error: %w", err)
	}

	return links, nil
}

// CreateItemWebLink adds a web link, whose address and title have been checked, to an item
func (s *Service) CreateItemWebLink(ctx context.Context, projectID string, itemID string, userID string,
	input thunderdome.ItemWebLinkInput,
) (*thunderdome.ItemWebLink, error) {
	var id string
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		// the project lock keeps simultaneous additions from passing the limit together
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.project_item_web_link WHERE item_id = $1`, itemID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count item web links error: %w", err)
		}
		if count >= thunderdome.ItemWebLinkMaxPerItem {
			return thunderdome.ErrWebLinkLimitReached
		}

		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_item_web_link (project_id, item_id, created_by, url, title)
			VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5) RETURNING id`,
			projectID, itemID, userID, input.URL, input.Title,
		).Scan(&id); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return thunderdome.ErrWebLinkExists
			}
			return fmt.Errorf("create item web link error: %w", err)
		}

		return recordWebLink(ctx, tx, itemID, userID, id, input.Title, true)
	})
	if err != nil {
		return nil, err
	}

	w, err := scanWebLink(s.DB.QueryRowContext(ctx, `SELECT `+webLinkColumns+` `+webLinkTables+` WHERE w.id = $1`, id))
	if err != nil {
		return nil, fmt.Errorf("get item web link error: %w", err)
	}

	return w, nil
}

// DeleteItemWebLink removes a web link from an item
func (s *Service) DeleteItemWebLink(ctx context.Context, projectID string, itemID string, webLinkID string,
	userID string,
) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		var title string
		err := tx.QueryRowContext(ctx,
			`DELETE FROM thunderdome.project_item_web_link WHERE id = $1 AND item_id = $2 AND project_id = $3
			RETURNING title`, webLinkID, itemID, projectID,
		).Scan(&title)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrWebLinkNotFound
		}
		if err != nil {
			return fmt.Errorf("delete item web link error: %w", err)
		}

		return recordWebLink(ctx, tx, itemID, userID, webLinkID, title, false)
	})
}
