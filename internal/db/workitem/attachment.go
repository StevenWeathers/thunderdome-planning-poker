package workitem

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

const attachmentColumns = `a.id, a.item_id, a.name, a.content_type, a.size, a.created_at, u.id, COALESCE(u.name, ''),
	COALESCE(u.email, ''), COALESCE(u.avatar, ''), COALESCE(u.picture, ''), a.imported_author`

const attachmentTables = `FROM thunderdome.project_item_attachment a
	LEFT JOIN thunderdome.users u ON u.id = a.created_by`

func scanAttachment(row interface{ Scan(dest ...any) error }, extra ...any) (*thunderdome.ItemAttachment, error) {
	a := &thunderdome.ItemAttachment{}
	var authorID sql.NullString
	var author thunderdome.ItemAssignee
	var email string
	if err := row.Scan(
		append([]any{&a.ID, &a.ItemID, &a.Name, &a.ContentType, &a.Size, &a.CreatedAt, &authorID, &author.Name,
			&email, &author.Avatar, &author.PictureURL, &a.ImportedAuthor}, extra...)...); err != nil {
		return nil, err
	}
	if authorID.Valid {
		author.ID = authorID.String
		author.GravatarHash = db.CreateGravatarHash(email)
		a.CreatedBy = &author
	}

	return a, nil
}

// recordAttachment adds to an item's history a file attached or removed, and marks the item changed
func recordAttachment(ctx context.Context, tx *sql.Tx, itemID string, userID string, id string, name string,
	added bool,
) error {
	value := []thunderdome.ItemHistoryValue{{ID: id, Name: name}}
	var from, to []thunderdome.ItemHistoryValue
	if added {
		to = value
	} else {
		from = value
	}
	if err := addHistory(ctx, tx, itemID, userID, thunderdome.ItemHistoryAttachments, from, to); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET updated_at = NOW() WHERE id = $1`, itemID,
	); err != nil {
		return fmt.Errorf("mark item changed error: %w", err)
	}

	return nil
}

// AttachmentsAvailable says whether files can be attached, which they can when files are kept outside the database
func (s *Service) AttachmentsAvailable() bool {
	return s.Storage.ActiveBackend() != nil
}

// ListItemAttachments gets an item's attachments, oldest first, and how many bytes the project's attachments take up
func (s *Service) ListItemAttachments(ctx context.Context, projectID string, itemID string,
) ([]*thunderdome.ItemAttachment, int64, error) {
	if err := ensureItem(ctx, s.DB, projectID, itemID); err != nil {
		return nil, 0, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+attachmentColumns+` `+attachmentTables+` WHERE a.item_id = $1 ORDER BY a.created_at, a.id`, itemID)
	if err != nil {
		return nil, 0, fmt.Errorf("list item attachments error: %w", err)
	}
	defer rows.Close()

	attachments := make([]*thunderdome.ItemAttachment, 0)
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan item attachment error: %w", err)
		}
		attachments = append(attachments, a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list item attachments error: %w", err)
	}

	var used int64
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(size), 0) FROM thunderdome.project_item_attachment WHERE project_id = $1`, projectID,
	).Scan(&used); err != nil {
		return nil, 0, fmt.Errorf("get project attachments size error: %w", err)
	}

	return attachments, used, nil
}

// CreateItemAttachment attaches a file that has been checked to an item, unless the project's attachments would then
// take up more than maxTotalBytes
func (s *Service) CreateItemAttachment(ctx context.Context, projectID string, itemID string, userID string,
	file thunderdome.ItemAttachmentFile, maxTotalBytes int64,
) (*thunderdome.ItemAttachment, error) {
	id, _, err := s.addAttachment(ctx, projectID, itemID, userID, file, maxTotalBytes, nil)
	if err != nil {
		return nil, err
	}

	return s.getAttachment(ctx, id)
}

// copiedAttachment says an attachment is copied from another tool, which is recorded and not made known in the item's
// history
type copiedAttachment struct {
	externalID string
	author     string
	createdAt  time.Time
}

// addAttachment keeps the file and adds its row, returning the ID of the attachment, and whether it was there already
// when it is a copy of one from another tool
func (s *Service) addAttachment(ctx context.Context, projectID string, itemID string, userID string,
	file thunderdome.ItemAttachmentFile, maxTotalBytes int64, copied *copiedAttachment,
) (string, bool, error) {
	backend := s.Storage.ActiveBackend()
	if backend == nil {
		return "", false, thunderdome.ErrAttachmentsUnavailable
	}
	// an item that isn't there, or can't be changed, is found out before the file is kept
	if err := ensureActive(ctx, s.DB, projectID, itemID); err != nil {
		return "", false, err
	}

	// the file is kept before the project is locked, for as long as keeping it takes, and taken away again when it
	// isn't saved
	key, err := storage.NewKey(storage.KindItemAttachment)
	if err != nil {
		return "", false, err
	}
	if err := backend.Put(ctx, key, file.ContentType, file.Data); err != nil {
		return "", false, fmt.Errorf("keep item attachment error: %w", err)
	}
	var id string
	existed := false
	defer func() {
		if id == "" {
			s.forgetAttachment(ctx, backend, key)
		}
	}()

	err = s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		if copied != nil {
			var found string
			err := tx.QueryRowContext(ctx,
				`SELECT id FROM thunderdome.project_item_attachment WHERE item_id = $1 AND external_id = $2`,
				itemID, copied.externalID).Scan(&found)
			if err == nil {
				existed = true
				return nil
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("find copied item attachment error: %w", err)
			}
		}

		// the project lock keeps simultaneous uploads from passing the total together
		var total int64
		if err := tx.QueryRowContext(ctx,
			`SELECT COALESCE(SUM(size), 0) FROM thunderdome.project_item_attachment WHERE project_id = $1`, projectID,
		).Scan(&total); err != nil {
			return fmt.Errorf("get project attachments size error: %w", err)
		}
		if total+int64(len(file.Data)) > maxTotalBytes {
			return thunderdome.ErrAttachmentQuotaReached
		}

		var externalID, author any
		createdAt := time.Now()
		if copied != nil {
			externalID, author = copied.externalID, copied.author
			if !copied.createdAt.IsZero() && copied.createdAt.Before(createdAt) {
				createdAt = copied.createdAt
			}
		}
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_item_attachment
				(project_id, item_id, created_by, name, content_type, size, storage, storage_key, external_id,
				imported_author, created_at)
			VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5, $6, $7, $8, $9, COALESCE($10, ''), $11) RETURNING id`,
			projectID, itemID, userID, file.Name, file.ContentType, len(file.Data), backend.Name(), key, externalID, author,
			createdAt,
		).Scan(&id); err != nil {
			id = ""
			return fmt.Errorf("create item attachment error: %w", err)
		}

		// an import has its own line in the item's history
		if copied == nil {
			if err := recordAttachment(ctx, tx, itemID, userID, id, file.Name, true); err != nil {
				id = ""
				return err
			}
		}

		return nil
	})
	if err != nil {
		id = ""
		return "", false, err
	}

	return id, existed, nil
}

func (s *Service) getAttachment(ctx context.Context, attachmentID string) (*thunderdome.ItemAttachment, error) {
	a, err := scanAttachment(s.DB.QueryRowContext(ctx,
		`SELECT `+attachmentColumns+` `+attachmentTables+` WHERE a.id = $1`, attachmentID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrAttachmentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get item attachment error: %w", err)
	}

	return a, nil
}

// GetItemAttachment gets one of an item's attachments with its bytes, which are read from where they are kept
func (s *Service) GetItemAttachment(ctx context.Context, projectID string, itemID string, attachmentID string,
) (*thunderdome.ItemAttachment, []byte, error) {
	var place, key string
	a, err := scanAttachment(s.DB.QueryRowContext(ctx,
		`SELECT `+attachmentColumns+`, a.storage, a.storage_key `+attachmentTables+`
		WHERE a.id = $1 AND a.item_id = $2 AND a.project_id = $3`, attachmentID, itemID, projectID), &place, &key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, thunderdome.ErrAttachmentNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("get item attachment error: %w", err)
	}

	backend, err := s.Storage.Backend(place)
	if err != nil {
		return nil, nil, fmt.Errorf("get item attachment error: %w", err)
	}
	data, err := backend.Get(ctx, key, thunderdome.ItemAttachmentCeilingBytes)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, nil, thunderdome.ErrAttachmentNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("get item attachment error: %w", err)
	}

	return a, data, nil
}

// DeleteItemAttachment removes an attachment from an item, which only who attached it and project admins may do
func (s *Service) DeleteItemAttachment(ctx context.Context, projectID string, itemID string, attachmentID string,
	userID string, isAdmin bool,
) error {
	var place, key string
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		var name string
		var createdBy sql.NullString
		err := tx.QueryRowContext(ctx,
			`SELECT name, created_by, storage, storage_key FROM thunderdome.project_item_attachment
			WHERE id = $1 AND item_id = $2 AND project_id = $3 FOR UPDATE`,
			attachmentID, itemID, projectID,
		).Scan(&name, &createdBy, &place, &key)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrAttachmentNotFound
		}
		if err != nil {
			return fmt.Errorf("find item attachment error: %w", err)
		}
		if !isAdmin && createdBy.String != userID {
			return thunderdome.ErrAttachmentForbidden
		}

		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_item_attachment WHERE id = $1`, attachmentID,
		); err != nil {
			return fmt.Errorf("delete item attachment error: %w", err)
		}

		return recordAttachment(ctx, tx, itemID, userID, attachmentID, name, false)
	})
	if err != nil {
		return err
	}

	// nothing points to the file now, if it can't be removed here the sweep removes it
	if backend, err := s.Storage.Backend(place); err == nil {
		s.forgetAttachment(ctx, backend, key)
	}

	return nil
}

// forgetAttachment removes the bytes of an attachment that is gone
func (s *Service) forgetAttachment(ctx context.Context, backend storage.Backend, key string) {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if err := backend.Delete(cleanup, key); err != nil {
		s.Logger.Ctx(ctx).Warn("remove item attachment error", zap.Error(err), zap.String("storage", backend.Name()))
	}
}
