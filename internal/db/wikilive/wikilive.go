// Package wikilive keeps the changes of the wiki pages being written live in PostgreSQL, so every node of a cluster
// serves the same document to everyone writing a page, whichever node they are connected to.
package wikilive

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	live "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikilive"
)

const (
	// queryTimeout bounds each statement, as a change is kept while someone types
	queryTimeout = 5 * time.Second
	// beatEvery is how often the node says it is alive, and aliveFor how long that is believed. A node that crashed
	// leaves its writers counted, and a page is only free to be forgotten once they are not.
	beatEvery = 20 * time.Second
	aliveFor  = 60 * time.Second
)

// Service is the PostgreSQL implementation of wikilive.Store
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
	nodeID string
}

var _ live.Store = (*Service)(nil)

// New makes a service for this node, which says it is alive until the context ends
func New(ctx context.Context, db *sql.DB, logger *otelzap.Logger) *Service {
	s := &Service{DB: db, Logger: logger, nodeID: uuid.NewString()}
	go s.beat(ctx)

	return s
}

func (s *Service) beat(ctx context.Context) {
	ticker := time.NewTicker(beatEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := s.DB.ExecContext(ctx, `
				UPDATE thunderdome.wiki_live_member SET beat_at = now() WHERE node_id = $1 AND members > 0`,
				s.nodeID); err != nil && ctx.Err() == nil {
				s.Logger.Ctx(ctx).Warn("wiki live heartbeat failed", zap.Error(err))
			}
		}
	}
}

func (s *Service) timeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, queryTimeout)
}

// sweep forgets the pages nobody is writing on any node that is alive
func (s *Service) sweep(ctx context.Context, except string) error {
	_, err := s.DB.ExecContext(ctx, `
		DELETE FROM thunderdome.wiki_live_room r
		WHERE r.page_id <> $1 AND r.keep_until < now() AND NOT EXISTS (
			SELECT 1 FROM thunderdome.wiki_live_member m
			WHERE m.page_id = r.page_id AND m.members > 0 AND m.beat_at > now() - $2 * interval '1 second')`,
		except, int(aliveFor.Seconds()))

	return err
}

// Enter counts a writer into the page's room, making it when they are the first
func (s *Service) Enter(ctx context.Context, pageID string, version int, epoch string) (live.Joined, error) {
	ctx, cancel := s.timeout(ctx)
	defer cancel()

	if err := s.sweep(ctx, pageID); err != nil {
		return live.Joined{}, fmt.Errorf("wiki live sweep: %w", err)
	}
	resumed := false
	if _, err := uuid.Parse(epoch); err == nil {
		resumed = true
	} else {
		epoch = uuid.NewString()
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return live.Joined{}, fmt.Errorf("wiki live enter: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err = tx.ExecContext(ctx, `
		INSERT INTO thunderdome.wiki_live_room (page_id, epoch, version, resumed) VALUES ($1, $2, $3, $4)
		ON CONFLICT (page_id) DO NOTHING`, pageID, epoch, version, resumed); err != nil {
		return live.Joined{}, fmt.Errorf("wiki live enter: %w", err)
	}
	// holds the room, so it can't be forgotten or compacted while the writer is told of it
	var joined live.Joined
	var nextN int
	var wasResumed bool
	if err = tx.QueryRowContext(ctx, `
		SELECT epoch, version, next_n, resumed FROM thunderdome.wiki_live_room WHERE page_id = $1 FOR UPDATE`,
		pageID).Scan(&joined.Epoch, &joined.Version, &nextN, &wasResumed); err != nil {
		return live.Joined{}, fmt.Errorf("wiki live enter: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO thunderdome.wiki_live_member (page_id, node_id, members, beat_at) VALUES ($1, $2, 1, now())
		ON CONFLICT (page_id, node_id) DO UPDATE SET members = wiki_live_member.members + 1, beat_at = now()`,
		pageID, s.nodeID); err != nil {
		return live.Joined{}, fmt.Errorf("wiki live enter: %w", err)
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT change FROM thunderdome.wiki_live_update WHERE page_id = $1 ORDER BY n`, pageID)
	if err != nil {
		return live.Joined{}, fmt.Errorf("wiki live enter: %w", err)
	}
	defer func() { _ = rows.Close() }()
	joined.Updates = make([]string, 0)
	for rows.Next() {
		var update string
		if err = rows.Scan(&update); err != nil {
			return live.Joined{}, fmt.Errorf("wiki live enter: %w", err)
		}
		joined.Updates = append(joined.Updates, update)
	}
	if err = rows.Err(); err != nil {
		return live.Joined{}, fmt.Errorf("wiki live enter: %w", err)
	}
	_ = rows.Close()
	if err = tx.Commit(); err != nil {
		return live.Joined{}, fmt.Errorf("wiki live enter: %w", err)
	}
	joined.Next = nextN
	joined.Seed = nextN == 0 && !wasResumed

	return joined, nil
}

// Leave counts a writer out
func (s *Service) Leave(ctx context.Context, pageID string) error {
	ctx, cancel := s.timeout(ctx)
	defer cancel()

	if _, err := s.DB.ExecContext(ctx, `
		UPDATE thunderdome.wiki_live_member SET members = GREATEST(members - 1, 0)
		WHERE page_id = $1 AND node_id = $2`, pageID, s.nodeID); err != nil {
		return fmt.Errorf("wiki live leave: %w", err)
	}
	if err := s.sweep(ctx, ""); err != nil {
		return fmt.Errorf("wiki live sweep: %w", err)
	}

	return nil
}

// Keep adds a change and returns its number. The number is taken in the statement that checks the room has space, so
// two nodes can't be given the same.
func (s *Service) Keep(ctx context.Context, pageID string, update string, onlyFirst bool) (int, bool, error) {
	ctx, cancel := s.timeout(ctx)
	defer cancel()

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, false, fmt.Errorf("wiki live keep: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var n int
	err = tx.QueryRowContext(ctx, `
		UPDATE thunderdome.wiki_live_room SET next_n = next_n + 1, bytes = bytes + $2
		WHERE page_id = $1 AND bytes + $2 <= $3 AND (NOT $4 OR (next_n = 0 AND NOT resumed))
		RETURNING next_n - 1`, pageID, len(update), live.MaxRoomBytes, onlyFirst).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		var bytes int
		if err = tx.QueryRowContext(ctx, `
			SELECT bytes FROM thunderdome.wiki_live_room WHERE page_id = $1`, pageID).Scan(&bytes); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return 0, false, nil
			}
			return 0, false, fmt.Errorf("wiki live keep: %w", err)
		}
		if bytes+len(update) > live.MaxRoomBytes {
			return 0, false, live.ErrRoomFull
		}

		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("wiki live keep: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO thunderdome.wiki_live_update (page_id, n, change) VALUES ($1, $2, $3)`,
		pageID, n, update); err != nil {
		return 0, false, fmt.Errorf("wiki live keep: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return 0, false, fmt.Errorf("wiki live keep: %w", err)
	}

	return n, true, nil
}

// Compact replaces the changes before upTo with the state, which takes the number before upTo. Changes made since stay.
func (s *Service) Compact(ctx context.Context, pageID string, upTo int, state string) error {
	ctx, cancel := s.timeout(ctx)
	defer cancel()

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("wiki live compact: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var first, next int
	if err = tx.QueryRowContext(ctx, `
		SELECT first_n, next_n FROM thunderdome.wiki_live_room WHERE page_id = $1 FOR UPDATE`,
		pageID).Scan(&first, &next); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("wiki live compact: %w", err)
	}
	if upTo <= first+1 || upTo > next {
		return nil
	}
	if _, err = tx.ExecContext(ctx, `
		DELETE FROM thunderdome.wiki_live_update WHERE page_id = $1 AND n < $2`, pageID, upTo); err != nil {
		return fmt.Errorf("wiki live compact: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO thunderdome.wiki_live_update (page_id, n, change) VALUES ($1, $2, $3)`,
		pageID, upTo-1, state); err != nil {
		return fmt.Errorf("wiki live compact: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `
		UPDATE thunderdome.wiki_live_room SET first_n = $2,
			bytes = (SELECT COALESCE(SUM(octet_length(change)), 0) FROM thunderdome.wiki_live_update WHERE page_id = $1)
		WHERE page_id = $1`, pageID, upTo-1); err != nil {
		return fmt.Errorf("wiki live compact: %w", err)
	}

	return tx.Commit()
}

// Saved notes the version the page was saved as
func (s *Service) Saved(ctx context.Context, pageID string, version int) error {
	ctx, cancel := s.timeout(ctx)
	defer cancel()

	if _, err := s.DB.ExecContext(ctx, `
		UPDATE thunderdome.wiki_live_room SET version = GREATEST(version, $2) WHERE page_id = $1`,
		pageID, version); err != nil {
		return fmt.Errorf("wiki live saved: %w", err)
	}

	return nil
}

// Hold keeps the rooms this node has writers in for a while after they are sent away
func (s *Service) Hold(ctx context.Context, grace time.Duration) error {
	ctx, cancel := s.timeout(ctx)
	defer cancel()

	if _, err := s.DB.ExecContext(ctx, `
		UPDATE thunderdome.wiki_live_room SET keep_until = now() + $2 * interval '1 millisecond'
		WHERE page_id IN (SELECT page_id FROM thunderdome.wiki_live_member WHERE node_id = $1 AND members > 0)`,
		s.nodeID, grace.Milliseconds()); err != nil {
		return fmt.Errorf("wiki live hold: %w", err)
	}

	return nil
}
