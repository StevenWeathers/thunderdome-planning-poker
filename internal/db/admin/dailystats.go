package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// dailyStatRecords lists every record that is counted, with when it was made and whether it is in the totals
const dailyStatRecords = `
	kinds (kind) AS (VALUES ('users_registered'), ('users_guest'), ('organizations'), ('teams'), ('projects'),
		('games'), ('retros'), ('sprint_reviews'), ('storyboards'), ('work_items'), ('wiki_pages'), ('diagrams'),
		('sketchboards')),
	records (kind, created, live) AS (
		SELECT CASE WHEN email IS NULL THEN 'users_guest' ELSE 'users_registered' END, created_date, TRUE
		FROM thunderdome.users
		UNION ALL SELECT 'organizations', created_date, TRUE FROM thunderdome.organization
		UNION ALL SELECT 'teams', created_date, TRUE FROM thunderdome.team
		UNION ALL SELECT 'projects', created_at, TRUE FROM thunderdome.project
		UNION ALL SELECT 'games', created_date, TRUE FROM thunderdome.poker
		UNION ALL SELECT 'retros', created_date, TRUE FROM thunderdome.retro
		UNION ALL SELECT 'sprint_reviews', created_date, TRUE FROM thunderdome.sprint_review
		UNION ALL SELECT 'storyboards', created_date, TRUE FROM thunderdome.storyboard
		UNION ALL SELECT 'work_items', created_at, TRUE FROM thunderdome.project_item
		UNION ALL SELECT 'wiki_pages', created_at, deleted_at IS NULL FROM thunderdome.wiki_page
		UNION ALL SELECT 'diagrams', created_at, TRUE FROM thunderdome.diagram
		UNION ALL SELECT 'sketchboards', created_at, TRUE FROM thunderdome.sketchboard
	)`

// RecordDailyStats records the current UTC day's counts, replacing what was recorded earlier that day, so it can be
// run again and by several instances. It also completes the new counts of the day before, when that was recorded, with
// what was made after its last run. The database's clock is used so that instances agree on the day.
func (d *Service) RecordDailyStats(ctx context.Context) error {
	// new counts only go up, so that deleting a record doesn't undo what was made that day
	if _, err := d.DB.ExecContext(ctx, `
		WITH today (day, start) AS (
			SELECT (NOW() AT TIME ZONE 'UTC')::date, date_trunc('day', NOW() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
		),`+dailyStatRecords+`,
		counts AS (
			SELECT k.kind, COUNT(*) FILTER (WHERE r.live) AS total,
				COUNT(*) FILTER (WHERE r.created >= t.start) AS made
			FROM kinds k CROSS JOIN today t LEFT JOIN records r ON r.kind = k.kind
			GROUP BY k.kind
		),
		active (metric, value) AS (
			SELECT w.metric, COUNT(u.id)
			FROM (VALUES ('active_users_1d', 1), ('active_users_7d', 7), ('active_users_30d', 30)) w (metric, days)
			CROSS JOIN today t
			LEFT JOIN thunderdome.users u ON u.email IS NOT NULL
				AND u.last_active >= t.start - (w.days - 1) * INTERVAL '24 hours'
			GROUP BY w.metric
		)
		INSERT INTO thunderdome.daily_stat AS s (day, metric, value)
		SELECT t.day, m.metric, m.value FROM today t CROSS JOIN (
			SELECT kind || '_total' AS metric, total AS value FROM counts
			UNION ALL SELECT kind || '_new', made FROM counts
			UNION ALL SELECT metric, value FROM active
		) m
		ORDER BY m.metric
		ON CONFLICT (day, metric) DO UPDATE SET
			value = CASE WHEN s.metric LIKE '%\_new' THEN GREATEST(s.value, EXCLUDED.value) ELSE EXCLUDED.value END,
			estimated = FALSE`); err != nil {
		return fmt.Errorf("unable to record daily stats: %w", err)
	}

	if _, err := d.DB.ExecContext(ctx, `
		WITH today (start) AS (SELECT date_trunc('day', NOW() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'),`+
		dailyStatRecords+`
		UPDATE thunderdome.daily_stat s SET value = c.made
		FROM (
			SELECT r.kind || '_new' AS metric, COUNT(*) AS made
			FROM records r CROSS JOIN today t
			WHERE r.created >= t.start - INTERVAL '24 hours' AND r.created < t.start
			GROUP BY r.kind
		) c
		WHERE s.day = (NOW() AT TIME ZONE 'UTC')::date - 1 AND s.metric = c.metric
			AND NOT s.estimated AND s.value < c.made`); err != nil {
		return fmt.Errorf("unable to complete the daily stats of the day before: %w", err)
	}

	return nil
}

// ListDailyStats gets what was recorded of the metrics from one day through another, oldest first
func (d *Service) ListDailyStats(ctx context.Context, from, to time.Time, metrics []string) ([]*thunderdome.DailyStat, error) {
	rows, err := d.DB.QueryContext(ctx, `
		SELECT to_char(day, 'YYYY-MM-DD'), metric, value, estimated FROM thunderdome.daily_stat
		WHERE day BETWEEN $1::date AND $2::date AND metric = ANY($3)
		ORDER BY day, metric`,
		from.Format(time.DateOnly), to.Format(time.DateOnly), metrics)
	if err != nil {
		return nil, fmt.Errorf("unable to list daily stats: %w", err)
	}
	defer rows.Close()

	stats := make([]*thunderdome.DailyStat, 0)
	for rows.Next() {
		s := &thunderdome.DailyStat{}
		if err := rows.Scan(&s.Day, &s.Metric, &s.Value, &s.Estimated); err != nil {
			return nil, fmt.Errorf("unable to read daily stats: %w", err)
		}
		stats = append(stats, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("unable to list daily stats: %w", err)
	}

	return stats, nil
}
