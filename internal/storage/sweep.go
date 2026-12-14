package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// the kinds of file kept, which the first part of a key says
const (
	KindProjectImage         = "project-images"
	KindStoryImage           = "story-images"
	KindItemAttachment       = "item-attachments"
	KindStoryboardAttachment = "storyboard-attachments"
	KindEntityLogo           = "entity-logos"
	KindUserAvatar           = "user-avatars"
	KindWikiFile             = "wiki-files"
	kindProbe                = "probe"
)

// madeHere is what a key made here looks like. Nothing else is ever removed by a sweep, so what shares a bucket with
// the app is left alone.
var madeHere = regexp.MustCompile(`^(project-images|story-images|item-attachments|storyboard-attachments|user-avatars|entity-logos|wiki-files|probe)/[0-9a-f]{2}/[0-9a-f]{32}$`)

// the places in the database a file's key is kept
var keepers = []string{"project_image", "poker_imported_image", "project_item_attachment", "storyboard_story_attachment", "user_avatar", "entity_logo", "wiki_file"}

const (
	// a file kept this recently may be one whose row isn't saved yet
	defaultGrace = time.Hour
	// sweeps are this far apart
	defaultInterval = time.Hour
	// the most orphans removed by one sweep, the rest are for the next
	maxPerSweep = 10000
	// something this much of what is kept isn't the app's own to remove, so it isn't
	maxOrphanShare = 0.5
	// below this many files the share means nothing
	minForShare = 100
	// holds the sweep to one instance at a time
	sweepLock = 7311452
)

// Sweeper removes files that nothing in the database points to, which is what rows being deleted leave behind, as
// deleting a project, a game or an image does, and what a crash between keeping a file and saving its row does. A file
// is only removed when it is old enough that its row would have been saved by now.
type Sweeper struct {
	DB     *sql.DB
	Store  *Store
	Logger *otelzap.Logger
	// Interval is how long between sweeps, an hour when zero
	Interval time.Duration
	// Grace is how old a file is before it can be removed, an hour when zero
	Grace time.Duration
}

// Run sweeps until the context ends, once soon after starting and then every interval
func (s *Sweeper) Run(ctx context.Context) {
	interval := s.Interval
	if interval <= 0 {
		interval = defaultInterval
	}
	timer := time.NewTimer(time.Minute)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		if removed, err := s.Sweep(ctx); err != nil {
			s.Logger.Ctx(ctx).Error("sweep stored files error", zap.Error(err))
		} else if removed > 0 {
			s.Logger.Ctx(ctx).Info("swept stored files", zap.Int("removed", removed))
		}
		timer.Reset(interval)
	}
}

// Sweep makes one pass over every place files are kept outside the database, returning how many it removed. Only one
// instance sweeps at a time.
func (s *Sweeper) Sweep(ctx context.Context) (int, error) {
	conn, err := s.DB.Conn(ctx)
	if err != nil {
		return 0, fmt.Errorf("sweep: %w", err)
	}
	defer func() { _ = conn.Close() }()

	var locked bool
	if err := conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock($1)`, sweepLock).Scan(&locked); err != nil {
		return 0, fmt.Errorf("sweep: %w", err)
	}
	if !locked {
		return 0, nil
	}
	defer func() {
		_, _ = conn.ExecContext(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock($1)`, sweepLock)
	}()

	removed := 0
	var failed error
	for _, backend := range s.Store.Backends() {
		n, err := s.sweepBackend(ctx, conn, backend)
		removed += n
		if err != nil {
			failed = errors.Join(failed, fmt.Errorf("%s: %w", backend.Name(), err))
		}
	}

	return removed, failed
}

func (s *Sweeper) sweepBackend(ctx context.Context, conn *sql.Conn, backend Backend) (int, error) {
	grace := s.Grace
	if grace <= 0 {
		grace = defaultGrace
	}
	cutoff := time.Now().Add(-grace)

	// what is old enough to be one with no row, found in groups
	total := 0
	orphans := []string{}
	var checking []string
	var failure error
	check := func() {
		if len(checking) == 0 || failure != nil {
			return
		}
		kept, err := s.referenced(ctx, conn, backend.Name(), checking)
		if err != nil {
			failure = err
			return
		}
		for _, key := range checking {
			if !kept[key] && len(orphans) < maxPerSweep {
				orphans = append(orphans, key)
			}
		}
		checking = checking[:0]
	}
	err := backend.List(ctx, "", func(key string, modified time.Time) bool {
		if !madeHere.MatchString(key) {
			return true
		}
		total++
		if modified.IsZero() || modified.After(cutoff) {
			return true
		}
		checking = append(checking, key)
		if len(checking) >= 500 {
			check()
		}

		return failure == nil && len(orphans) < maxPerSweep
	})
	check()
	if err = errors.Join(err, failure); err != nil {
		return 0, err
	}

	// most of what is kept having no row means the files are not this database's, as when two sites share a bucket
	if total >= minForShare && float64(len(orphans)) > float64(total)*maxOrphanShare {
		return 0, fmt.Errorf("%d of %d files have no row, which looks like files of another site, so none are removed",
			len(orphans), total)
	}

	removed := 0
	for _, key := range orphans {
		if err := backend.Delete(ctx, key); err != nil {
			return removed, err
		}
		removed++
	}

	return removed, nil
}

// referenced says which of the keys a row points to
func (s *Sweeper) referenced(ctx context.Context, conn *sql.Conn, backend string, keys []string) (map[string]bool, error) {
	kept := make(map[string]bool, len(keys))
	for _, table := range keepers {
		rows, err := conn.QueryContext(ctx,
			`SELECT storage_key FROM thunderdome.`+table+` WHERE storage = $1 AND storage_key = ANY($2::text[])`,
			backend, keys)
		if err != nil {
			return nil, fmt.Errorf("find rows of stored files: %w", err)
		}
		for rows.Next() {
			var key string
			if err := rows.Scan(&key); err != nil {
				_ = rows.Close()
				return nil, fmt.Errorf("find rows of stored files: %w", err)
			}
			kept[key] = true
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("find rows of stored files: %w", err)
		}
		if err := rows.Close(); err != nil {
			return nil, fmt.Errorf("find rows of stored files: %w", err)
		}
	}

	return kept, nil
}
