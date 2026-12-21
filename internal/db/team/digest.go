package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // zone names must not depend on the host having zone files

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// weeklyGap is how long since a member's last digest a weekly one waits, a day short so that the same weekday fits
const weeklyGap = 6 * 24 * time.Hour

// DigestSettingGet gets how a team's digest is scheduled, off until an admin turns it on
func (d *Service) DigestSettingGet(ctx context.Context, teamID string) (*thunderdome.DigestSetting, error) {
	setting := &thunderdome.DigestSetting{Weekdays: 62, SendHour: 8}

	err := d.DB.QueryRowContext(ctx,
		`SELECT enabled, weekdays, send_hour, timezone FROM thunderdome.team_digest_setting WHERE team_id = $1`,
		teamID,
	).Scan(&setting.Enabled, &setting.Weekdays, &setting.SendHour, &setting.Timezone)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("digest setting get error: %w", err)
	}

	return setting, nil
}

// DigestSettingSave replaces how a team's digest is scheduled
func (d *Service) DigestSettingSave(ctx context.Context, teamID string, setting *thunderdome.DigestSetting) error {
	if _, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.team_digest_setting (team_id, enabled, weekdays, send_hour, timezone)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (team_id) DO UPDATE SET enabled = EXCLUDED.enabled, weekdays = EXCLUDED.weekdays,
			send_hour = EXCLUDED.send_hour, timezone = EXCLUDED.timezone, updated_date = NOW()`,
		teamID, setting.Enabled, setting.Weekdays, setting.SendHour, setting.Timezone,
	); err != nil {
		return fmt.Errorf("digest setting save error: %w", err)
	}

	return nil
}

// DigestMemberGet gets what a member chose about their team's digest, every one unless they chose otherwise
func (d *Service) DigestMemberGet(ctx context.Context, teamID string, userID string) (*thunderdome.DigestMember, error) {
	member := &thunderdome.DigestMember{Frequency: thunderdome.DigestFrequencyEvery}

	err := d.DB.QueryRowContext(ctx,
		`SELECT frequency FROM thunderdome.team_digest_member WHERE team_id = $1 AND user_id = $2`,
		teamID, userID,
	).Scan(&member.Frequency)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("digest member get error: %w", err)
	}

	return member, nil
}

// DigestMemberSave saves what a member chose about their team's digest
func (d *Service) DigestMemberSave(ctx context.Context, teamID string, userID string, frequency string) error {
	if _, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.team_digest_member (team_id, user_id, frequency) VALUES ($1, $2, $3)
		ON CONFLICT (team_id, user_id) DO UPDATE SET frequency = EXCLUDED.frequency`,
		teamID, userID, frequency,
	); err != nil {
		return fmt.Errorf("digest member save error: %w", err)
	}

	return nil
}

// digestZone is the zone a team's digest is scheduled in: its own, else the check-in zone, else UTC
func digestZone(name string, checkinName string) *time.Location {
	for _, candidate := range []string{name, checkinName} {
		if candidate == "" {
			continue
		}
		if location, err := time.LoadLocation(candidate); err == nil {
			return location
		}
	}

	return time.UTC
}

// DigestStillLatest is whether no later digest of the team has been due since one sent at the time, nor the digest
// turned off
func (d *Service) DigestStillLatest(ctx context.Context, teamID string, at time.Time) (bool, error) {
	var enabled bool
	var zone, checkinZone, lastSent string
	err := d.DB.QueryRowContext(ctx,
		`SELECT s.enabled, s.timezone, t.checkin_timezone, COALESCE(to_char(s.last_sent_date, 'YYYY-MM-DD'), '')
		FROM thunderdome.team_digest_setting s JOIN thunderdome.team t ON t.id = s.team_id
		WHERE s.team_id = $1`,
		teamID,
	).Scan(&enabled, &zone, &checkinZone, &lastSent)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("digest still latest error: %w", err)
	}

	return enabled && lastSent <= at.In(digestZone(zone, checkinZone)).Format("2006-01-02"), nil
}

// DigestClaimDue takes the teams whose digest is due at now, once for the day in their zone, so that instances
// running together don't send it twice. A team is due on a chosen weekday from its hour on.
func (d *Service) DigestClaimDue(ctx context.Context, now time.Time) ([]string, error) {
	rows, err := d.DB.QueryContext(ctx,
		`SELECT s.team_id, s.weekdays, s.send_hour, s.timezone, t.checkin_timezone
		FROM thunderdome.team_digest_setting s JOIN thunderdome.team t ON t.id = s.team_id
		WHERE s.enabled`)
	if err != nil {
		return nil, fmt.Errorf("digest due query error: %w", err)
	}
	defer rows.Close()

	type candidate struct {
		teamID string
		date   string
	}
	candidates := make([]candidate, 0)
	for rows.Next() {
		var teamID, zone, checkinZone string
		var weekdays, hour int
		if err := rows.Scan(&teamID, &weekdays, &hour, &zone, &checkinZone); err != nil {
			return nil, fmt.Errorf("digest due scan error: %w", err)
		}
		local := now.In(digestZone(zone, checkinZone))
		if weekdays&(1<<int(local.Weekday())) == 0 || local.Hour() < hour {
			continue
		}
		candidates = append(candidates, candidate{teamID: teamID, date: local.Format("2006-01-02")})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("digest due rows error: %w", err)
	}
	rows.Close()

	claimed := make([]string, 0, len(candidates))
	for _, c := range candidates {
		result, err := d.DB.ExecContext(ctx,
			`UPDATE thunderdome.team_digest_setting SET last_sent_date = $2::date
			WHERE team_id = $1 AND (last_sent_date IS NULL OR last_sent_date < $2::date)`,
			c.teamID, c.date)
		if err != nil {
			return nil, fmt.Errorf("digest claim error: %w", err)
		}
		if n, _ := result.RowsAffected(); n > 0 {
			claimed = append(claimed, c.teamID)
		}
	}

	return claimed, nil
}

// DigestRecipients gets the members to send their team's digest at now: those with a verified email who haven't
// turned digests off, and weekly ones not sent one within the week. Since is when each was last sent one.
func (d *Service) DigestRecipients(ctx context.Context, teamID string, now time.Time) ([]*thunderdome.DigestRecipient, error) {
	recipients := make([]*thunderdome.DigestRecipient, 0)

	rows, err := d.DB.QueryContext(ctx,
		`SELECT u.id, u.name, u.email, m.last_sent_at
		FROM thunderdome.active_team_user tu
		JOIN thunderdome.users u ON u.id = tu.user_id
		LEFT JOIN thunderdome.team_digest_member m ON m.team_id = tu.team_id AND m.user_id = tu.user_id
		LEFT JOIN thunderdome.user_digest_preference p ON p.user_id = u.id
		WHERE tu.team_id = $1 AND u.verified AND u.disabled IS NOT TRUE AND COALESCE(u.email, '') <> ''
			AND COALESCE(p.digests, TRUE) AND COALESCE(m.frequency, 'every') <> 'off'
			AND (COALESCE(m.frequency, 'every') <> 'weekly' OR m.last_sent_at IS NULL OR m.last_sent_at <= $2::timestamptz)
		ORDER BY u.id`,
		teamID, now.Add(-weeklyGap))
	if err != nil {
		return nil, fmt.Errorf("digest recipients query error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		r := &thunderdome.DigestRecipient{}
		var last sql.NullTime
		if err := rows.Scan(&r.UserID, &r.Name, &r.Email, &last); err != nil {
			return nil, fmt.Errorf("digest recipients scan error: %w", err)
		}
		if last.Valid {
			r.Since = last.Time
		}
		recipients = append(recipients, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("digest recipients rows error: %w", err)
	}

	return recipients, nil
}

// DigestMarkSent records that the member was sent their team's digest at the time
func (d *Service) DigestMarkSent(ctx context.Context, teamID string, userID string, at time.Time) error {
	if _, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.team_digest_member (team_id, user_id, last_sent_at) VALUES ($1, $2, $3)
		ON CONFLICT (team_id, user_id) DO UPDATE SET last_sent_at = EXCLUDED.last_sent_at`,
		teamID, userID, at,
	); err != nil {
		return fmt.Errorf("digest mark sent error: %w", err)
	}

	return nil
}

// digestItemKinds are the lists of work items in a digest, each a condition over the item `i`, its status `s` and
// the window of the digest, $2 to $3
var digestItemKinds = map[string]string{
	"completed": `s.category = 'done' AND EXISTS (SELECT 1 FROM thunderdome.project_item_history h
		WHERE h.item_id = i.id AND h.field = 'status' AND h.created_at > $2 AND h.created_at <= $3
			AND h.new_value->0->>'category' = 'done' AND COALESCE(h.old_value->0->>'category', '') <> 'done')`,
	"started": `s.category = 'in_progress' AND s.status_key <> 'blocked' AND i.flagged_at IS NULL AND EXISTS (SELECT 1 FROM thunderdome.project_item_history h
		WHERE h.item_id = i.id AND h.field = 'status' AND h.created_at > $2 AND h.created_at <= $3
			AND h.new_value->0->>'category' = 'in_progress'
			AND COALESCE(h.old_value->0->>'category', '') <> 'in_progress')`,
	"blocked": `s.category <> 'done' AND (s.status_key = 'blocked' OR i.flagged_at IS NOT NULL) AND (
		(i.flagged_at > $2 AND i.flagged_at <= $3) OR EXISTS (SELECT 1 FROM thunderdome.project_item_history h
			WHERE h.item_id = i.id AND h.field = 'status' AND h.created_at > $2 AND h.created_at <= $3
				AND h.new_value->0->>'key' = 'blocked'))`,
	"added": `EXISTS (SELECT 1 FROM thunderdome.project_item_history h
		WHERE h.item_id = i.id AND h.field = 'created' AND h.created_at > $2 AND h.created_at <= $3)`,
}

// digestItems gets the work items of a kind in the team's projects that the reader can open
func (d *Service) digestItems(
	ctx context.Context, kind string, teamID string, userID string, since time.Time, until time.Time,
) (thunderdome.DigestItems, error) {
	result := thunderdome.DigestItems{Items: make([]*thunderdome.DigestItem, 0)}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT i.id, i.item_key, i.title, project.id, project.name, s.name, COUNT(*) OVER ()
		FROM thunderdome.project_item i
		JOIN thunderdome.project ON project.id = i.project_id
		JOIN thunderdome.item_status s ON s.id = i.status_id
		WHERE (project.team_id = $1 OR EXISTS (SELECT 1 FROM thunderdome.project_team pt
				WHERE pt.project_id = project.id AND pt.team_id = $1))
			AND `+project.Active+` AND i.archived_at IS NULL AND `+project.VisibleTo("$4")+`
			AND (`+digestItemKinds[kind]+`)
		ORDER BY i.updated_at DESC, i.id LIMIT $5`,
		teamID, since, until, userID, thunderdome.DigestMaxItems)
	if err != nil {
		return result, fmt.Errorf("digest %s items query error: %w", kind, err)
	}
	defer rows.Close()

	for rows.Next() {
		item := &thunderdome.DigestItem{}
		if err := rows.Scan(&item.ID, &item.Key, &item.Title, &item.ProjectID, &item.ProjectName, &item.Status,
			&result.Total); err != nil {
			return result, fmt.Errorf("digest %s items scan error: %w", kind, err)
		}
		item.Status = strings.ToUpper(item.Status[:min(1, len(item.Status))]) +
			strings.ReplaceAll(item.Status[min(1, len(item.Status)):], "_", " ")
		result.Items = append(result.Items, item)
	}

	return result, rows.Err()
}

// DigestBuild gets what happened in the team from since to until, as much as the reader may see: its check-ins, which
// only its members can, and the work in its projects that the reader can open, when projects are on
func (d *Service) DigestBuild(
	ctx context.Context, teamID string, userID string, since time.Time, until time.Time, withProjects bool,
) (*thunderdome.TeamDigest, error) {
	digest := &thunderdome.TeamDigest{
		TeamID: teamID, Since: since.UTC().Format(time.RFC3339), Until: until.UTC().Format(time.RFC3339),
		Checkins: make([]*thunderdome.DigestCheckin, 0),
	}
	digest.ItemsCompleted.Items = make([]*thunderdome.DigestItem, 0)
	digest.ItemsStarted.Items = digest.ItemsCompleted.Items
	digest.ItemsBlocked.Items = digest.ItemsCompleted.Items
	digest.ItemsAdded.Items = digest.ItemsCompleted.Items

	err := d.DB.QueryRowContext(ctx,
		`SELECT t.name,
			COUNT(tc.id), COUNT(tc.id) FILTER (WHERE tc.goals_met),
			COUNT(tc.id) FILTER (WHERE COALESCE(tc.blockers, '') <> '' OR ($4 AND EXISTS (
				SELECT 1 FROM thunderdome.team_checkin_work_item w WHERE w.checkin_id = tc.id AND w.field = 'blockers')))
		FROM thunderdome.team t
		LEFT JOIN thunderdome.team_checkin tc ON tc.team_id = t.id AND tc.created_date > $2 AND tc.created_date <= $3
		WHERE t.id = $1 GROUP BY t.name`,
		teamID, since, until, withProjects,
	).Scan(&digest.TeamName, &digest.CheckinTotal, &digest.GoalsMetTotal, &digest.BlockerTotal)
	if err != nil {
		return nil, fmt.Errorf("digest build check-in totals error: %w", err)
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT u.name, tc.checkin_date, COALESCE(tc.yesterday, ''), COALESCE(tc.today, ''),
			COALESCE(tc.blockers, ''), tc.goals_met
		FROM thunderdome.team_checkin tc JOIN thunderdome.users u ON u.id = tc.user_id
		WHERE tc.team_id = $1 AND tc.created_date > $2 AND tc.created_date <= $3
		ORDER BY tc.checkin_date DESC, tc.created_date LIMIT $4`,
		teamID, since, until, thunderdome.DigestMaxCheckins)
	if err != nil {
		return nil, fmt.Errorf("digest build check-ins error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		c := &thunderdome.DigestCheckin{}
		var date time.Time
		if err := rows.Scan(&c.Name, &date, &c.Yesterday, &c.Today, &c.Blockers, &c.GoalsMet); err != nil {
			return nil, fmt.Errorf("digest build check-ins scan error: %w", err)
		}
		c.CheckinDate = date.Format("2006-01-02")
		digest.Checkins = append(digest.Checkins, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("digest build check-ins rows error: %w", err)
	}
	rows.Close()

	if !withProjects {
		return digest, nil
	}
	for kind, target := range map[string]*thunderdome.DigestItems{
		"completed": &digest.ItemsCompleted, "started": &digest.ItemsStarted,
		"blocked": &digest.ItemsBlocked, "added": &digest.ItemsAdded,
	} {
		if *target, err = d.digestItems(ctx, kind, teamID, userID, since, until); err != nil {
			return nil, err
		}
	}

	return digest, nil
}
