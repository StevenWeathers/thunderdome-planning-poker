package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// TeamInviteUser invites a user to a team
func (d *Service) TeamInviteUser(ctx context.Context, teamID string, email string, role string) (string, error) {
	if err := d.refuseDisabledInTeam(ctx, teamID, personByEmail, email); err != nil {
		return "", err
	}

	var inviteID string
	// a new invite replaces any earlier one to the same address, expired or not
	err := d.DB.QueryRowContext(ctx,
		`WITH replaced AS (
			DELETE FROM thunderdome.team_user_invite WHERE team_id = $1 AND LOWER(email) = LOWER($2)
		), invite AS (
			INSERT INTO thunderdome.team_user_invite (team_id, email, role) VALUES ($1, $2, $3)
			RETURNING invite_id, team_id, email, role, expire_date
		), notified AS (
			INSERT INTO thunderdome.notification (user_id, type, reference_id, data, expire_date)
			SELECT u.id, $4::text, i.invite_id, jsonb_build_object('name', p.name, 'role', i.role), i.expire_date
			FROM invite i
			JOIN thunderdome.users u ON LOWER(u.email) = LOWER(i.email) AND u.type <> 'GUEST'
			JOIN thunderdome.team p ON p.id = i.team_id
		)
		SELECT invite_id FROM invite`,
		teamID,
		email,
		role,
		thunderdome.NotificationTypeTeamInvite,
	).Scan(&inviteID)

	if err != nil {
		return "", fmt.Errorf("team invite user query error: %v", err)
	}

	return inviteID, nil
}

// TeamUserGetInviteByID gets a team user invite by ID
func (d *Service) TeamUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.TeamUserInvite, error) {
	tui := thunderdome.TeamUserInvite{}
	err := d.DB.QueryRowContext(ctx,
		`SELECT invite_id, team_id, email, role, created_date, expire_date
 				FROM thunderdome.team_user_invite WHERE invite_id = $1 AND expire_date > CURRENT_TIMESTAMP;`,
		inviteID,
	).Scan(&tui.InviteID, &tui.TeamID, &tui.Email, &tui.Role, &tui.CreatedDate, &tui.ExpireDate)

	if err != nil {
		return tui, fmt.Errorf("team get user invite query error: %w", err)
	}

	return tui, nil
}

// TeamDeleteUserInvite deletes a user team invite
func (d *Service) TeamDeleteUserInvite(ctx context.Context, teamID string, inviteID string) error {
	_, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.team_user_invite WHERE team_id = $1 AND invite_id = $2;`,
		teamID,
		inviteID,
	)

	if err != nil {
		return fmt.Errorf("team delete user invite query error: %v", err)
	}

	return nil
}

// TeamGetUserInvites gets the team's invites, including those that expired in the last 30 days
func (d *Service) TeamGetUserInvites(ctx context.Context, teamID string) ([]thunderdome.TeamUserInvite, error) {
	var invites = make([]thunderdome.TeamUserInvite, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT invite_id, team_id, email, role, created_date, expire_date, expire_date <= CURRENT_TIMESTAMP
				FROM thunderdome.team_user_invite
				WHERE team_id = $1 AND expire_date > NOW() - INTERVAL '30 days'
				ORDER BY created_date DESC;`,
		teamID,
	)
	if err != nil {
		return nil, fmt.Errorf("team get user invites query error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var invite thunderdome.TeamUserInvite
		if err := rows.Scan(
			&invite.InviteID,
			&invite.TeamID,
			&invite.Email,
			&invite.Role,
			&invite.CreatedDate,
			&invite.ExpireDate,
			&invite.Expired,
		); err != nil {
			return nil, fmt.Errorf("team get user invites scan error: %w", err)
		}
		invites = append(invites, invite)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("team get user invites query error: %w", err)
	}

	return invites, nil
}

// TeamRenewUserInvite gives a team's invite, expired or not, another 30 days and returns it
func (d *Service) TeamRenewUserInvite(ctx context.Context, teamID string, inviteID string) (thunderdome.TeamUserInvite, error) {
	var invite thunderdome.TeamUserInvite
	if err := d.refuseDisabledInTeam(ctx, teamID,
		`LOWER(u.email) = (SELECT LOWER(i.email) FROM thunderdome.team_user_invite i
		WHERE i.team_id = $1 AND i.invite_id = $2)`, inviteID); err != nil {
		return invite, err
	}
	err := d.DB.QueryRowContext(ctx,
		`WITH invite AS (
			UPDATE thunderdome.team_user_invite SET expire_date = NOW() + INTERVAL '30 days'
			WHERE team_id = $1 AND invite_id = $2
			RETURNING invite_id, team_id, email, role, created_date, expire_date
		), notified AS (
			INSERT INTO thunderdome.notification (user_id, type, reference_id, data, expire_date)
			SELECT u.id, $3::text, i.invite_id, jsonb_build_object('name', p.name, 'role', i.role), i.expire_date
			FROM invite i
			JOIN thunderdome.users u ON LOWER(u.email) = LOWER(i.email) AND u.type <> 'GUEST'
			JOIN thunderdome.team p ON p.id = i.team_id
			-- a resend replaces an earlier notification, read or dismissed, with a new one
			ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
				expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL
		)
		SELECT i.invite_id, i.team_id, p.name, i.email, i.role, i.created_date, i.expire_date
		FROM invite i
		JOIN thunderdome.team p ON p.id = i.team_id`,
		teamID, inviteID, thunderdome.NotificationTypeTeamInvite,
	).Scan(&invite.InviteID, &invite.TeamID, &invite.TeamName, &invite.Email, &invite.Role, &invite.CreatedDate,
		&invite.ExpireDate)
	if errors.Is(err, sql.ErrNoRows) {
		return invite, thunderdome.ErrInviteNotFound
	}
	if err != nil {
		return invite, fmt.Errorf("team renew user invite query error: %w", err)
	}

	return invite, nil
}

// TeamGetUserPendingInvites gets pending team invites for a user by email
func (d *Service) TeamGetUserPendingInvites(ctx context.Context, email string) ([]thunderdome.TeamUserInvite, error) {
	var invites = make([]thunderdome.TeamUserInvite, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT tui.invite_id, tui.team_id, t.name, tui.email, tui.role, tui.created_date, tui.expire_date
				FROM thunderdome.team_user_invite tui
				LEFT JOIN thunderdome.team t ON tui.team_id = t.id
				WHERE LOWER(email) = LOWER($1)
					AND tui.expire_date > CURRENT_TIMESTAMP
				ORDER BY tui.created_date DESC;`,
		email,
	)

	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var invite thunderdome.TeamUserInvite

			if err := rows.Scan(
				&invite.InviteID,
				&invite.TeamID,
				&invite.TeamName,
				&invite.Email,
				&invite.Role,
				&invite.CreatedDate,
				&invite.ExpireDate,
			); err != nil {
				d.Logger.Ctx(ctx).Error("TeamGetUserPendingInvites query scan error", zap.Error(err))
			} else {
				invites = append(invites, invite)
			}
		}
	} else {
		if !errors.Is(err, sql.ErrNoRows) {
			d.Logger.Ctx(ctx).Error("TeamGetUserPendingInvites query error", zap.Error(err))
		}
	}

	return invites, nil
}
