package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const timeCategoryColumns = `c.id, c.name, c.color, c.sort_order, c.archived_at IS NOT NULL,
	(SELECT COUNT(*) FROM thunderdome.project_time_entry e WHERE e.category_id = c.id)`

func scanTimeCategory(row interface{ Scan(dest ...any) error }) (*thunderdome.TimeCategory, error) {
	c := &thunderdome.TimeCategory{}
	if err := row.Scan(&c.ID, &c.Name, &c.Color, &c.SortOrder, &c.Archived, &c.EntryCount); err != nil {
		return nil, err
	}

	return c, nil
}

func timeCategoryWriteError(action string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrTimeCategoryNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrTimeCategoryDuplicate
	}

	return fmt.Errorf("%s error: %w", action, err)
}

// ListTimeCategories gets the time categories of a project in order, those archived too when asked
func (s *Service) ListTimeCategories(ctx context.Context, projectID string, includeArchived bool,
) ([]*thunderdome.TimeCategory, error) {
	categories := make([]*thunderdome.TimeCategory, 0)

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+timeCategoryColumns+` FROM thunderdome.project_time_category c
		WHERE c.project_id = $1 AND ($2 OR c.archived_at IS NULL)
		ORDER BY c.sort_order, LOWER(c.name), c.id`,
		projectID, includeArchived)
	if err != nil {
		return nil, fmt.Errorf("list time categories error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		c, err := scanTimeCategory(rows)
		if err != nil {
			return nil, fmt.Errorf("scan time category error: %w", err)
		}
		categories = append(categories, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list time categories error: %w", err)
	}

	return categories, nil
}

func (s *Service) getTimeCategory(ctx context.Context, projectID string, categoryID string,
) (*thunderdome.TimeCategory, error) {
	c, err := scanTimeCategory(s.DB.QueryRowContext(ctx,
		`SELECT `+timeCategoryColumns+` FROM thunderdome.project_time_category c WHERE c.project_id = $1 AND c.id = $2`,
		projectID, categoryID))
	if err != nil {
		return nil, timeCategoryWriteError("get time category", err)
	}

	return c, nil
}

// CreateTimeCategory adds a category to a project. Without an order it goes last.
func (s *Service) CreateTimeCategory(ctx context.Context, projectID string, input thunderdome.TimeCategoryInput,
) (*thunderdome.TimeCategory, error) {
	var id string
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		// the project lock keeps simultaneous categories from passing the limit together
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.project_time_category WHERE project_id = $1`, projectID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count time categories error: %w", err)
		}
		if count >= thunderdome.TimeCategoriesMax {
			return thunderdome.ErrTimeCategoryLimitReached
		}

		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_time_category (project_id, name, color, sort_order, archived_at)
			VALUES ($1, $2, $3,
				COALESCE(NULLIF($4, 0), (SELECT COALESCE(MAX(sort_order), 0) + 1
					FROM thunderdome.project_time_category WHERE project_id = $1)),
				CASE WHEN $5 THEN NOW() END)
			RETURNING id`,
			projectID, input.Name, input.Color, input.SortOrder, input.Archived,
		).Scan(&id); err != nil {
			return timeCategoryWriteError("create time category", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.getTimeCategory(ctx, projectID, id)
}

// UpdateTimeCategory changes a category, archiving or restoring it
func (s *Service) UpdateTimeCategory(ctx context.Context, projectID string, categoryID string,
	input thunderdome.TimeCategoryInput,
) (*thunderdome.TimeCategory, error) {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var id string
		if err := tx.QueryRowContext(ctx,
			`UPDATE thunderdome.project_time_category
			SET name = $3, color = $4, sort_order = $5,
				archived_at = CASE WHEN $6 THEN COALESCE(archived_at, NOW()) END, updated_at = NOW()
			WHERE project_id = $1 AND id = $2 RETURNING id`,
			projectID, categoryID, input.Name, input.Color, input.SortOrder, input.Archived,
		).Scan(&id); err != nil {
			return timeCategoryWriteError("update time category", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.getTimeCategory(ctx, projectID, categoryID)
}

// DeleteTimeCategory removes a category nothing was logged or scheduled against, the others are archived instead
func (s *Service) DeleteTimeCategory(ctx context.Context, projectID string, categoryID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var used bool
		err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.project_time_entry WHERE category_id = c.id)
				OR EXISTS (SELECT 1 FROM thunderdome.project_ceremony WHERE category_id = c.id)
			FROM thunderdome.project_time_category c WHERE c.project_id = $1 AND c.id = $2`,
			projectID, categoryID).Scan(&used)
		if err != nil {
			return timeCategoryWriteError("find time category", err)
		}
		if used {
			return thunderdome.ErrTimeCategoryInUse
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_time_category WHERE project_id = $1 AND id = $2`, projectID, categoryID,
		); err != nil {
			return fmt.Errorf("delete time category error: %w", err)
		}

		return nil
	})
}

const timeEntryColumns = `e.id, e.project_id, e.category_id, c.name, c.color, e.sprint_id, e.minutes, e.started_at,
	e.description, e.created_at, u.id, COALESCE(u.name, ''), COALESCE(u.email, ''), COALESCE(u.avatar, ''),
	COALESCE(u.picture, '')`

const timeEntryTables = `FROM thunderdome.project_time_entry e
	JOIN thunderdome.project_time_category c ON c.id = e.category_id
	LEFT JOIN thunderdome.users u ON u.id = e.user_id`

func scanTimeEntry(row interface{ Scan(dest ...any) error }) (*thunderdome.TimeEntry, error) {
	e := &thunderdome.TimeEntry{}
	var sprintID, authorID sql.NullString
	var author thunderdome.ItemAssignee
	var email string
	if err := row.Scan(&e.ID, &e.ProjectID, &e.CategoryID, &e.CategoryName, &e.CategoryColor, &sprintID, &e.Minutes,
		&e.StartedAt, &e.Description, &e.CreatedAt, &authorID, &author.Name, &email, &author.Avatar,
		&author.PictureURL); err != nil {
		return nil, err
	}
	if sprintID.Valid {
		e.SprintID = &sprintID.String
	}
	if authorID.Valid {
		author.ID = authorID.String
		author.GravatarHash = db.CreateGravatarHash(email)
		e.Author = &author
	}

	return e, nil
}

func timeEntryWriteError(action string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrTimeEntryNotFound
	}
	var pgErr *pgconn.PgError
	// a sprint of another project
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return thunderdome.ErrTimeEntryInvalid
	}

	return fmt.Errorf("%s error: %w", action, err)
}

// ListTimeEntries gets the time logged on a project that isn't on a work item, the latest first and at most
// thunderdome.TimeEntryListMax of it
func (s *Service) ListTimeEntries(ctx context.Context, projectID string, filter thunderdome.TimeEntryFilter,
) ([]*thunderdome.TimeEntry, error) {
	entries := make([]*thunderdome.TimeEntry, 0)

	// the viewer's days, as the moments they begin and end
	offset := time.Duration(filter.OffsetMinutes) * time.Minute
	var start, end *time.Time
	if !filter.From.IsZero() {
		moment := filter.From.Add(-offset)
		start = &moment
	}
	if !filter.To.IsZero() {
		moment := filter.To.AddDate(0, 0, 1).Add(-offset)
		end = &moment
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+timeEntryColumns+` `+timeEntryTables+`
		WHERE e.project_id = $1
			AND ($2 = '' OR e.user_id = NULLIF($2, '')::uuid)
			AND ($3 = '' OR e.category_id = NULLIF($3, '')::uuid)
			AND ($4::timestamptz IS NULL OR e.started_at >= $4)
			AND ($5::timestamptz IS NULL OR e.started_at < $5)
		ORDER BY e.started_at DESC, e.created_at DESC, e.id
		LIMIT $6`,
		projectID, filter.UserID, filter.CategoryID, start, end, thunderdome.TimeEntryListMax)
	if err != nil {
		return nil, fmt.Errorf("list time entries error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		e, err := scanTimeEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("scan time entry error: %w", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list time entries error: %w", err)
	}

	return entries, nil
}

func (s *Service) getTimeEntry(ctx context.Context, projectID string, entryID string) (*thunderdome.TimeEntry, error) {
	e, err := scanTimeEntry(s.DB.QueryRowContext(ctx,
		`SELECT `+timeEntryColumns+` `+timeEntryTables+` WHERE e.project_id = $1 AND e.id = $2`, projectID, entryID))
	if err != nil {
		return nil, timeEntryWriteError("get time entry", err)
	}

	return e, nil
}

// ensureOpenTimeCategory fails when the project has no such category or it takes no more time
func ensureOpenTimeCategory(ctx context.Context, tx *sql.Tx, projectID string, categoryID string) error {
	var archived bool
	err := tx.QueryRowContext(ctx,
		`SELECT archived_at IS NOT NULL FROM thunderdome.project_time_category WHERE project_id = $1 AND id = $2`,
		projectID, categoryID).Scan(&archived)
	if err != nil {
		return timeCategoryWriteError("find time category", err)
	}
	if archived {
		return thunderdome.ErrTimeCategoryArchived
	}

	return nil
}

// CreateTimeEntry logs time, whose minutes and dates have been checked, on a project
func (s *Service) CreateTimeEntry(ctx context.Context, projectID string, userID string,
	input thunderdome.TimeEntryInput,
) (*thunderdome.TimeEntry, error) {
	var id string
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureOpenTimeCategory(ctx, tx, projectID, input.CategoryID); err != nil {
			return err
		}

		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_time_entry
				(project_id, user_id, category_id, sprint_id, minutes, started_at, description)
			VALUES ($1, NULLIF($2, '')::uuid, $3, NULLIF($4, '')::uuid, $5, $6, $7) RETURNING id`,
			projectID, userID, input.CategoryID, input.SprintID, input.Minutes, input.StartedAt, input.Description,
		).Scan(&id); err != nil {
			return timeEntryWriteError("create time entry", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.getTimeEntry(ctx, projectID, id)
}

func findTimeEntryAuthor(ctx context.Context, tx *sql.Tx, projectID string, entryID string,
) (sql.NullString, string, error) {
	var author sql.NullString
	var categoryID string
	err := tx.QueryRowContext(ctx,
		`SELECT user_id, category_id FROM thunderdome.project_time_entry WHERE project_id = $1 AND id = $2`,
		projectID, entryID).Scan(&author, &categoryID)
	if err != nil {
		return author, "", timeEntryWriteError("find time entry", err)
	}

	return author, categoryID, nil
}

// UpdateTimeEntry changes logged time, only its author may
func (s *Service) UpdateTimeEntry(ctx context.Context, projectID string, entryID string, userID string,
	input thunderdome.TimeEntryInput,
) (*thunderdome.TimeEntry, error) {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		author, categoryID, err := findTimeEntryAuthor(ctx, tx, projectID, entryID)
		if err != nil {
			return err
		}
		if author.String != userID {
			return thunderdome.ErrTimeEntryForbidden
		}
		// time stays in a category archived since, until it is moved to another
		if categoryID != input.CategoryID {
			if err := ensureOpenTimeCategory(ctx, tx, projectID, input.CategoryID); err != nil {
				return err
			}
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_time_entry
			SET category_id = $3, sprint_id = NULLIF($4, '')::uuid, minutes = $5, started_at = $6, description = $7,
				updated_at = NOW()
			WHERE project_id = $1 AND id = $2`,
			projectID, entryID, input.CategoryID, input.SprintID, input.Minutes, input.StartedAt, input.Description,
		); err != nil {
			return timeEntryWriteError("update time entry", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.getTimeEntry(ctx, projectID, entryID)
}

// DeleteTimeEntry removes logged time, only its author and project admins may
func (s *Service) DeleteTimeEntry(ctx context.Context, projectID string, entryID string, userID string,
	isAdmin bool,
) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		author, _, err := findTimeEntryAuthor(ctx, tx, projectID, entryID)
		if err != nil {
			return err
		}
		if !isAdmin && author.String != userID {
			return thunderdome.ErrTimeEntryForbidden
		}

		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_time_entry WHERE project_id = $1 AND id = $2`, projectID, entryID,
		); err != nil {
			return fmt.Errorf("delete time entry error: %w", err)
		}

		return nil
	})
}
