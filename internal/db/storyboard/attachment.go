package storyboard

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const attachmentColumns = `a.id, a.story_id, a.name, a.content_type, a.size, a.created_at, u.id, COALESCE(u.name, ''),
	COALESCE(u.email, ''), COALESCE(u.avatar, ''), COALESCE(u.picture, '')`

const attachmentTables = `FROM thunderdome.storyboard_story_attachment a
	LEFT JOIN thunderdome.users u ON u.id = a.created_by`

func scanAttachment(row interface{ Scan(dest ...any) error }, extra ...any) (*thunderdome.ItemAttachment, error) {
	a := &thunderdome.ItemAttachment{}
	var authorID sql.NullString
	var author thunderdome.ItemAssignee
	var email string
	if err := row.Scan(
		append([]any{&a.ID, &a.ItemID, &a.Name, &a.ContentType, &a.Size, &a.CreatedAt, &authorID, &author.Name,
			&email, &author.Avatar, &author.PictureURL}, extra...)...); err != nil {
		return nil, err
	}
	if authorID.Valid {
		author.ID = authorID.String
		author.GravatarHash = db.CreateGravatarHash(email)
		a.CreatedBy = &author
	}

	return a, nil
}

// AttachmentsAvailable says whether files can be attached, which they can when files are kept outside the database
func (d *Service) AttachmentsAvailable() bool {
	return d.Storage != nil && d.Storage.ActiveBackend() != nil
}

// ensureStory finds out that a story is on the storyboard
func (d *Service) ensureStory(ctx context.Context, q interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}, storyboardID string, storyID string,
) error {
	if !isUUID(storyID) {
		return thunderdome.ErrStoryboardStoryNotFound
	}
	var found bool
	if err := q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.storyboard_story WHERE id = $1 AND storyboard_id = $2)`,
		storyID, storyboardID,
	).Scan(&found); err != nil {
		return fmt.Errorf("get storyboard story error: %w", err)
	}
	if !found {
		return thunderdome.ErrStoryboardStoryNotFound
	}

	return nil
}

// ListStoryAttachments gets a story's attachments, oldest first, and how many bytes the storyboard's attachments take up
func (d *Service) ListStoryAttachments(ctx context.Context, storyboardID string, storyID string,
) ([]*thunderdome.ItemAttachment, int64, error) {
	if err := d.ensureStory(ctx, d.DB, storyboardID, storyID); err != nil {
		return nil, 0, err
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT `+attachmentColumns+` `+attachmentTables+` WHERE a.story_id = $1 ORDER BY a.created_at, a.id`, storyID)
	if err != nil {
		return nil, 0, fmt.Errorf("list storyboard story attachments error: %w", err)
	}
	defer rows.Close()

	attachments := make([]*thunderdome.ItemAttachment, 0)
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan storyboard story attachment error: %w", err)
		}
		attachments = append(attachments, a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list storyboard story attachments error: %w", err)
	}

	var used int64
	if err := d.DB.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(size), 0) FROM thunderdome.storyboard_story_attachment WHERE storyboard_id = $1`, storyboardID,
	).Scan(&used); err != nil {
		return nil, 0, fmt.Errorf("get storyboard attachments size error: %w", err)
	}

	return attachments, used, nil
}

// CreateStoryAttachment attaches a file that has been checked to a story, unless the storyboard's attachments would
// then take up more than maxTotalBytes
func (d *Service) CreateStoryAttachment(ctx context.Context, storyboardID string, storyID string, userID string,
	file thunderdome.ItemAttachmentFile, maxTotalBytes int64,
) (*thunderdome.ItemAttachment, error) {
	if !d.AttachmentsAvailable() {
		return nil, thunderdome.ErrAttachmentsUnavailable
	}
	backend := d.Storage.ActiveBackend()
	// a story that isn't there is found out before the file is kept
	if err := d.ensureStory(ctx, d.DB, storyboardID, storyID); err != nil {
		return nil, err
	}

	// the file is kept before the storyboard is locked, for as long as keeping it takes, and taken away again when it
	// isn't saved
	key, err := storage.NewKey(storage.KindStoryboardAttachment)
	if err != nil {
		return nil, err
	}
	if err := backend.Put(ctx, key, file.ContentType, file.Data); err != nil {
		return nil, fmt.Errorf("keep storyboard attachment error: %w", err)
	}
	saved := false
	defer func() {
		if !saved {
			d.forgetAttachment(ctx, backend, key)
		}
	}()

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("attach storyboard file begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// the lock keeps simultaneous uploads from passing the total together
	var locked string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.storyboard WHERE id = $1 FOR UPDATE`, storyboardID,
	).Scan(&locked); err != nil {
		return nil, fmt.Errorf("lock storyboard error: %w", err)
	}
	if err := d.ensureStory(ctx, tx, storyboardID, storyID); err != nil {
		return nil, err
	}
	var total int64
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(size), 0) FROM thunderdome.storyboard_story_attachment WHERE storyboard_id = $1`, storyboardID,
	).Scan(&total); err != nil {
		return nil, fmt.Errorf("get storyboard attachments size error: %w", err)
	}
	if total+int64(len(file.Data)) > maxTotalBytes {
		return nil, thunderdome.ErrAttachmentQuotaReached
	}

	var id string
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.storyboard_story_attachment
			(storyboard_id, story_id, created_by, name, content_type, size, storage, storage_key)
		VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5, $6, $7, $8) RETURNING id`,
		storyboardID, storyID, userID, file.Name, file.ContentType, len(file.Data), backend.Name(), key,
	).Scan(&id); err != nil {
		return nil, fmt.Errorf("create storyboard attachment error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_story SET updated_date = NOW() WHERE id = $1`, storyID,
	); err != nil {
		return nil, fmt.Errorf("mark storyboard story changed error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("attach storyboard file commit error: %w", err)
	}
	saved = true

	a, err := scanAttachment(d.DB.QueryRowContext(ctx,
		`SELECT `+attachmentColumns+` `+attachmentTables+` WHERE a.id = $1`, id))
	if err != nil {
		return nil, fmt.Errorf("get storyboard attachment error: %w", err)
	}

	return a, nil
}

// GetStoryAttachment gets one of a story's attachments with its bytes, which are read from where they are kept
func (d *Service) GetStoryAttachment(ctx context.Context, storyboardID string, storyID string, attachmentID string,
) (*thunderdome.ItemAttachment, []byte, error) {
	if !isUUID(attachmentID) || !isUUID(storyID) {
		return nil, nil, thunderdome.ErrAttachmentNotFound
	}
	var place, key string
	a, err := scanAttachment(d.DB.QueryRowContext(ctx,
		`SELECT `+attachmentColumns+`, a.storage, a.storage_key `+attachmentTables+`
		WHERE a.id = $1 AND a.story_id = $2 AND a.storyboard_id = $3`, attachmentID, storyID, storyboardID), &place, &key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, thunderdome.ErrAttachmentNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("get storyboard attachment error: %w", err)
	}

	if d.Storage == nil {
		return nil, nil, thunderdome.ErrAttachmentsUnavailable
	}
	backend, err := d.Storage.Backend(place)
	if err != nil {
		return nil, nil, fmt.Errorf("get storyboard attachment error: %w", err)
	}
	data, err := backend.Get(ctx, key, thunderdome.ItemAttachmentCeilingBytes)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, nil, thunderdome.ErrAttachmentNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("get storyboard attachment error: %w", err)
	}

	return a, data, nil
}

// DeleteStoryAttachment removes an attachment from a story, which only who attached it and facilitators may do
func (d *Service) DeleteStoryAttachment(ctx context.Context, storyboardID string, storyID string, attachmentID string,
	userID string, isFacilitator bool,
) error {
	if !isUUID(attachmentID) || !isUUID(storyID) {
		return thunderdome.ErrAttachmentNotFound
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("remove storyboard attachment begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var place, key string
	var createdBy sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT created_by, storage, storage_key FROM thunderdome.storyboard_story_attachment
		WHERE id = $1 AND story_id = $2 AND storyboard_id = $3 FOR UPDATE`,
		attachmentID, storyID, storyboardID,
	).Scan(&createdBy, &place, &key)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrAttachmentNotFound
	}
	if err != nil {
		return fmt.Errorf("find storyboard attachment error: %w", err)
	}
	if !isFacilitator && createdBy.String != userID {
		return thunderdome.ErrAttachmentForbidden
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.storyboard_story_attachment WHERE id = $1`, attachmentID,
	); err != nil {
		return fmt.Errorf("delete storyboard attachment error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_story SET updated_date = NOW() WHERE id = $1`, storyID,
	); err != nil {
		return fmt.Errorf("mark storyboard story changed error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("remove storyboard attachment commit error: %w", err)
	}

	// nothing points to the file now, if it can't be removed here the sweep removes it
	if d.Storage != nil {
		if backend, err := d.Storage.Backend(place); err == nil {
			d.forgetAttachment(ctx, backend, key)
		}
	}

	return nil
}

// forgetAttachment removes the bytes of an attachment that is gone
func (d *Service) forgetAttachment(ctx context.Context, backend storage.Backend, key string) {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if err := backend.Delete(cleanup, key); err != nil {
		d.Logger.Ctx(ctx).Warn("remove storyboard attachment error", zap.Error(err), zap.String("storage", backend.Name()))
	}
}

// GetStoryboardOwnership gets who owns a storyboard and the team it belongs to, which is empty for none
func (d *Service) GetStoryboardOwnership(ctx context.Context, storyboardID string) (string, string, error) {
	var ownerID, teamID string
	err := d.DB.QueryRowContext(ctx,
		`SELECT owner_id, COALESCE(team_id::text, '') FROM thunderdome.storyboard WHERE id = $1`, storyboardID,
	).Scan(&ownerID, &teamID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", err
	}
	if err != nil {
		return "", "", fmt.Errorf("get storyboard ownership error: %w", err)
	}

	return ownerID, teamID, nil
}
