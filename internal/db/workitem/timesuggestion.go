package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// a source finds the time a person may have spent on the project that ended since a moment
type timeSuggestionSource func(ctx context.Context, s *Service, projectID string, userID string, since time.Time,
) ([]*thunderdome.TimeSuggestion, error)

var timeSuggestionSources = []timeSuggestionSource{pokerSuggestions, retroSuggestions, storyboardSuggestions}

// pokerSuggestions are the finished games linked to the project the person played in. The time is the voting on its
// stories, else the length of the game.
func pokerSuggestions(ctx context.Context, s *Service, projectID string, userID string, since time.Time,
) ([]*thunderdome.TimeSuggestion, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT p.id, COALESCE(p.name, ''), p.created_date, p.end_time,
			COALESCE((SELECT SUM(EXTRACT(EPOCH FROM st.voteend_time - st.votestart_time))
				FROM thunderdome.poker_story st
				WHERE st.poker_id = p.id AND st.voteend_time > st.votestart_time), 0)
		FROM thunderdome.poker p
		JOIN thunderdome.project_poker pp ON pp.poker_id = p.id AND pp.project_id = $1
		JOIN thunderdome.poker_user pu ON pu.poker_id = p.id AND pu.user_id = $2 AND pu.spectator = false
		WHERE p.end_time IS NOT NULL AND p.end_time >= $3`,
		projectID, userID, since)
	if err != nil {
		return nil, fmt.Errorf("list poker time suggestions error: %w", err)
	}
	defer rows.Close()

	suggestions := make([]*thunderdome.TimeSuggestion, 0)
	for rows.Next() {
		suggestion := &thunderdome.TimeSuggestion{SourceType: thunderdome.TimeSourcePoker}
		var voting float64
		if err := rows.Scan(&suggestion.SourceID, &suggestion.Name, &suggestion.StartedAt, &suggestion.EndedAt,
			&voting); err != nil {
			return nil, fmt.Errorf("scan poker time suggestion error: %w", err)
		}
		suggestion.Minutes = thunderdome.SuggestedMinutes(time.Duration(voting * float64(time.Second)))
		if suggestion.Minutes == nil {
			suggestion.Minutes = thunderdome.SuggestedMinutes(suggestion.EndedAt.Sub(suggestion.StartedAt))
		}
		suggestions = append(suggestions, suggestion)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list poker time suggestions error: %w", err)
	}

	return suggestions, nil
}

// ListTimeSuggestions gets the time the person may have spent on the project's games, retros and storyboards that
// ended in the last thunderdome.TimeSuggestionDays days and that they haven't confirmed or dismissed, the latest first
func (s *Service) ListTimeSuggestions(ctx context.Context, projectID string, userID string, now time.Time,
) ([]*thunderdome.TimeSuggestion, error) {
	since := now.AddDate(0, 0, -thunderdome.TimeSuggestionDays)
	suggestions := make([]*thunderdome.TimeSuggestion, 0)
	for _, source := range timeSuggestionSources {
		found, err := source(ctx, s, projectID, userID, since)
		if err != nil {
			return nil, err
		}
		suggestions = append(suggestions, found...)
	}

	answered := make(map[string]bool)
	rows, err := s.DB.QueryContext(ctx,
		`SELECT source_type, source_id FROM thunderdome.project_time_suggestion_answer
		WHERE project_id = $1 AND user_id = $2`, projectID, userID)
	if err != nil {
		return nil, fmt.Errorf("list time suggestion answers error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var sourceType, sourceID string
		if err := rows.Scan(&sourceType, &sourceID); err != nil {
			return nil, fmt.Errorf("scan time suggestion answer error: %w", err)
		}
		answered[sourceType+sourceID] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list time suggestion answers error: %w", err)
	}

	open := make([]*thunderdome.TimeSuggestion, 0, len(suggestions))
	categories, err := s.ListTimeCategories(ctx, projectID, false)
	if err != nil {
		return nil, err
	}
	ceremonies, err := s.ListCeremonies(ctx, projectID)
	if err != nil {
		return nil, err
	}
	responses, err := s.ceremonyResponses(ctx, projectID, userID, now)
	if err != nil {
		return nil, err
	}
	for _, suggestion := range suggestions {
		if answered[suggestion.SourceType+suggestion.SourceID] {
			continue
		}
		suggestion.CategoryID = thunderdome.SuggestedCategoryID(categories, suggestion.SourceType)
		if heldInCeremony(suggestion, ceremonies, responses, userID) {
			// that time was already logged from the ceremony
			continue
		}
		open = append(open, suggestion)
	}
	// the latest first, then by name so that the order is the same on every read
	sort.SliceStable(open, func(i, j int) bool {
		if !open[i].EndedAt.Equal(open[j].EndedAt) {
			return open[i].EndedAt.After(open[j].EndedAt)
		}

		return strings.ToLower(open[i].Name) < strings.ToLower(open[j].Name)
	})

	return open, nil
}

// heldInCeremony ties a suggestion to the scheduled occurrence its time falls in, among the ceremonies of the same
// category the person is asked about, so that both are not offered for the same time. It says when the person
// already confirmed that occurrence, as then the time is logged. An occurrence they skipped is left alone, as it
// says they weren't there but the game or retro says they were.
func heldInCeremony(suggestion *thunderdome.TimeSuggestion, ceremonies []*thunderdome.ProjectCeremony,
	responses map[string]string, userID string,
) (confirmed bool) {
	if suggestion.CategoryID == "" {
		return false
	}
	start, end := suggestion.Span()
	for _, ceremony := range ceremonies {
		if ceremony.CategoryID != suggestion.CategoryID || !ceremony.AsksAbout(userID) {
			continue
		}
		for _, occurrence := range ceremony.Occurrences(start.AddDate(0, 0, -1), end.AddDate(0, 0, 1)) {
			if occurrence.Cancelled || !occurrence.Overlaps(start, end) {
				continue
			}
			switch responses[ceremony.ID+occurrence.Date] {
			case thunderdome.CeremonyResponseConfirmed:
				return true
			case thunderdome.CeremonyResponseSkipped:
				continue
			}
			suggestion.CeremonyID, suggestion.CeremonyTitle = ceremony.ID, ceremony.Title
			suggestion.OccurrenceDate = occurrence.Date

			return false
		}
	}

	return false
}

// answerTimeSuggestion records what the person did with a suggestion, and the time it logged when they confirmed it,
// in one step so that a source is only ever answered once by a person
func (s *Service) answerTimeSuggestion(ctx context.Context, projectID string, userID string, sourceType string,
	sourceID string, now time.Time, confirmation *thunderdome.TimeSuggestionConfirmation,
) (string, error) {
	suggestions, err := s.ListTimeSuggestions(ctx, projectID, userID, now)
	if err != nil {
		return "", err
	}
	var found *thunderdome.TimeSuggestion
	for _, suggestion := range suggestions {
		if suggestion.SourceType == sourceType && suggestion.SourceID == sourceID {
			found = suggestion
			break
		}
	}
	if found == nil {
		return "", thunderdome.ErrTimeSuggestionNotFound
	}

	status := "DISMISSED"
	if confirmation != nil {
		status = "CONFIRMED"
	}
	var entryID string
	err = s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var inserted bool
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_time_suggestion_answer (project_id, user_id, source_type, source_id, status)
			VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING RETURNING TRUE`,
			projectID, userID, sourceType, sourceID, status,
		).Scan(&inserted); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return thunderdome.ErrTimeSuggestionNotFound
			}
			return fmt.Errorf("answer time suggestion error: %w", err)
		}
		if confirmation == nil {
			return nil
		}

		if err := ensureOpenTimeCategory(ctx, tx, projectID, confirmation.CategoryID); err != nil {
			return err
		}
		description := confirmation.Description
		if description == "" {
			description = found.Name
		}
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_time_entry
				(project_id, user_id, category_id, ceremony_id, source_type, source_id, minutes, started_at, description)
			VALUES ($1, $2, $3, NULLIF($4, '')::uuid, $5, $6, $7, $8, $9) RETURNING id`,
			projectID, userID, confirmation.CategoryID, found.CeremonyID, sourceType, sourceID, confirmation.Minutes,
			found.StartedAt, description,
		).Scan(&entryID); err != nil {
			return timeEntryWriteError("create suggested time entry", err)
		}
		if found.CeremonyID != "" {
			// the scheduled occurrence is answered by the same time, never logged a second time
			var linked bool
			if err := tx.QueryRowContext(ctx,
				`INSERT INTO thunderdome.project_ceremony_response
					(ceremony_id, user_id, occurrence_date, status, entry_id)
				VALUES ($1, $2, $3::date, 'CONFIRMED', $4) ON CONFLICT DO NOTHING RETURNING TRUE`,
				found.CeremonyID, userID, found.OccurrenceDate, entryID,
			).Scan(&linked); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return thunderdome.ErrCeremonyOccurrenceNotPending
				}
				return fmt.Errorf("answer suggested ceremony error: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_time_suggestion_answer SET entry_id = $5
			WHERE project_id = $1 AND source_type = $2 AND source_id = $3 AND user_id = $4`,
			projectID, sourceType, sourceID, userID, entryID,
		); err != nil {
			return fmt.Errorf("link suggested time entry error: %w", err)
		}

		return nil
	})

	return entryID, err
}

// ConfirmTimeSuggestion logs the time of a suggestion, whose minutes, category and description have been checked
func (s *Service) ConfirmTimeSuggestion(ctx context.Context, projectID string, userID string, sourceType string,
	sourceID string, confirmation thunderdome.TimeSuggestionConfirmation, now time.Time,
) (*thunderdome.TimeEntry, error) {
	id, err := s.answerTimeSuggestion(ctx, projectID, userID, sourceType, sourceID, now, &confirmation)
	if err != nil {
		return nil, err
	}

	return s.getTimeEntry(ctx, projectID, id)
}

// DismissTimeSuggestion records that the person spent no time on it, so it is not suggested again
func (s *Service) DismissTimeSuggestion(ctx context.Context, projectID string, userID string, sourceType string,
	sourceID string, now time.Time,
) error {
	_, err := s.answerTimeSuggestion(ctx, projectID, userID, sourceType, sourceID, now, nil)

	return err
}

// retroSuggestions are the completed retros linked to the project the person took part in. The time runs from the
// start of the retro to when it was completed.
func retroSuggestions(ctx context.Context, s *Service, projectID string, userID string, since time.Time,
) ([]*thunderdome.TimeSuggestion, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT r.id, COALESCE(r.name, ''), r.created_date, r.completed_date
		FROM thunderdome.retro r
		JOIN thunderdome.project_retro pr ON pr.retro_id = r.id AND pr.project_id = $1
		JOIN thunderdome.retro_user ru ON ru.retro_id = r.id AND ru.user_id = $2 AND ru.spectator = false
		WHERE r.phase = 'completed' AND r.completed_date >= $3`,
		projectID, userID, since)
	if err != nil {
		return nil, fmt.Errorf("list retro time suggestions error: %w", err)
	}
	defer rows.Close()

	suggestions := make([]*thunderdome.TimeSuggestion, 0)
	for rows.Next() {
		suggestion := &thunderdome.TimeSuggestion{SourceType: thunderdome.TimeSourceRetro}
		if err := rows.Scan(&suggestion.SourceID, &suggestion.Name, &suggestion.StartedAt, &suggestion.EndedAt); err != nil {
			return nil, fmt.Errorf("scan retro time suggestion error: %w", err)
		}
		suggestion.Minutes = thunderdome.SuggestedMinutes(suggestion.EndedAt.Sub(suggestion.StartedAt))
		suggestions = append(suggestions, suggestion)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list retro time suggestions error: %w", err)
	}

	return suggestions, nil
}

// storyboardSuggestions are the storyboards linked to the project the person took part in that were updated in the
// window. A storyboard keeps no duration, so the minutes are left for the person to say, and it is suggested for the
// day it was last updated.
func storyboardSuggestions(ctx context.Context, s *Service, projectID string, userID string, since time.Time,
) ([]*thunderdome.TimeSuggestion, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT b.id, COALESCE(b.name, ''), b.updated_date
		FROM thunderdome.storyboard b
		JOIN thunderdome.project_storyboard pb ON pb.storyboard_id = b.id AND pb.project_id = $1
		JOIN thunderdome.storyboard_user bu ON bu.storyboard_id = b.id AND bu.user_id = $2
		WHERE b.updated_date >= $3`,
		projectID, userID, since)
	if err != nil {
		return nil, fmt.Errorf("list storyboard time suggestions error: %w", err)
	}
	defer rows.Close()

	suggestions := make([]*thunderdome.TimeSuggestion, 0)
	for rows.Next() {
		suggestion := &thunderdome.TimeSuggestion{SourceType: thunderdome.TimeSourceStoryboard}
		if err := rows.Scan(&suggestion.SourceID, &suggestion.Name, &suggestion.EndedAt); err != nil {
			return nil, fmt.Errorf("scan storyboard time suggestion error: %w", err)
		}
		suggestion.StartedAt = suggestion.EndedAt
		suggestions = append(suggestions, suggestion)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list storyboard time suggestions error: %w", err)
	}

	return suggestions, nil
}
