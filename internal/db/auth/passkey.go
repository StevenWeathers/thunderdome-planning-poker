package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// CreatePasskeyChallenge stores the state of the user's passkey registration for thunderdome.PasskeyChallengeTTL and
// returns the token that identifies it. It replaces any registration the user had waiting, so each user holds one.
func (d *Service) CreatePasskeyChallenge(ctx context.Context, userID string, sessionData []byte) (string, error) {
	token, err := db.RandomBase64String(32)
	if err != nil {
		return "", fmt.Errorf("create passkey challenge token error: %w", err)
	}

	// expired challenges are swept as new ones come in
	if _, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.auth_passkey_challenge WHERE expire_date < NOW()`,
	); err != nil {
		return "", fmt.Errorf("create passkey challenge cleanup error: %w", err)
	}

	if _, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.auth_passkey_challenge (token_hash, user_id, session_data, expire_date)
			VALUES ($1, $2, $3, NOW() + make_interval(secs => $4))
			ON CONFLICT (user_id) DO UPDATE SET token_hash = EXCLUDED.token_hash,
				session_data = EXCLUDED.session_data, expire_date = EXCLUDED.expire_date`,
		db.HashString(token), userID, sessionData, thunderdome.PasskeyChallengeTTL.Seconds(),
	); err != nil {
		return "", fmt.Errorf("create passkey challenge query error: %w", err)
	}

	return token, nil
}

// ConsumePasskeyChallenge returns the state stored for the user's registration, deleting it first so it can only be
// used once
func (d *Service) ConsumePasskeyChallenge(ctx context.Context, token string, userID string) ([]byte, error) {
	var sessionData []byte
	err := d.DB.QueryRowContext(ctx,
		`DELETE FROM thunderdome.auth_passkey_challenge
			WHERE token_hash = $1 AND user_id = $2 AND expire_date > NOW()
			RETURNING session_data`,
		db.HashString(token), userID,
	).Scan(&sessionData)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrPasskeyInvalid
	} else if err != nil {
		return nil, fmt.Errorf("consume passkey challenge query error: %w", err)
	}

	return sessionData, nil
}

// UsePasskeyLoginChallenge records that a login challenge a passkey signed has been used, until it would have
// expired anyway, returning thunderdome.ErrPasskeyInvalid when it already was
func (d *Service) UsePasskeyLoginChallenge(ctx context.Context, challenge string) error {
	// used challenges are swept as new ones come in
	if _, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.auth_passkey_login_used WHERE expire_date < NOW()`,
	); err != nil {
		return fmt.Errorf("use passkey login challenge cleanup error: %w", err)
	}

	res, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.auth_passkey_login_used (challenge_hash, expire_date)
			VALUES ($1, NOW() + make_interval(secs => $2))
			ON CONFLICT (challenge_hash) DO NOTHING`,
		db.HashString(challenge), thunderdome.PasskeyChallengeTTL.Seconds(),
	)
	if err != nil {
		return fmt.Errorf("use passkey login challenge query error: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("use passkey login challenge rows error: %w", err)
	} else if n == 0 {
		return thunderdome.ErrPasskeyInvalid
	}

	return nil
}

// GetUserPasskeys gets the passkeys a user has registered, oldest first
func (d *Service) GetUserPasskeys(ctx context.Context, userID string) ([]*thunderdome.Passkey, error) {
	passkeys := make([]*thunderdome.Passkey, 0)

	rows, err := d.DB.QueryContext(ctx,
		`SELECT id, name, created_date, last_used_date, credential_id, credential
			FROM thunderdome.auth_passkey WHERE user_id = $1 ORDER BY created_date, id`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("get user passkeys query error: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var p thunderdome.Passkey
		var lastUsed sql.NullTime
		if err := rows.Scan(&p.ID, &p.Name, &p.CreatedDate, &lastUsed, &p.CredentialID, &p.Credential); err != nil {
			return nil, fmt.Errorf("get user passkeys scan error: %w", err)
		}
		if lastUsed.Valid {
			p.LastUsedDate = &lastUsed.Time
		}
		passkeys = append(passkeys, &p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get user passkeys rows error: %w", err)
	}

	return passkeys, nil
}

// AddUserPasskey registers a passkey for a user, up to thunderdome.MaxUserPasskeys
func (d *Service) AddUserPasskey(ctx context.Context, userID string, name string, credentialID []byte, credential []byte) (*thunderdome.Passkey, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("add user passkey begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// serializing by user keeps concurrent registrations from passing the limit
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "passkey:"+userID); err != nil {
		return nil, fmt.Errorf("add user passkey lock error: %w", err)
	}

	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.auth_passkey WHERE user_id = $1`, userID,
	).Scan(&count); err != nil {
		return nil, fmt.Errorf("add user passkey count error: %w", err)
	}
	if count >= thunderdome.MaxUserPasskeys {
		return nil, thunderdome.ErrPasskeyLimit
	}

	passkey := &thunderdome.Passkey{Name: name}
	err = tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.auth_passkey (user_id, credential_id, credential, name)
			VALUES ($1, $2, $3, $4) RETURNING id, created_date`,
		userID, credentialID, credential, name,
	).Scan(&passkey.ID, &passkey.CreatedDate)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return nil, thunderdome.ErrPasskeyExists
	} else if err != nil {
		return nil, fmt.Errorf("add user passkey query error: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("add user passkey commit error: %w", err)
	}

	return passkey, nil
}

// DeleteUserPasskey removes one of a user's passkeys
func (d *Service) DeleteUserPasskey(ctx context.Context, userID string, passkeyID string) error {
	res, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.auth_passkey WHERE user_id = $1 AND id = $2`, userID, passkeyID,
	)
	if err != nil {
		return fmt.Errorf("delete user passkey query error: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return thunderdome.ErrPasskeyNotFound
	}

	return nil
}

// AuthUserPasskey creates a session for a user who presented one of their passkeys, saving the credential record
// with its updated signature counter. A passkey verifies the user itself, so the session needs no second factor.
func (d *Service) AuthUserPasskey(ctx context.Context, userID string, credentialID []byte, credential []byte) (*thunderdome.User, *thunderdome.Credential, string, error) {
	var user thunderdome.User
	var cred thunderdome.Credential

	err := d.DB.QueryRowContext(ctx,
		`SELECT u.id, u.name, c.email, u.type, u.avatar, c.verified, u.verified, u.notifications_enabled,
			COALESCE(u.locale, ''), u.disabled, c.mfa_enabled, u.theme, COALESCE(u.picture, '')
			FROM thunderdome.auth_credential c
			JOIN thunderdome.users u ON c.user_id = u.id
			WHERE c.user_id = $1`,
		userID,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Type,
		&user.Avatar,
		&cred.Verified,
		&user.Verified,
		&user.NotificationsEnabled,
		&user.Locale,
		&user.Disabled,
		&cred.MFAEnabled,
		&user.Theme,
		&user.Picture,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, "", thunderdome.ErrPasskeyInvalid
	} else if err != nil {
		return nil, nil, "", fmt.Errorf("passkey auth user query error: %w", err)
	}
	if user.Disabled {
		return nil, nil, "", thunderdome.ErrPasskeyInvalid
	}
	// the passkey is already proven, so there is nothing to hide, and the person is told what to do
	if err := d.requireVerifiedEmail(ctx, user.ID, user.Verified); err != nil {
		return nil, nil, "", err
	}

	res, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.auth_passkey SET credential = $3, last_used_date = $4
			WHERE user_id = $1 AND credential_id = $2`,
		userID, credentialID, credential, time.Now(),
	)
	if err != nil {
		return nil, nil, "", fmt.Errorf("passkey auth update query error: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return nil, nil, "", thunderdome.ErrPasskeyInvalid
	}

	sessionID, err := d.CreateSession(ctx, user.ID, true)
	if err != nil {
		return nil, nil, "", err
	}

	return &user, &cred, sessionID, nil
}

// HasPasskeyAccount checks whether a user has an email and password account, which passkeys belong to. Users who
// only sign in with Google or another provider don't have one and can't use passkeys.
func (d *Service) HasPasskeyAccount(ctx context.Context, userID string) (bool, error) {
	var exists bool
	if err := d.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.auth_credential WHERE user_id = $1)`, userID,
	).Scan(&exists); err != nil {
		return false, fmt.Errorf("passkey account query error: %w", err)
	}

	return exists, nil
}

// DeleteUserSessionsExcept ends a user's sessions other than the one given, all of them when it is empty. It is how
// removing a passkey also ends the logins that passkey may have created.
func (d *Service) DeleteUserSessionsExcept(ctx context.Context, userID string, keepSessionID string) error {
	if _, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.user_session WHERE user_id = $1 AND session_id <> $2`, userID, keepSessionID,
	); err != nil {
		return fmt.Errorf("delete user sessions query error: %w", err)
	}

	return nil
}

// ReauthUser checks the password, and the authenticator passcode when the user has 2FA, so that a
// stolen session alone can't add a passkey. Accounts with no password, such as Google users who added email login,
// are only asked for the passcode, and need 2FA to add a passkey at all.
func (d *Service) ReauthUser(ctx context.Context, userID string, password string, passcode string) error {
	var hash string
	var mfaEnabled bool
	err := d.DB.QueryRowContext(ctx,
		`SELECT password, mfa_enabled FROM thunderdome.auth_credential WHERE user_id = $1`, userID,
	).Scan(&hash, &mfaEnabled)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrReauthFailed
	} else if err != nil {
		return fmt.Errorf("reauth query error: %w", err)
	}

	// an account created without a password holds the hash of an empty one
	hasPassword := !db.ComparePasswords(hash, "")
	if !hasPassword && !mfaEnabled {
		return thunderdome.ErrReauthNeedsPassword
	}
	// the password goes first, so wrong guesses don't count against the passcode attempts
	if hasPassword && !db.ComparePasswords(hash, password) {
		return thunderdome.ErrReauthFailed
	}
	if mfaEnabled {
		if err := d.CheckMFAPasscode(ctx, userID, passcode); err != nil {
			if err.Error() == "INVALID_AUTHENTICATOR_TOKEN" {
				return thunderdome.ErrReauthFailed
			}
			return err
		}
	}

	return nil
}
