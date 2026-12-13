package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// pruneFiles removes the images of a wiki that nothing shows. An earlier save of a page counts, so that restoring it
// brings its images back, as does a project's other rich text for its wiki, which an image can be pasted into. Uploads
// are kept for a day, so that one added to a page that hasn't been saved yet survives.
const pruneFiles = `DELETE FROM thunderdome.wiki_file f
	USING thunderdome.wiki w
	WHERE w.id = f.wiki_id AND f.created_at < NOW() - INTERVAL '1 day'
		AND NOT EXISTS (SELECT 1 FROM thunderdome.wiki_page p
			JOIN thunderdome.wiki_page_version v ON v.page_id = p.id
			WHERE p.wiki_id = f.wiki_id AND strpos(v.body_html, f.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item i
			WHERE i.project_id = w.project_id AND strpos(i.description, f.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item_comment c
			JOIN thunderdome.project_item ci ON ci.id = c.item_id
			WHERE ci.project_id = w.project_id AND strpos(c.content, f.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item_worklog l
			WHERE l.project_id = w.project_id AND strpos(l.description, f.id::text) > 0)`

// PruneProjectFiles removes the unused images of a project's wiki, which count towards the project's images
func PruneProjectFiles(ctx context.Context, tx *sql.Tx, projectID string) error {
	if _, err := tx.ExecContext(ctx, pruneFiles+` AND w.project_id = $1`, projectID); err != nil {
		return fmt.Errorf("prune wiki images error: %w", err)
	}

	return nil
}

// lockImages holds back other uploads that count towards the same total, until the transaction ends. A project's is the
// lock work item images take too.
func lockImages(ctx context.Context, tx *sql.Tx, scope thunderdome.WikiScope, wikiID string) error {
	if scope.ProjectID == "" {
		if _, err := tx.ExecContext(ctx,
			`SELECT 1 FROM thunderdome.wiki WHERE id = $1 FOR NO KEY UPDATE`, wikiID,
		); err != nil {
			return fmt.Errorf("lock wiki error: %w", err)
		}
		return nil
	}

	var archived bool
	err := tx.QueryRowContext(ctx,
		`SELECT archived_at IS NOT NULL FROM thunderdome.project WHERE id = $1 FOR NO KEY UPDATE`, scope.ProjectID,
	).Scan(&archived)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrProjectNotFound
	}
	if err != nil {
		return fmt.Errorf("lock project error: %w", err)
	}
	if archived {
		return thunderdome.ErrProjectArchived
	}

	return nil
}

// imagesSize is how much the images that count towards the same total take up. A project's are those of its work items
// and its wiki, any other owner's are those of its wiki.
func imagesSize(ctx context.Context, tx *sql.Tx, scope thunderdome.WikiScope, wikiID string) (int64, error) {
	var total int64
	query, id := `SELECT COALESCE(SUM(size), 0) FROM thunderdome.wiki_file WHERE wiki_id = $1`, wikiID
	if scope.ProjectID != "" {
		query, id = `SELECT (SELECT COALESCE(SUM(size), 0) FROM thunderdome.project_image WHERE project_id = $1)
			+ (SELECT COALESCE(SUM(f.size), 0) FROM thunderdome.wiki_file f
				JOIN thunderdome.wiki w ON w.id = f.wiki_id WHERE w.project_id = $1)`, scope.ProjectID
	}
	if err := tx.QueryRowContext(ctx, query, id).Scan(&total); err != nil {
		return 0, fmt.Errorf("get images size error: %w", err)
	}

	return total, nil
}

// CreateImage stores an image in the owner's wiki, returning its ID, unless the images counting towards the same total
// would then take up more than maxTotalBytes. The content type must already be checked.
func (s *Service) CreateImage(ctx context.Context, scope thunderdome.WikiScope, wikiID string, userID string,
	image thunderdome.ProjectImage, maxTotalBytes int64,
) (string, error) {
	var id string

	// where the bytes go. They are kept before anything is locked, which is for as long as keeping them takes, and
	// taken away again if the image isn't saved.
	var place, key string
	data := image.Data
	if backend := s.Storage.ActiveBackend(); backend != nil {
		var err error
		if key, err = storage.NewKey(storage.KindWikiFile); err != nil {
			return "", err
		}
		if err := backend.Put(ctx, key, image.ContentType, image.Data); err != nil {
			return "", fmt.Errorf("keep wiki image error: %w", err)
		}
		place, data = backend.Name(), nil
		defer func() {
			if id == "" {
				s.forget(ctx, backend, key)
			}
		}()
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin wiki image error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockImages(ctx, tx, scope, wikiID); err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, pruneFiles+` AND f.wiki_id = $1`, wikiID); err != nil {
		return "", fmt.Errorf("prune wiki images error: %w", err)
	}
	total, err := imagesSize(ctx, tx, scope, wikiID)
	if err != nil {
		return "", err
	}
	if total+int64(len(image.Data)) > maxTotalBytes {
		return "", thunderdome.ErrImageQuotaReached
	}

	var created string
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.wiki_file (wiki_id, created_by, content_type, size, data, storage, storage_key)
		VALUES ($1, NULLIF($2, '')::uuid, $3, $4, $5, COALESCE(NULLIF($6, ''), 'database'), NULLIF($7, ''))
		RETURNING id`,
		wikiID, userID, image.ContentType, len(image.Data), data, place, key,
	).Scan(&created); err != nil {
		return "", fmt.Errorf("create wiki image error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit wiki image error: %w", err)
	}
	id = created

	return id, nil
}

// GetImage gets one of the wiki's images
func (s *Service) GetImage(ctx context.Context, wikiID string, imageID string) (*thunderdome.ProjectImage, error) {
	image := &thunderdome.ProjectImage{}
	var place string
	var key sql.NullString
	err := s.DB.QueryRowContext(ctx,
		`SELECT content_type, data, storage, storage_key FROM thunderdome.wiki_file WHERE wiki_id = $1 AND id = $2`,
		wikiID, imageID,
	).Scan(&image.ContentType, &image.Data, &place, &key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrImageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get wiki image error: %w", err)
	}

	if place != storage.Database {
		backend, err := s.Storage.Backend(place)
		if err != nil {
			return nil, fmt.Errorf("get wiki image error: %w", err)
		}
		image.Data, err = backend.Get(ctx, key.String, thunderdome.ProjectImageMaxBytes)
		if errors.Is(err, storage.ErrNotFound) {
			return nil, thunderdome.ErrImageNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("get wiki image error: %w", err)
		}
	}

	return image, nil
}

// forget removes the bytes of an image that wasn't saved. Failing to isn't a failure, as the sweep finds them.
func (s *Service) forget(ctx context.Context, backend storage.Backend, key string) {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if err := backend.Delete(cleanup, key); err != nil {
		s.Logger.Ctx(ctx).Warn("remove unsaved wiki image error", zap.Error(err), zap.String("storage", backend.Name()))
	}
}
