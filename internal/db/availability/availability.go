// Package availability keeps when people work, their time off and the holidays of their teams, departments and
// organizations, and works out from them how many days people can give a sprint.
package availability

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service is the data service for availability, time off and holidays
type Service struct {
	DB *sql.DB
}

const assigneeColumns = `u.id, u.name, COALESCE(u.email, ''), u.avatar, COALESCE(u.picture, '')`

func scanAssignee(row interface{ Scan(dest ...any) error }, a *thunderdome.ItemAssignee, extra ...any) error {
	var email string
	if err := row.Scan(append([]any{&a.ID, &a.Name, &email, &a.Avatar, &a.PictureURL}, extra...)...); err != nil {
		return err
	}
	a.GravatarHash = db.CreateGravatarHash(email)

	return nil
}

// ListTeamAvailability gets the working days and focus factor of the team's members, the default for those who
// haven't set theirs
func (s *Service) ListTeamAvailability(ctx context.Context, teamID string) ([]*thunderdome.TeamMemberAvailability, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+assigneeColumns+`, COALESCE(a.working_days, 62), COALESCE(a.focus_percent, 100)
		FROM thunderdome.active_team_user tu
		JOIN thunderdome.users u ON u.id = tu.user_id
		LEFT JOIN thunderdome.user_availability a ON a.user_id = u.id
		WHERE tu.team_id = $1
		ORDER BY lower(u.name), u.id`, teamID)
	if err != nil {
		return nil, fmt.Errorf("list team availability error: %w", err)
	}
	defer rows.Close()

	members := make([]*thunderdome.TeamMemberAvailability, 0)
	for rows.Next() {
		m := &thunderdome.TeamMemberAvailability{}
		var mask int
		if err := scanAssignee(rows, &m.User, &mask, &m.FocusPercent); err != nil {
			return nil, fmt.Errorf("scan team availability error: %w", err)
		}
		m.WorkingDays = thunderdome.WorkingDaysFromMask(mask)
		members = append(members, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list team availability error: %w", err)
	}

	return members, nil
}

// SetTeamMemberAvailability sets the working days and focus factor of a member of the team. The input must be
// normalized.
func (s *Service) SetTeamMemberAvailability(ctx context.Context, teamID string, userID string,
	input thunderdome.Availability,
) error {
	res, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.user_availability (user_id, working_days, focus_percent)
		SELECT tu.user_id, $3, $4 FROM thunderdome.active_team_user tu WHERE tu.team_id = $1 AND tu.user_id = $2
		ON CONFLICT (user_id) DO UPDATE SET working_days = EXCLUDED.working_days,
			focus_percent = EXCLUDED.focus_percent, updated_at = CURRENT_TIMESTAMP`,
		teamID, userID, thunderdome.WorkingDaysMask(input.WorkingDays), input.FocusPercent)
	if err != nil {
		return fmt.Errorf("set availability error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return thunderdome.ErrAvailabilityNotTeamMember
	}

	return nil
}

// ListTeamTimeOff gets the time off of the team's members that ends on or after from and starts on or before to,
// both YYYY-MM-DD and either optional, soonest first
func (s *Service) ListTeamTimeOff(ctx context.Context, teamID string, from string, to string,
) ([]*thunderdome.TimeOff, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+assigneeColumns+`, o.id, to_char(o.start_date, 'YYYY-MM-DD'), to_char(o.end_date, 'YYYY-MM-DD')
		FROM thunderdome.user_time_off o
		JOIN thunderdome.active_team_user tu ON tu.user_id = o.user_id AND tu.team_id = $1
		JOIN thunderdome.users u ON u.id = o.user_id
		WHERE ($2 = '' OR o.end_date >= NULLIF($2, '')::date) AND ($3 = '' OR o.start_date <= NULLIF($3, '')::date)
		ORDER BY o.start_date, o.end_date, lower(u.name), o.id`, teamID, from, to)
	if err != nil {
		return nil, fmt.Errorf("list team time off error: %w", err)
	}
	defer rows.Close()

	list := make([]*thunderdome.TimeOff, 0)
	for rows.Next() {
		t := &thunderdome.TimeOff{}
		if err := scanAssignee(rows, &t.User, &t.ID, &t.Start, &t.End); err != nil {
			return nil, fmt.Errorf("scan team time off error: %w", err)
		}
		list = append(list, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list team time off error: %w", err)
	}

	return list, nil
}

// CreateTeamTimeOff records time off for a member of the team. The input must be normalized.
func (s *Service) CreateTeamTimeOff(ctx context.Context, teamID string, userID string,
	input thunderdome.TimeOffInput,
) (string, error) {
	var id string
	err := s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.user_time_off (user_id, start_date, end_date)
		SELECT tu.user_id, $3::date, $4::date FROM thunderdome.active_team_user tu WHERE tu.team_id = $1 AND tu.user_id = $2
		RETURNING id`, teamID, userID, input.Start, input.End).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrAvailabilityNotTeamMember
	}
	if err != nil {
		return "", fmt.Errorf("create time off error: %w", err)
	}

	return id, nil
}

// TeamTimeOffUser gets who the time off belongs to, when they are in the team
func (s *Service) TeamTimeOffUser(ctx context.Context, teamID string, timeOffID string) (string, error) {
	var userID string
	err := s.DB.QueryRowContext(ctx,
		`SELECT o.user_id FROM thunderdome.user_time_off o
		JOIN thunderdome.active_team_user tu ON tu.user_id = o.user_id AND tu.team_id = $1
		WHERE o.id = $2`, teamID, timeOffID).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrTimeOffNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get time off error: %w", err)
	}

	return userID, nil
}

// DeleteTeamTimeOff removes the time off of a member of the team
func (s *Service) DeleteTeamTimeOff(ctx context.Context, teamID string, timeOffID string) error {
	res, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.user_time_off o
		WHERE o.id = $2 AND EXISTS (SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.user_id = o.user_id AND tu.team_id = $1)`,
		teamID, timeOffID)
	if err != nil {
		return fmt.Errorf("delete time off error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return thunderdome.ErrTimeOffNotFound
	}

	return nil
}

// Scope is where a holiday applies, exactly one of its IDs is set
type Scope struct {
	OrganizationID string
	DepartmentID   string
	TeamID         string
}

// ListHolidays gets the holidays that apply to the scope: those set for it, and for the department and organization
// above it. Soonest first.
func (s *Service) ListHolidays(ctx context.Context, scope Scope) ([]*thunderdome.Holiday, error) {
	rows, err := s.DB.QueryContext(ctx,
		`WITH scope AS (
			SELECT t.id AS team_id, t.department_id, COALESCE(t.organization_id, od.organization_id) AS organization_id
			FROM thunderdome.team t
			LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
			WHERE t.id = NULLIF($1, '')::uuid
			UNION ALL
			SELECT NULL, od.id, od.organization_id
			FROM thunderdome.organization_department od WHERE od.id = NULLIF($2, '')::uuid
			UNION ALL
			SELECT NULL, NULL, NULLIF($3, '')::uuid WHERE $3 <> ''
		)
		SELECT h.id, h.name, to_char(h.holiday_date, 'YYYY-MM-DD'),
			CASE WHEN h.team_id IS NOT NULL THEN 'team' WHEN h.department_id IS NOT NULL THEN 'department'
				ELSE 'organization' END
		FROM thunderdome.calendar_holiday h
		WHERE EXISTS (SELECT 1 FROM scope sc WHERE h.team_id = sc.team_id OR h.department_id = sc.department_id
			OR h.organization_id = sc.organization_id)
		ORDER BY h.holiday_date, lower(h.name), h.id`,
		scope.TeamID, scope.DepartmentID, scope.OrganizationID)
	if err != nil {
		return nil, fmt.Errorf("list holidays error: %w", err)
	}
	defer rows.Close()

	list := make([]*thunderdome.Holiday, 0)
	for rows.Next() {
		h := &thunderdome.Holiday{}
		if err := rows.Scan(&h.ID, &h.Name, &h.Date, &h.Scope); err != nil {
			return nil, fmt.Errorf("scan holiday error: %w", err)
		}
		list = append(list, h)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list holidays error: %w", err)
	}

	return list, nil
}

// CreateHoliday adds a holiday to the scope, which must have exactly one ID. The input must be normalized.
func (s *Service) CreateHoliday(ctx context.Context, scope Scope, input thunderdome.HolidayInput,
) (*thunderdome.Holiday, error) {
	column, id, name, err := scope.column()
	if err != nil {
		return nil, err
	}
	h := &thunderdome.Holiday{Name: input.Name, Date: input.Date, Scope: name}
	if err := s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.calendar_holiday (`+column+`, name, holiday_date) VALUES ($1, $2, $3::date)
		RETURNING id`, id, input.Name, input.Date).Scan(&h.ID); err != nil {
		return nil, fmt.Errorf("create holiday error: %w", err)
	}

	return h, nil
}

// DeleteHoliday removes a holiday that was set for the scope, not one it inherits
func (s *Service) DeleteHoliday(ctx context.Context, scope Scope, holidayID string) error {
	column, id, _, err := scope.column()
	if err != nil {
		return err
	}
	res, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.calendar_holiday WHERE id = $1 AND `+column+` = $2`, holidayID, id)
	if err != nil {
		return fmt.Errorf("delete holiday error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return thunderdome.ErrHolidayNotFound
	}

	return nil
}

// column is the holiday column for the scope, its ID and name
func (s Scope) column() (column string, id string, name string, err error) {
	switch {
	case s.TeamID != "" && s.DepartmentID == "" && s.OrganizationID == "":
		return "team_id", s.TeamID, "team", nil
	case s.DepartmentID != "" && s.TeamID == "" && s.OrganizationID == "":
		return "department_id", s.DepartmentID, "department", nil
	case s.OrganizationID != "" && s.TeamID == "" && s.DepartmentID == "":
		return "organization_id", s.OrganizationID, "organization", nil
	}

	return "", "", "", thunderdome.ErrHolidayNotFound
}
