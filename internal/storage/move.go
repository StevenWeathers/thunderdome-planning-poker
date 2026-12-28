package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// clearBytes is what an update leaves out of a row once its bytes are elsewhere. Attachments never had them in the row.
func clearBytes(table string) string {
	if table == "project_item_attachment" || table == "storyboard_story_attachment" || table == "risk_attachment" ||
		table == "test_case_attachment" {
		return ""
	}

	return ", data = NULL"
}

// the images of the app, where each is kept and the kind of key it is given
var movable = []struct {
	table string
	kind  string
	// maxBytes is the largest an image of the table is
	maxBytes int64
}{
	{table: "project_image", kind: KindProjectImage, maxBytes: 5 << 20},
	{table: "poker_imported_image", kind: KindStoryImage, maxBytes: 5 << 20},
	// the most an attachment may be set to be, which is 100 MB
	{table: "project_item_attachment", kind: KindItemAttachment, maxBytes: 100 << 20},
	{table: "storyboard_story_attachment", kind: KindStoryboardAttachment, maxBytes: 100 << 20},
	{table: "risk_attachment", kind: KindRiskAttachment, maxBytes: 100 << 20},
	{table: "test_case_attachment", kind: KindTestAttachment, maxBytes: 100 << 20},
	{table: "user_avatar", kind: KindUserAvatar, maxBytes: 2 << 20},
	{table: "entity_logo", kind: KindEntityLogo, maxBytes: 2 << 20},
	// its images, and files of as much as an attachment may be set to be
	{table: "wiki_file", kind: KindWikiFile, maxBytes: 100 << 20},
}

// MoveOptions says which images are moved, and where to
type MoveOptions struct {
	// To is where they go: Filesystem or S3, which has to be set up
	To string
	// From limits it to images kept in one place: Database, Filesystem or S3. All the others are moved when empty.
	From string
	// DryRun counts what would be moved and moves nothing
	DryRun bool
	// Limit is the most images moved, with no limit when zero
	Limit int
	// BatchSize is how many rows are looked at in one go, 200 when zero
	BatchSize int
}

// MoveReport is what a move did
type MoveReport struct {
	// Moved is how many images, and Bytes how many bytes. For a dry run it is what would be.
	Moved int
	Bytes int64
	// Failed is how many could not be moved, which are left where they are
	Failed int
	// Stopped is set when the limit was reached or the move was cancelled before all were looked at
	Stopped bool
}

// Mover moves the bytes of images from where they are kept to another place: out of the database when a site starts
// keeping images elsewhere, or from one place to another. Each image is moved on its own, so a move that stops, or is
// run while the app is, loses nothing and can simply be run again.
type Mover struct {
	DB     *sql.DB
	Store  *Store
	Logger *otelzap.Logger
	// Progress is called after each image that was looked at, and may be nil
	Progress func(table string, report MoveReport)
}

// Move moves the images that are not where they should be
func (m *Mover) Move(ctx context.Context, opts MoveOptions) (MoveReport, error) {
	var report MoveReport
	if opts.To != Filesystem && opts.To != S3 {
		return report, fmt.Errorf("images are moved to filesystem or s3, not %q", opts.To)
	}
	target, err := m.Store.Backend(opts.To)
	if err != nil {
		return report, fmt.Errorf("%s isn't set up, so images can't be moved there: %w", opts.To, err)
	}
	if opts.From != "" {
		if opts.From == opts.To {
			return report, errors.New("images are moved from one place to another")
		}
		if opts.From != Database {
			if _, err := m.Store.Backend(opts.From); err != nil {
				return report, fmt.Errorf("%s isn't set up, so images can't be moved from there: %w", opts.From, err)
			}
		}
	}
	batch := opts.BatchSize
	if batch <= 0 {
		batch = 200
	}

	for _, table := range movable {
		err := m.moveTable(ctx, target, table.table, table.kind, table.maxBytes, opts, batch, &report)
		if err != nil {
			return report, err
		}
		if report.Stopped {
			break
		}
	}

	return report, nil
}

// row is an image not where it should be
type row struct {
	id          string
	place       string
	key         sql.NullString
	contentType string
}

func (m *Mover) moveTable(ctx context.Context, target Backend, table string, kind string, maxBytes int64,
	opts MoveOptions, batch int, report *MoveReport,
) error {
	last := "00000000-0000-0000-0000-000000000000"
	for {
		if ctx.Err() != nil {
			report.Stopped = true
			return nil
		}

		// in the order of their IDs, so that one that can't be moved isn't looked at again in this run
		query := `SELECT id, storage, storage_key, content_type FROM thunderdome.` + table +
			` WHERE storage <> $1 AND id > $2::uuid AND ($3 = '' OR storage = $3) ORDER BY id LIMIT $4`
		rows, err := m.DB.QueryContext(ctx, query, opts.To, last, opts.From, batch)
		if err != nil {
			return fmt.Errorf("find images in %s: %w", table, err)
		}
		var found []row
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.id, &r.place, &r.key, &r.contentType); err != nil {
				_ = rows.Close()
				return fmt.Errorf("find images in %s: %w", table, err)
			}
			found = append(found, r)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return fmt.Errorf("find images in %s: %w", table, err)
		}
		if err := rows.Close(); err != nil {
			return fmt.Errorf("find images in %s: %w", table, err)
		}
		if len(found) == 0 {
			return nil
		}

		for _, r := range found {
			last = r.id
			if ctx.Err() != nil {
				report.Stopped = true
				return nil
			}
			if opts.Limit > 0 && report.Moved >= opts.Limit {
				report.Stopped = true
				return nil
			}

			size, err := m.moveOne(ctx, target, table, kind, maxBytes, opts.DryRun, r)
			switch {
			case errors.Is(err, errChanged):
				// it was changed or removed while it was moved, which leaves nothing to do
			case err != nil:
				report.Failed++
				m.Logger.Ctx(ctx).Warn("move image error", zap.Error(err), zap.String("table", table),
					zap.String("image_id", r.id), zap.String("from", r.place))
			default:
				report.Moved++
				report.Bytes += size
			}
			if m.Progress != nil {
				m.Progress(table, *report)
			}
		}
	}
}

// errChanged says the image was changed or deleted while it was moved
var errChanged = errors.New("image changed while it was moved")

// moveOne moves one image, returning how many bytes
func (m *Mover) moveOne(ctx context.Context, target Backend, table string, kind string, maxBytes int64, dryRun bool,
	r row,
) (int64, error) {
	var data []byte
	if r.place == Database {
		if err := m.DB.QueryRowContext(ctx, `SELECT data FROM thunderdome.`+table+` WHERE id = $1`, r.id).Scan(&data); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return 0, errChanged
			}
			return 0, fmt.Errorf("read image: %w", err)
		}
	} else {
		source, err := m.Store.Backend(r.place)
		if err != nil {
			return 0, fmt.Errorf("images kept in %s can't be read until it is set up: %w", r.place, err)
		}
		if data, err = source.Get(ctx, r.key.String, maxBytes); err != nil {
			return 0, fmt.Errorf("read image from %s: %w", r.place, err)
		}
	}
	if dryRun {
		return int64(len(data)), nil
	}

	key, err := NewKey(kind)
	if err != nil {
		return 0, err
	}
	if err := target.Put(ctx, key, r.contentType, data); err != nil {
		return 0, fmt.Errorf("keep image in %s: %w", target.Name(), err)
	}

	// the row is changed only if it is as it was found, so that an image changed or deleted since isn't pointed at
	// bytes that are no longer its own
	result, err := m.DB.ExecContext(ctx,
		`UPDATE thunderdome.`+table+` SET storage = $2, storage_key = $3`+clearBytes(table)+`
		WHERE id = $1 AND storage = $4 AND storage_key IS NOT DISTINCT FROM $5`,
		r.id, target.Name(), key, r.place, nullable(r.key))
	if err != nil {
		m.forget(ctx, target, key)
		return 0, fmt.Errorf("point image to %s: %w", target.Name(), err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		m.forget(ctx, target, key)
		return 0, errChanged
	}

	// what was kept before is no longer pointed to. If it can't be removed now the sweep removes it.
	if r.place != Database {
		if source, err := m.Store.Backend(r.place); err == nil {
			m.forget(ctx, source, r.key.String)
		}
	}

	return int64(len(data)), nil
}

func nullable(s sql.NullString) any {
	if !s.Valid {
		return nil
	}

	return s.String
}

// forget removes bytes that nothing points to, which isn't a failure when it can't be done
func (m *Mover) forget(ctx context.Context, backend Backend, key string) {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if err := backend.Delete(cleanup, key); err != nil {
		m.Logger.Ctx(ctx).Warn("remove moved image error", zap.Error(err), zap.String("storage", backend.Name()))
	}
}
