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

// pruneFiles removes the images and files of a wiki that nothing shows. An earlier save of a page counts, so that
// restoring it brings them back, as do its templates and comments, and a project's other rich text for its wiki, which they can be pasted
// into.
// Uploads are kept for a day, so that one added to a page that hasn't been saved yet survives.
const pruneFiles = `DELETE FROM thunderdome.wiki_file f
	USING thunderdome.wiki w
	WHERE w.id = f.wiki_id AND f.created_at < NOW() - INTERVAL '1 day'
		AND NOT EXISTS (SELECT 1 FROM thunderdome.wiki_page p
			JOIN thunderdome.wiki_page_comment pc ON pc.page_id = p.id
			WHERE p.wiki_id = f.wiki_id AND strpos(pc.comment, f.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM thunderdome.wiki_template t
			WHERE t.wiki_id = f.wiki_id
				AND (strpos(t.body_html, f.id::text) > 0 OR strpos(t.markdown, f.id::text) > 0))
		AND NOT EXISTS (SELECT 1 FROM thunderdome.wiki_page p
			JOIN thunderdome.wiki_page_version v ON v.page_id = p.id
			WHERE p.wiki_id = f.wiki_id
				AND (strpos(v.body_html, f.id::text) > 0 OR strpos(v.markdown, f.id::text) > 0))
		AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item i
			WHERE i.project_id = w.project_id AND strpos(i.description, f.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item_pitch pp
			JOIN thunderdome.project_item pi ON pi.id = pp.item_id
			WHERE pi.project_id = w.project_id AND strpos(pp.solution || pp.rabbit_holes || pp.no_gos, f.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item_comment c
			JOIN thunderdome.project_item ci ON ci.id = c.item_id
			WHERE ci.project_id = w.project_id AND strpos(c.content, f.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item_worklog l
			WHERE l.project_id = w.project_id AND strpos(l.description, f.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM thunderdome.diagram_comment dc
			JOIN thunderdome.diagram d ON d.id = dc.diagram_id
			WHERE (d.project_id = w.project_id OR d.team_id = w.team_id OR d.department_id = w.department_id
				OR d.organization_id = w.organization_id) AND strpos(dc.comment, f.id::text) > 0)
		-- and the diagrams of whatever owns the wiki keep theirs, unless it is a project, which keeps them itself
		AND NOT EXISTS (SELECT 1 FROM thunderdome.diagram d
			WHERE (d.project_id = w.project_id OR d.team_id = w.team_id OR d.department_id = w.department_id
				OR d.organization_id = w.organization_id) AND strpos(d.data::text, f.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM thunderdome.diagram_version dv
			JOIN thunderdome.diagram d ON d.id = dv.diagram_id
			WHERE (d.project_id = w.project_id OR d.team_id = w.team_id OR d.department_id = w.department_id
				OR d.organization_id = w.organization_id) AND strpos(dv.data::text, f.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM thunderdome.diagram_history dh
			JOIN thunderdome.diagram d ON d.id = dh.diagram_id
			WHERE (d.project_id = w.project_id OR d.team_id = w.team_id OR d.department_id = w.department_id
				OR d.organization_id = w.organization_id) AND strpos(dh.data::text, f.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM thunderdome.diagram_template dt
			WHERE (dt.project_id = w.project_id OR dt.team_id = w.team_id OR dt.department_id = w.department_id
				OR dt.organization_id = w.organization_id) AND strpos(dt.data::text, f.id::text) > 0)
		-- the boards of whatever owns the wiki keep their pictures in it
		AND NOT EXISTS (SELECT 1 FROM thunderdome.sketchboard_element se
			JOIN thunderdome.sketchboard sb ON sb.id = se.sketchboard_id
			WHERE (sb.project_id = w.project_id OR sb.team_id = w.team_id OR sb.department_id = w.department_id
				OR sb.organization_id = w.organization_id) AND se.data->>'image' = f.id::text)
		AND NOT EXISTS (SELECT 1 FROM thunderdome.sketchboard_history sh
			JOIN thunderdome.sketchboard sb ON sb.id = sh.sketchboard_id
			WHERE (sb.project_id = w.project_id OR sb.team_id = w.team_id OR sb.department_id = w.department_id
				OR sb.organization_id = w.organization_id) AND strpos(sh.previous::text, f.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM thunderdome.sketchboard_version sv
			JOIN thunderdome.sketchboard sb ON sb.id = sv.sketchboard_id
			WHERE (sb.project_id = w.project_id OR sb.team_id = w.team_id OR sb.department_id = w.department_id
				OR sb.organization_id = w.organization_id) AND strpos(sv.data::text, f.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM thunderdome.sketchboard_comment scm
			JOIN thunderdome.sketchboard sb ON sb.id = scm.sketchboard_id
			WHERE (sb.project_id = w.project_id OR sb.team_id = w.team_id OR sb.department_id = w.department_id
				OR sb.organization_id = w.organization_id) AND strpos(scm.comment, f.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM thunderdome.sketchboard_template st
			WHERE (st.project_id = w.project_id OR st.team_id = w.team_id OR st.department_id = w.department_id
				OR st.organization_id = w.organization_id) AND strpos(st.data::text, f.id::text) > 0)`

// PruneProjectFiles removes the unused images and files of a project's wiki, which count towards the project's
func PruneProjectFiles(ctx context.Context, tx *sql.Tx, projectID string) error {
	if _, err := tx.ExecContext(ctx, pruneFiles+` AND w.project_id = $1`, projectID); err != nil {
		return fmt.Errorf("prune wiki files error: %w", err)
	}

	return nil
}

// lockUploads holds back other uploads that count towards the same total, until the transaction ends. A project's is the
// lock work item images take too.
func lockUploads(ctx context.Context, tx *sql.Tx, scope thunderdome.WikiScope, wikiID string) error {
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
	query, id := `SELECT COALESCE(SUM(size), 0) FROM thunderdome.wiki_file WHERE wiki_id = $1 AND kind = 'image'`, wikiID
	if scope.ProjectID != "" {
		query, id = `SELECT (SELECT COALESCE(SUM(size), 0) FROM thunderdome.project_image WHERE project_id = $1)
			+ (SELECT COALESCE(SUM(f.size), 0) FROM thunderdome.wiki_file f
				JOIN thunderdome.wiki w ON w.id = f.wiki_id WHERE w.project_id = $1 AND f.kind = 'image')`, scope.ProjectID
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

	if err := lockUploads(ctx, tx, scope, wikiID); err != nil {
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
		// only images are shown in a page, a file is never served as one
		`SELECT content_type, data, storage, storage_key FROM thunderdome.wiki_file
		WHERE wiki_id = $1 AND id = $2 AND kind = 'image'`,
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

// attachmentsSize is how much the files that count towards the same total take up. A project's are those of its work
// items and its wiki, any other owner's are those of its wiki.
func attachmentsSize(ctx context.Context, tx *sql.Tx, scope thunderdome.WikiScope, wikiID string) (int64, error) {
	if scope.ProjectID != "" {
		return ProjectAttachmentsSize(ctx, tx, scope.ProjectID)
	}

	var total int64
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(size), 0) FROM thunderdome.wiki_file WHERE wiki_id = $1 AND kind = 'file'`, wikiID,
	).Scan(&total); err != nil {
		return 0, fmt.Errorf("get wiki files size error: %w", err)
	}

	return total, nil
}

// ProjectAttachmentsSize is how much the files of a project's work items, wiki, risks and test cases take up together
func ProjectAttachmentsSize(ctx context.Context, db interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}, projectID string) (int64, error) {
	var total int64
	if err := db.QueryRowContext(ctx,
		`SELECT (SELECT COALESCE(SUM(size), 0) FROM thunderdome.project_item_attachment WHERE project_id = $1)
			+ (SELECT COALESCE(SUM(f.size), 0) FROM thunderdome.wiki_file f
				JOIN thunderdome.wiki w ON w.id = f.wiki_id WHERE w.project_id = $1 AND f.kind = 'file')
			+ (SELECT COALESCE(SUM(a.size), 0) FROM thunderdome.risk_attachment a
				JOIN thunderdome.risk r ON r.id = a.risk_id WHERE r.project_id = $1)
			+ (SELECT COALESCE(SUM(size), 0) FROM thunderdome.test_case_attachment WHERE project_id = $1)`, projectID,
	).Scan(&total); err != nil {
		return 0, fmt.Errorf("get project attachments size error: %w", err)
	}

	return total, nil
}

// CreateAttachment stores a file that has been checked in the owner's wiki, returning its ID, unless the files counting
// towards the same total would then take up more than maxTotalBytes. It needs a place outside the database.
func (s *Service) CreateAttachment(ctx context.Context, scope thunderdome.WikiScope, wikiID string, userID string,
	file thunderdome.ItemAttachmentFile, maxTotalBytes int64,
) (string, error) {
	backend := s.Storage.ActiveBackend()
	if backend == nil {
		return "", thunderdome.ErrAttachmentsUnavailable
	}
	// the file is kept before anything is locked, which is for as long as keeping it takes, and taken away again if it
	// isn't saved
	key, err := storage.NewKey(storage.KindWikiFile)
	if err != nil {
		return "", err
	}
	if err := backend.Put(ctx, key, file.ContentType, file.Data); err != nil {
		return "", fmt.Errorf("keep wiki file error: %w", err)
	}
	var id string
	defer func() {
		if id == "" {
			s.forget(ctx, backend, key)
		}
	}()

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin wiki file error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockUploads(ctx, tx, scope, wikiID); err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, pruneFiles+` AND f.wiki_id = $1`, wikiID); err != nil {
		return "", fmt.Errorf("prune wiki files error: %w", err)
	}
	total, err := attachmentsSize(ctx, tx, scope, wikiID)
	if err != nil {
		return "", err
	}
	if total+int64(len(file.Data)) > maxTotalBytes {
		return "", thunderdome.ErrAttachmentQuotaReached
	}

	var created string
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.wiki_file (wiki_id, created_by, kind, name, content_type, size, storage, storage_key)
		VALUES ($1, NULLIF($2, '')::uuid, 'file', $3, $4, $5, $6, $7) RETURNING id`,
		wikiID, userID, file.Name, file.ContentType, len(file.Data), backend.Name(), key,
	).Scan(&created); err != nil {
		return "", fmt.Errorf("create wiki file error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit wiki file error: %w", err)
	}
	id = created

	return id, nil
}

// GetAttachment gets one of the wiki's files with its bytes
func (s *Service) GetAttachment(ctx context.Context, wikiID string, fileID string,
) (*thunderdome.WikiAttachment, []byte, error) {
	file := &thunderdome.WikiAttachment{ID: fileID}
	var place, key string
	err := s.DB.QueryRowContext(ctx,
		`SELECT name, content_type, size, storage, storage_key FROM thunderdome.wiki_file
		WHERE wiki_id = $1 AND id = $2 AND kind = 'file'`,
		wikiID, fileID,
	).Scan(&file.Name, &file.ContentType, &file.Size, &place, &key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, thunderdome.ErrAttachmentNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("get wiki file error: %w", err)
	}

	backend, err := s.Storage.Backend(place)
	if err != nil {
		return nil, nil, fmt.Errorf("get wiki file error: %w", err)
	}
	data, err := backend.Get(ctx, key, thunderdome.ItemAttachmentCeilingBytes)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, nil, thunderdome.ErrAttachmentNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("get wiki file error: %w", err)
	}

	return file, data, nil
}
