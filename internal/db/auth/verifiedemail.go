package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ReconcileEmailVerificationPolicy records whether requiring verified emails is on. It stamps when it started, once,
// so accounts created before then are let in unverified, and clears the stamp when it is off so the next time it
// is turned on starts a new period. Both statements are safe to run from several servers at once.
func (d *Service) ReconcileEmailVerificationPolicy(ctx context.Context, required bool) error {
	if required {
		if _, err := d.DB.ExecContext(ctx,
			`INSERT INTO thunderdome.auth_policy (id, verified_email_enforced_since) VALUES (true, NOW())
				ON CONFLICT (id) DO UPDATE SET verified_email_enforced_since =
					COALESCE(thunderdome.auth_policy.verified_email_enforced_since, EXCLUDED.verified_email_enforced_since)`,
		); err != nil {
			return fmt.Errorf("reconcile email verification policy query error: %w", err)
		}

		return nil
	}

	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.auth_policy SET verified_email_enforced_since = NULL WHERE id`,
	); err != nil {
		return fmt.Errorf("reconcile email verification policy query error: %w", err)
	}

	return nil
}

// requireVerifiedEmail returns thunderdome.ErrEmailNotVerified when the user may not sign in for want of a verified
// email. That is when the instance requires one, and the account's credentials were made after that started: those
// of accounts that already existed are let in unverified. Callers check the password or passkey first, so
// this tells nothing to someone who doesn't have it.
func (d *Service) requireVerifiedEmail(ctx context.Context, userID string, verified bool) error {
	if verified {
		return nil
	}

	var blocked bool
	if err := d.DB.QueryRowContext(ctx,
		`SELECT EXISTS (
			SELECT 1 FROM thunderdome.auth_policy p
				JOIN thunderdome.auth_credential c ON c.user_id = $1
				WHERE p.verified_email_enforced_since IS NOT NULL AND c.created_date >= p.verified_email_enforced_since)`,
		userID,
	).Scan(&blocked); err != nil {
		return fmt.Errorf("check verified email query error: %w", err)
	}
	if blocked {
		return thunderdome.ErrEmailNotVerified
	}

	return nil
}

// ResendVerification starts a new verification for the account that signs in with the email, returning the user and
// the token to send them. It returns nil when nothing should be sent, because there is no such account, it is
// disabled or already verified, or one was started in the last 3 minutes, so callers can't tell which and must
// respond the same. The account is locked while it checks, so concurrent requests send one.
func (d *Service) ResendVerification(ctx context.Context, email string) (*thunderdome.User, string, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, "", fmt.Errorf("resend verification begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var user thunderdome.User
	var disabled bool
	err = tx.QueryRowContext(ctx,
		`SELECT u.id, u.name, c.email, u.verified, u.disabled
			FROM thunderdome.auth_credential c
			JOIN thunderdome.users u ON u.id = c.user_id
			WHERE c.email = $1
			FOR UPDATE OF u`,
		db.SanitizeEmail(email),
	).Scan(&user.ID, &user.Name, &user.Email, &user.Verified, &disabled)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", nil
	} else if err != nil {
		return nil, "", fmt.Errorf("resend verification user query error: %w", err)
	}
	if user.Verified || disabled {
		return nil, "", nil
	}

	var throttled bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.user_verify
			WHERE user_id = $1 AND created_date > (NOW() - INTERVAL '3 minutes'))`,
		user.ID,
	).Scan(&throttled); err != nil {
		return nil, "", fmt.Errorf("resend verification throttle query error: %w", err)
	}
	if throttled {
		return nil, "", nil
	}

	var verifyID string
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.user_verify (user_id) VALUES ($1) RETURNING verify_id`, user.ID,
	).Scan(&verifyID); err != nil {
		return nil, "", fmt.Errorf("resend verification create query error: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, "", fmt.Errorf("resend verification commit error: %w", err)
	}

	return &user, verifyID, nil
}

// AdminVerifyUser marks a registered user's email verified without them opening a link, for an account whose email
// can't be reached. Pending verification links are removed as they are no longer needed.
func (d *Service) AdminVerifyUser(ctx context.Context, userID string) error {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("admin verify user begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.users SET verified = true, updated_date = NOW()
			WHERE id = $1 AND type <> $2`,
		userID, thunderdome.GuestUserType,
	)
	if err != nil {
		return fmt.Errorf("admin verify user query error: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return thunderdome.ErrUserNotFound
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.auth_credential SET verified = true, updated_date = NOW() WHERE user_id = $1`, userID,
	); err != nil {
		return fmt.Errorf("admin verify credential query error: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.user_verify WHERE user_id = $1`, userID); err != nil {
		return fmt.Errorf("admin verify cleanup query error: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("admin verify user commit error: %w", err)
	}

	return nil
}
