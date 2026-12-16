package availability

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Querier is what loading availability needs of the database
type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// SprintWindow is a sprint with dates, which are YYYY-MM-DD
type SprintWindow struct {
	ID    string
	Start string
	End   string
}

// SprintAvailability is who can work how many days in a set of sprints
type SprintAvailability struct {
	windows  map[string]SprintWindow
	profiles map[string]thunderdome.Availability
	timeOff  map[string][]thunderdome.DateRange
	holidays map[string][]thunderdome.Holiday
}

// Days is how many of its days the user works in the sprint, with their working days, time off and the holidays that
// apply to the sprint taken into account
func (a *SprintAvailability) Days(sprintID string, userID string) int {
	w, ok := a.windows[sprintID]
	if !ok {
		return 0
	}
	holidays := make(map[string]bool)
	for _, h := range a.holidays[sprintID] {
		holidays[h.Date] = true
	}
	profile := a.Profile(userID)

	return thunderdome.AvailableDays(w.Start, w.End, profile.WorkingDays, a.timeOff[userID], holidays)
}

// Profile is the user's working days and focus factor, the default for someone who hasn't set them
func (a *SprintAvailability) Profile(userID string) thunderdome.Availability {
	if p, ok := a.profiles[userID]; ok {
		return p
	}

	return thunderdome.DefaultAvailability()
}

// Holidays are the days off that apply to the sprint
func (a *SprintAvailability) Holidays(sprintID string) []thunderdome.Holiday {
	if h := a.holidays[sprintID]; h != nil {
		return h
	}

	return make([]thunderdome.Holiday, 0)
}

// LoadSprintAvailability gets what is needed to tell how many days the users work in the sprints. Holidays are those
// of the teams in each sprint: its own team, or for a sprint of the whole project the teams the project belongs to or
// is shared with, along with the department and organization above them and those that own the project.
func LoadSprintAvailability(ctx context.Context, q Querier, windows []SprintWindow, userIDs []string,
) (*SprintAvailability, error) {
	a := &SprintAvailability{
		windows:  make(map[string]SprintWindow, len(windows)),
		profiles: make(map[string]thunderdome.Availability),
		timeOff:  make(map[string][]thunderdome.DateRange),
		holidays: make(map[string][]thunderdome.Holiday),
	}
	if len(windows) == 0 {
		return a, nil
	}

	sprintIDs := make([]string, 0, len(windows))
	first, last := windows[0].Start, windows[0].End
	for _, w := range windows {
		a.windows[w.ID] = w
		sprintIDs = append(sprintIDs, w.ID)
		first, last = min(first, w.Start), max(last, w.End)
	}

	if len(userIDs) > 0 {
		if err := a.loadPeople(ctx, q, userIDs, first, last); err != nil {
			return nil, err
		}
	}

	rows, err := q.QueryContext(ctx,
		`WITH sprint_teams AS (
			SELECT sp.id AS sprint_id, sp.team_id FROM thunderdome.project_sprint sp
			WHERE sp.id = ANY($1::text[]::uuid[]) AND sp.team_id IS NOT NULL
			UNION
			SELECT sp.id, p.team_id FROM thunderdome.project_sprint sp
			JOIN thunderdome.project p ON p.id = sp.project_id
			WHERE sp.id = ANY($1::text[]::uuid[]) AND sp.team_id IS NULL AND p.team_id IS NOT NULL
			UNION
			SELECT sp.id, pt.team_id FROM thunderdome.project_sprint sp
			JOIN thunderdome.project_team pt ON pt.project_id = sp.project_id
			WHERE sp.id = ANY($1::text[]::uuid[]) AND sp.team_id IS NULL
		), scope AS (
			SELECT st.sprint_id, st.team_id, t.department_id,
				COALESCE(t.organization_id, od.organization_id) AS organization_id
			FROM sprint_teams st
			JOIN thunderdome.team t ON t.id = st.team_id
			LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
			UNION
			SELECT sp.id, NULL::uuid, p.department_id, COALESCE(p.organization_id, od.organization_id)
			FROM thunderdome.project_sprint sp
			JOIN thunderdome.project p ON p.id = sp.project_id
			LEFT JOIN thunderdome.organization_department od ON od.id = p.department_id
			WHERE sp.id = ANY($1::text[]::uuid[]) AND sp.team_id IS NULL
				AND (p.department_id IS NOT NULL OR p.organization_id IS NOT NULL)
		)
		SELECT DISTINCT sc.sprint_id, h.id, h.name, to_char(h.holiday_date, 'YYYY-MM-DD'),
			CASE WHEN h.team_id IS NOT NULL THEN 'team' WHEN h.department_id IS NOT NULL THEN 'department'
				ELSE 'organization' END
		FROM scope sc
		JOIN thunderdome.project_sprint sp ON sp.id = sc.sprint_id
		JOIN thunderdome.calendar_holiday h ON h.holiday_date BETWEEN sp.start_date AND sp.end_date
			AND (h.team_id = sc.team_id OR h.department_id = sc.department_id
				OR h.organization_id = sc.organization_id)
		ORDER BY 4, 3, 2`, sprintIDs)
	if err != nil {
		return nil, fmt.Errorf("list sprint holidays error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var sprintID string
		var h thunderdome.Holiday
		if err := rows.Scan(&sprintID, &h.ID, &h.Name, &h.Date, &h.Scope); err != nil {
			return nil, fmt.Errorf("scan sprint holiday error: %w", err)
		}
		a.holidays[sprintID] = append(a.holidays[sprintID], h)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint holidays error: %w", err)
	}

	return a, nil
}

// loadPeople gets the working days of the users and their time off between the dates
func (a *SprintAvailability) loadPeople(ctx context.Context, q Querier, userIDs []string, first string, last string,
) error {
	userIDs = slices.Compact(slices.Sorted(slices.Values(userIDs)))

	rows, err := q.QueryContext(ctx,
		`SELECT user_id, working_days, focus_percent FROM thunderdome.user_availability
		WHERE user_id = ANY($1::text[]::uuid[])`, userIDs)
	if err != nil {
		return fmt.Errorf("list availability error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var mask int
		var p thunderdome.Availability
		if err := rows.Scan(&id, &mask, &p.FocusPercent); err != nil {
			return fmt.Errorf("scan availability error: %w", err)
		}
		p.WorkingDays = thunderdome.WorkingDaysFromMask(mask)
		a.profiles[id] = p
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list availability error: %w", err)
	}

	off, err := q.QueryContext(ctx,
		`SELECT user_id, to_char(start_date, 'YYYY-MM-DD'), to_char(end_date, 'YYYY-MM-DD')
		FROM thunderdome.user_time_off
		WHERE user_id = ANY($1::text[]::uuid[]) AND end_date >= $2::date AND start_date <= $3::date`,
		userIDs, first, last)
	if err != nil {
		return fmt.Errorf("list time off error: %w", err)
	}
	defer off.Close()
	for off.Next() {
		var id string
		var r thunderdome.DateRange
		if err := off.Scan(&id, &r.Start, &r.End); err != nil {
			return fmt.Errorf("scan time off error: %w", err)
		}
		a.timeOff[id] = append(a.timeOff[id], r)
	}
	if err := off.Err(); err != nil {
		return fmt.Errorf("list time off error: %w", err)
	}

	return nil
}
