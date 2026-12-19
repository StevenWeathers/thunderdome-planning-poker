package team

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// agreementAsked is the condition that the member tu of a team is asked to acknowledge its agreement
const agreementAsked = `tu.role <> '` + thunderdome.EntityViewerUserType + `'`

// agreementPerson is the person, or nil when no one is named. Their hash is made of their email.
func agreementPerson(person thunderdome.AgreementPerson) *thunderdome.AgreementPerson {
	if person.ID == "" {
		return nil
	}
	person.GravatarHash = db.CreateGravatarHash(person.GravatarHash)

	return &person
}

// AgreementGet gets a team's working agreement, which has version 0 and no agreements when there is none yet
func (d *Service) AgreementGet(ctx context.Context, teamID string) (*thunderdome.TeamAgreement, error) {
	agreement := &thunderdome.TeamAgreement{
		TeamID: teamID, Items: make([]*thunderdome.AgreementItem, 0), Members: make([]*thunderdome.AgreementMember, 0),
	}
	var items []byte
	var updater, reviewer thunderdome.AgreementPerson
	err := d.DB.QueryRowContext(ctx,
		`SELECT a.version, COALESCE(v.items, '[]'), v.created_at, `+parkingLotUser("up")+`,
			a.review_months, a.retro_prompt, COALESCE(to_char(a.next_review_on, 'YYYY-MM-DD'), ''),
			COALESCE(a.next_review_on <= CURRENT_DATE, FALSE), a.last_reviewed_at, `+parkingLotUser("rev")+`
		FROM thunderdome.team_agreement a
		LEFT JOIN thunderdome.team_agreement_version v ON v.team_id = a.team_id AND v.version = a.version
		LEFT JOIN thunderdome.users up ON up.id = v.created_by
		LEFT JOIN thunderdome.users rev ON rev.id = a.last_reviewed_by
		WHERE a.team_id = $1`, teamID,
	).Scan(&agreement.Version, &items, &agreement.UpdatedAt,
		&updater.ID, &updater.Name, &updater.GravatarHash, &updater.Avatar, &updater.PictureURL,
		&agreement.ReviewMonths, &agreement.RetroPrompt, &agreement.NextReviewOn, &agreement.ReviewDue,
		&agreement.LastReviewedAt,
		&reviewer.ID, &reviewer.Name, &reviewer.GravatarHash, &reviewer.Avatar, &reviewer.PictureURL)
	if errors.Is(err, sql.ErrNoRows) {
		return agreement, nil
	}
	if err != nil {
		return nil, fmt.Errorf("team agreement get query error: %w", err)
	}
	if err := json.Unmarshal(items, &agreement.Items); err != nil {
		return nil, fmt.Errorf("team agreement items decode error: %w", err)
	}
	agreement.UpdatedBy = agreementPerson(updater)
	agreement.LastReviewedBy = agreementPerson(reviewer)

	rows, err := d.DB.QueryContext(ctx,
		`SELECT `+parkingLotUser("u")+`, COALESCE(m.acknowledged_version = a.version, FALSE), m.acknowledged_at
		FROM thunderdome.active_team_user tu
		JOIN thunderdome.users u ON u.id = tu.user_id
		JOIN thunderdome.team_agreement a ON a.team_id = tu.team_id
		LEFT JOIN thunderdome.team_agreement_member m ON m.team_id = tu.team_id AND m.user_id = tu.user_id
		WHERE tu.team_id = $1 AND a.version > 0 AND `+agreementAsked+`
		ORDER BY lower(u.name), u.id`, teamID)
	if err != nil {
		return nil, fmt.Errorf("team agreement members query error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		member := &thunderdome.AgreementMember{}
		var email string
		if err := rows.Scan(&member.ID, &member.Name, &email, &member.Avatar, &member.PictureURL,
			&member.Acknowledged, &member.AcknowledgedAt); err != nil {
			return nil, fmt.Errorf("team agreement members scan error: %w", err)
		}
		member.GravatarHash = db.CreateGravatarHash(email)
		agreement.Members = append(agreement.Members, member)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("team agreement members rows error: %w", err)
	}

	return agreement, nil
}

// AgreementVersions gets the history of a team's agreement, latest first, a page of it with how many versions there are
func (d *Service) AgreementVersions(ctx context.Context, teamID string, limit int, offset int,
) ([]*thunderdome.AgreementVersion, int, error) {
	versions := make([]*thunderdome.AgreementVersion, 0)
	var total int
	if err := d.DB.QueryRowContext(ctx,
		`SELECT count(*) FROM thunderdome.team_agreement_version WHERE team_id = $1`, teamID,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("team agreement versions count query error: %w", err)
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT v.version, v.note, v.created_at, v.items, COALESCE(prev.items, '[]'), `+parkingLotUser("u")+`
		FROM thunderdome.team_agreement_version v
		LEFT JOIN thunderdome.team_agreement_version prev ON prev.team_id = v.team_id AND prev.version = v.version - 1
		LEFT JOIN thunderdome.users u ON u.id = v.created_by
		WHERE v.team_id = $1 ORDER BY v.version DESC LIMIT $2 OFFSET $3`, teamID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("team agreement versions query error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		version := &thunderdome.AgreementVersion{}
		var items, before []byte
		var person thunderdome.AgreementPerson
		if err := rows.Scan(&version.Version, &version.Note, &version.CreatedAt, &items, &before,
			&person.ID, &person.Name, &person.GravatarHash, &person.Avatar, &person.PictureURL); err != nil {
			return nil, 0, fmt.Errorf("team agreement versions scan error: %w", err)
		}
		var now, was []*thunderdome.AgreementItem
		if err := errors.Join(json.Unmarshal(items, &now), json.Unmarshal(before, &was)); err != nil {
			return nil, 0, fmt.Errorf("team agreement version items decode error: %w", err)
		}
		version.CreatedBy = agreementPerson(person)
		version.Changes = thunderdome.AgreementChanges(was, now)
		versions = append(versions, version)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("team agreement versions rows error: %w", err)
	}

	return versions, total, nil
}

// AgreementSave makes a new version of a team's agreement, which the members are asked to acknowledge. The person who
// made it has by doing so. Saving what is already in force changes nothing, and changing a version that no longer is
// gives a conflict.
func (d *Service) AgreementSave(ctx context.Context, teamID string, userID string, in thunderdome.AgreementInput,
) (*thunderdome.TeamAgreement, error) {
	if err := in.Normalize(); err != nil {
		return nil, err
	}

	saved := false
	err := inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.team_agreement (team_id) VALUES ($1) ON CONFLICT (team_id) DO NOTHING`, teamID,
		); err != nil {
			return fmt.Errorf("team agreement create query error: %w", err)
		}
		// held until the new version is in, so that two saves of the same version can't both be
		var version int
		var encoded []byte
		if err := tx.QueryRowContext(ctx,
			`SELECT a.version, COALESCE((SELECT v.items FROM thunderdome.team_agreement_version v
				WHERE v.team_id = a.team_id AND v.version = a.version), '[]')
			FROM thunderdome.team_agreement a WHERE a.team_id = $1 FOR UPDATE`, teamID,
		).Scan(&version, &encoded); err != nil {
			return fmt.Errorf("team agreement lock query error: %w", err)
		}
		if version != in.Version {
			return thunderdome.ErrAgreementConflict
		}
		var current []*thunderdome.AgreementItem
		if err := json.Unmarshal(encoded, &current); err != nil {
			return fmt.Errorf("team agreement items decode error: %w", err)
		}
		items := agreementItemIDs(current, in.Items)
		if slices.EqualFunc(current, items, func(a, b *thunderdome.AgreementItem) bool { return *a == *b }) {
			return nil
		}
		encoded, err := json.Marshal(items)
		if err != nil {
			return fmt.Errorf("team agreement items encode error: %w", err)
		}

		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.team_agreement_version (team_id, version, items, note, created_by)
			VALUES ($1, $2, $3, $4, $5)`, teamID, version+1, string(encoded), in.Note, userID,
		); err != nil {
			return fmt.Errorf("team agreement version create query error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.team_agreement SET version = $2 WHERE team_id = $1`, teamID, version+1,
		); err != nil {
			return fmt.Errorf("team agreement update query error: %w", err)
		}
		if _, err := acknowledgeAgreement(ctx, tx, teamID, userID, version+1); err != nil {
			return err
		}
		saved = true

		return nil
	})
	if err != nil {
		return nil, err
	}
	if saved {
		// the save is done, and whoever wasn't told is by the next run of the reminders
		if _, err := d.notifyAgreementMembers(ctx, teamID); err != nil {
			d.Logger.Ctx(ctx).Error("notify team agreement change error", zap.Error(err), zap.String("team_id", teamID))
		}
	}

	return d.AgreementGet(ctx, teamID)
}

// agreementItemIDs gives the items the IDs they have in the version in force, and new ones to those that aren't in it
func agreementItemIDs(current []*thunderdome.AgreementItem, items []*thunderdome.AgreementItem,
) []*thunderdome.AgreementItem {
	known := make(map[string]bool, len(current))
	for _, item := range current {
		known[item.ID] = true
	}
	result := make([]*thunderdome.AgreementItem, 0, len(items))
	for _, item := range items {
		kept := *item
		if !known[kept.ID] {
			kept.ID = uuid.NewString()
		}
		// an ID is only for the first that has it
		delete(known, kept.ID)
		result = append(result, &kept)
	}

	return result
}

// acknowledgeAgreement keeps that a member who is asked to acknowledged the version, reporting whether they are
func acknowledgeAgreement(ctx context.Context, tx *sql.Tx, teamID string, userID string, version int) (bool, error) {
	result, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.team_agreement_member
			(team_id, user_id, acknowledged_version, acknowledged_at, notified_version)
		SELECT tu.team_id, tu.user_id, $3::int, CURRENT_TIMESTAMP, $3::int
		FROM thunderdome.active_team_user tu WHERE tu.team_id = $1 AND tu.user_id = $2 AND `+agreementAsked+`
		ON CONFLICT (team_id, user_id) DO UPDATE SET acknowledged_version = EXCLUDED.acknowledged_version,
			acknowledged_at = EXCLUDED.acknowledged_at, notified_version = EXCLUDED.notified_version`,
		teamID, userID, version)
	if err != nil {
		return false, fmt.Errorf("team agreement acknowledge query error: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("team agreement acknowledge query error: %w", err)
	}

	return count > 0, nil
}

// AgreementAcknowledge keeps that a member acknowledged the version in force. Naming another gives a conflict, as it
// isn't what they read.
func (d *Service) AgreementAcknowledge(ctx context.Context, teamID string, userID string, version int) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		var current int
		err := tx.QueryRowContext(ctx,
			`SELECT version FROM thunderdome.team_agreement WHERE team_id = $1 AND version > 0 FOR SHARE`, teamID,
		).Scan(&current)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrAgreementNotFound
		}
		if err != nil {
			return fmt.Errorf("team agreement version query error: %w", err)
		}
		if current != version {
			return thunderdome.ErrAgreementConflict
		}
		asked, err := acknowledgeAgreement(ctx, tx, teamID, userID, version)
		if err != nil {
			return err
		}
		if !asked {
			return thunderdome.ErrAgreementNotMember
		}
		// what they were asked is done, so it is neither left unread nor emailed
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.notification SET read_date = NOW()
			WHERE user_id = $1 AND reference_id = $2 AND type = $3 AND read_date IS NULL`,
			userID, teamID, thunderdome.NotificationTypeAgreementAcknowledge,
		); err != nil {
			return fmt.Errorf("team agreement notification read error: %w", err)
		}

		return nil
	})
}

// AgreementSetSettings changes how often a team's agreement is reviewed and whether retros ask for it. A new cadence
// counts from the last review, or from today when there was none.
func (d *Service) AgreementSetSettings(ctx context.Context, teamID string, settings thunderdome.AgreementSettings,
) error {
	if err := settings.Validate(); err != nil {
		return err
	}

	return d.updateAgreement(ctx, "settings",
		`UPDATE thunderdome.team_agreement SET retro_prompt = $3, review_months = $2::int,
			next_review_on = CASE WHEN $2::int = 0 THEN NULL WHEN review_months = $2::int THEN next_review_on
				ELSE (COALESCE(last_reviewed_at, CURRENT_TIMESTAMP)::date + make_interval(months => $2::int))::date END
		WHERE team_id = $1 AND version > 0`, teamID, settings.ReviewMonths, settings.RetroPrompt)
}

// AgreementReview keeps that the team went over its agreement today, which sets when it is next due
func (d *Service) AgreementReview(ctx context.Context, teamID string, userID string) error {
	return d.updateAgreement(ctx, "review",
		`UPDATE thunderdome.team_agreement SET last_reviewed_at = CURRENT_TIMESTAMP, last_reviewed_by = $2,
			next_review_on = CASE WHEN review_months > 0
				THEN (CURRENT_DATE + make_interval(months => review_months))::date END
		WHERE team_id = $1 AND version > 0`, teamID, userID)
}

func (d *Service) updateAgreement(ctx context.Context, action string, query string, args ...any) error {
	result, err := d.DB.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("team agreement %s query error: %w", action, err)
	}
	if count, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("team agreement %s query error: %w", action, err)
	} else if count == 0 {
		return thunderdome.ErrAgreementNotFound
	}

	return nil
}

// AgreementNotifyMembers asks the members who haven't acknowledged their team's agreement to, once for each version.
// It tells those who joined since as well as any a save didn't get to, and gives how many it told.
func (d *Service) AgreementNotifyMembers(ctx context.Context) (int, error) {
	return d.notifyAgreementMembers(ctx, "")
}

// notifyAgreementMembers is AgreementNotifyMembers for one team, or for all when none is named
func (d *Service) notifyAgreementMembers(ctx context.Context, teamID string) (int, error) {
	type ask struct {
		teamID, userID string
		version        int
	}
	asks, err := queryAgreementRows(ctx, d.DB, func(rows *sql.Rows) (ask, error) {
		var a ask
		err := rows.Scan(&a.teamID, &a.userID, &a.version)

		return a, err
	}, `SELECT tu.team_id, tu.user_id, a.version
		FROM thunderdome.team_agreement a
		JOIN thunderdome.team_agreement_version v ON v.team_id = a.team_id AND v.version = a.version
		JOIN thunderdome.active_team_user tu ON tu.team_id = a.team_id
		LEFT JOIN thunderdome.team_agreement_member m ON m.team_id = tu.team_id AND m.user_id = tu.user_id
		WHERE ($1::text = '' OR a.team_id = NULLIF($1::text, '')::uuid) AND jsonb_array_length(v.items) > 0
			AND `+agreementAsked+`
			AND COALESCE(m.acknowledged_version, 0) < a.version AND COALESCE(m.notified_version, 0) < a.version
		ORDER BY tu.team_id, tu.user_id LIMIT 1000`, teamID)
	if err != nil {
		return 0, fmt.Errorf("team agreement members to ask query error: %w", err)
	}

	told := 0
	for len(asks) > 0 {
		team, version := asks[0].teamID, asks[0].version
		var users []string
		for len(asks) > 0 && asks[0].teamID == team {
			users = append(users, asks[0].userID)
			asks = asks[1:]
		}
		if err := d.notifyAgreement(ctx, team, thunderdome.NotificationTypeAgreementAcknowledge, users); err != nil {
			return told, err
		}
		if _, err := d.DB.ExecContext(ctx,
			// someone who left since has no row to keep
			`INSERT INTO thunderdome.team_agreement_member (team_id, user_id, notified_version)
			SELECT tu.team_id, tu.user_id, $3::int FROM thunderdome.active_team_user tu
			WHERE tu.team_id = $1 AND tu.user_id = ANY($2::text[]::uuid[])
			ON CONFLICT (team_id, user_id) DO UPDATE SET notified_version = EXCLUDED.notified_version`,
			team, users, version,
		); err != nil {
			return told, fmt.Errorf("mark team agreement members asked error: %w", err)
		}
		told += len(users)
	}

	return told, nil
}

// AgreementNotifyReviews tells the members of the teams whose agreement is due for review, once for each day it was
// due, and gives how many teams
func (d *Service) AgreementNotifyReviews(ctx context.Context) (int, error) {
	type due struct{ teamID, reviewOn string }
	teams, err := queryAgreementRows(ctx, d.DB, func(rows *sql.Rows) (due, error) {
		var t due
		err := rows.Scan(&t.teamID, &t.reviewOn)

		return t, err
	}, `SELECT a.team_id, to_char(a.next_review_on, 'YYYY-MM-DD') FROM thunderdome.team_agreement a
		JOIN thunderdome.team_agreement_version v ON v.team_id = a.team_id AND v.version = a.version
		WHERE a.next_review_on <= CURRENT_DATE AND a.review_notified_for IS DISTINCT FROM a.next_review_on
			AND jsonb_array_length(v.items) > 0
		ORDER BY a.next_review_on, a.team_id LIMIT 500`)
	if err != nil {
		return 0, fmt.Errorf("team agreements due for review query error: %w", err)
	}

	told := 0
	for _, team := range teams {
		users, err := queryAgreementRows(ctx, d.DB, func(rows *sql.Rows) (string, error) {
			var id string
			err := rows.Scan(&id)

			return id, err
		}, `SELECT tu.user_id FROM thunderdome.active_team_user tu WHERE tu.team_id = $1 AND `+agreementAsked, team.teamID)
		if err != nil {
			return told, fmt.Errorf("team agreement reviewers query error: %w", err)
		}
		if err := d.notifyAgreement(ctx, team.teamID, thunderdome.NotificationTypeAgreementReviewDue, users); err != nil {
			return told, err
		}
		if _, err := d.DB.ExecContext(ctx,
			`UPDATE thunderdome.team_agreement SET review_notified_for = $2::date WHERE team_id = $1`,
			team.teamID, team.reviewOn,
		); err != nil {
			return told, fmt.Errorf("mark team agreement review notified error: %w", err)
		}
		told++
	}

	return told, nil
}

// notifyAgreement gives the users a notice about the agreement of their team, whose owner says where it is in the app
func (d *Service) notifyAgreement(ctx context.Context, teamID string, kind string, userIDs []string) error {
	var departmentID, organizationID string
	if err := d.DB.QueryRowContext(ctx,
		`SELECT COALESCE(t.department_id::text, ''), COALESCE(COALESCE(t.organization_id, od.organization_id)::text, '')
		FROM thunderdome.team t LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
		WHERE t.id = $1`, teamID,
	).Scan(&departmentID, &organizationID); err != nil {
		return fmt.Errorf("team agreement notice team query error: %w", err)
	}

	return notification.Notify(ctx, d.DB, notification.Notice{
		Type: kind, ReferenceID: teamID,
		Data: map[string]string{"teamId": teamID, "departmentId": departmentID, "organizationId": organizationID},
	}, userIDs)
}

// queryAgreementRows reads all rows before any is acted on
func queryAgreementRows[T any](ctx context.Context, db *sql.DB, scan func(*sql.Rows) (T, error), query string,
	args ...any,
) ([]T, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	found := make([]T, 0)
	for rows.Next() {
		row, err := scan(rows)
		if err != nil {
			return nil, err
		}
		found = append(found, row)
	}

	return found, rows.Err()
}
