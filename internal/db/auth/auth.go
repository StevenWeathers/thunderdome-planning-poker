package auth

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/pquerna/otp/totp"
	"go.uber.org/zap"
)

// Service represents the auth database service
type Service struct {
	DB         *sql.DB
	Logger     *otelzap.Logger
	AESHashkey string
	// RequireVerifiedEmail refuses sign in by password or passkey to accounts made since it was first turned on whose
	// email isn't verified
	RequireVerifiedEmail bool
	// OrgSSOEnabled applies organizations' requirements to sign in through their SSO
	OrgSSOEnabled bool
}

// AuthUser authenticate the user
func (d *Service) AuthUser(ctx context.Context, userEmail string, userPassword string) (*thunderdome.User, *thunderdome.Credential, string, error) {
	var user thunderdome.User
	var cred thunderdome.Credential
	var passHash string
	sanitizedEmail := db.SanitizeEmail(userEmail)

	err := d.DB.QueryRowContext(ctx,
		`SELECT u.id, u.name, c.email, u.type, c.password, u.avatar, c.verified, u.verified, u.notifications_enabled,
 			COALESCE(u.locale, ''), u.disabled, c.mfa_enabled, u.theme, COALESCE(u.picture, '')
			FROM thunderdome.auth_credential c
			JOIN thunderdome.users u ON c.user_id = u.id
			WHERE c.email = $1`,
		sanitizedEmail,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Type,
		&passHash,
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
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			d.Logger.Ctx(ctx).Error("Unable to auth user not found", zap.Error(err), zap.String("email", sanitizedEmail))
			return nil, nil, "", errors.New("USER_NOT_FOUND")
		} else {
			return nil, nil, "", err
		}
	}

	if !db.ComparePasswords(passHash, userPassword) {
		return nil, nil, "", errors.New("INVALID_PASSWORD")
	}

	if user.Disabled {
		return nil, nil, "", errors.New("USER_DISABLED")
	}

	// only once the password is right, so it tells nothing to someone without it, and before a session is made
	if err := d.requireVerifiedEmail(ctx, user.ID, user.Verified); err != nil {
		return nil, nil, "", err
	}

	// check to see if the bcrypt cost has been updated, if not do so
	if db.CheckPasswordCost(passHash) {
		hashedPassword, hashErr := db.HashSaltPassword(userPassword)
		if hashErr == nil {
			_, updateErr := d.DB.Exec(`UPDATE thunderdome.auth_credential SET password = $2, updated_date = NOW() WHERE user_id = $1;`, user.ID, hashedPassword)
			if updateErr != nil {
				d.Logger.Error("Unable to update password cost", zap.Error(updateErr), zap.String("email", sanitizedEmail))
			}
		}
	}

	sessionID, sessErr := d.CreateSession(ctx, user.ID, !cred.MFAEnabled)
	if errors.Is(sessErr, thunderdome.ErrSSORequired) {
		// the password was right, so its owner may be offered linking to the SSO instead of a session
		return nil, nil, "", &thunderdome.SSORequiredError{UserID: user.ID, Email: user.Email, MFARequired: cred.MFAEnabled}
	}
	if sessErr != nil {
		return nil, nil, "", sessErr
	}

	return &user, &cred, sessionID, nil
}

// UserResetRequest inserts a new user reset request
func (d *Service) UserResetRequest(ctx context.Context, userEmail string) (resetID string, userName string, resetErr error) {
	// an account its organization requires to use SSO has no password to reset, its break-glass admin excepted
	var credentialUserID string
	if err := d.DB.QueryRowContext(ctx,
		`SELECT user_id FROM thunderdome.auth_credential WHERE email = $1`, db.SanitizeEmail(userEmail),
	).Scan(&credentialUserID); err == nil {
		if err := d.refuseSSORequired(ctx, credentialUserID); err != nil {
			return "", "", err
		}
	}

	var resetIDVal sql.NullString
	var userID sql.NullString
	var name sql.NullString

	// Check if a reset request has been made in the last 3 minutes to reduce spamming
	resetCount := 0
	err := d.DB.QueryRowContext(ctx, `
		SELECT count(ur.reset_id)
		FROM thunderdome.user_reset ur
		JOIN thunderdome.auth_credential ac ON ac.user_id = ur.user_id
		WHERE ac.email = $1 AND ur.created_date > (CURRENT_TIMESTAMP - INTERVAL '3 minutes');
		`,
		db.SanitizeEmail(userEmail),
	).Scan(&resetCount)
	if err != nil || resetCount > 0 {
		return "", "", fmt.Errorf("insert user reset request query error: %v", err)
	}

	err = d.DB.QueryRowContext(ctx, `
		SELECT resetId, userId, userName FROM thunderdome.user_reset_create($1);
		`,
		db.SanitizeEmail(userEmail),
	).Scan(&resetIDVal, &userID, &name)
	if err != nil {
		return "", "", fmt.Errorf("insert user reset request query error: %v", err)
	}

	return resetIDVal.String, name.String, nil
}

// UserResetPassword resets the user's password to a new password
func (d *Service) UserResetPassword(ctx context.Context, resetID string, userPassword string) (userName string, userEmail string, resetErr error) {
	var name sql.NullString
	var email sql.NullString

	hashedPassword, hashErr := db.HashSaltPassword(userPassword)
	if hashErr != nil {
		return "", "", hashErr
	}

	// Start a transaction
	tx, err := d.DB.Begin()
	if err != nil {
		return "", "", fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback() // Rollback if not committed

	// Get the matched user ID
	var matchedUserID string
	err = tx.QueryRow(`
        SELECT w.id, w.name, w.email
        FROM thunderdome.user_reset wr
        LEFT JOIN thunderdome.users w ON w.id = wr.user_id
        WHERE wr.reset_id = $1 AND NOW() < wr.expire_date
    `, resetID).Scan(&matchedUserID, &name, &email)
	if err == nil {
		// a link sent before the organization required SSO can't set a password it wouldn't let them use
		if ssoErr := d.refuseSSORequired(ctx, matchedUserID); ssoErr != nil {
			return "", "", ssoErr
		}
	}

	if err == sql.ErrNoRows {
		// Attempt to delete in case reset record expired
		_, delErr := tx.Exec(`DELETE FROM thunderdome.user_reset WHERE reset_id = $1`, resetID)
		if delErr != nil {
			d.Logger.Ctx(ctx).Error("failed to delete expired reset record: %w", zap.Error(delErr))
		}
		return "", "", fmt.Errorf("valid Reset ID not found")
	} else if err != nil {
		return "", "", fmt.Errorf("failed to query for matched user: %w", err)
	}

	// Update auth_credential
	_, err = tx.Exec(`
        UPDATE thunderdome.auth_credential
        SET password = $1, updated_date = NOW()
        WHERE user_id = $2
    `, hashedPassword, matchedUserID)
	if err != nil {
		return "", "", fmt.Errorf("failed to update auth_credential: %w", err)
	}

	// the link went to the account's email address, so opening it proves the user owns it
	_, err = tx.Exec(`
        UPDATE thunderdome.users
        SET verified = true, last_active = NOW(), updated_date = NOW()
        WHERE id = $1
    `, matchedUserID)
	if err != nil {
		return "", "", fmt.Errorf("failed to update users: %w", err)
	}
	if _, err = tx.Exec(`
        UPDATE thunderdome.auth_credential SET verified = true WHERE user_id = $1
    `, matchedUserID); err != nil {
		return "", "", fmt.Errorf("failed to verify auth_credential: %w", err)
	}

	// Delete from user_reset
	_, err = tx.Exec(`DELETE FROM thunderdome.user_reset WHERE reset_id = $1`, resetID)
	if err != nil {
		return "", "", fmt.Errorf("failed to delete from user_reset: %w", err)
	}

	// Delete any user sessions to log the user out since password was reset
	_, err = tx.Exec(`DELETE FROM thunderdome.user_session WHERE user_id = $1`, matchedUserID)
	if err != nil {
		return "", "", fmt.Errorf("failed to delete from user_session: %w", err)
	}

	// apps connected with OAuth may be an attacker's, so a reset disconnects them
	for _, table := range []string{"mcp_oauth_request", "mcp_oauth_grant"} {
		if _, err = tx.Exec(`DELETE FROM thunderdome.`+table+` WHERE user_id = $1`, matchedUserID); err != nil {
			return "", "", fmt.Errorf("failed to delete from %s: %w", table, err)
		}
	}

	// passkeys log in without the password, so a reset that recovers an account must remove any an attacker added
	if _, err = tx.Exec(`DELETE FROM thunderdome.auth_passkey WHERE user_id = $1`, matchedUserID); err != nil {
		return "", "", fmt.Errorf("failed to delete from auth_passkey: %w", err)
	}

	if _, err = tx.Exec(`DELETE FROM thunderdome.auth_magic_link WHERE user_id = $1`, matchedUserID); err != nil {
		return "", "", fmt.Errorf("failed to delete from auth_magic_link: %w", err)
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return "", "", fmt.Errorf("failed to commit transaction: %w", err)
	}

	return name.String, email.String, nil
}

// UserUpdatePassword changes a user's password once they confirm the current one, so a session alone can't take
// over the account. It returns thunderdome.ErrPasswordIncorrect for a wrong current password, and
// thunderdome.ErrPasswordNotSet for an account without one, which sets it with Forgot Password instead.
func (d *Service) UserUpdatePassword(ctx context.Context, userID string, currentPassword string, userPassword string) (name string, email string, err error) {
	hashedPassword, err := db.HashSaltPassword(userPassword)
	if err != nil {
		return "", "", fmt.Errorf("hash password for password update error: %w", err)
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", "", fmt.Errorf("password update begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// the row is locked so two changes can't both pass the check against the same old password
	var hash string
	var userName, userEmail sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT c.password, u.name, u.email
			FROM thunderdome.auth_credential c
			JOIN thunderdome.users u ON u.id = c.user_id
			WHERE c.user_id = $1
			FOR UPDATE OF c`,
		userID,
	).Scan(&hash, &userName, &userEmail)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", thunderdome.ErrPasswordNotSet
	} else if err != nil {
		return "", "", fmt.Errorf("password update query error: %w", err)
	}
	// an account created without a password holds the hash of an empty one
	if db.ComparePasswords(hash, "") {
		return "", "", thunderdome.ErrPasswordNotSet
	}
	if !db.ComparePasswords(hash, currentPassword) {
		return "", "", thunderdome.ErrPasswordIncorrect
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.auth_credential SET password = $2, updated_date = NOW() WHERE user_id = $1`,
		userID, hashedPassword); err != nil {
		return "", "", fmt.Errorf("update password query error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.auth_magic_link WHERE user_id = $1`, userID); err != nil {
		return "", "", fmt.Errorf("delete magic links query error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.users SET last_active = NOW() WHERE id = $1`, userID); err != nil {
		return "", "", fmt.Errorf("update user last_active query error: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return "", "", fmt.Errorf("password update commit error: %w", err)
	}

	return userName.String, userEmail.String, nil
}

// UserRecoverPassword sets a user's password for them, as an admin does, and secures the account as a reset does:
// their sessions, passkeys and login links are removed, so whoever had access without the password loses it
func (d *Service) UserRecoverPassword(ctx context.Context, userID string, userPassword string) (name string, email string, err error) {
	hashedPassword, err := db.HashSaltPassword(userPassword)
	if err != nil {
		return "", "", fmt.Errorf("hash password for password recovery error: %w", err)
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", "", fmt.Errorf("password recovery begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var userName, userEmail sql.NullString
	if err := tx.QueryRowContext(ctx,
		`UPDATE thunderdome.users SET last_active = NOW(), updated_date = NOW() WHERE id = $1 RETURNING name, email`,
		userID,
	).Scan(&userName, &userEmail); err != nil {
		return "", "", fmt.Errorf("password recovery user query error: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.auth_credential SET password = $2, updated_date = NOW() WHERE user_id = $1`,
		userID, hashedPassword,
	); err != nil {
		return "", "", fmt.Errorf("password recovery update query error: %w", err)
	}
	for _, table := range []string{"user_session", "auth_passkey", "auth_passkey_challenge", "auth_magic_link"} {
		if _, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.`+table+` WHERE user_id = $1`, userID); err != nil {
			return "", "", fmt.Errorf("password recovery delete from %s error: %w", table, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return "", "", fmt.Errorf("password recovery commit error: %w", err)
	}

	return userName.String, userEmail.String, nil
}

// UserVerifyRequest inserts a new user verify request
func (d *Service) UserVerifyRequest(ctx context.Context, userID string) (*thunderdome.User, string, error) {
	var verifyID string
	user := &thunderdome.User{
		ID: userID,
	}

	e := d.DB.QueryRowContext(ctx,
		`SELECT name, email FROM thunderdome.users WHERE id = $1`,
		user.ID,
	).Scan(
		&user.Name,
		&user.Email,
	)
	if e != nil {
		return nil, "", fmt.Errorf("find user for verify request error: %v", e)
	}

	err := d.DB.QueryRowContext(ctx, `
		INSERT INTO thunderdome.user_verify (user_id) VALUES ($1) RETURNING verify_id;
		`,
		user.ID,
	).Scan(&verifyID)
	if err != nil {
		return nil, verifyID, fmt.Errorf("create user verify query error: %v", err)
	}

	return user, verifyID, nil
}

// VerifyUserAccount updates a user account verified status
func (d *Service) VerifyUserAccount(ctx context.Context, verifyID string) error {
	if _, err := d.DB.ExecContext(ctx,
		`CALL thunderdome.user_account_verify($1)`, verifyID); err != nil {
		return fmt.Errorf("verify user acocunt query error: %v", err)
	}

	return nil
}

// MFASetupGenerate generates an MFA secret and QR code image base64
func (d *Service) MFASetupGenerate(email string) (string, string, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "Thunderdome.dev",
		AccountName: email,
	})
	if err != nil {
		return "", "", fmt.Errorf("error generating MFA TOTP key: %w", err)
	}

	// Convert TOTP key into a PNG
	var buf bytes.Buffer
	img, err := key.Image(200, 200)
	if err != nil {
		return "", "", fmt.Errorf("error converting MFA TOTP key to PNG: %w", err)
	}
	err = png.Encode(&buf, img)
	if err != nil {
		return "", "", fmt.Errorf("error encoding MFA PNG: %w", err)
	}

	return key.Secret(), base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// MFASetupValidate validates the MFA secret and authenticator token
// if success enables the user mfa and stores the secret in db
func (d *Service) MFASetupValidate(ctx context.Context, userID string, secret string, passcode string) error {
	if passcode == "" || secret == "" {
		return errors.New("MISSING_SECRET_OR_PASSCODE")
	}
	valid := totp.Validate(passcode, secret)

	if !valid {
		return errors.New("INVALID_AUTHENTICATOR_TOKEN")
	}

	encryptedSecret, secretErr := db.Encrypt(secret, d.AESHashkey)
	if secretErr != nil {
		return fmt.Errorf("error encrypting MFA secret: %w", secretErr)
	}

	if _, err := d.DB.ExecContext(ctx,
		`CALL thunderdome.user_mfa_enable($1, $2)`, userID, encryptedSecret); err != nil {
		return fmt.Errorf("error enabling user MFA: %w", err)
	}

	return nil
}

// MFARemove removes MFA requirement from user
func (d *Service) MFARemove(ctx context.Context, userID string) error {
	if _, err := d.DB.ExecContext(ctx,
		`CALL thunderdome.user_mfa_remove($1)`, userID); err != nil {
		return fmt.Errorf("error removing user MFA: %w", err)
	}

	return nil
}

// MFATokenValidate validates the MFA secret and authenticator token for auth login
func (d *Service) MFATokenValidate(ctx context.Context, sessionID string, passcode string) error {
	var userID string
	if err := d.DB.QueryRowContext(ctx,
		`SELECT user_id FROM thunderdome.user_session
			WHERE session_id = $1 AND disabled = true AND NOW() < expire_date`,
		sessionID,
	).Scan(&userID); err != nil {
		return fmt.Errorf("find user mfa session query error: %w", err)
	}

	if err := d.CheckMFAPasscode(ctx, userID, passcode); err != nil {
		return err
	}

	if err := d.EnableSession(ctx, sessionID); err != nil {
		return fmt.Errorf("unable to enable user session: %v", err)
	}

	return nil
}

// CheckMFAPasscode checks a user's authenticator passcode, counting the attempt towards the lockout
func (d *Service) CheckMFAPasscode(ctx context.Context, userID string, passcode string) error {
	// the attempt is counted before the passcode is checked, so concurrent guesses can't exceed the limit.
	// The attempt that reaches the limit locks the user out, longer each time, unless its passcode is correct.
	// Counting by user rather than session means logging in again doesn't allow more guesses.
	var encryptedSecret string
	var lockoutMinutes int
	err := d.DB.QueryRowContext(ctx, `
		UPDATE thunderdome.user_mfa SET
			failed_attempts = CASE WHEN failed_attempts + 1 >= $2 THEN 0 ELSE failed_attempts + 1 END,
			lockout_count = CASE WHEN failed_attempts + 1 >= $2 THEN lockout_count + 1 ELSE lockout_count END,
			locked_until = CASE WHEN failed_attempts + 1 >= $2
				THEN NOW() + make_interval(mins => ($3::int[])[LEAST(lockout_count + 1, cardinality($3::int[]))])
			END
		WHERE user_id = $1 AND (locked_until IS NULL OR locked_until <= NOW())
		RETURNING secret, COALESCE(EXTRACT(EPOCH FROM locked_until - NOW()) / 60, 0)::int`,
		userID, thunderdome.MFAMaxAttempts, thunderdome.MFALockoutMinutes(),
	).Scan(&encryptedSecret, &lockoutMinutes)
	if errors.Is(err, sql.ErrNoRows) {
		return d.rejectMFAAttempts(ctx, userID)
	} else if err != nil {
		return fmt.Errorf("find user mfa secret query error: %w", err)
	}

	if encryptedSecret == "" {
		return errors.New("no secret to validate against")
	}
	decryptedSecret, secretErr := db.Decrypt(encryptedSecret, d.AESHashkey)
	if secretErr != nil {
		return fmt.Errorf("unable to decode MFA secret: %v", secretErr)
	}

	if !totp.Validate(passcode, decryptedSecret) {
		if lockoutMinutes > 0 {
			return d.startMFALockout(ctx, userID, lockoutMinutes)
		}
		return errors.New("INVALID_AUTHENTICATOR_TOKEN")
	}

	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.user_mfa SET failed_attempts = 0, lockout_count = 0, locked_until = NULL
			WHERE user_id = $1`, userID,
	); err != nil {
		return fmt.Errorf("reset mfa attempts query error: %w", err)
	}

	return nil
}

// startMFALockout rejects the attempt that used up the limit, returning who to tell about it
func (d *Service) startMFALockout(ctx context.Context, userID string, minutes int) error {
	err := d.rejectMFAAttempts(ctx, userID)
	if !errors.Is(err, thunderdome.ErrMFAAttemptsExceeded) {
		return err
	}

	lockout := &thunderdome.MFALockoutError{Minutes: minutes}
	if queryErr := d.DB.QueryRowContext(ctx,
		`SELECT u.name, c.email FROM thunderdome.auth_credential c
			JOIN thunderdome.users u ON u.id = c.user_id
			WHERE c.user_id = $1`,
		userID,
	).Scan(&lockout.UserName, &lockout.Email); queryErr != nil {
		// the lockout stands even if the user can't be told
		d.Logger.Ctx(ctx).Error("find locked out user query error", zap.Error(queryErr))
		return err
	}

	return lockout
}

// rejectMFAAttempts discards the user's sessions awaiting a passcode, they have to log in again
func (d *Service) rejectMFAAttempts(ctx context.Context, userID string) error {
	if _, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.user_session WHERE user_id = $1 AND disabled = true`, userID,
	); err != nil {
		return fmt.Errorf("delete pending mfa sessions query error: %w", err)
	}

	return thunderdome.ErrMFAAttemptsExceeded
}
