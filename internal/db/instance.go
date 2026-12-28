package db

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	// instanceBeatEvery is how often a running instance says so, and instanceAliveFor how long that is believed. An
	// instance that crashed is only taken as gone once its last beat is older than that.
	instanceBeatEvery = 10 * time.Second
	instanceAliveFor  = 30 * time.Second
)

// deactivateStaleUsers clears the active flags a crashed instance left on the people of games. With one instance that
// is everyone, as nobody is connected before it serves. Instances that share a bus (SharedInstances) first look for
// others that are running, whose people are connected and stay active, and clear only when there are none. The lock the
// migrations take makes two instances starting together decide one after the other, the second seeing the first.
func (s *Service) deactivateStaleUsers(ctx context.Context) {
	if !s.Config.SharedInstances {
		s.deactivateAll(ctx)
		return
	}

	s.instanceID = uuid.NewString()
	err := s.withMigrationLock(func() error {
		var others bool
		if err := s.DB.QueryRowContext(ctx, `
			SELECT EXISTS (SELECT 1 FROM thunderdome.instance WHERE beat_at > now() - $1 * interval '1 second')`,
			int(instanceAliveFor.Seconds())).Scan(&others); err != nil {
			return fmt.Errorf("look for other instances: %w", err)
		}
		if !others {
			s.deactivateAll(ctx)
		}
		if _, err := s.DB.ExecContext(ctx, `
			DELETE FROM thunderdome.instance WHERE beat_at < now() - interval '1 hour'`); err != nil {
			return fmt.Errorf("forget instances long gone: %w", err)
		}

		return s.beat(ctx)
	})
	if err != nil {
		s.Logger.Ctx(ctx).Error("register this instance error", zap.Error(err))
	}

	beatCtx, stop := context.WithCancel(context.Background())
	s.stopBeating = stop
	go s.keepBeating(beatCtx)
}

func (s *Service) deactivateAll(ctx context.Context) {
	if _, err := s.DB.ExecContext(ctx, `CALL thunderdome.users_deactivate_all();`); err != nil {
		s.Logger.Ctx(ctx).Error("CALL thunderdome.deactivate_all_users error", zap.Error(err))
	}
	// the procedure predates Sprint Reviews
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.sprint_review_user SET active = FALSE WHERE active`); err != nil {
		s.Logger.Ctx(ctx).Error("deactivate sprint review users error", zap.Error(err))
	}
}

// beat says this instance is running
func (s *Service) beat(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO thunderdome.instance (instance_id, beat_at) VALUES ($1, now())
		ON CONFLICT (instance_id) DO UPDATE SET beat_at = now()`, s.instanceID)

	return err
}

func (s *Service) keepBeating(ctx context.Context) {
	ticker := time.NewTicker(instanceBeatEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.beat(ctx); err != nil && ctx.Err() == nil {
				s.Logger.Ctx(ctx).Warn("instance heartbeat failed", zap.Error(err))
			}
		}
	}
}

// StopHeartbeat says this instance is going, so the others needn't wait for its last beat to lapse
func (s *Service) StopHeartbeat() {
	if s.stopBeating == nil {
		return
	}
	s.stopBeating()
	s.stopBeating = nil
	if _, err := s.DB.ExecContext(context.Background(),
		`DELETE FROM thunderdome.instance WHERE instance_id = $1`, s.instanceID); err != nil {
		s.Logger.Warn("forget this instance error", zap.Error(err))
	}
}
