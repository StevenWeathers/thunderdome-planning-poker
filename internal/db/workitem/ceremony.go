package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const ceremonyColumns = `r.id, r.project_id, r.category_id, c.name, c.color, r.title, r.duration_minutes,
	to_char(r.start_time, 'HH24:MI'), r.time_zone, r.weekdays, r.interval_weeks, to_char(r.start_date, 'YYYY-MM-DD'),
	COALESCE(to_char(r.end_date, 'YYYY-MM-DD'), ''), r.active, r.all_members, r.created_at`

const ceremonyTables = `FROM thunderdome.project_ceremony r
	JOIN thunderdome.project_time_category c ON c.id = r.category_id`

func scanCeremony(row interface{ Scan(dest ...any) error }) (*thunderdome.ProjectCeremony, error) {
	r := &thunderdome.ProjectCeremony{Attendees: make([]*thunderdome.ItemAssignee, 0), CancelledDates: make([]string, 0)}
	var weekdays int
	if err := row.Scan(&r.ID, &r.ProjectID, &r.CategoryID, &r.CategoryName, &r.CategoryColor, &r.Title,
		&r.DurationMinutes, &r.StartTime, &r.TimeZone, &weekdays, &r.IntervalWeeks, &r.StartDate, &r.EndDate, &r.Active,
		&r.AllMembers, &r.CreatedAt); err != nil {
		return nil, err
	}
	r.Weekdays = thunderdome.CeremonyWeekdays(weekdays)

	return r, nil
}

func ceremonyWriteError(action string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrCeremonyNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		// a category of another project
		return thunderdome.ErrTimeCategoryNotFound
	}

	return fmt.Errorf("%s error: %w", action, err)
}

// listCeremonies gets the ceremonies of a project, or one of them, with the people they are limited to
func (s *Service) listCeremonies(ctx context.Context, projectID string, ceremonyID string,
) ([]*thunderdome.ProjectCeremony, error) {
	ceremonies := make([]*thunderdome.ProjectCeremony, 0)
	byID := map[string]*thunderdome.ProjectCeremony{}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+ceremonyColumns+` `+ceremonyTables+`
		WHERE r.project_id = $1 AND ($2 = '' OR r.id = NULLIF($2, '')::uuid)
		ORDER BY r.start_time, LOWER(r.title), r.id`,
		projectID, ceremonyID)
	if err != nil {
		return nil, fmt.Errorf("list ceremonies error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		r, err := scanCeremony(rows)
		if err != nil {
			return nil, fmt.Errorf("scan ceremony error: %w", err)
		}
		ceremonies = append(ceremonies, r)
		byID[r.ID] = r
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list ceremonies error: %w", err)
	}

	attendees, err := s.DB.QueryContext(ctx,
		`SELECT `+assigneeColumns+`, a.ceremony_id
		FROM thunderdome.project_ceremony_attendee a
		JOIN thunderdome.project_ceremony r ON r.id = a.ceremony_id
		JOIN thunderdome.users u ON u.id = a.user_id
		WHERE r.project_id = $1 AND ($2 = '' OR r.id = NULLIF($2, '')::uuid)
		ORDER BY u.name, u.id`,
		projectID, ceremonyID)
	if err != nil {
		return nil, fmt.Errorf("list ceremony attendees error: %w", err)
	}
	defer attendees.Close()
	for attendees.Next() {
		u := &thunderdome.ItemAssignee{}
		var id string
		if err := scanAssignee(attendees, u, &id); err != nil {
			return nil, fmt.Errorf("scan ceremony attendee error: %w", err)
		}
		if r := byID[id]; r != nil {
			r.Attendees = append(r.Attendees, u)
		}
	}
	if err := attendees.Err(); err != nil {
		return nil, fmt.Errorf("list ceremony attendees error: %w", err)
	}

	cancelled, err := s.DB.QueryContext(ctx,
		`SELECT x.ceremony_id, to_char(x.occurrence_date, 'YYYY-MM-DD')
		FROM thunderdome.project_ceremony_cancellation x
		JOIN thunderdome.project_ceremony r ON r.id = x.ceremony_id
		WHERE r.project_id = $1 AND ($2 = '' OR r.id = NULLIF($2, '')::uuid)
		ORDER BY x.occurrence_date`,
		projectID, ceremonyID)
	if err != nil {
		return nil, fmt.Errorf("list ceremony cancellations error: %w", err)
	}
	defer cancelled.Close()
	for cancelled.Next() {
		var id, date string
		if err := cancelled.Scan(&id, &date); err != nil {
			return nil, fmt.Errorf("scan ceremony cancellation error: %w", err)
		}
		if r := byID[id]; r != nil {
			r.CancelledDates = append(r.CancelledDates, date)
		}
	}
	if err := cancelled.Err(); err != nil {
		return nil, fmt.Errorf("list ceremony cancellations error: %w", err)
	}

	return ceremonies, nil
}

// ListCeremonies gets a project's ceremonies by the time of day they start
func (s *Service) ListCeremonies(ctx context.Context, projectID string) ([]*thunderdome.ProjectCeremony, error) {
	return s.listCeremonies(ctx, projectID, "")
}

// GetCeremony gets one of a project's ceremonies
func (s *Service) GetCeremony(ctx context.Context, projectID string, ceremonyID string,
) (*thunderdome.ProjectCeremony, error) {
	ceremonies, err := s.listCeremonies(ctx, projectID, ceremonyID)
	if err != nil {
		return nil, err
	}
	if len(ceremonies) == 0 {
		return nil, thunderdome.ErrCeremonyNotFound
	}

	return ceremonies[0], nil
}

// writeCeremonyAttendees names the people a ceremony is limited to, who must have access to the project
func writeCeremonyAttendees(ctx context.Context, tx *sql.Tx, projectID string, ceremonyID string,
	input thunderdome.CeremonyInput,
) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_ceremony_attendee WHERE ceremony_id = $1`, ceremonyID,
	); err != nil {
		return fmt.Errorf("clear ceremony attendees error: %w", err)
	}
	if len(input.AttendeeIDs) == 0 {
		return nil
	}

	people, err := assignableUsers(ctx, tx, projectID, input.AttendeeIDs)
	if err != nil {
		return err
	}
	if len(people) != len(input.AttendeeIDs) {
		return thunderdome.ErrCeremonyInvalid
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_ceremony_attendee (ceremony_id, user_id)
		SELECT $1, u FROM unnest($2::text[]::uuid[]) AS u`,
		ceremonyID, input.AttendeeIDs,
	); err != nil {
		return fmt.Errorf("create ceremony attendees error: %w", err)
	}

	return nil
}

// CreateCeremony adds a ceremony, whose input has been normalized, to a project
func (s *Service) CreateCeremony(ctx context.Context, projectID string, userID string,
	input thunderdome.CeremonyInput,
) (*thunderdome.ProjectCeremony, error) {
	var id string
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		// the project lock keeps simultaneous ceremonies from passing the limit together
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.project_ceremony WHERE project_id = $1`, projectID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count ceremonies error: %w", err)
		}
		if count >= thunderdome.CeremoniesMax {
			return thunderdome.ErrCeremonyLimitReached
		}
		// time can't be logged against an archived category, so nothing is scheduled for one
		if err := ensureOpenTimeCategory(ctx, tx, projectID, input.CategoryID); err != nil {
			return err
		}

		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_ceremony
				(project_id, category_id, title, duration_minutes, start_time, time_zone, weekdays, interval_weeks,
				start_date, end_date, active, all_members, created_by)
			VALUES ($1, $2, $3, $4, $5::time, $6, $7, $8, $9::date, NULLIF($10, '')::date, $11, $12, NULLIF($13, '')::uuid)
			RETURNING id`,
			projectID, input.CategoryID, input.Title, input.DurationMinutes, input.StartTime, input.TimeZone,
			thunderdome.CeremonyWeekdaysMask(input.Weekdays), input.IntervalWeeks, input.StartDate, input.EndDate,
			input.Active, input.AllMembers, userID,
		).Scan(&id); err != nil {
			return ceremonyWriteError("create ceremony", err)
		}

		return writeCeremonyAttendees(ctx, tx, projectID, id, input)
	})
	if err != nil {
		return nil, err
	}

	return s.GetCeremony(ctx, projectID, id)
}

// UpdateCeremony changes a ceremony, whose input has been normalized
func (s *Service) UpdateCeremony(ctx context.Context, projectID string, ceremonyID string,
	input thunderdome.CeremonyInput,
) (*thunderdome.ProjectCeremony, error) {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		// a ceremony may keep the category it has even once archived, but can only move to an open one
		var current string
		if err := tx.QueryRowContext(ctx,
			`SELECT category_id FROM thunderdome.project_ceremony WHERE project_id = $1 AND id = $2`,
			projectID, ceremonyID).Scan(&current); err != nil {
			return ceremonyWriteError("find ceremony", err)
		}
		if current != input.CategoryID {
			if err := ensureOpenTimeCategory(ctx, tx, projectID, input.CategoryID); err != nil {
				return err
			}
		}

		var id string
		if err := tx.QueryRowContext(ctx,
			`UPDATE thunderdome.project_ceremony
			SET category_id = $3, title = $4, duration_minutes = $5, start_time = $6::time, time_zone = $7, weekdays = $8,
				interval_weeks = $9, start_date = $10::date, end_date = NULLIF($11, '')::date, active = $12,
				all_members = $13, updated_at = NOW()
			WHERE project_id = $1 AND id = $2 RETURNING id`,
			projectID, ceremonyID, input.CategoryID, input.Title, input.DurationMinutes, input.StartTime,
			input.TimeZone, thunderdome.CeremonyWeekdaysMask(input.Weekdays), input.IntervalWeeks, input.StartDate,
			input.EndDate, input.Active, input.AllMembers,
		).Scan(&id); err != nil {
			return ceremonyWriteError("update ceremony", err)
		}

		return writeCeremonyAttendees(ctx, tx, projectID, id, input)
	})
	if err != nil {
		return nil, err
	}

	return s.GetCeremony(ctx, projectID, ceremonyID)
}

// DeleteCeremony removes a ceremony. The time already logged from it stays, no longer linked to it.
func (s *Service) DeleteCeremony(ctx context.Context, projectID string, ceremonyID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_ceremony WHERE project_id = $1 AND id = $2`, projectID, ceremonyID)
		if err != nil {
			return fmt.Errorf("delete ceremony error: %w", err)
		}
		if n, _ := result.RowsAffected(); n == 0 {
			return thunderdome.ErrCeremonyNotFound
		}

		return nil
	})
}

// CancelCeremonyOccurrence calls off the ceremony on one day it would be held, or brings it back. The day is in the
// ceremony's own time zone.
func (s *Service) CancelCeremonyOccurrence(ctx context.Context, projectID string, ceremonyID string, day time.Time,
	userID string, cancelled bool,
) (*thunderdome.ProjectCeremony, error) {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var exists bool
		if err := tx.QueryRowContext(ctx,
			`SELECT TRUE FROM thunderdome.project_ceremony WHERE project_id = $1 AND id = $2`, projectID, ceremonyID,
		).Scan(&exists); err != nil {
			return ceremonyWriteError("find ceremony", err)
		}

		date := day.Format(time.DateOnly)
		if !cancelled {
			if _, err := tx.ExecContext(ctx,
				`DELETE FROM thunderdome.project_ceremony_cancellation WHERE ceremony_id = $1 AND occurrence_date = $2::date`,
				ceremonyID, date,
			); err != nil {
				return fmt.Errorf("restore ceremony occurrence error: %w", err)
			}

			return nil
		}

		// only a day the ceremony is held on is called off
		ceremony, err := s.GetCeremony(ctx, projectID, ceremonyID)
		if err != nil {
			return err
		}
		if len(ceremony.Occurrences(day, day)) == 0 {
			return thunderdome.ErrCeremonyOccurrenceInvalid
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_ceremony_cancellation (ceremony_id, occurrence_date, cancelled_by)
			VALUES ($1, $2::date, NULLIF($3, '')::uuid) ON CONFLICT DO NOTHING`,
			ceremonyID, date, userID,
		); err != nil {
			return fmt.Errorf("cancel ceremony occurrence error: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.GetCeremony(ctx, projectID, ceremonyID)
}

// GetCeremonySettings gets how a project treats its ceremonies, the defaults for a project that never set them
func (s *Service) GetCeremonySettings(ctx context.Context, projectID string) (thunderdome.CeremonySettings, error) {
	var settings thunderdome.CeremonySettings
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COALESCE((SELECT subtract_from_capacity FROM thunderdome.project_ceremony_setting WHERE project_id = $1), FALSE)`,
		projectID,
	).Scan(&settings.SubtractFromCapacity); err != nil {
		return settings, fmt.Errorf("get ceremony settings error: %w", err)
	}

	return settings, nil
}

// SetCeremonySettings sets how a project treats its ceremonies
func (s *Service) SetCeremonySettings(ctx context.Context, projectID string, settings thunderdome.CeremonySettings) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_ceremony_setting (project_id, subtract_from_capacity) VALUES ($1, $2)
			ON CONFLICT (project_id) DO UPDATE SET subtract_from_capacity = EXCLUDED.subtract_from_capacity,
				updated_at = NOW()`,
			projectID, settings.SubtractFromCapacity,
		); err != nil {
			return fmt.Errorf("set ceremony settings error: %w", err)
		}

		return nil
	})
}
