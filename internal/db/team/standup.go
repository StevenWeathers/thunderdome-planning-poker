package team

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// standupRunning is the condition that a stand-up hasn't been left behind: nothing has happened to it for an hour
const standupRunning = `turn_started > NOW() - INTERVAL '1 hour'`

// StandupGet gets the team's stand-up, nil when none is running
func (d *CheckinService) StandupGet(ctx context.Context, teamID string) (*thunderdome.Standup, error) {
	standup := &thunderdome.Standup{}
	var userIDs []byte

	err := d.DB.QueryRowContext(ctx,
		`SELECT to_char(checkin_date, 'YYYY-MM-DD'), user_ids, position, timer_seconds,
			GREATEST(EXTRACT(EPOCH FROM NOW() - turn_started), 0)::int
		FROM thunderdome.team_standup WHERE team_id = $1 AND `+standupRunning,
		teamID,
	).Scan(&standup.Date, &userIDs, &standup.Position, &standup.TimerSeconds, &standup.ElapsedSeconds)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("standup get error: %w", err)
	}
	if err := json.Unmarshal(userIDs, &standup.UserIDs); err != nil {
		return nil, fmt.Errorf("standup users error: %w", err)
	}

	return standup, nil
}

// StandupStart begins a stand-up of the day with the first person, in place of any the team had
func (d *CheckinService) StandupStart(
	ctx context.Context, teamID string, date string, userIDs []string, timerSeconds int,
) error {
	encoded, err := json.Marshal(userIDs)
	if err != nil {
		return fmt.Errorf("standup users error: %w", err)
	}

	// only those who check in with the team have a turn, each of them once
	result, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.team_standup (team_id, checkin_date, user_ids, timer_seconds)
		SELECT $1, $2::date, $3::jsonb, $4
		WHERE jsonb_array_length($3::jsonb) = (
			SELECT count(*) FROM thunderdome.active_team_user tu
			WHERE tu.team_id = $1 AND tu.role <> 'VIEWER'
				AND tu.user_id::text IN (SELECT jsonb_array_elements_text($3::jsonb)))
		ON CONFLICT (team_id) DO UPDATE SET checkin_date = EXCLUDED.checkin_date, user_ids = EXCLUDED.user_ids,
			position = 0, timer_seconds = EXCLUDED.timer_seconds, turn_started = NOW()`,
		teamID, date, string(encoded), timerSeconds)
	if err != nil {
		return fmt.Errorf("standup start error: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return thunderdome.ErrStandupInvalid
	}

	return nil
}

// StandupStep gives the turn at the position, one past the last person being the parking lot. Naming the position
// rather than a direction keeps two people pressing Next together from skipping anyone.
func (d *CheckinService) StandupStep(ctx context.Context, teamID string, position int) error {
	result, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.team_standup SET position = $2,
			turn_started = CASE WHEN position = $2 THEN turn_started ELSE NOW() END
		WHERE team_id = $1 AND $2 BETWEEN 0 AND jsonb_array_length(user_ids) AND `+standupRunning,
		teamID, position)
	if err != nil {
		return fmt.Errorf("standup step error: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return thunderdome.ErrStandupNotFound
	}

	return nil
}

// StandupEnd ends the team's stand-up for everyone
func (d *CheckinService) StandupEnd(ctx context.Context, teamID string) error {
	if _, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.team_standup WHERE team_id = $1`, teamID); err != nil {
		return fmt.Errorf("standup end error: %w", err)
	}

	return nil
}
