package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const worklogColumns = `w.id, w.item_id, w.time_spent_minutes, w.remaining_minutes, w.started_at, w.description,
	w.created_at, u.id, COALESCE(u.name, ''), COALESCE(u.email, ''), COALESCE(u.avatar, ''), COALESCE(u.picture, '')`

const worklogTables = `FROM thunderdome.project_item_worklog w
	LEFT JOIN thunderdome.users u ON u.id = w.user_id`

func scanWorklog(row interface{ Scan(dest ...any) error }) (*thunderdome.ItemWorklogEntry, error) {
	w := &thunderdome.ItemWorklogEntry{}
	var remaining sql.NullInt64
	var authorID sql.NullString
	var author thunderdome.ItemAssignee
	var email string
	if err := row.Scan(&w.ID, &w.ItemID, &w.TimeSpentMinutes, &remaining, &w.StartedAt, &w.Description,
		&w.CreatedAt, &authorID, &author.Name, &email, &author.Avatar, &author.PictureURL); err != nil {
		return nil, err
	}
	if remaining.Valid {
		minutes := int(remaining.Int64)
		w.RemainingMinutes = &minutes
	}
	if authorID.Valid {
		author.ID = authorID.String
		author.GravatarHash = db.CreateGravatarHash(email)
		w.Author = &author
	}

	return w, nil
}

// worklogDescription sanitizes what was done, a description that says nothing is none, as an editor left empty gives
// an empty paragraph
func (s *Service) worklogDescription(description string) string {
	sanitized := s.sanitize(description)
	if !strings.Contains(sanitized, "<img ") &&
		strings.TrimSpace(html.UnescapeString(textOnly.Sanitize(sanitized))) == "" {
		return ""
	}

	return sanitized
}

// markWorklogChanged marks the item changed, so that those looking at it read its work log again
func markWorklogChanged(ctx context.Context, tx *sql.Tx, itemID string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET updated_at = NOW() WHERE id = $1`, itemID,
	); err != nil {
		return fmt.Errorf("mark item changed error: %w", err)
	}

	return nil
}

// ListItemWorklog gets the work logged on an item, the latest work first, with the time it adds up to and the latest
// estimate of what is left
func (s *Service) ListItemWorklog(ctx context.Context, projectID string, itemID string,
) (*thunderdome.ItemWorklog, error) {
	if err := ensureItem(ctx, s.DB, projectID, itemID); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+worklogColumns+` `+worklogTables+` WHERE w.item_id = $1 ORDER BY w.started_at DESC, w.created_at DESC, w.id`,
		itemID)
	if err != nil {
		return nil, fmt.Errorf("list item worklog error: %w", err)
	}
	defer rows.Close()

	worklog := &thunderdome.ItemWorklog{Entries: make([]*thunderdome.ItemWorklogEntry, 0)}
	for rows.Next() {
		w, err := scanWorklog(rows)
		if err != nil {
			return nil, fmt.Errorf("scan item worklog error: %w", err)
		}
		worklog.Entries = append(worklog.Entries, w)
		worklog.TotalMinutes += w.TimeSpentMinutes
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item worklog error: %w", err)
	}

	// what is left is the latest estimate made, whichever day its work was on
	var remaining sql.NullInt64
	err = s.DB.QueryRowContext(ctx,
		`SELECT remaining_minutes FROM thunderdome.project_item_worklog
		WHERE item_id = $1 AND remaining_minutes IS NOT NULL ORDER BY created_at DESC, id DESC LIMIT 1`, itemID,
	).Scan(&remaining)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("get item remaining time error: %w", err)
	}
	if remaining.Valid {
		minutes := int(remaining.Int64)
		worklog.RemainingMinutes = &minutes
	}

	return worklog, nil
}

func (s *Service) getWorklogEntry(ctx context.Context, entryID string) (*thunderdome.ItemWorklogEntry, error) {
	w, err := scanWorklog(s.DB.QueryRowContext(ctx, `SELECT `+worklogColumns+` `+worklogTables+` WHERE w.id = $1`, entryID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWorklogNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get item worklog entry error: %w", err)
	}

	return w, nil
}

// CreateItemWorklog logs work, whose time and dates have been checked, on an item
func (s *Service) CreateItemWorklog(ctx context.Context, projectID string, itemID string, userID string,
	input thunderdome.ItemWorklogInput,
) (*thunderdome.ItemWorklogEntry, error) {
	input.Description = s.worklogDescription(input.Description)

	var id string
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		// the project lock keeps simultaneous entries from passing the limit together
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.project_item_worklog WHERE item_id = $1`, itemID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count item worklog error: %w", err)
		}
		if count >= thunderdome.ItemWorklogMaxPerItem {
			return thunderdome.ErrWorklogLimitReached
		}

		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_item_worklog
				(project_id, item_id, user_id, time_spent_minutes, remaining_minutes, started_at, description)
			VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5, $6, $7) RETURNING id`,
			projectID, itemID, userID, input.TimeSpentMinutes, input.RemainingMinutes, input.StartedAt,
			input.Description,
		).Scan(&id); err != nil {
			return fmt.Errorf("create item worklog error: %w", err)
		}

		return markWorklogChanged(ctx, tx, itemID)
	})
	if err != nil {
		return nil, err
	}

	return s.getWorklogEntry(ctx, id)
}

// findWorklogAuthor gets who logged an entry, reached through its item and project
func findWorklogAuthor(ctx context.Context, tx *sql.Tx, projectID string, itemID string, entryID string,
) (sql.NullString, error) {
	var author sql.NullString
	err := tx.QueryRowContext(ctx,
		`SELECT user_id FROM thunderdome.project_item_worklog WHERE id = $1 AND item_id = $2 AND project_id = $3`,
		entryID, itemID, projectID,
	).Scan(&author)
	if errors.Is(err, sql.ErrNoRows) {
		return author, thunderdome.ErrWorklogNotFound
	}
	if err != nil {
		return author, fmt.Errorf("find item worklog entry error: %w", err)
	}

	return author, nil
}

// UpdateItemWorklog changes logged work, only its author may
func (s *Service) UpdateItemWorklog(ctx context.Context, projectID string, itemID string, entryID string,
	userID string, input thunderdome.ItemWorklogInput,
) (*thunderdome.ItemWorklogEntry, error) {
	input.Description = s.worklogDescription(input.Description)

	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		author, err := findWorklogAuthor(ctx, tx, projectID, itemID, entryID)
		if err != nil {
			return err
		}
		if author.String != userID {
			return thunderdome.ErrWorklogForbidden
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item_worklog
			SET time_spent_minutes = $2, remaining_minutes = $3, started_at = $4, description = $5,
				updated_at = NOW()
			WHERE id = $1`,
			entryID, input.TimeSpentMinutes, input.RemainingMinutes, input.StartedAt, input.Description,
		); err != nil {
			return fmt.Errorf("update item worklog error: %w", err)
		}

		return markWorklogChanged(ctx, tx, itemID)
	})
	if err != nil {
		return nil, err
	}

	return s.getWorklogEntry(ctx, entryID)
}

// DeleteItemWorklog removes logged work, only its author and project admins may
func (s *Service) DeleteItemWorklog(ctx context.Context, projectID string, itemID string, entryID string,
	userID string, isAdmin bool,
) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		author, err := findWorklogAuthor(ctx, tx, projectID, itemID, entryID)
		if err != nil {
			return err
		}
		if !isAdmin && author.String != userID {
			return thunderdome.ErrWorklogForbidden
		}

		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_item_worklog WHERE id = $1`, entryID,
		); err != nil {
			return fmt.Errorf("delete item worklog error: %w", err)
		}

		return markWorklogChanged(ctx, tx, itemID)
	})
}
