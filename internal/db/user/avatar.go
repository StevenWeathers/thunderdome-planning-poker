package user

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

// SetUserAvatar keeps the picture a user uploaded, in place of any they had, and makes it their avatar. It returns
// the avatar setting that says so.
func (d *Service) SetUserAvatar(ctx context.Context, userID string, avatar thunderdome.UserAvatar) (string, error) {
	// where the bytes go. They are kept before the row is changed, and taken away again if it isn't.
	var place, key string
	data := avatar.Data
	saved := false
	if backend := d.Storage.ActiveBackend(); backend != nil {
		var err error
		if key, err = storage.NewKey(storage.KindUserAvatar); err != nil {
			return "", err
		}
		if err := backend.Put(ctx, key, avatar.ContentType, avatar.Data); err != nil {
			return "", fmt.Errorf("keep user avatar error: %w", err)
		}
		place, data = backend.Name(), nil
		defer func() {
			if !saved {
				d.forget(ctx, backend, key)
			}
		}()
	}

	setting := thunderdome.UploadedAvatarSetting(time.Now())
	var oldPlace string
	var oldKey sql.NullString

	err := d.inTx(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx,
			`SELECT storage, storage_key FROM thunderdome.user_avatar WHERE user_id = $1 FOR UPDATE`, userID,
		).Scan(&oldPlace, &oldKey)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("get user avatar error: %w", err)
		}

		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.user_avatar (user_id, content_type, size, data, storage, storage_key)
			VALUES ($1, $2, $3, $4, COALESCE(NULLIF($5, ''), 'database'), NULLIF($6, ''))
			ON CONFLICT (user_id) DO UPDATE SET content_type = EXCLUDED.content_type, size = EXCLUDED.size,
				data = EXCLUDED.data, storage = EXCLUDED.storage, storage_key = EXCLUDED.storage_key,
				created_date = NOW()`,
			userID, avatar.ContentType, len(avatar.Data), data, place, key,
		); err != nil {
			return fmt.Errorf("save user avatar error: %w", err)
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.users SET avatar = $2, updated_date = NOW() WHERE id = $1`, userID, setting,
		); err != nil {
			return fmt.Errorf("set user avatar error: %w", err)
		}

		return nil
	})
	if err != nil {
		return "", err
	}
	saved = true

	d.forgetStored(ctx, oldPlace, oldKey)

	return setting, nil
}

// GetUserAvatar gets the picture a user uploaded, thunderdome.ErrAvatarNotFound when they have not
func (d *Service) GetUserAvatar(ctx context.Context, userID string) (*thunderdome.UserAvatar, error) {
	avatar := &thunderdome.UserAvatar{}
	var place string
	var key sql.NullString
	err := d.DB.QueryRowContext(ctx,
		`SELECT content_type, data, storage, storage_key FROM thunderdome.user_avatar WHERE user_id = $1`, userID,
	).Scan(&avatar.ContentType, &avatar.Data, &place, &key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrAvatarNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user avatar error: %w", err)
	}

	if place != storage.Database {
		backend, err := d.Storage.Backend(place)
		if err != nil {
			return nil, fmt.Errorf("get user avatar error: %w", err)
		}
		avatar.Data, err = backend.Get(ctx, key.String, thunderdome.UserAvatarMaxBytes)
		if errors.Is(err, storage.ErrNotFound) {
			return nil, thunderdome.ErrAvatarNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("get user avatar error: %w", err)
		}
	}

	return avatar, nil
}

// DeleteUserAvatar removes the picture a user uploaded, which puts their avatar back to the default. It is no error
// when they have none.
func (d *Service) DeleteUserAvatar(ctx context.Context, userID string) error {
	var oldPlace string
	var oldKey sql.NullString

	err := d.inTx(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx,
			`DELETE FROM thunderdome.user_avatar WHERE user_id = $1 RETURNING storage, storage_key`, userID,
		).Scan(&oldPlace, &oldKey)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("delete user avatar error: %w", err)
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.users SET avatar = 'robohash', updated_date = NOW()
			WHERE id = $1 AND avatar LIKE $2`, userID, thunderdome.UserAvatarPrefix+"%",
		); err != nil {
			return fmt.Errorf("reset user avatar error: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	d.forgetStored(ctx, oldPlace, oldKey)

	return nil
}

func (d *Service) inTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit()
}

// forgetStored removes the bytes of a picture that was replaced or deleted, when they are kept outside the database
func (d *Service) forgetStored(ctx context.Context, place string, key sql.NullString) {
	if place == "" || place == storage.Database || !key.Valid {
		return
	}
	if backend, err := d.Storage.Backend(place); err == nil {
		d.forget(ctx, backend, key.String)
	}
}

// forget removes bytes that nothing points to. Failing to isn't a failure, as the sweep finds them.
func (d *Service) forget(ctx context.Context, backend storage.Backend, key string) {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if err := backend.Delete(cleanup, key); err != nil {
		d.Logger.Ctx(ctx).Warn("remove user avatar bytes error", zap.Error(err), zap.String("storage", backend.Name()))
	}
}
