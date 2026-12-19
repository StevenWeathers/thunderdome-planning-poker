package retro

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// RetroGetUsers retrieves the users for a given retro from db
func (d *Service) RetroGetUsers(retroID string) []*thunderdome.RetroUser {
	var users = make([]*thunderdome.RetroUser, 0)
	rows, err := d.DB.Query(
		`SELECT
			u.id, u.name, su.active, u.avatar, COALESCE(u.email, ''), COALESCE(u.picture, ''),
			EXISTS (SELECT 1 FROM thunderdome.retro dr
				WHERE dr.id = $1 AND `+db.SessionDisabled("retro", "dr", "u.id")+`)
		FROM thunderdome.retro_user su
		LEFT JOIN thunderdome.users u ON su.user_id = u.id
		WHERE su.retro_id = $1
		ORDER BY u.name;`,
		retroID,
	)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var ru thunderdome.RetroUser
			if err := rows.Scan(&ru.ID, &ru.Name, &ru.Active, &ru.Avatar, &ru.Email, &ru.PictureURL, &ru.MemberDisabled); err != nil {
				d.Logger.Error("get retro users error", zap.Error(err))
			} else {
				if ru.Email != "" {
					ru.GravatarHash = db.CreateGravatarHash(ru.Email)
				} else {
					ru.GravatarHash = db.CreateGravatarHash(ru.ID)
				}
				users = append(users, &ru)
			}
		}
	}

	return users
}

// RetroGetCompletedEmailUsers retrieves the users of a retro to be emailed its overview: those with an email address,
// except who turned retro emails off
func (d *Service) RetroGetCompletedEmailUsers(ctx context.Context, retroID string) ([]*thunderdome.RetroUser, error) {
	users := make([]*thunderdome.RetroUser, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT u.id, u.name, u.email
		FROM thunderdome.retro_user su
		JOIN thunderdome.users u ON su.user_id = u.id
		LEFT JOIN thunderdome.user_item_email_preference p ON p.user_id = u.id
		WHERE su.retro_id = $1 AND COALESCE(u.email, '') <> '' AND COALESCE(p.retros, true)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.retro dr WHERE dr.id = $1
				AND `+db.SessionDisabled("retro", "dr", "u.id")+`)
		ORDER BY u.name;`,
		retroID,
	)
	if err != nil {
		return nil, fmt.Errorf("get retro completed email users error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var ru thunderdome.RetroUser
		if err := rows.Scan(&ru.ID, &ru.Name, &ru.Email); err != nil {
			return nil, fmt.Errorf("get retro completed email users error: %w", err)
		}
		users = append(users, &ru)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get retro completed email users error: %w", err)
	}

	return users, nil
}

// CanUserAccessRetro checks whether a user may change a retro's actions: they joined, facilitate or own it,
// or belong to (or administer) its team. Returns sql.ErrNoRows when the retro does not exist.
func (d *Service) CanUserAccessRetro(ctx context.Context, retroID string, userID string) (bool, error) {
	var allowed bool

	if err := d.DB.QueryRowContext(ctx, `
		SELECT COALESCE(r.owner_id = $2, FALSE)
			OR EXISTS (SELECT 1 FROM thunderdome.retro_user ru WHERE ru.retro_id = r.id AND ru.user_id = $2)
			OR EXISTS (SELECT 1 FROM thunderdome.retro_facilitator rf WHERE rf.retro_id = r.id AND rf.user_id = $2)
			OR EXISTS (SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.team_id = r.team_id AND tu.user_id = $2)
			OR `+db.TeamAdminCondition("r.team_id", "$2")+`
		FROM thunderdome.retro r
		WHERE r.id = $1;`,
		retroID, userID,
	).Scan(&allowed); err != nil {
		return false, fmt.Errorf("can user access retro query error: %w", err)
	}

	return allowed, nil
}

// RetroAddUser adds a user by ID to the retro by ID
func (d *Service) RetroAddUser(retroID string, userID string) ([]*thunderdome.RetroUser, error) {
	if _, err := d.DB.Exec(
		`INSERT INTO thunderdome.retro_user (retro_id, user_id, active)
		VALUES ($1, $2, true)
		ON CONFLICT (retro_id, user_id) DO UPDATE SET active = true, abandoned = false`,
		retroID,
		userID,
	); err != nil {
		d.Logger.Error("insert retro user error", zap.Error(err))
	}

	users := d.RetroGetUsers(retroID)

	return users, nil
}

// RetroRetreatUser removes a user from the current retro by ID
func (d *Service) RetroRetreatUser(retroID string, userID string) []*thunderdome.RetroUser {
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.retro_user SET active = false WHERE retro_id = $1 AND user_id = $2`, retroID, userID); err != nil {
		d.Logger.Error("update retro user active false error", zap.Error(err))
	}

	if _, err := d.DB.Exec(
		`UPDATE thunderdome.users SET last_active = NOW() WHERE id = $1`, userID); err != nil {
		d.Logger.Error("update user last active timestamp error", zap.Error(err))
	}

	users := d.RetroGetUsers(retroID)

	return users
}

// RetroAbandon removes a user from the current retro by ID and sets abandoned true
func (d *Service) RetroAbandon(retroID string, userID string) ([]*thunderdome.RetroUser, error) {
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.retro_user SET active = false, abandoned = true WHERE retro_id = $1 AND user_id = $2`, retroID, userID); err != nil {
		return nil, fmt.Errorf("abandon retro query error: %v", err)
	}

	if _, err := d.DB.Exec(
		`UPDATE thunderdome.users SET last_active = NOW() WHERE id = $1`, userID); err != nil {
		return nil, fmt.Errorf("abandon retro update user query error: %v", err)
	}

	users := d.RetroGetUsers(retroID)

	return users, nil
}

// GetRetroUserActiveStatus checks retro active status of User for given retro
func (d *Service) GetRetroUserActiveStatus(retroID string, userID string) error {
	var active bool

	err := d.DB.QueryRow(`
		SELECT coalesce(active, FALSE)
		FROM thunderdome.retro_user
		WHERE user_id = $2 AND retro_id = $1;`,
		retroID,
		userID,
	).Scan(
		&active,
	)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("get retro user active status query error: %v", err)
	} else if err != nil && errors.Is(err, sql.ErrNoRows) {
		return err
	}

	if active {
		return errors.New("DUPLICATE_RETRO_USER")
	}

	return nil
}

// MarkUserReady marks a user as ready for next phase
func (d *Service) MarkUserReady(retroID string, userID string) ([]string, error) {
	var rawReadyUsers string
	readyUsers := make([]string, 0)

	err := d.DB.QueryRow(
		`UPDATE thunderdome.retro
		SET updated_date = NOW(),
			ready_users = CASE WHEN ready_users::jsonb @> to_jsonb(array[$2::text]) THEN ready_users::jsonb
				ELSE ready_users::jsonb || to_jsonb(array[$2::text]) END
		WHERE id = $1
		RETURNING ready_users;`,
		retroID, userID,
	).Scan(&rawReadyUsers)
	if err != nil {
		return readyUsers, fmt.Errorf("retro MarkUserReady query error: %v", err)
	}

	err = json.Unmarshal([]byte(rawReadyUsers), &readyUsers)
	if err != nil {
		d.Logger.Error("ready_users json error", zap.Error(err))
	}

	return readyUsers, nil
}

// UnmarkUserReady un-marks a user as ready for next phase
func (d *Service) UnmarkUserReady(retroID string, userID string) ([]string, error) {
	var rawReadyUsers string
	readyUsers := make([]string, 0)

	err := d.DB.QueryRow(
		`UPDATE thunderdome.retro
		SET updated_date = NOW(), ready_users = ready_users::jsonb - $2
		WHERE id = $1
		RETURNING ready_users;`,
		retroID, userID,
	).Scan(&rawReadyUsers)
	if err != nil {
		return readyUsers, fmt.Errorf("retro UnmarkUserReady query error: %v", err)
	}

	err = json.Unmarshal([]byte(rawReadyUsers), &readyUsers)
	if err != nil {
		d.Logger.Error("ready_users json error", zap.Error(err))
	}

	return readyUsers, nil
}
