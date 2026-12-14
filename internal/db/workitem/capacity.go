package workitem

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// capacityMembers selects who can give a sprint capacity, given the project ($1) and the sprint ($2). For a sprint of
// a team that is the team's members. For one of the whole project it is the project's own users and the members of the
// team it belongs to or the teams taking part in it. Viewers only watch, so they don't count.
const capacityMembers = `SELECT tu.user_id FROM thunderdome.team_user tu
	JOIN thunderdome.project_sprint sp ON sp.team_id = tu.team_id
	WHERE sp.id = $2 AND sp.project_id = $1 AND tu.role <> 'VIEWER'
	UNION
	SELECT pu.user_id FROM thunderdome.project_user pu
	WHERE pu.project_id = $1 AND pu.role <> 'VIEWER'
		AND EXISTS (SELECT 1 FROM thunderdome.project_sprint sp WHERE sp.id = $2 AND sp.team_id IS NULL)
	UNION
	SELECT tu.user_id FROM thunderdome.team_user tu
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
		if m.Set {
			m.EffectivePoints = thunderdome.Effective(m.Points, m.AllocationPercent, m.DaysOff, capacity.WorkingDays)
			m.EffectiveHours = thunderdome.Effective(m.Hours, m.AllocationPercent, m.DaysOff, capacity.WorkingDays)
			capacity.Points += m.EffectivePoints
			capacity.Hours += m.EffectiveHours
		}
		capacity.Members = append(capacity.Members, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint capacity error: %w", err)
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
