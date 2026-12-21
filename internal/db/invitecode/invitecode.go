// Package invitecode provides the data service for the codes in emailed invite links
package invitecode

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the invite code data service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

func hash(code string) []byte {
	sum := sha256.Sum256([]byte(code))

	return sum[:]
}

// InviteCodeIssue creates the code to email for an invite, replacing any earlier one, and returns it.
// Only its hash is stored, so a code can't be shown again, only replaced.
func (s *Service) InviteCodeIssue(ctx context.Context, kind string, inviteID string) (string, error) {
	raw := make([]byte, thunderdome.InviteCodeLength/2)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("invite code issue random error: %w", err)
	}
	code := hex.EncodeToString(raw)

	if _, err := s.DB.ExecContext(ctx,
		`WITH revoked AS (DELETE FROM thunderdome.invite_code WHERE invite_id = $1)
		INSERT INTO thunderdome.invite_code (code_hash, kind, invite_id) VALUES ($2, $3, $1)`,
		inviteID, hash(code), kind,
	); err != nil {
		return "", fmt.Errorf("invite code issue query error: %w", err)
	}

	return code, nil
}

// InviteCodeResolve gets the ID of the invite of the kind that an unexpired code opens
func (s *Service) InviteCodeResolve(ctx context.Context, kind string, code string) (string, error) {
	var inviteID string
	err := s.DB.QueryRowContext(ctx,
		`SELECT invite_id FROM thunderdome.invite_code
		WHERE code_hash = $1 AND kind = $2 AND expire_date > NOW()`,
		hash(code), kind,
	).Scan(&inviteID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrInviteNotFound
	}
	if err != nil {
		return "", fmt.Errorf("invite code resolve query error: %w", err)
	}

	return inviteID, nil
}

// InviteCodeVerifyEmail marks the user's email verified, as opening an invite link emailed to it proves they own it.
// It does nothing unless the email is the one the invite was sent to.
func (s *Service) InviteCodeVerifyEmail(ctx context.Context, userID string, email string) error {
	if _, err := s.DB.ExecContext(ctx,
		`WITH verified AS (
			UPDATE thunderdome.users SET verified = true, updated_date = NOW()
			WHERE id = $1 AND LOWER(email) = LOWER($2) AND NOT verified
			RETURNING id
		)
		UPDATE thunderdome.auth_credential SET verified = true, updated_date = NOW()
		WHERE user_id IN (SELECT id FROM verified)`,
		userID, email,
	); err != nil {
		return fmt.Errorf("invite code verify email query error: %w", err)
	}

	return nil
}

// InviteSendQueue queues an invite whose email just failed to send for reason, to be tried again. One already queued,
// whether sent or given up on, starts over.
func (s *Service) InviteSendQueue(ctx context.Context, kind string, inviteID string, reason string) error {
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.invite_send (kind, invite_id, last_error, last_attempt_date)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (kind, invite_id) DO UPDATE SET attempts = 0, last_error = EXCLUDED.last_error,
			last_attempt_date = NOW(), sent_date = NULL, created_date = NOW()`,
		kind, inviteID, truncateReason(reason),
	); err != nil {
		return fmt.Errorf("invite send queue query error: %w", err)
	}

	return nil
}

// truncateReason cuts why sending failed to what is kept of it, as text the database takes whatever the mail server said
func truncateReason(reason string) string {
	if len(reason) > 500 {
		reason = reason[:500]
	}

	return strings.ToValidUTF8(reason, "")
}

// InviteSendClaim takes up to limit queued invites of the kinds that are due a try, waiting retryDelay per try made
// between them and giving up after maxAttempts, counting it as an attempt so that
// one that crashes the sender can't be tried forever. Instances running together don't take the same ones.
func (s *Service) InviteSendClaim(
	ctx context.Context, kinds []string, maxAttempts int, retryDelay time.Duration, limit int,
) ([]thunderdome.QueuedInvite, error) {
	rows, err := s.DB.QueryContext(ctx,
		`UPDATE thunderdome.invite_send q SET attempts = q.attempts + 1, last_attempt_date = NOW()
		WHERE (q.kind, q.invite_id) IN (
			SELECT kind, invite_id FROM thunderdome.invite_send
			WHERE sent_date IS NULL AND attempts < $1 AND kind = ANY($2)
				-- one retried by an admin waits as after a first try, as that send may still be under way
				AND (last_attempt_date IS NULL OR last_attempt_date < NOW() - GREATEST(attempts, 1) * $3::interval)
			ORDER BY created_date LIMIT $4
			FOR UPDATE SKIP LOCKED
		)
		RETURNING q.kind, q.invite_id`,
		maxAttempts, kinds,
		fmt.Sprintf("%d seconds", int(retryDelay.Seconds())), limit,
	)
	if err != nil {
		return nil, fmt.Errorf("invite send claim query error: %w", err)
	}
	defer rows.Close()

	claimed := make([]thunderdome.QueuedInvite, 0)
	for rows.Next() {
		var q thunderdome.QueuedInvite
		if err := rows.Scan(&q.Kind, &q.InviteID); err != nil {
			return nil, fmt.Errorf("invite send claim scan error: %w", err)
		}
		claimed = append(claimed, q)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("invite send claim rows error: %w", err)
	}

	return claimed, nil
}

// InviteSendSent marks a queued invite sent, unless it was queued again while that send was under way, as the newer
// code revoked the one sent. A row just queued is told apart by its last attempt being when it was queued.
func (s *Service) InviteSendSent(ctx context.Context, kind string, inviteID string) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.invite_send SET sent_date = NOW(), last_error = ''
		WHERE kind = $1 AND invite_id = $2 AND last_attempt_date IS DISTINCT FROM created_date`, kind, inviteID,
	); err != nil {
		return fmt.Errorf("invite send mark sent query error: %w", err)
	}

	return nil
}

// InviteSendFailed keeps why sending a queued invite failed, for it to be tried again until it has used its attempts
func (s *Service) InviteSendFailed(ctx context.Context, kind string, inviteID string, reason string) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.invite_send SET last_error = $3 WHERE kind = $1 AND invite_id = $2`,
		kind, inviteID, truncateReason(reason),
	); err != nil {
		return fmt.Errorf("invite send mark failed query error: %w", err)
	}

	return nil
}

// InviteSendGone drops a queued invite that no longer needs sending, as it was emailed some other way, no longer exists
// or is no longer pending, and the sent ones kept for a month
func (s *Service) InviteSendGone(ctx context.Context, kind string, inviteID string) error {
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.invite_send WHERE (kind = $1 AND invite_id = $2)
			OR sent_date < NOW() - INTERVAL '30 days'`, kind, inviteID,
	); err != nil {
		return fmt.Errorf("invite send drop query error: %w", err)
	}

	return nil
}
