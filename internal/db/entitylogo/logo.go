// Package entitylogo keeps the logos of projects, teams, organizations and departments.
package entitylogo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the logo database service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
	// Storage is where the bytes of logos are kept, in the database when nil
	Storage *storage.Store
}

// the column of a logo that names its owner, and the table of the owners. Only these are ever put in a statement.
var owners = map[thunderdome.EntityLogoKind]struct{ column, table string }{
	thunderdome.EntityLogoProject:      {"project_id", "project"},
	thunderdome.EntityLogoTeam:         {"team_id", "team"},
	thunderdome.EntityLogoOrganization: {"organization_id", "organization"},
	thunderdome.EntityLogoDepartment:   {"department_id", "organization_department"},
}

func ownerOf(kind thunderdome.EntityLogoKind) (struct{ column, table string }, error) {
	owner, ok := owners[kind]
	if !ok {
		return owner, fmt.Errorf("no logos are kept for %q", kind)
	}

	return owner, nil
}

// SetLogo keeps the logo of the owner, in place of any it had, and returns its version
func (s *Service) SetLogo(ctx context.Context, kind thunderdome.EntityLogoKind, ownerID string,
	logo thunderdome.EntityLogo,
) (int64, error) {
	owner, err := ownerOf(kind)
	if err != nil {
		return 0, err
	}

	// where the bytes go. They are kept before the row is changed, and taken away again if it isn't.
	var place, key string
	data := logo.Data
	saved := false
	if backend := s.Storage.ActiveBackend(); backend != nil {
		if key, err = storage.NewKey(storage.KindEntityLogo); err != nil {
			return 0, err
		}
		if err := backend.Put(ctx, key, logo.ContentType, logo.Data); err != nil {
			return 0, fmt.Errorf("keep logo error: %w", err)
		}
		place, data = backend.Name(), nil
		defer func() {
			if !saved {
				s.forget(ctx, backend, key)
			}
		}()
	}

	version := time.Now().UnixMilli()
	var oldPlace string
	var oldKey sql.NullString

	err = s.inTx(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx,
			`SELECT storage, storage_key FROM thunderdome.entity_logo WHERE `+owner.column+` = $1 FOR UPDATE`, ownerID,
		).Scan(&oldPlace, &oldKey)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("get logo error: %w", err)
		}

		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.entity_logo (`+owner.column+`, content_type, size, data, storage, storage_key)
			VALUES ($1, $2, $3, $4, COALESCE(NULLIF($5, ''), 'database'), NULLIF($6, ''))
			ON CONFLICT (`+owner.column+`) DO UPDATE SET content_type = EXCLUDED.content_type, size = EXCLUDED.size,
				data = EXCLUDED.data, storage = EXCLUDED.storage, storage_key = EXCLUDED.storage_key,
				created_date = NOW()`,
			ownerID, logo.ContentType, len(logo.Data), data, place, key,
		); err != nil {
			return saveError(err)
		}

		return setVersion(ctx, tx, owner.table, ownerID, version)
	})
	if err != nil {
		return 0, err
	}
	saved = true

	s.forgetStored(ctx, oldPlace, oldKey)

	return version, nil
}

// saveError says the owner is gone when that is why a logo couldn't be saved
func saveError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return thunderdome.ErrLogoNotFound
	}

	return fmt.Errorf("save logo error: %w", err)
}

func setVersion(ctx context.Context, tx *sql.Tx, table string, ownerID string, version int64) error {
	result, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.`+table+` SET logo_version = $2 WHERE id = $1`, ownerID, version)
	if err != nil {
		return fmt.Errorf("set logo version error: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return thunderdome.ErrLogoNotFound
	}

	return nil
}

// GetLogo gets the logo of the owner, thunderdome.ErrLogoNotFound when it has none
func (s *Service) GetLogo(ctx context.Context, kind thunderdome.EntityLogoKind, ownerID string) (*thunderdome.EntityLogo, error) {
	owner, err := ownerOf(kind)
	if err != nil {
		return nil, err
	}

	logo := &thunderdome.EntityLogo{}
	var place string
	var key sql.NullString
	err = s.DB.QueryRowContext(ctx,
		`SELECT content_type, data, storage, storage_key FROM thunderdome.entity_logo WHERE `+owner.column+` = $1`,
		ownerID,
	).Scan(&logo.ContentType, &logo.Data, &place, &key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrLogoNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get logo error: %w", err)
	}

	if place != storage.Database {
		backend, err := s.Storage.Backend(place)
		if err != nil {
			return nil, fmt.Errorf("get logo error: %w", err)
		}
		logo.Data, err = backend.Get(ctx, key.String, thunderdome.EntityLogoMaxBytes)
		if errors.Is(err, storage.ErrNotFound) {
			return nil, thunderdome.ErrLogoNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("get logo error: %w", err)
		}
	}

	return logo, nil
}

// DeleteLogo removes the logo of the owner, which puts it back to its color tile. It is no error when it has none.
func (s *Service) DeleteLogo(ctx context.Context, kind thunderdome.EntityLogoKind, ownerID string) error {
	owner, err := ownerOf(kind)
	if err != nil {
		return err
	}

	var oldPlace string
	var oldKey sql.NullString

	err = s.inTx(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx,
			`DELETE FROM thunderdome.entity_logo WHERE `+owner.column+` = $1 RETURNING storage, storage_key`, ownerID,
		).Scan(&oldPlace, &oldKey)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("delete logo error: %w", err)
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.`+owner.table+` SET logo_version = 0 WHERE id = $1`, ownerID,
		); err != nil {
			return fmt.Errorf("reset logo version error: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	s.forgetStored(ctx, oldPlace, oldKey)

	return nil
}

func (s *Service) inTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit()
}

// forgetStored removes the bytes of a logo that was replaced or deleted, when they are kept outside the database
func (s *Service) forgetStored(ctx context.Context, place string, key sql.NullString) {
	if place == "" || place == storage.Database || !key.Valid {
		return
	}
	if backend, err := s.Storage.Backend(place); err == nil {
		s.forget(ctx, backend, key.String)
	}
}

// forget removes bytes that nothing points to. Failing to isn't a failure, as the sweep finds them.
func (s *Service) forget(ctx context.Context, backend storage.Backend, key string) {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if err := backend.Delete(cleanup, key); err != nil {
		s.Logger.Ctx(ctx).Warn("remove logo bytes error", zap.Error(err), zap.String("storage", backend.Name()))
	}
}
