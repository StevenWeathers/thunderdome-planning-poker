package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// CreateSession creates a new user authenticated session, one that isn't enabled is only awaiting an MFA passcode.
// It returns thunderdome.ErrSSORequired for a user whose organization requires them to sign in through its SSO, as
// every way of signing in other than that SSO ends here.
func (d *Service) CreateSession(ctx context.Context, userID string, enabled bool) (string, error) {
	if err := d.refuseSSORequired(ctx, userID); err != nil {
		return "", err
	}

	sessionID, err := db.RandomBase64String(32)
	if err != nil {
		return "", err
	}

	if _, sessionErr := d.DB.ExecContext(ctx, `
		INSERT INTO thunderdome.user_session (session_id, user_id, disabled, expire_date)
		VALUES ($1, $2, $3, NOW() + CASE WHEN $3 THEN make_interval(mins => $4) ELSE INTERVAL '7 days' END);
		`,
		sessionID,
		userID,
		!enabled,
		thunderdome.MFAPendingSessionMinutes,
	); sessionErr != nil {
		return "", fmt.Errorf("create user session query error: %v", sessionErr)
	}

	return sessionID, nil
}

// refuseSSORequired returns thunderdome.ErrSSORequired when an organization requires the user to sign in through
// its SSO. Sessions are checked again on every use, this keeps one that would be refused from being made.
func (d *Service) refuseSSORequired(ctx context.Context, userID string) error {
	if !d.OrgSSOEnabled {
		return nil
	}

	var blocked bool
	err := d.DB.QueryRowContext(ctx,
		`SELECT `+db.SSOBlockedSQL(true, "u.id", "u.email", "NULL::uuid")+` FROM thunderdome.users u WHERE u.id = $1`,
		userID,
	).Scan(&blocked)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	} else if err != nil {
		return fmt.Errorf("check sso required query error: %w", err)
	}
	if blocked {
		return thunderdome.ErrSSORequired
	}

	return nil
}

// emailRequiresSSO returns thunderdome.ErrSSORequired when an organization requires its SSO for the email's domain,
// for refusing to make an account that could only ever sign in through it another way
func (d *Service) emailRequiresSSO(ctx context.Context, email string) error {
	if !d.OrgSSOEnabled {
		return nil
	}

	var required bool
	if err := d.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.org_sso_domain dm
			JOIN thunderdome.org_sso_config c ON c.organization_id = dm.organization_id
			WHERE c.enabled AND c.enforced AND dm.verified_date IS NOT NULL
				AND dm.domain = lower(split_part($1, '@', 2)))`,
		email,
	).Scan(&required); err != nil {
		return fmt.Errorf("check email sso required query error: %w", err)
	}
	if required {
		return thunderdome.ErrSSORequired
	}

	return nil
}

// EnableSession enables a user authenticated session
func (d *Service) EnableSession(ctx context.Context, sessionID string) error {
	if _, sessionErr := d.DB.ExecContext(ctx, `
		UPDATE thunderdome.user_session SET disabled = false, expire_date = NOW() + INTERVAL '7 days'
		WHERE session_id = $1;
		`,
		sessionID,
	); sessionErr != nil {
		return fmt.Errorf("enable user session query error: %v", sessionErr)
	}

	return nil
}

// GetSessionUserByID gets a user session by sessionID. A session that didn't come through the SSO an organization
// requires of the user is refused, which also ends those made before it was required.
func (d *Service) GetSessionUserByID(ctx context.Context, sessionID string) (*thunderdome.User, error) {
	user := &thunderdome.User{}
	var stale bool

	err := d.DB.QueryRowContext(ctx, `
		SELECT
        u.id,
        u.name,
        u.email,
        u.type,
        u.avatar,
		u.verified,
        u.notifications_enabled,
        COALESCE(u.country, ''),
        COALESCE(u.locale, ''),
        COALESCE(u.company, ''),
        COALESCE(u.job_title, ''),
        COALESCE(u.picture, ''),
        u.created_date,
        u.updated_date,
        u.last_active,
        COALESCE(us.sso_organization_id::text, ''),
        `+db.StaleActivitySQL("u.last_active")+`
    FROM thunderdome.user_session us
    JOIN thunderdome.users u ON u.id = us.user_id
	WHERE us.session_id = $1 AND us.disabled = false AND NOW() < us.expire_date
		AND NOT `+db.SSOBlockedSQL(d.OrgSSOEnabled, "u.id", "u.email", "us.sso_organization_id"),
		sessionID,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Type,
		&user.Avatar,
		&user.Verified,
		&user.NotificationsEnabled,
		&user.Country,
		&user.Locale,
		&user.Company,
		&user.JobTitle,
		&user.Picture,
		&user.CreatedDate,
		&user.UpdatedDate,
		&user.LastActive,
		&user.SSOOrganizationID,
		&stale,
	)
	if err != nil {
		return nil, fmt.Errorf("get session user query error: %v", err)
	}

	user.GravatarHash = db.CreateGravatarHash(user.Email)
	if stale {
		db.RecordUserActivity(ctx, d.DB, d.Logger, user.ID)
	}

	return user, nil
}

// DeleteSession deletes a user authenticated session
func (d *Service) DeleteSession(ctx context.Context, sessionID string) error {
	if _, sessionErr := d.DB.ExecContext(ctx, `
		DELETE FROM thunderdome.user_session WHERE session_id = $1;
		`,
		sessionID,
	); sessionErr != nil {
		return fmt.Errorf("delete user session query error: %v", sessionErr)
	}

	return nil
}
