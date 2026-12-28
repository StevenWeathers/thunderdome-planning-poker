package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// pruneImages removes the project's images that no item, comment, work log entry, wiki page, diagram, diagram comment,
// sketchboard, release notes, test case or Planning Poker story uses. Uploads are kept for a day, so that one added to an item that hasn't been saved yet survives.
func pruneImages(ctx context.Context, tx *sql.Tx, projectID string) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_image img
		WHERE img.project_id = $1 AND img.created_at < NOW() - INTERVAL '1 day'
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item i
				WHERE i.project_id = img.project_id AND strpos(i.description, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item_pitch pp
				JOIN thunderdome.project_item pi ON pi.id = pp.item_id
				WHERE pi.project_id = img.project_id AND strpos(pp.solution || pp.rabbit_holes || pp.no_gos, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item_comment c
				JOIN thunderdome.project_item ci ON ci.id = c.item_id
				WHERE ci.project_id = img.project_id AND strpos(c.content, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item_worklog w
				WHERE w.project_id = img.project_id AND strpos(w.description, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.wiki w
				JOIN thunderdome.wiki_page p ON p.wiki_id = w.id
				JOIN thunderdome.wiki_page_version v ON v.page_id = p.id
				WHERE w.project_id = img.project_id AND strpos(v.body_html, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.diagram d
				WHERE d.project_id = img.project_id AND strpos(d.data::text, img.id::text) > 0)
			-- what a version shows, or an earlier state that can be gone back to
			AND NOT EXISTS (SELECT 1 FROM thunderdome.diagram_version dv
				JOIN thunderdome.diagram d ON d.id = dv.diagram_id
				WHERE d.project_id = img.project_id AND strpos(dv.data::text, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.diagram_history dh
				JOIN thunderdome.diagram d ON d.id = dh.diagram_id
				WHERE d.project_id = img.project_id AND strpos(dh.data::text, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.diagram_template dt
				WHERE dt.project_id = img.project_id AND strpos(dt.data::text, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.diagram_comment dc
				JOIN thunderdome.diagram d ON d.id = dc.diagram_id
				WHERE d.project_id = img.project_id AND strpos(dc.comment, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.sketchboard_element se
				JOIN thunderdome.sketchboard sb ON sb.id = se.sketchboard_id
				WHERE sb.project_id = img.project_id AND se.data->>'image' = img.id::text)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.sketchboard_history sh
				JOIN thunderdome.sketchboard sb ON sb.id = sh.sketchboard_id
				WHERE sb.project_id = img.project_id AND strpos(sh.previous::text, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.sketchboard_version sv
				JOIN thunderdome.sketchboard sb ON sb.id = sv.sketchboard_id
				WHERE sb.project_id = img.project_id AND strpos(sv.data::text, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.sketchboard_comment scm
				JOIN thunderdome.sketchboard sb ON sb.id = scm.sketchboard_id
				WHERE sb.project_id = img.project_id AND strpos(scm.comment, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.sketchboard_template st
				WHERE st.project_id = img.project_id AND strpos(st.data::text, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_release_notes rn
				WHERE rn.project_id = img.project_id AND strpos(rn.body, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.test_case tc
				WHERE tc.project_id = img.project_id AND strpos(tc.preconditions || tc.steps::text, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.test_result tr
				WHERE tr.project_id = img.project_id
					AND strpos(tr.note || tr.preconditions || tr.steps::text, img.id::text) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.poker_story_image s WHERE s.image_id = img.id)`,
		projectID,
	); err != nil {
		return fmt.Errorf("prune project images error: %w", err)
	}

	return nil
}

// pruneAfterChange tidies up once an item change is saved, failing to must not fail the change
func (s *Service) pruneAfterChange(ctx context.Context, projectID string) {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		return pruneImages(ctx, tx, projectID)
	})
	if err != nil {
		s.Logger.Ctx(ctx).Error("prune project images error", zap.Error(err), zap.String("project_id", projectID))
	}
}

// CreateImage stores an image in a project, returning its ID, unless the project's images would then take up more than
// maxTotalBytes. The content type must already be checked.
func (s *Service) CreateImage(ctx context.Context, projectID string, userID string, image thunderdome.ProjectImage,
	maxTotalBytes int64,
) (string, error) {
	var id string

	// where the bytes go. They are kept before the project is locked, which is for as long as keeping them takes, and
	// taken away again if the image isn't saved.
	var place, key string
	data := image.Data
	if backend := s.Storage.ActiveBackend(); backend != nil {
		var err error
		if key, err = storage.NewKey(storage.KindProjectImage); err != nil {
			return "", err
		}
		if err := backend.Put(ctx, key, image.ContentType, image.Data); err != nil {
			return "", fmt.Errorf("keep project image error: %w", err)
		}
		place, data = backend.Name(), nil
		defer func() {
			if id == "" {
				s.forget(ctx, backend, key)
			}
		}()
	}

	// the project lock keeps simultaneous uploads from passing the total together
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := pruneImages(ctx, tx, projectID); err != nil {
			return err
		}

		// the images of the project's wiki count too
		if err := wiki.PruneProjectFiles(ctx, tx, projectID); err != nil {
			return err
		}
		var total int64
		if err := tx.QueryRowContext(ctx,
			`SELECT (SELECT COALESCE(SUM(size), 0) FROM thunderdome.project_image WHERE project_id = $1)
				+ (SELECT COALESCE(SUM(f.size), 0) FROM thunderdome.wiki_file f
					JOIN thunderdome.wiki w ON w.id = f.wiki_id WHERE w.project_id = $1 AND f.kind = 'image')`, projectID,
		).Scan(&total); err != nil {
			return fmt.Errorf("get project images size error: %w", err)
		}
		if total+int64(len(image.Data)) > maxTotalBytes {
			return thunderdome.ErrImageQuotaReached
		}

		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_image (project_id, created_by, content_type, size, data, storage, storage_key)
			VALUES ($1, $2, $3, $4, $5, COALESCE(NULLIF($6, ''), 'database'), NULLIF($7, '')) RETURNING id`,
			projectID, userID, image.ContentType, len(image.Data), data, place, key,
		).Scan(&id); err != nil {
			return fmt.Errorf("create project image error: %w", err)
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	return id, nil
}

// GetImage gets one of a project's images
func (s *Service) GetImage(ctx context.Context, projectID string, imageID string) (*thunderdome.ProjectImage, error) {
	image := &thunderdome.ProjectImage{}
	var place string
	var key sql.NullString
	err := s.DB.QueryRowContext(ctx,
		`SELECT content_type, data, storage, storage_key FROM thunderdome.project_image WHERE project_id = $1 AND id = $2`,
		projectID, imageID,
	).Scan(&image.ContentType, &image.Data, &place, &key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrImageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get project image error: %w", err)
	}

	if place != storage.Database {
		if image.Data, err = readStored(ctx, s.Storage, place, key.String); err != nil {
			return nil, fmt.Errorf("get project image error: %w", err)
		}
	}

	return image, nil
}

// readStored reads the bytes of an image kept outside the database. Bytes that are gone are an image that isn't there.
func readStored(ctx context.Context, store *storage.Store, place string, key string) ([]byte, error) {
	backend, err := store.Backend(place)
	if err != nil {
		return nil, err
	}
	data, err := backend.Get(ctx, key, thunderdome.ProjectImageMaxBytes)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, thunderdome.ErrImageNotFound
	}

	return data, err
}

// forget removes the bytes of an image that wasn't saved. Failing to isn't a failure, as the sweep finds them.
func (s *Service) forget(ctx context.Context, backend storage.Backend, key string) {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if err := backend.Delete(cleanup, key); err != nil {
		s.Logger.Ctx(ctx).Warn("remove unsaved project image error", zap.Error(err), zap.String("storage", backend.Name()))
	}
}
