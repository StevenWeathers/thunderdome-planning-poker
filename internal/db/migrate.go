package db

import (
	"context"
	"fmt"
	"time"

	"github.com/pressly/goose/v3"
	"go.uber.org/zap"
)

// migrationLockKey is the PostgreSQL advisory lock that one instance at a time holds while it migrates. Advisory lock
// keys are shared by everything on the database, so it spells "tdome" and nothing else uses it.
const migrationLockKey int64 = 0x74646f6d65

// migrationLockTimeout is how long an instance waits for another to finish migrating before giving up
const migrationLockTimeout = 10 * time.Minute

// withMigrationLock runs migrate while holding the migration lock, so instances that start together don't apply the
// same migration at once. An instance that waits finds the work done and has nothing left to apply. The lock belongs to
// the connection it was taken on, which is set aside for it, and goes when the connection does.
func (s *Service) withMigrationLock(migrate func() error) error {
	ctx, cancel := context.WithTimeout(context.Background(), migrationLockTimeout)
	defer cancel()

	conn, err := s.DB.Conn(ctx)
	if err != nil {
		return fmt.Errorf("take a connection for the migration lock: %w", err)
	}
	defer func() { _ = conn.Close() }()

	var locked bool
	if err = conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock($1)`, migrationLockKey).Scan(&locked); err != nil {
		return fmt.Errorf("take the migration lock: %w", err)
	}
	if !locked {
		s.Logger.Ctx(ctx).Info("another instance is migrating the database, waiting for it to finish")
		if _, err = conn.ExecContext(ctx, `SELECT pg_advisory_lock($1)`, migrationLockKey); err != nil {
			return fmt.Errorf("wait for the migration lock: %w", err)
		}
	}
	defer func() {
		if _, unlockErr := conn.ExecContext(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock($1)`, migrationLockKey); unlockErr != nil {
			s.Logger.Ctx(ctx).Warn("release the migration lock failed, it goes when the connection does", zap.Error(unlockErr))
		}
	}()

	return migrate()
}

// MigrateUp runs all up migrations using goose, one instance at a time
func (s *Service) MigrateUp() error {
	return s.withMigrationLock(func() error {
		return goose.Up(s.DB, migrationsDir, goose.WithAllowMissing())
	})
}

// MigrateDown rolls back the most recent migration using goose, one instance at a time
func (s *Service) MigrateDown() error {
	return s.withMigrationLock(func() error {
		return goose.Down(s.DB, migrationsDir, goose.WithAllowMissing())
	})
}

// MigrateStatus prints the status of all migrations
func (s *Service) MigrateStatus() error {
	return goose.Status(s.DB, migrationsDir, goose.WithAllowMissing())
}

// MigrateVersion returns the current migration version
func (s *Service) MigrateVersion(ctx context.Context) (int64, error) {
	return goose.GetDBVersionContext(ctx, s.DB)
}

// Ping checks that the database answers
func (s *Service) Ping(ctx context.Context) error {
	return s.DB.PingContext(ctx)
}
