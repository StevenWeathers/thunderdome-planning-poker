package workitem

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/availability"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// capacityMembers selects who can give a sprint capacity, given the project ($1) and the sprint ($2). For a sprint of
// a team that is the team's members. For one of the whole project it is the project's own users and the members of the
// team it belongs to or the teams taking part in it. Viewers only watch, so they don't count.
const capacityMembers = `SELECT tu.user_id FROM thunderdome.active_team_user tu
	JOIN thunderdome.project_sprint sp ON sp.team_id = tu.team_id
	WHERE sp.id = $2 AND sp.project_id = $1 AND tu.role <> 'VIEWER'
	UNION
	SELECT pu.user_id FROM thunderdome.active_project_user pu
	WHERE pu.project_id = $1 AND pu.role <> 'VIEWER'
		AND EXISTS (SELECT 1 FROM thunderdome.project_sprint sp WHERE sp.id = $2 AND sp.team_id IS NULL)
	UNION
	SELECT tu.user_id FROM thunderdome.active_team_user tu
	WHERE tu.role <> 'VIEWER'
		AND EXISTS (SELECT 1 FROM thunderdome.project_sprint sp WHERE sp.id = $2 AND sp.team_id IS NULL)
		AND tu.team_id IN (
		SELECT team_id FROM thunderdome.project WHERE id = $1 AND team_id IS NOT NULL
		UNION
		SELECT team_id FROM thunderdome.project_team WHERE project_id = $1
	)`

// GetSprintCapacity gets what the sprint's members can give it, with the work planned in it and the velocity of the
// sprints before it to set it against
func (s *Service) GetSprintCapacity(ctx context.Context, projectID string, sprintID string,
) (*thunderdome.SprintCapacity, error) {
	sprint, err := s.GetSprint(ctx, projectID, sprintID)
	if err != nil {
		return nil, err
	}
	capacity := &thunderdome.SprintCapacity{
		WorkingDays:   thunderdome.WorkingDays(sprint.StartDate, sprint.EndDate),
		Members:       make([]*thunderdome.SprintCapacityMember, 0),
		PlannedPoints: sprint.Progress.Points,
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+assigneeColumns+`, c.user_id IS NOT NULL,
			COALESCE(c.points, 0)::float8, COALESCE(c.hours, 0)::float8, COALESCE(c.days_off, 0)::float8,
			COALESCE(c.allocation_percent, 100)
		FROM thunderdome.users u
		LEFT JOIN thunderdome.project_sprint_capacity c ON c.user_id = u.id AND c.sprint_id = $2
		WHERE u.id IN (`+capacityMembers+`) OR c.user_id IS NOT NULL
		ORDER BY lower(u.name), u.id`,
		projectID, sprintID,
	)
	if err != nil {
		return nil, fmt.Errorf("list sprint capacity error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		m := &thunderdome.SprintCapacityMember{}
		if err := scanAssignee(rows, &m.User, &m.Set, &m.Points, &m.Hours, &m.DaysOff, &m.AllocationPercent); err != nil {
			return nil, fmt.Errorf("scan sprint capacity error: %w", err)
		}
		capacity.Members = append(capacity.Members, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint capacity error: %w", err)
	}
	_ = rows.Close()

	if err := s.applyAvailability(ctx, sprint, capacity); err != nil {
		return nil, err
	}

	velocityTeam := thunderdome.SprintFilterNoTeam
	if sprint.TeamID != nil {
		velocityTeam = *sprint.TeamID
	}
	velocity, err := s.ListVelocity(ctx, projectID, velocityTeam)
	if err != nil {
		return nil, err
	}
	if len(velocity) > 0 {
		total := 0.0
		for _, v := range velocity {
			total += v.Completed.Points
		}
		average := total / float64(len(velocity))
		capacity.AverageVelocity = &average
	}

	return capacity, nil
}

// applyAvailability works out what each member gives the sprint from their capacity, working days, focus factor, time
// off and the holidays that apply, and sets it against the work assigned to them while the sprint is open
func (s *Service) applyAvailability(ctx context.Context, sprint *thunderdome.Sprint,
	capacity *thunderdome.SprintCapacity,
) error {
	userIDs := make([]string, 0, len(capacity.Members))
	for _, m := range capacity.Members {
		userIDs = append(userIDs, m.User.ID)
	}
	var windows []availability.SprintWindow
	if capacity.WorkingDays > 0 {
		windows = append(windows, availability.SprintWindow{ID: sprint.ID, Start: sprint.StartDate, End: sprint.EndDate})
	}
	avail, err := availability.LoadSprintAvailability(ctx, s.DB, windows, userIDs)
	if err != nil {
		return err
	}
	capacity.Holidays = avail.Holidays(sprint.ID)

	open := sprint.State != thunderdome.SprintCompleted
	plannedPoints, plannedHours := map[string]float64{}, map[string]float64{}
	if open {
		if plannedPoints, plannedHours, err = s.assigneeLoad(ctx, sprint.ID); err != nil {
			return err
		}
	}

	// the time of scheduled ceremonies is always shown, and taken from what members give only when the project says so
	ceremonies, err := s.ListCeremonies(ctx, sprint.ProjectID)
	if err != nil {
		return err
	}
	settings, err := s.GetCeremonySettings(ctx, sprint.ProjectID)
	if err != nil {
		return err
	}
	capacity.CeremoniesSubtracted = settings.SubtractFromCapacity
	ceremonyTotal := 0.0

	for _, m := range capacity.Members {
		m.FocusPercent = avail.Profile(m.User.ID).FocusPercent
		m.AvailableDays = avail.Days(sprint.ID, m.User.ID)
		m.PlannedPoints = round2(plannedPoints[m.User.ID])
		m.PlannedHours = round2(plannedHours[m.User.ID])
		m.CeremonyHours = thunderdome.CeremonyHoursInSprint(ceremonies, m.User.ID, sprint.StartDate, sprint.EndDate)
		ceremonyTotal += m.CeremonyHours
		if m.Set {
			m.EffectivePoints = thunderdome.EffectiveWith(m.Points, m.AllocationPercent, m.FocusPercent,
				m.AvailableDays, m.DaysOff, capacity.WorkingDays)
			m.EffectiveHours = thunderdome.EffectiveWith(m.Hours, m.AllocationPercent, m.FocusPercent,
				m.AvailableDays, m.DaysOff, capacity.WorkingDays)
			if settings.SubtractFromCapacity {
				// hours and points shrink by the same share
				fraction := thunderdome.CeremonyFraction(m.CeremonyHours, m.AllocationPercent, m.AvailableDays,
					m.DaysOff, capacity.WorkingDays)
				m.EffectivePoints = round2(m.EffectivePoints * fraction)
				m.EffectiveHours = round2(m.EffectiveHours * fraction)
			}
			capacity.Points += m.EffectivePoints
			capacity.Hours += m.EffectiveHours
		}
		m.Over = open && m.IsOver()
	}
	if len(capacity.Members) > 0 {
		capacity.CeremonyHoursPerPerson = round2(ceremonyTotal / float64(len(capacity.Members)))
	}

	return nil
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// assigneeLoad adds up the points and hours of the sprint's work for each person assigned to it, sharing the work of
// an item between those assigned. Dropped items are left out.
func (s *Service) assigneeLoad(ctx context.Context, sprintID string) (points map[string]float64,
	hours map[string]float64, err error,
) {
	points, hours = map[string]float64{}, map[string]float64{}
	const shared = `JOIN thunderdome.project_item_assignee a ON a.item_id = %s
		JOIN (SELECT item_id, COUNT(*)::numeric AS n FROM thunderdome.project_item_assignee GROUP BY item_id) ac
			ON ac.item_id = a.item_id`

	queries := []struct {
		into  map[string]float64
		query string
	}{
		{points, `SELECT a.user_id, SUM(m.points / ac.n)::float8 FROM (` + sprintMembers("$1") + `) m ` +
			fmt.Sprintf(shared, "m.id") + ` WHERE NOT m.dropped GROUP BY a.user_id`},
		{hours, `SELECT a.user_id, SUM(i.original_estimate_hours / ac.n)::float8 FROM thunderdome.project_item i
			JOIN thunderdome.item_status s ON s.id = i.status_id ` + fmt.Sprintf(shared, "i.id") + `
			WHERE i.sprint_id = $1 AND i.archived_at IS NULL AND NOT s.not_delivered
				AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item c
					WHERE c.parent_id = i.id AND c.sprint_id = $1 AND c.archived_at IS NULL)
			GROUP BY a.user_id`},
	}
	for _, q := range queries {
		rows, err := s.DB.QueryContext(ctx, q.query, sprintID)
		if err != nil {
			return nil, nil, fmt.Errorf("list sprint assignee load error: %w", err)
		}
		for rows.Next() {
			var id string
			var v sql.NullFloat64
			if err := rows.Scan(&id, &v); err != nil {
				_ = rows.Close()
				return nil, nil, fmt.Errorf("scan sprint assignee load error: %w", err)
			}
			q.into[id] = v.Float64
		}
		err = rows.Err()
		_ = rows.Close()
		if err != nil {
			return nil, nil, fmt.Errorf("list sprint assignee load error: %w", err)
		}
	}

	return points, hours, nil
}

// SetSprintCapacity sets what one member can give a sprint that isn't completed. The input must be normalized.
func (s *Service) SetSprintCapacity(ctx context.Context, projectID string, sprintID string, userID string,
	input thunderdome.SprintCapacityInput,
) error {
	return s.changeCapacity(ctx, projectID, sprintID, userID, true, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_sprint_capacity
				(sprint_id, user_id, points, hours, days_off, allocation_percent)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (sprint_id, user_id) DO UPDATE SET points = EXCLUDED.points, hours = EXCLUDED.hours,
				days_off = EXCLUDED.days_off, allocation_percent = EXCLUDED.allocation_percent,
				updated_at = CURRENT_TIMESTAMP`,
			sprintID, userID, input.Points, input.Hours, input.DaysOff, input.AllocationPercent,
		); err != nil {
			return fmt.Errorf("set sprint capacity error: %w", err)
		}

		return nil
	})
}

// ClearSprintCapacity removes what a member was set to give a sprint that isn't completed
func (s *Service) ClearSprintCapacity(ctx context.Context, projectID string, sprintID string, userID string) error {
	return s.changeCapacity(ctx, projectID, sprintID, userID, false, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_sprint_capacity WHERE sprint_id = $1 AND user_id = $2`,
			sprintID, userID,
		); err != nil {
			return fmt.Errorf("clear sprint capacity error: %w", err)
		}

		return nil
	})
}

// changeCapacity runs a change to a member's capacity once the sprint is known to take it, and when it adds capacity,
// the person to be one who can give it
func (s *Service) changeCapacity(ctx context.Context, projectID string, sprintID string, userID string, adding bool,
	change func(tx *sql.Tx) error,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin sprint capacity error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	state, err := sprintState(ctx, tx, projectID, sprintID)
	if err != nil {
		return err
	}
	if state == thunderdome.SprintCompleted {
		return thunderdome.ErrSprintCompleted
	}
	if adding {
		rows, err := tx.QueryContext(ctx, capacityMembers, projectID, sprintID)
		if err != nil {
			return fmt.Errorf("find capacity members error: %w", err)
		}
		var members []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				_ = rows.Close()
				return fmt.Errorf("scan capacity member error: %w", err)
			}
			members = append(members, id)
		}
		_ = rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("find capacity members error: %w", err)
		}
		if !slices.Contains(members, userID) {
			return thunderdome.ErrSprintCapacityMemberInvalid
		}
	}
	if err := change(tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit sprint capacity error: %w", err)
	}

	return nil
}
