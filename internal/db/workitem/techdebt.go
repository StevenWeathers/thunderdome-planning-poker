package workitem

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// monthStart is the first moment of the month a moment is in, in the viewer's time zone
func monthStart(moment time.Time, zone *time.Location) time.Time {
	year, month, _ := moment.In(zone).Date()

	return time.Date(year, month, 1, 0, 0, 0, 0, zone)
}

// techDebtMonths gets the months the report covers, oldest first, ending with the one now is in
func techDebtMonths(months int, now time.Time, zone *time.Location) []time.Time {
	// the handler only allows the periods offered, this keeps the allocation bounded whatever calls it
	if months < 1 || months > thunderdome.TechDebtMaxMonths {
		months = thunderdome.TechDebtMaxMonths
	}
	current := monthStart(now, zone)
	result := make([]time.Time, 0, thunderdome.TechDebtMaxMonths)
	for back := months - 1; back >= 0; back-- {
		result = append(result, current.AddDate(0, -back, 0))
	}

	return result
}

// finishedAt is the moment an item that is done was last moved into a done status, or when it was created for one with
// no history, as for imported items. It is a lateral join that needs the item as `i`.
const finishedAt = `CROSS JOIN LATERAL (
	SELECT COALESCE(MAX(h.created_at) FILTER (WHERE h.new_value->0->>'category' = 'done'
			AND COALESCE(h.old_value->0->>'category', '') <> 'done'), i.created_at) AS at
	FROM thunderdome.project_item_history h
	WHERE h.item_id = i.id AND h.field = ANY($3::text[])
) fin`

// GetTechDebtReport shows how much of a project's delivered work and open backlog is tech debt. Which work is debt is
// as it is flagged now, except that the open debt of a past month only counts from when it was flagged.
func (s *Service) GetTechDebtReport(ctx context.Context, projectID string, filter thunderdome.TechDebtReportFilter,
) (*thunderdome.TechDebtReport, error) {
	var now time.Time
	if err := s.DB.QueryRowContext(ctx, `SELECT NOW()`).Scan(&now); err != nil {
		return nil, fmt.Errorf("get report time error: %w", err)
	}
	zone := time.FixedZone("viewer", filter.OffsetMinutes*60)
	starts := techDebtMonths(filter.Months, now, zone)
	report := &thunderdome.TechDebtReport{Months: make([]*thunderdome.TechDebtMonth, 0, thunderdome.TechDebtMaxMonths)}
	index := make(map[string]*thunderdome.TechDebtMonth, thunderdome.TechDebtMaxMonths)
	ends := make([]time.Time, 0, thunderdome.TechDebtMaxMonths)
	for position, start := range starts {
		month := &thunderdome.TechDebtMonth{Month: start.Format("2006-01")}
		report.Months = append(report.Months, month)
		index[month.Month] = month
		end := start.AddDate(0, 1, 0).Add(-time.Microsecond)
		if position == len(starts)-1 || end.After(now) {
			end = now
		}
		ends = append(ends, end)
	}
	statusFields := []string{thunderdome.ItemHistoryCreated, thunderdome.ItemHistoryStatus}

	// work delivered in each month
	rows, err := s.DB.QueryContext(ctx,
		`SELECT to_char(fin.at + make_interval(mins => $2), 'YYYY-MM'), COUNT(*), COUNT(*) FILTER (WHERE i.tech_debt)
		FROM thunderdome.project_item i
		JOIN thunderdome.item_status st ON st.id = i.status_id AND st.category = 'done' AND NOT st.not_delivered
		`+finishedAt+`
		WHERE i.project_id = $1 AND i.archived_at IS NULL AND fin.at >= $4
		GROUP BY 1`,
		projectID, filter.OffsetMinutes, statusFields, starts[0],
	)
	if err != nil {
		return nil, fmt.Errorf("list tech debt completed error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var month string
		var share thunderdome.TechDebtShare
		if err := rows.Scan(&month, &share.Total, &share.Debt); err != nil {
			return nil, fmt.Errorf("scan tech debt completed error: %w", err)
		}
		if entry, ok := index[month]; ok {
			entry.Completed = share
			report.Completed.Total += share.Total
			report.Completed.Debt += share.Debt
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list tech debt completed error: %w", err)
	}

	// the work that was open when each month ended: made by then, and not finished until after
	backlog, err := s.DB.QueryContext(ctx,
		`SELECT m.position, COUNT(*), COUNT(*) FILTER (WHERE w.tech_debt AND w.flagged_at <= m.end_at)
		FROM unnest($2::timestamptz[]) WITH ORDINALITY AS m(end_at, position)
		JOIN (
			SELECT i.created_at, i.tech_debt, COALESCE(i.tech_debt_at, i.created_at) AS flagged_at,
				CASE WHEN st.category = 'done' THEN fin.at END AS closed_at
			FROM thunderdome.project_item i
			JOIN thunderdome.item_status st ON st.id = i.status_id
			`+finishedAt+`
			WHERE i.project_id = $1 AND i.archived_at IS NULL
		) w ON w.created_at <= m.end_at AND (w.closed_at IS NULL OR w.closed_at > m.end_at)
		GROUP BY m.position`,
		projectID, ends, statusFields,
	)
	if err != nil {
		return nil, fmt.Errorf("list tech debt backlog error: %w", err)
	}
	defer backlog.Close()
	for backlog.Next() {
		var position int
		var share thunderdome.TechDebtShare
		if err := backlog.Scan(&position, &share.Total, &share.Debt); err != nil {
			return nil, fmt.Errorf("scan tech debt backlog error: %w", err)
		}
		if position >= 1 && position <= len(report.Months) {
			report.Months[position-1].Backlog = share
		}
	}
	if err := backlog.Err(); err != nil {
		return nil, fmt.Errorf("list tech debt backlog error: %w", err)
	}
	// the open backlog now is the last month's, which ends now
	report.Backlog = report.Months[len(report.Months)-1].Backlog

	if report.Sprints, err = s.techDebtSprints(ctx, projectID); err != nil {
		return nil, err
	}
	if err := s.techDebtAges(ctx, projectID, report); err != nil {
		return nil, err
	}

	return report, nil
}

// techDebtSprints gets the work the latest completed sprints delivered, oldest first
func (s *Service) techDebtSprints(ctx context.Context, projectID string) ([]*thunderdome.TechDebtSprint, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT sp.id, sp.name, sp.completed_at,
			COUNT(*) FILTER (WHERE r.at_end AND r.end_category = $2 AND NOT r.end_not_delivered),
			COUNT(*) FILTER (WHERE r.at_end AND r.end_category = $2 AND NOT r.end_not_delivered AND i.tech_debt)
		FROM thunderdome.project_sprint sp
		LEFT JOIN thunderdome.project_sprint_item r ON r.sprint_id = sp.id
		LEFT JOIN thunderdome.project_item i ON i.id = r.item_id
		WHERE sp.project_id = $1 AND sp.completed_at IS NOT NULL
		GROUP BY sp.id
		ORDER BY sp.completed_at DESC, sp.id
		LIMIT $3`,
		projectID, thunderdome.ItemCategoryDone, thunderdome.VelocitySprints,
	)
	if err != nil {
		return nil, fmt.Errorf("list tech debt sprints error: %w", err)
	}
	defer rows.Close()

	sprints := make([]*thunderdome.TechDebtSprint, 0)
	for rows.Next() {
		sprint := &thunderdome.TechDebtSprint{}
		if err := rows.Scan(&sprint.ID, &sprint.Name, &sprint.CompletedAt, &sprint.Completed.Total,
			&sprint.Completed.Debt); err != nil {
			return nil, fmt.Errorf("scan tech debt sprint error: %w", err)
		}
		sprints = append(sprints, sprint)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list tech debt sprints error: %w", err)
	}
	for left, right := 0, len(sprints)-1; left < right; left, right = left+1, right-1 {
		sprints[left], sprints[right] = sprints[right], sprints[left]
	}

	return sprints, nil
}

// techDebtAges groups the open debt by how long it has been flagged, and lists the oldest
func (s *Service) techDebtAges(ctx context.Context, projectID string, report *thunderdome.TechDebtReport) error {
	const age = `FLOOR(EXTRACT(EPOCH FROM NOW() - COALESCE(i.tech_debt_at, i.created_at)) / 86400)::int`
	ranges := thunderdome.TechDebtAgeRanges
	counts := make([]string, 0, len(ranges))
	report.Ages = make([]*thunderdome.TechDebtAgeBucket, 0, len(ranges))
	for position, from := range ranges {
		bucket := &thunderdome.TechDebtAgeBucket{FromDays: from}
		condition := fmt.Sprintf("age >= %d", from)
		if position+1 < len(ranges) {
			bucket.ToDays = ranges[position+1]
			condition += fmt.Sprintf(" AND age < %d", bucket.ToDays)
		}
		report.Ages = append(report.Ages, bucket)
		counts = append(counts, "COUNT(*) FILTER (WHERE "+condition+")")
	}

	// the ranges are the code's own numbers
	row := s.DB.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(age), 0), `+strings.Join(counts, ", ")+` FROM (
			SELECT `+age+` AS age FROM thunderdome.project_item i
			JOIN thunderdome.item_status st ON st.id = i.status_id AND st.category <> 'done'
			WHERE i.project_id = $1 AND i.archived_at IS NULL AND i.tech_debt
		) open`, projectID)
	dest := []any{&report.OldestAgeDays}
	for _, bucket := range report.Ages {
		dest = append(dest, &bucket.Items)
	}
	if err := row.Scan(dest...); err != nil {
		return fmt.Errorf("get tech debt ages error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT i.id, i.item_key, i.title, i.debt_impact, i.debt_effort, `+age+`
		FROM thunderdome.project_item i
		JOIN thunderdome.item_status st ON st.id = i.status_id AND st.category <> 'done'
		WHERE i.project_id = $1 AND i.archived_at IS NULL AND i.tech_debt
		ORDER BY COALESCE(i.tech_debt_at, i.created_at), i.id
		LIMIT $2`,
		projectID, thunderdome.TechDebtOpenListMax,
	)
	if err != nil {
		return fmt.Errorf("list open tech debt error: %w", err)
	}
	defer rows.Close()

	report.Open = make([]*thunderdome.TechDebtOpenItem, 0)
	for rows.Next() {
		item := &thunderdome.TechDebtOpenItem{}
		if err := rows.Scan(&item.ID, &item.ItemKey, &item.Title, &item.Impact, &item.Effort, &item.AgeDays); err != nil {
			return fmt.Errorf("scan open tech debt error: %w", err)
		}
		report.Open = append(report.Open, item)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list open tech debt error: %w", err)
	}

	return nil
}
