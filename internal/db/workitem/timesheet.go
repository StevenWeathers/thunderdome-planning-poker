package workitem

import (
	"context"
	"fmt"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ListTimesheet gets the time logged in a project from the first to the last day, which are dates in the viewer's time
// zone, offsetMinutes ahead of UTC. Time counts on the day it started, on work items and on time categories alike. The
// rows are limited to one member's time when a user is given, the members are not.
func (s *Service) ListTimesheet(ctx context.Context, projectID string, from time.Time, to time.Time,
	offsetMinutes int, userID string,
) (*thunderdome.Timesheet, error) {
	// the viewer's days, as the moments they begin and end
	offset := time.Duration(offsetMinutes) * time.Minute
	start := from.Add(-offset)
	end := to.AddDate(0, 0, 1).Add(-offset)

	timesheet := &thunderdome.Timesheet{
		From:         from.Format(time.DateOnly),
		To:           to.Format(time.DateOnly),
		Members:      make([]*thunderdome.TimesheetMember, 0),
		Rows:         make([]*thunderdome.TimesheetRow, 0),
		CategoryRows: make([]*thunderdome.TimesheetCategoryRow, 0),
	}

	members, err := s.DB.QueryContext(ctx,
		`SELECT COALESCE(t.user_id::text, ''), COALESCE(u.name, ''), SUM(t.minutes)
		FROM (
			SELECT w.user_id, w.time_spent_minutes AS minutes
			FROM thunderdome.project_item_worklog w
			WHERE w.project_id = $1 AND w.started_at >= $2 AND w.started_at < $3
			UNION ALL
			SELECT e.user_id, e.minutes
			FROM thunderdome.project_time_entry e
			WHERE e.project_id = $1 AND e.started_at >= $2 AND e.started_at < $3
		) t
		LEFT JOIN thunderdome.users u ON u.id = t.user_id
		GROUP BY t.user_id, u.name
		ORDER BY u.name NULLS LAST, t.user_id`,
		projectID, start, end,
	)
	if err != nil {
		return nil, fmt.Errorf("list timesheet members error: %w", err)
	}
	defer members.Close()
	for members.Next() {
		member := &thunderdome.TimesheetMember{}
		if err := members.Scan(&member.ID, &member.Name, &member.TotalMinutes); err != nil {
			return nil, fmt.Errorf("scan timesheet member error: %w", err)
		}
		timesheet.Members = append(timesheet.Members, member)
	}
	if err := members.Err(); err != nil {
		return nil, fmt.Errorf("list timesheet members error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT COALESCE(w.user_id::text, ''), i.id, i.item_key, i.title,
			to_char((w.started_at AT TIME ZONE 'UTC') + $4::int * INTERVAL '1 minute', 'YYYY-MM-DD') AS day,
			SUM(w.time_spent_minutes)
		FROM thunderdome.project_item_worklog w
		JOIN thunderdome.project_item i ON i.id = w.item_id
		WHERE w.project_id = $1 AND w.started_at >= $2 AND w.started_at < $3
			AND ($5 = '' OR w.user_id = NULLIF($5, '')::uuid)
		GROUP BY w.user_id, i.id, i.item_key, i.title, day
		ORDER BY day, i.item_key, w.user_id`,
		projectID, start, end, offsetMinutes, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list timesheet error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		row := &thunderdome.TimesheetRow{}
		if err := rows.Scan(&row.UserID, &row.ItemID, &row.ItemKey, &row.ItemTitle, &row.Date, &row.Minutes); err != nil {
			return nil, fmt.Errorf("scan timesheet row error: %w", err)
		}
		timesheet.Rows = append(timesheet.Rows, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list timesheet error: %w", err)
	}

	categoryRows, err := s.DB.QueryContext(ctx,
		`SELECT COALESCE(e.user_id::text, ''), c.id, c.name, c.color,
			to_char((e.started_at AT TIME ZONE 'UTC') + $4::int * INTERVAL '1 minute', 'YYYY-MM-DD') AS day,
			SUM(e.minutes)
		FROM thunderdome.project_time_entry e
		JOIN thunderdome.project_time_category c ON c.id = e.category_id
		WHERE e.project_id = $1 AND e.started_at >= $2 AND e.started_at < $3
			AND ($5 = '' OR e.user_id = NULLIF($5, '')::uuid)
		GROUP BY e.user_id, c.id, c.name, c.color, c.sort_order, day
		ORDER BY day, c.sort_order, LOWER(c.name), c.id, e.user_id`,
		projectID, start, end, offsetMinutes, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list timesheet categories error: %w", err)
	}
	defer categoryRows.Close()
	for categoryRows.Next() {
		row := &thunderdome.TimesheetCategoryRow{}
		if err := categoryRows.Scan(&row.UserID, &row.CategoryID, &row.CategoryName, &row.CategoryColor, &row.Date,
			&row.Minutes); err != nil {
			return nil, fmt.Errorf("scan timesheet category row error: %w", err)
		}
		timesheet.CategoryRows = append(timesheet.CategoryRows, row)
	}
	if err := categoryRows.Err(); err != nil {
		return nil, fmt.Errorf("list timesheet categories error: %w", err)
	}

	return timesheet, nil
}
