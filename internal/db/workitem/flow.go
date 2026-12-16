package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// dayStart is the start of the day a moment is in, in the viewer's time zone
func dayStart(moment time.Time, zone *time.Location) time.Time {
	year, month, day := moment.In(zone).Date()

	return time.Date(year, month, day, 0, 0, 0, 0, zone)
}

// lastMoment is the end of a day, or now when the day isn't over
func lastMoment(day time.Time, now time.Time) time.Time {
	moment := day.AddDate(0, 0, 1).Add(-time.Microsecond)
	if moment.After(now) {
		return now
	}

	return moment
}

// flowDays is the days a period of days ends the day of now with, oldest first
func flowDays(days int, now time.Time, zone *time.Location) []time.Time {
	today := dayStart(now, zone)
	result := make([]time.Time, 0)
	for back := days - 1; back >= 0; back-- {
		result = append(result, today.AddDate(0, 0, -back))
	}

	return result
}

// cumulativeFlow counts the work in each status category at the end of each of the days. Work that was archived or
// closed without being delivered is not part of it.
func cumulativeFlow(items map[string]replayItem, days []time.Time, now time.Time) []*thunderdome.FlowDay {
	for _, item := range items {
		sortChanges(item.changes)
	}

	result := make([]*thunderdome.FlowDay, 0, len(days))
	for _, day := range days {
		moment := lastMoment(day, now)
		entry := &thunderdome.FlowDay{Date: day.Format(time.DateOnly)}
		for _, item := range items {
			state, existed := item.stateAt(moment)
			if !existed || state.archived || state.dropped {
				continue
			}
			switch state.category {
			case thunderdome.ItemCategoryDone:
				entry.Done++
			case thunderdome.ItemCategoryInProgress:
				entry.InProgress++
			default:
				entry.ToDo++
			}
		}
		result = append(result, entry)
	}

	return result
}

// createdResolved counts the moments that fall on each of the days
func createdResolved(days []time.Time, created []time.Time, resolved []time.Time, zone *time.Location,
) []*thunderdome.CreatedResolvedDay {
	result := make([]*thunderdome.CreatedResolvedDay, 0, len(days))
	index := make(map[string]*thunderdome.CreatedResolvedDay, len(days))
	for _, day := range days {
		entry := &thunderdome.CreatedResolvedDay{Date: day.Format(time.DateOnly)}
		result = append(result, entry)
		index[entry.Date] = entry
	}
	for _, moment := range created {
		if entry, ok := index[dayStart(moment, zone).Format(time.DateOnly)]; ok {
			entry.Created++
		}
	}
	for _, moment := range resolved {
		if entry, ok := index[dayStart(moment, zone).Format(time.DateOnly)]; ok {
			entry.Resolved++
		}
	}

	return result
}

// GetCumulativeFlow counts a project's work by status category at the end of each of the last days, in days
// offsetMinutes ahead of UTC
func (s *Service) GetCumulativeFlow(ctx context.Context, projectID string, filter thunderdome.ReportFilter,
	offsetMinutes int,
) (*thunderdome.CumulativeFlow, error) {
	ids, err := queryIDs(ctx, s.DB,
		`SELECT i.id FROM thunderdome.project_item i
		WHERE i.project_id = $1 AND ($2 = '' OR i.type_id::text = $2) AND `+labeled("$3"),
		projectID, filter.TypeID, filter.Label,
	)
	if err != nil {
		return nil, err
	}
	items, err := s.replayItems(ctx, projectID, ids)
	if err != nil {
		return nil, err
	}

	// the database's clock stamped the history, so it says what now is
	var now time.Time
	if err := s.DB.QueryRowContext(ctx, `SELECT NOW()`).Scan(&now); err != nil {
		return nil, fmt.Errorf("get report time error: %w", err)
	}
	zone := time.FixedZone("viewer", offsetMinutes*60)

	return &thunderdome.CumulativeFlow{Days: cumulativeFlow(items, flowDays(filter.Days, now, zone), now)}, nil
}

// queryTimes reads the moments a query selects
func (s *Service) queryTimes(ctx context.Context, query string, args ...any) ([]time.Time, error) {
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list report times error: %w", err)
	}
	defer rows.Close()

	times := make([]time.Time, 0)
	for rows.Next() {
		var moment time.Time
		if err := rows.Scan(&moment); err != nil {
			return nil, fmt.Errorf("scan report time error: %w", err)
		}
		times = append(times, moment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list report times error: %w", err)
	}

	return times, nil
}

// GetCreatedResolved counts the work items created and resolved on each of the last days, in days offsetMinutes ahead
// of UTC. Resolving is a move into a done status that delivers the work, so an item reopened and finished again counts
// again.
func (s *Service) GetCreatedResolved(ctx context.Context, projectID string, filter thunderdome.ReportFilter,
	offsetMinutes int,
) (*thunderdome.CreatedResolved, error) {
	var now time.Time
	if err := s.DB.QueryRowContext(ctx, `SELECT NOW()`).Scan(&now); err != nil {
		return nil, fmt.Errorf("get report time error: %w", err)
	}
	zone := time.FixedZone("viewer", offsetMinutes*60)
	period := flowDays(filter.Days, now, zone)
	since := period[0]

	created, err := s.queryTimes(ctx,
		`SELECT i.created_at FROM thunderdome.project_item i
		WHERE i.project_id = $1 AND i.created_at >= $2 AND ($3 = '' OR i.type_id::text = $3) AND `+labeled("$4"),
		projectID, since, filter.TypeID, filter.Label,
	)
	if err != nil {
		return nil, err
	}
	resolved, err := s.queryTimes(ctx,
		`SELECT h.created_at FROM thunderdome.project_item_history h
		JOIN thunderdome.project_item i ON i.id = h.item_id
		LEFT JOIN thunderdome.item_status st ON st.id = (h.new_value->0->>'id')::uuid
		WHERE i.project_id = $1 AND h.field = $2 AND h.created_at >= $3
			AND h.new_value->0->>'category' = $4 AND COALESCE(h.old_value->0->>'category', '') <> $4
			AND NOT COALESCE(st.not_delivered, false) AND ($5 = '' OR i.type_id::text = $5)
			AND `+labeled("$6"),
		projectID, thunderdome.ItemHistoryStatus, since, thunderdome.ItemCategoryDone, filter.TypeID, filter.Label,
	)
	if err != nil {
		return nil, err
	}

	return &thunderdome.CreatedResolved{Days: createdResolved(period, created, resolved, zone)}, nil
}

// releaseBurnup follows a release day by day from first to last, each day showing how it stood when it ended
func releaseBurnup(items map[string]replayItem, releaseID string, first, last time.Time, end time.Time,
	zone *time.Location,
) []*thunderdome.ReleaseBurnupDay {
	for _, item := range items {
		sortChanges(item.changes)
	}
	inRelease := func(state replayState) bool { return state.releaseID == releaseID }

	result := make([]*thunderdome.ReleaseBurnupDay, 0)
	for day := first; !day.After(last); day = day.AddDate(0, 0, 1) {
		entry := &thunderdome.ReleaseBurnupDay{Date: day.Format(time.DateOnly)}
		if !day.After(dayStart(end, zone)) {
			total, remaining := workAt(items, inRelease, lastMoment(day, end))
			done := thunderdome.Amount{Items: total.Items - remaining.Items, Points: total.Points - remaining.Points}
			entry.Scope, entry.Done = &total, &done
		}
		result = append(result, entry)
	}

	return result
}

// GetReleaseBurnup follows the work in a release against what of it is finished, from when it started, or was
// created, until it was released or is due, in days offsetMinutes ahead of UTC. At most ReleaseBurnupMaxDays are
// shown, the latest.
func (s *Service) GetReleaseBurnup(ctx context.Context, projectID string, releaseID string, offsetMinutes int,
) (*thunderdome.ReleaseBurnup, error) {
	zone := time.FixedZone("viewer", offsetMinutes*60)
	var startDate, targetDate string
	var createdAt time.Time
	var releasedAt sql.NullTime
	err := s.DB.QueryRowContext(ctx,
		`SELECT COALESCE(to_char(start_date, 'YYYY-MM-DD'), ''), COALESCE(to_char(target_date, 'YYYY-MM-DD'), ''),
			created_at, released_at
		FROM thunderdome.project_release WHERE project_id = $1 AND id = $2`,
		projectID, releaseID,
	).Scan(&startDate, &targetDate, &createdAt, &releasedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrReleaseNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find release for burnup error: %w", err)
	}

	ids, err := s.groupCandidates(ctx, projectID, "release_id", thunderdome.ItemHistoryRelease, releaseID)
	if err != nil {
		return nil, err
	}
	items, err := s.replayItems(ctx, projectID, ids)
	if err != nil {
		return nil, err
	}

	// the database's clock stamped the history, so it says what now is
	var now time.Time
	if err := s.DB.QueryRowContext(ctx, `SELECT NOW()`).Scan(&now); err != nil {
		return nil, fmt.Errorf("get report time error: %w", err)
	}

	// what has happened runs until now, or until the release came out
	end := now
	if releasedAt.Valid && releasedAt.Time.Before(now) {
		end = releasedAt.Time
	}
	first := dayStart(createdAt, zone)
	if date, err := time.ParseInLocation(time.DateOnly, startDate, zone); err == nil {
		first = date
	}
	last := dayStart(end, zone)
	// a release due after it is released, or before today, is shown up to its due date, an unreleased one to today
	if date, err := time.ParseInLocation(time.DateOnly, targetDate, zone); err == nil && date.After(last) {
		last = date
	}
	if first.After(last) {
		first = last
	}
	if earliest := last.AddDate(0, 0, -(thunderdome.ReleaseBurnupMaxDays - 1)); first.Before(earliest) {
		first = earliest
	}

	return &thunderdome.ReleaseBurnup{
		TargetDate: targetDate,
		Days:       releaseBurnup(items, releaseID, first, last, end, zone),
	}, nil
}
