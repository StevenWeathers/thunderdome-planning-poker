package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
)

// RequestEmailChange sends a request to change the email address of a user. The returned ID is to be sent to the current address.
func (d *Service) RequestEmailChange(ctx context.Context, userId string) (string, error) {
	changeId := ""
	// Start a transaction
	tx, err := d.DB.Begin()
	if err != nil {
		return "", fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback() // Rollback if not committed

	// Check if an email change request has been made in the last 10 minutes to reduce spamming
	changeCount := 0
	err = tx.QueryRowContext(ctx, `
		SELECT count(uec.change_id)
		FROM thunderdome.user_email_change uec
		WHERE uec.user_id = $1 AND uec.created_date > (CURRENT_TIMESTAMP - INTERVAL '10 minutes');
		`,
		userId,
	).Scan(&changeCount)
	if err != nil {
		return "", fmt.Errorf("insert user email change request query error: %v", err)
	}
	if changeCount > 0 {
		return "", fmt.Errorf("email change request already made in the last 10 minutes")
	}

	err = tx.QueryRowContext(ctx, `
		INSERT INTO thunderdome.user_email_change (user_id) VALUES ($1) RETURNING change_id;
		`,
		userId,
	).Scan(&changeId)
	if err != nil {
		return "", fmt.Errorf("create user email change request query error: %v", err)
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return "", fmt.Errorf("failed to commit transaction: %w", err)
	}

	return changeId, nil
}

// StartNewEmailVerification exchanges the change ID sent to the current address for a token to be sent to the
// new address. The account is left unchanged until that token is confirmed.
func (d *Service) StartNewEmailVerification(ctx context.Context, userID string, changeID string, newEmail string) (string, error) {
	sanitizedEmail := db.SanitizeEmail(newEmail)

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// deleting first makes the change ID single use
	result, err := tx.ExecContext(ctx, `
		DELETE FROM thunderdome.user_email_change
		WHERE change_id = $1 AND user_id = $2 AND new_email IS NULL AND expire_date > CURRENT_TIMESTAMP;
		`,
		changeID, userID,
	)
	if err != nil {
		return "", fmt.Errorf("change user email query error: %w", err)
	}
	if rows, err := result.RowsAffected(); err != nil {
		return "", fmt.Errorf("change user email query error: %w", err)
	} else if rows == 0 {
		return "", fmt.Errorf("no matching email change request found or already expired")
	}

	if err := checkEmailUnused(ctx, tx, sanitizedEmail); err != nil {
		return "", err
	}

	var token string
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.user_email_change (user_id, new_email) VALUES ($1, $2) RETURNING change_id;`,
		userID, sanitizedEmail,
	).Scan(&token); err != nil {
		return "", fmt.Errorf("create new email verification query error: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("failed to commit transaction: %w", err)
	}

	return token, nil
}

// ConfirmEmailChange applies an email change with the token sent to the new address, returning that address
func (d *Service) ConfirmEmailChange(ctx context.Context, userID string, token string) (string, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var newEmail string
	if err := tx.QueryRowContext(ctx, `
		DELETE FROM thunderdome.user_email_change
		WHERE change_id = $1 AND user_id = $2 AND new_email IS NOT NULL AND expire_date > CURRENT_TIMESTAMP
		RETURNING new_email;
		`,
		token, userID,
	).Scan(&newEmail); errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("no matching email change request found or already expired")
	} else if err != nil {
		return "", fmt.Errorf("change user email confirm query error: %w", err)
	}

	// the address may have been taken since the verification was sent
	if err := checkEmailUnused(ctx, tx, newEmail); err != nil {
		return "", err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE thunderdome.users
		SET email = $1, verified = true, last_active = NOW(), updated_date = NOW()
		WHERE id = $2;
		`,
		newEmail, userID,
	); err != nil {
		return "", fmt.Errorf("update user email query error: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE thunderdome.auth_credential
		SET email = $1, verified = true, updated_date = NOW()
		WHERE user_id = $2;
		`,
		newEmail, userID,
	); err != nil {
		return "", fmt.Errorf("update user email in auth_credential query error: %w", err)
	}

	// links sent to the old address must stop working
	for _, query := range []string{
		`DELETE FROM thunderdome.user_email_change WHERE user_id = $1`,
		`DELETE FROM thunderdome.user_reset WHERE user_id = $1`,
		`DELETE FROM thunderdome.auth_magic_link WHERE user_id = $1`,
	} {
		if _, err := tx.ExecContext(ctx, query, userID); err != nil {
			return "", fmt.Errorf("change user email cleanup query error: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("failed to commit transaction: %w", err)
	}

	return newEmail, nil
}

func checkEmailUnused(ctx context.Context, tx *sql.Tx, email string) error {
	var used bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.users WHERE lower(email) = $1)
			OR EXISTS (SELECT 1 FROM thunderdome.auth_credential WHERE lower(email) = $1)`,
		email,
	).Scan(&used); err != nil {
		return fmt.Errorf("check new email query error: %w", err)
	}
	if used {
		return fmt.Errorf("email address already in use")
	}

	return nil
}
