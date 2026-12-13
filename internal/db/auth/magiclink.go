package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// googleAccountQuery finds the account of a Google user by their verified address, which is stored as Google
// provides it. Accounts that log in by a different email address are left out.
const googleAccountQuery = `SELECT u.id, u.name, u.disabled
	FROM thunderdome.auth_identity ai
	JOIN thunderdome.users u ON u.id = ai.user_id
	WHERE ai.provider = 'google' AND ai.verified AND lower(ai.email) = $1
		AND NOT EXISTS (
			SELECT 1 FROM thunderdome.auth_credential c WHERE c.user_id = u.id AND lower(c.email) <> $1
		)
	ORDER BY u.last_active DESC NULLS LAST
	LIMIT 1`

// HasGoogleAccount checks whether a verified Google user has exactly this email address
func (d *Service) HasGoogleAccount(ctx context.Context, userEmail string) (bool, error) {
	var exists bool
	if err := d.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.auth_identity
			WHERE provider = 'google' AND verified AND lower(email) = $1)`,
		strings.ToLower(userEmail),
	).Scan(&exists); err != nil {
		return false, fmt.Errorf("google account query error: %w", err)
	}

	return exists, nil
}

func newMagicLinkToken() (string, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", fmt.Errorf("create magic link token error: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(tokenBytes), nil
}

// CreateRegistrationMagicLink creates the login link that activates a newly registered account. It isn't
// throttled, as the address may have just requested a link before it had an account to receive one.
func (d *Service) CreateRegistrationMagicLink(ctx context.Context, userID string, email string) (string, error) {
	token, err := newMagicLinkToken()
	if err != nil {
		return "", err
	}

	if _, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.auth_magic_link (token_hash, email, user_id) VALUES ($1, $2, $3)`,
		db.HashString(token), strings.ToLower(email), userID,
	); err != nil {
		return "", fmt.Errorf("create registration magic link query error: %w", err)
	}

	return token, nil
}

// CreateMagicLink records a login link request for an email address.
// It returns nil when no email should be sent: a request was made in the last 3 minutes or the account is disabled.
// The returned Token is empty when no account uses the address.
// includeGoogle also matches Google users, for when they have no other way to log in.
func (d *Service) CreateMagicLink(ctx context.Context, userEmail string, includeGoogle bool) (*thunderdome.MagicLinkRequest, error) {
	// the link is only ever sent to the address the account was found by
	typed := strings.ToLower(strings.TrimSpace(userEmail))
	email := db.SanitizeEmail(typed)

	token, err := newMagicLinkToken()
	if err != nil {
		return nil, err
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("create magic link begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// serialize requests for the same address so concurrent requests can't get past the throttle
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, email); err != nil {
		return nil, fmt.Errorf("create magic link lock error: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.auth_magic_link WHERE expire_date < NOW()`); err != nil {
		return nil, fmt.Errorf("create magic link cleanup error: %w", err)
	}

	var throttled bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.auth_magic_link
			WHERE email IN ($1, $2) AND created_date > (NOW() - INTERVAL '3 minutes'))`,
		email, typed,
	).Scan(&throttled); err != nil {
		return nil, fmt.Errorf("create magic link throttle query error: %w", err)
	}
	if throttled {
		return nil, nil
	}

	var userID, userName sql.NullString
	var disabled sql.NullBool
	find := func(query string, address string) error {
		err := tx.QueryRowContext(ctx, query, address).Scan(&userID, &userName, &disabled)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("create magic link user query error: %w", err)
		}
		return nil
	}

	// Google users keep the characters other accounts are stored without
	if includeGoogle && typed != email {
		if err := find(googleAccountQuery, typed); err != nil {
			return nil, err
		}
		if userID.Valid {
			email = typed
		}
	}
	if !userID.Valid {
		if err := find(
			`SELECT u.id, u.name, u.disabled
				FROM thunderdome.auth_credential c
				JOIN thunderdome.users u ON c.user_id = u.id
				WHERE c.email = $1`,
			email,
		); err != nil {
			return nil, err
		}
	}
	if !userID.Valid && includeGoogle {
		if err := find(googleAccountQuery, email); err != nil {
			return nil, err
		}
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.auth_magic_link (token_hash, email, user_id) VALUES ($1, $2, $3)`,
		db.HashString(token), email, userID,
	); err != nil {
		return nil, fmt.Errorf("create magic link query error: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("create magic link commit error: %w", err)
	}

	if disabled.Bool {
		return nil, nil
	}
	// a link would only be refused when opened, for an account its organization requires to use SSO
	if userID.Valid {
		if err := d.refuseSSORequired(ctx, userID.String); errors.Is(err, thunderdome.ErrSSORequired) {
			return nil, nil
		} else if err != nil {
			return nil, err
		}
	}

	request := &thunderdome.MagicLinkRequest{Email: email}
	if userID.Valid {
		request.UserName = userName.String
		request.Token = token
	}

	return request, nil
}

// AuthUserMagicLink consumes a login link token and creates a session for its user.
// The session stays disabled until the second factor is validated when the user has MFA enabled.
func (d *Service) AuthUserMagicLink(ctx context.Context, token string) (*thunderdome.User, *thunderdome.Credential, string, error) {
	var user thunderdome.User
	var cred thunderdome.Credential

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, "", fmt.Errorf("magic link auth begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// deleting first makes the token single use, even for concurrent requests
	var userID, email string
	err = tx.QueryRowContext(ctx,
		`DELETE FROM thunderdome.auth_magic_link
			WHERE token_hash = $1 AND user_id IS NOT NULL AND expire_date > NOW()
			RETURNING user_id, email`,
		db.HashString(token),
	).Scan(&userID, &email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, "", thunderdome.ErrMagicLinkInvalid
	} else if err != nil {
		return nil, nil, "", fmt.Errorf("magic link auth token query error: %w", err)
	}

	// matching the email too invalidates links sent before the account's email changed
	findUser := func() error {
		return tx.QueryRowContext(ctx,
			`SELECT u.id, u.name, c.email, u.type, u.avatar, u.notifications_enabled,
				COALESCE(u.locale, ''), u.disabled, c.mfa_enabled, u.theme, COALESCE(u.picture, '')
				FROM thunderdome.auth_credential c
				JOIN thunderdome.users u ON c.user_id = u.id
				WHERE c.user_id = $1 AND lower(c.email) = $2`,
			userID, email,
		).Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Type,
			&user.Avatar,
			&user.NotificationsEnabled,
			&user.Locale,
			&user.Disabled,
			&cred.MFAEnabled,
			&user.Theme,
			&user.Picture,
		)
	}
	err = findUser()
	if errors.Is(err, sql.ErrNoRows) {
		if err := addGoogleUserCredential(ctx, tx, userID, email); err != nil {
			return nil, nil, "", err
		}
		err = findUser()
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, "", thunderdome.ErrMagicLinkInvalid
	} else if err != nil {
		return nil, nil, "", fmt.Errorf("magic link auth user query error: %w", err)
	}
	if user.Disabled {
		return nil, nil, "", thunderdome.ErrMagicLinkInvalid
	}

	// opening the link proves the user owns the email address
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.users SET verified = true, updated_date = NOW() WHERE id = $1`, userID,
	); err != nil {
		return nil, nil, "", fmt.Errorf("magic link auth verify user error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.auth_credential SET verified = true, updated_date = NOW() WHERE user_id = $1`, userID,
	); err != nil {
		return nil, nil, "", fmt.Errorf("magic link auth verify credential error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.auth_magic_link WHERE user_id = $1`, userID,
	); err != nil {
		return nil, nil, "", fmt.Errorf("magic link auth cleanup error: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, "", fmt.Errorf("magic link auth commit error: %w", err)
	}

	user.Verified = true
	cred.Verified = true

	sessionID, err := d.CreateSession(ctx, user.ID, !cred.MFAEnabled)
	if err != nil {
		return nil, nil, "", err
	}

	return &user, &cred, sessionID, nil
}

// addGoogleUserCredential lets a Google user who requested a link log in by email from now on.
// It does nothing for other users. The password is empty, which password login rejects.
func addGoogleUserCredential(ctx context.Context, tx *sql.Tx, userID string, email string) error {
	hashedPassword, err := db.HashSaltPassword("")
	if err != nil {
		return fmt.Errorf("magic link auth hash password error: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.auth_credential (user_id, email, password, verified)
			SELECT $1::uuid, $2::text, $3::text, true
			WHERE EXISTS (SELECT 1 FROM thunderdome.auth_identity
				WHERE user_id = $1::uuid AND provider = 'google' AND verified AND lower(email) = $2::text)
			ON CONFLICT DO NOTHING`,
		userID, email, hashedPassword,
	); err != nil {
		return fmt.Errorf("magic link auth add credential error: %w", err)
	}

	return nil
}
