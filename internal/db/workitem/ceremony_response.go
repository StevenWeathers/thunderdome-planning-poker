package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ListPendingCeremonies gets the occurrences of the project's ceremonies the person is asked about, which ended within
// thunderdome.CeremonyPendingDays days and weren't answered, the latest first
func (s *Service) ListPendingCeremonies(ctx context.Context, projectID string, userID string, now time.Time,
) ([]*thunderdome.PendingCeremonyOccurrence, error) {
	pending := make([]*thunderdome.PendingCeremonyOccurrence, 0)
	ceremonies, err := s.ListCeremonies(ctx, projectID)
	if err != nil {
		return nil, err
	}

	answered := make(map[string]bool)
	rows, err := s.DB.QueryContext(ctx,
		`SELECT a.ceremony_id, to_char(a.occurrence_date, 'YYYY-MM-DD')
		FROM thunderdome.project_ceremony_response a
		JOIN thunderdome.project_ceremony r ON r.id = a.ceremony_id
		WHERE r.project_id = $1 AND a.user_id = $2 AND a.occurrence_date >= $3::date - 2`,
		projectID, userID, now.AddDate(0, 0, -thunderdome.CeremonyPendingDays).Format(time.DateOnly))
	if err != nil {
		return nil, fmt.Errorf("list ceremony responses error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, date string
		if err := rows.Scan(&id, &date); err != nil {
			return nil, fmt.Errorf("scan ceremony response error: %w", err)
		}
		answered[id+date] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list ceremony responses error: %w", err)
	}

	for _, ceremony := range ceremonies {
		if !ceremony.AsksAbout(userID) {
			continue
		}
		for _, occurrence := range ceremony.Finished(now) {
			if answered[ceremony.ID+occurrence.Date] {
				continue
			}
			pending = append(pending, &thunderdome.PendingCeremonyOccurrence{
				CeremonyID: ceremony.ID, Title: ceremony.Title, CategoryID: ceremony.CategoryID,
				CategoryName: ceremony.CategoryName, CategoryColor: ceremony.CategoryColor,
				DurationMinutes: ceremony.DurationMinutes, Date: occurrence.Date,
				StartsAt: occurrence.StartsAt, EndsAt: occurrence.EndsAt,
			})
		}
	}
	// newest first, by start then by title so the order is the same on every read
	sort.SliceStable(pending, func(i, j int) bool {
		if !pending[i].StartsAt.Equal(pending[j].StartsAt) {
			return pending[i].StartsAt.After(pending[j].StartsAt)
		}

		return pending[i].Title < pending[j].Title
	})

	return pending, nil
}

// answerCeremony records the person's answer to an occurrence, and what time it logged, in one step so that an
// occurrence is only ever answered once. It returns the ID of the time logged.
func (s *Service) answerCeremony(ctx context.Context, projectID string, ceremonyID string, userID string, day time.Time,
	now time.Time, status string, minutes int,
) (entryID string, err error) {
	ceremony, err := s.GetCeremony(ctx, projectID, ceremonyID)
	if err != nil {
		return "", err
	}
	date := day.Format(time.DateOnly)
	var occurrence *thunderdome.CeremonyOccurrence
	if ceremony.AsksAbout(userID) {
		for _, candidate := range ceremony.Finished(now) {
			if candidate.Date == date {
				occurrence = &candidate
				break
			}
		}
	}
	if occurrence == nil {
		return "", thunderdome.ErrCeremonyOccurrenceNotPending
	}

	err = s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var inserted bool
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_ceremony_response (ceremony_id, user_id, occurrence_date, status)
			VALUES ($1, $2, $3::date, $4) ON CONFLICT DO NOTHING RETURNING TRUE`,
			ceremonyID, userID, date, status,
		).Scan(&inserted); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return thunderdome.ErrCeremonyOccurrenceNotPending
			}
			return fmt.Errorf("answer ceremony error: %w", err)
		}
		if minutes == 0 {
			minutes = ceremony.DurationMinutes
		}
		if status != "CONFIRMED" {
			return nil
		}

		if err := ensureOpenTimeCategory(ctx, tx, projectID, ceremony.CategoryID); err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_time_entry
				(project_id, user_id, category_id, ceremony_id, minutes, started_at, description)
			VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			projectID, userID, ceremony.CategoryID, ceremonyID, minutes, occurrence.StartsAt, ceremony.Title,
		).Scan(&entryID); err != nil {
			return timeEntryWriteError("create ceremony time entry", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_ceremony_response SET entry_id = $4
			WHERE ceremony_id = $1 AND user_id = $2 AND occurrence_date = $3::date`,
			ceremonyID, userID, date, entryID,
		); err != nil {
			return fmt.Errorf("link ceremony time entry error: %w", err)
		}

		return nil
	})

	return entryID, err
}

// ConfirmCeremonyOccurrence logs the time of a ceremony the person attended, minutes long, which have been checked.
// Without minutes it is as long as the ceremony.
func (s *Service) ConfirmCeremonyOccurrence(ctx context.Context, projectID string, ceremonyID string, userID string,
	day time.Time, minutes int, now time.Time,
) (*thunderdome.TimeEntry, error) {
	if minutes < 0 || minutes > thunderdome.TimeEntryMaxMinutes {
		return nil, thunderdome.ErrTimeEntryInvalid
	}
	id, err := s.answerCeremony(ctx, projectID, ceremonyID, userID, day, now, "CONFIRMED", minutes)
	if err != nil {
		return nil, err
	}

	return s.getTimeEntry(ctx, projectID, id)
}

// SkipCeremonyOccurrence records that the person didn't attend, so it is not asked about again
func (s *Service) SkipCeremonyOccurrence(ctx context.Context, projectID string, ceremonyID string, userID string,
	day time.Time, now time.Time,
) error {
	_, err := s.answerCeremony(ctx, projectID, ceremonyID, userID, day, now, "SKIPPED", 0)

	return err
}
