// Package wsclaim keeps the claims of live rooms in PostgreSQL, so every node of a cluster sees who is changing what.
package wsclaim

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
)

// queryTimeout bounds each statement, as a claim is asked for while a person drags something and must not hang
const queryTimeout = 3 * time.Second

// Service is the PostgreSQL implementation of wshub.ClaimStore for the rooms of one game
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
	// Namespace is the game the claims belong to, as a room ID is only unique within its game
	Namespace string
	// TTL is how long a claim lasts without renewal, wshub's own when zero
	TTL time.Duration
}

var _ wshub.ClaimStore = (*Service)(nil)

func (s *Service) ttl() time.Duration {
	if s.TTL <= 0 {
		return wshub.ClaimTTL
	}

	return s.TTL
}

func (s *Service) context() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), queryTimeout)
}

func (s *Service) failed(action string, err error) error {
	s.Logger.Ctx(context.Background()).Error("websocket claim "+action+" failed", zap.Error(err))

	return fmt.Errorf("websocket claim %s: %w", action, err)
}

// Claim claims the key for the user, or renews the claim they hold, in one statement so two nodes can't both win
func (s *Service) Claim(roomID string, key string, userID string) error {
	ctx, cancel := s.context()
	defer cancel()

	res, err := s.DB.ExecContext(ctx, `
		INSERT INTO thunderdome.ws_claim AS c (namespace, room_id, claim_key, user_id, expires_at)
		VALUES ($1, $2, $3, $4, now() + $5 * interval '1 millisecond')
		ON CONFLICT (namespace, room_id, claim_key) DO UPDATE
		SET user_id = EXCLUDED.user_id, expires_at = EXCLUDED.expires_at
		WHERE c.expires_at <= now() OR c.user_id = EXCLUDED.user_id`,
		s.Namespace, roomID, key, userID, s.ttl().Milliseconds())
	if err != nil {
		return s.failed("acquire", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return s.failed("acquire", err)
	}
	if affected == 0 {
		return wshub.ErrClaimed
	}

	return nil
}

// Check returns ErrClaimed when someone other than the user holds the key
func (s *Service) Check(roomID string, key string, userID string) error {
	ctx, cancel := s.context()
	defer cancel()

	var held bool
	err := s.DB.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM thunderdome.ws_claim
			WHERE namespace = $1 AND room_id = $2 AND claim_key = $3 AND user_id <> $4 AND expires_at > now()
		)`, s.Namespace, roomID, key, userID).Scan(&held)
	if err != nil {
		return s.failed("check", err)
	}
	if held {
		return wshub.ErrClaimed
	}

	return nil
}

// Release frees the claim if the user holds it, and reports whether it did
func (s *Service) Release(roomID string, key string, userID string) bool {
	ctx, cancel := s.context()
	defer cancel()

	res, err := s.DB.ExecContext(ctx, `
		DELETE FROM thunderdome.ws_claim
		WHERE namespace = $1 AND room_id = $2 AND claim_key = $3 AND user_id = $4 AND expires_at > now()`,
		s.Namespace, roomID, key, userID)
	if err != nil {
		_ = s.failed("release", err)
		return false
	}
	affected, err := res.RowsAffected()

	return err == nil && affected > 0
}

// ReleaseUser frees everything the user holds in the room, and sweeps claims long expired while it is at it
func (s *Service) ReleaseUser(roomID string, userID string) {
	ctx, cancel := s.context()
	defer cancel()

	_, err := s.DB.ExecContext(ctx, `
		DELETE FROM thunderdome.ws_claim
		WHERE (namespace = $1 AND room_id = $2 AND user_id = $3) OR expires_at < now() - interval '1 minute'`,
		s.Namespace, roomID, userID)
	if err != nil {
		_ = s.failed("release", err)
	}
}
