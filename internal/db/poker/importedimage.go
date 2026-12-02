package poker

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

// StoreImportedImage keeps an image copied from another tool for a story of the game, returning its ID. The same
// source is kept once, and a game takes only so many bytes of them.
func (d *Service) StoreImportedImage(ctx context.Context, pokerID string, storyID string, sourceURL string,
	image thunderdome.ProjectImage,
) (string, error) {
	// where the bytes go. They are kept before the game is locked, and taken away again when no row is made for them,
	// as when the image was already there.
	var place, key string
	data := image.Data
	if backend := d.Storage.ActiveBackend(); backend != nil {
		var err error
		if key, err = storage.NewKey(storage.KindStoryImage); err != nil {
			return "", err
		}
		if err := backend.Put(ctx, key, image.ContentType, image.Data); err != nil {
			return "", fmt.Errorf("keep imported image: %w", err)
		}
		place, data = backend.Name(), nil

		id, inserted, err := d.storeImportedImage(ctx, pokerID, storyID, sourceURL, image, data, place, key)
		if !inserted {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
			defer cancel()
			if deleteErr := backend.Delete(cleanup, key); deleteErr != nil {
				d.Logger.Ctx(ctx).Warn("remove unsaved imported image error", zap.Error(deleteErr),
					zap.String("storage", backend.Name()))
			}
		}

		return id, err
	}

	id, _, err := d.storeImportedImage(ctx, pokerID, storyID, sourceURL, image, data, place, key)

	return id, err
}

// storeImportedImage makes the row for an image, whose bytes are in it unless they were kept elsewhere. It says whether
// a row was made, which isn't when the image was already there.
func (d *Service) storeImportedImage(ctx context.Context, pokerID string, storyID string, sourceURL string,
	image thunderdome.ProjectImage, data []byte, place string, key string,
) (string, bool, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", false, fmt.Errorf("begin store imported image: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// the game's row orders the checks of its size
	var id string
	err = tx.QueryRowContext(ctx,
		`SELECT p.id FROM thunderdome.poker p
			JOIN thunderdome.poker_story s ON s.poker_id = p.id AND s.id = $2
			WHERE p.id = $1 FOR NO KEY UPDATE OF p`,
		pokerID, storyID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, thunderdome.ErrIssueTargetNotFound
	} else if err != nil {
		return "", false, fmt.Errorf("find story for imported image: %w", err)
	}

	err = tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.poker_imported_image WHERE story_id = $1 AND source_url = $2`,
		storyID, sourceURL).Scan(&id)
	if err == nil {
		return id, false, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return "", false, fmt.Errorf("find imported image: %w", err)
	}

	var used int64
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(size), 0) FROM thunderdome.poker_imported_image WHERE poker_id = $1`, pokerID,
	).Scan(&used); err != nil {
		return "", false, fmt.Errorf("sum imported images: %w", err)
	}
	if used+int64(len(image.Data)) > thunderdome.StoryImagesMaxGameBytes {
		return "", false, thunderdome.ErrImageQuotaReached
	}

	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.poker_imported_image (poker_id, story_id, source_url, content_type, size, data, storage,
				storage_key)
			VALUES ($1, $2, $3, $4, $5, $6, COALESCE(NULLIF($7, ''), 'database'), NULLIF($8, '')) RETURNING id`,
		pokerID, storyID, sourceURL, image.ContentType, len(image.Data), data, place, key,
	).Scan(&id); err != nil {
		return "", false, fmt.Errorf("insert imported image: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", false, fmt.Errorf("commit imported image: %w", err)
	}

	return id, true, nil
}

// GetImportedImage returns an image copied into a game
func (d *Service) GetImportedImage(ctx context.Context, pokerID string, imageID string,
) (*thunderdome.ProjectImage, error) {
	image := &thunderdome.ProjectImage{}
	var place string
	var key sql.NullString
	err := d.DB.QueryRowContext(ctx,
		`SELECT content_type, data, storage, storage_key FROM thunderdome.poker_imported_image
		WHERE poker_id = $1 AND id = $2`,
		pokerID, imageID,
	).Scan(&image.ContentType, &image.Data, &place, &key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrImageNotFound
	} else if err != nil {
		return nil, fmt.Errorf("get imported image: %w", err)
	}

	if place != storage.Database {
		backend, err := d.Storage.Backend(place)
		if err != nil {
			return nil, fmt.Errorf("get imported image: %w", err)
		}
		image.Data, err = backend.Get(ctx, key.String, thunderdome.ProjectImageMaxBytes)
		if errors.Is(err, storage.ErrNotFound) {
			return nil, thunderdome.ErrImageNotFound
		} else if err != nil {
			return nil, fmt.Errorf("get imported image: %w", err)
		}
	}

	return image, nil
}

// ReplaceImportedDescription gives a story the description with its images in place, but only while it still has the
// one it was made with, so that nothing anyone has written since is lost. It reports whether it did.
func (d *Service) ReplaceImportedDescription(ctx context.Context, pokerID string, storyID string, expected string,
	description string,
) (bool, error) {
	result, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.poker_story SET description = $4, updated_date = NOW()
			WHERE poker_id = $1 AND id = $2 AND description = $3`,
		pokerID, storyID, expected, d.HTMLSanitizerPolicy.Sanitize(description))
	if err != nil {
		return false, fmt.Errorf("replace imported description: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("replace imported description rows: %w", err)
	}

	return rows == 1, nil
}
