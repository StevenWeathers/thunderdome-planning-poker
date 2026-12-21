package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// checkinReminderHidden is the condition that check-ins are hidden for the team `t`, whose department is `od`
const checkinReminderHidden = `(EXISTS (SELECT 1 FROM thunderdome.team_hidden_feature h
		WHERE h.team_id = t.id AND h.feature = '` + thunderdome.ScopeFeatureCheckin + `')
	OR EXISTS (SELECT 1 FROM thunderdome.department_hidden_feature h
		WHERE h.department_id = t.department_id AND h.feature = '` + thunderdome.ScopeFeatureCheckin + `')
	OR EXISTS (SELECT 1 FROM thunderdome.organization_hidden_feature h
		WHERE h.organization_id = COALESCE(t.organization_id, od.organization_id)
		AND h.feature = '` + thunderdome.ScopeFeatureCheckin + `'))`

// checkinReminderZone is the zone a team's reminder is timed in: its check-in zone, else UTC
func checkinReminderZone(name string) *time.Location {
	if location, err := time.LoadLocation(name); err == nil {
		return location
	}

	return time.UTC
}

func (d *CheckinService) reminderZone(ctx context.Context, teamID string) (*time.Location, error) {
	var zone string
	err := d.DB.QueryRowContext(ctx, `SELECT checkin_timezone FROM thunderdome.team WHERE id = $1`, teamID).Scan(&zone)
	if err != nil {
		return nil, fmt.Errorf("checkin reminder time zone error: %w", err)
	}

	return checkinReminderZone(zone), nil
}

// CheckinReminderGet gets when a team is reminded to check in, off until an admin turns it on
func (d *CheckinService) CheckinReminderGet(ctx context.Context, teamID string) (*thunderdome.CheckinReminderSetting, error) {
	zone, err := d.reminderZone(ctx, teamID)
	if err != nil {
		return nil, err
	}
	setting := &thunderdome.CheckinReminderSetting{SendTime: "09:00", TimeZone: zone.String()}

	err = d.DB.QueryRowContext(ctx,
		`SELECT enabled, to_char(send_time, 'HH24:MI') FROM thunderdome.team_checkin_reminder WHERE team_id = $1`,
		teamID,
	).Scan(&setting.Enabled, &setting.SendTime)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("checkin reminder get error: %w", err)
	}

	return setting, nil
}

// CheckinReminderSave replaces when a team is reminded to check in. A time already past on the day of now waits for
// the next one, so that saving doesn't remind anyone at once.
func (d *CheckinService) CheckinReminderSave(
	ctx context.Context, teamID string, enabled bool, sendTime string, now time.Time,
) (*thunderdome.CheckinReminderSetting, error) {
	zone, err := d.reminderZone(ctx, teamID)
	if err != nil {
		return nil, err
	}
	var passed *string
	if local := now.In(zone); local.Format("15:04") >= sendTime {
		date := local.Format("2006-01-02")
		passed = &date
	}

	if _, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.team_checkin_reminder AS r (team_id, enabled, send_time, last_sent_date)
		VALUES ($1, $2, $3::time, $4::date)
		ON CONFLICT (team_id) DO UPDATE SET enabled = EXCLUDED.enabled, send_time = EXCLUDED.send_time,
			last_sent_date = GREATEST(r.last_sent_date, EXCLUDED.last_sent_date), updated_date = NOW()`,
		teamID, enabled, sendTime, passed,
	); err != nil {
		return nil, fmt.Errorf("checkin reminder save error: %w", err)
	}

	return &thunderdome.CheckinReminderSetting{Enabled: enabled, SendTime: sendTime, TimeZone: zone.String()}, nil
}

// CheckinReminderClaimDue takes the teams whose reminder is due at now, once for the day in their zone, so that
// instances running together don't send it twice
func (d *CheckinService) CheckinReminderClaimDue(
	ctx context.Context, now time.Time,
) ([]*thunderdome.CheckinReminderTeam, error) {
	rows, err := d.DB.QueryContext(ctx,
		`SELECT t.id, t.name, t.checkin_timezone, to_char(r.send_time, 'HH24:MI')
		FROM thunderdome.team_checkin_reminder r
		JOIN thunderdome.team t ON t.id = r.team_id
		LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
		WHERE r.enabled AND NOT `+checkinReminderHidden)
	if err != nil {
		return nil, fmt.Errorf("checkin reminder due query error: %w", err)
	}
	defer rows.Close()

	due := make([]*thunderdome.CheckinReminderTeam, 0)
	for rows.Next() {
		team := &thunderdome.CheckinReminderTeam{}
		var zone, sendTime string
		if err := rows.Scan(&team.ID, &team.Name, &zone, &sendTime); err != nil {
			return nil, fmt.Errorf("checkin reminder due scan error: %w", err)
		}
		if local := now.In(checkinReminderZone(zone)); local.Format("15:04") >= sendTime {
			team.Date = local.Format("2006-01-02")
			due = append(due, team)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("checkin reminder due rows error: %w", err)
	}
	rows.Close()

	claimed := make([]*thunderdome.CheckinReminderTeam, 0, len(due))
	for _, team := range due {
		result, err := d.DB.ExecContext(ctx,
			`UPDATE thunderdome.team_checkin_reminder SET last_sent_date = $2::date
			WHERE team_id = $1 AND (last_sent_date IS NULL OR last_sent_date < $2::date)`,
			team.ID, team.Date)
		if err != nil {
			return nil, fmt.Errorf("checkin reminder claim error: %w", err)
		}
		if n, _ := result.RowsAffected(); n > 0 {
			claimed = append(claimed, team)
		}
	}

	return claimed, nil
}

// CheckinReminderRecipients gets the members to remind of a day: those who check in, work that day, aren't away and
// haven't checked in or turned reminders off, none where check-ins are hidden for the team
func (d *CheckinService) CheckinReminderRecipients(
	ctx context.Context, teamID string, date string,
) ([]*thunderdome.CheckinReminderRecipient, error) {
	rows, err := d.DB.QueryContext(ctx,
		// working days are a bitmask from Sunday, Monday to Friday for those who set none
		`SELECT u.id, u.name, CASE WHEN u.verified THEN COALESCE(u.email, '') ELSE '' END
		FROM thunderdome.active_team_user tu
		JOIN thunderdome.users u ON u.id = tu.user_id
		JOIN thunderdome.team t ON t.id = tu.team_id
		LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
		LEFT JOIN thunderdome.user_availability a ON a.user_id = u.id
		LEFT JOIN thunderdome.user_checkin_reminder_preference p ON p.user_id = u.id
		WHERE tu.team_id = $1 AND tu.role <> 'VIEWER' AND u.disabled IS NOT TRUE AND u.type <> 'GUEST'
			AND NOT `+checkinReminderHidden+`
			AND COALESCE(p.reminders, TRUE)
			AND COALESCE(a.working_days, 62) & (1 << EXTRACT(DOW FROM $2::date)::int) <> 0
			AND NOT EXISTS (SELECT 1 FROM thunderdome.team_checkin c
				WHERE c.team_id = tu.team_id AND c.user_id = u.id AND c.checkin_date = $2::date)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.user_time_off o
				WHERE o.user_id = u.id AND $2::date BETWEEN o.start_date AND o.end_date)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.calendar_holiday h
				WHERE h.holiday_date = $2::date AND (h.team_id = t.id OR h.department_id = t.department_id
					OR h.organization_id = COALESCE(t.organization_id, od.organization_id)))
		ORDER BY u.id`,
		teamID, date)
	if err != nil {
		return nil, fmt.Errorf("checkin reminder recipients query error: %w", err)
	}
	defer rows.Close()

	recipients := make([]*thunderdome.CheckinReminderRecipient, 0)
	for rows.Next() {
		r := &thunderdome.CheckinReminderRecipient{}
		if err := rows.Scan(&r.UserID, &r.Name, &r.Email); err != nil {
			return nil, fmt.Errorf("checkin reminder recipients scan error: %w", err)
		}
		recipients = append(recipients, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("checkin reminder recipients rows error: %w", err)
	}

	return recipients, nil
}

// CheckinReminderNotify reminds the members in the app
func (d *CheckinService) CheckinReminderNotify(ctx context.Context, teamID string, userIDs []string) error {
	return notification.Notify(ctx, d.DB,
		notification.Notice{Type: thunderdome.NotificationTypeCheckinReminder, ReferenceID: teamID}, userIDs)
}

// CheckinReminderPreferenceGet gets whether a person is reminded to check in, which they are unless they chose not
func (d *CheckinService) CheckinReminderPreferenceGet(
	ctx context.Context, userID string,
) (thunderdome.CheckinReminderPreference, error) {
	preference := thunderdome.CheckinReminderPreference{Reminders: true}
	err := d.DB.QueryRowContext(ctx,
		`SELECT reminders FROM thunderdome.user_checkin_reminder_preference WHERE user_id = $1`, userID,
	).Scan(&preference.Reminders)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return preference, fmt.Errorf("checkin reminder preference get error: %w", err)
	}

	return preference, nil
}

// CheckinReminderPreferenceSave saves whether a person is reminded to check in
func (d *CheckinService) CheckinReminderPreferenceSave(
	ctx context.Context, userID string, preference thunderdome.CheckinReminderPreference,
) error {
	if _, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.user_checkin_reminder_preference (user_id, reminders) VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET reminders = EXCLUDED.reminders`,
		userID, preference.Reminders,
	); err != nil {
		return fmt.Errorf("checkin reminder preference save error: %w", err)
	}

	return nil
}
