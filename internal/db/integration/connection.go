// Package integration stores people's connections to other tools
package integration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service is the connection data service
type Service struct {
	DB         *sql.DB
	Logger     *otelzap.Logger
	AESHashKey string
}

// every column but the secret
const connectionColumns = `id, user_id, provider, auth_type, name, base_url, api_url, account, access, status,
	last_used_at, last_used_for, last_error, expires_at, created_at, updated_at`

type scanner interface{ Scan(dest ...any) error }

func scanConnection(row scanner) (thunderdome.Connection, error) {
	var c thunderdome.Connection
	err := row.Scan(
		&c.ID, &c.UserID, &c.Provider, &c.AuthType, &c.Name, &c.BaseURL, &c.APIURL, &c.Account, &c.Access, &c.Status,
		&c.LastUsedAt, &c.LastUsedFor, &c.LastError, &c.ExpiresAt, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return c, thunderdome.ErrConnectionNotFound
	}

	return c, err
}

// ListConnections returns a user's connections, oldest first
func (s *Service) ListConnections(ctx context.Context, userID string) ([]thunderdome.Connection, error) {
	connections := make([]thunderdome.Connection, 0)
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+connectionColumns+` FROM thunderdome.integration_connection WHERE user_id = $1 ORDER BY created_at, id`,
		userID,
	)
	if err != nil {
		return connections, fmt.Errorf("list connections: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		c, err := scanConnection(rows)
		if err != nil {
			return connections, fmt.Errorf("list connections scan: %w", err)
		}
		connections = append(connections, c)
	}
	if err := rows.Err(); err != nil {
		return connections, fmt.Errorf("list connections rows: %w", err)
	}

	return connections, nil
}

// GetConnection returns a connection of any user, so the caller must check whose it is
func (s *Service) GetConnection(ctx context.Context, connectionID string) (thunderdome.Connection, error) {
	c, err := scanConnection(s.DB.QueryRowContext(ctx,
		`SELECT `+connectionColumns+` FROM thunderdome.integration_connection WHERE id = $1`, connectionID))
	if err != nil && !errors.Is(err, thunderdome.ErrConnectionNotFound) {
		err = fmt.Errorf("get connection: %w", err)
	}

	return c, err
}

// GetSecret returns a connection's decrypted secret, for calling the tool with
func (s *Service) GetSecret(ctx context.Context, connectionID string) (thunderdome.ConnectionSecret, error) {
	var stored string
	var version int
	err := s.DB.QueryRowContext(ctx,
		`SELECT secret, secret_version FROM thunderdome.integration_connection WHERE id = $1`, connectionID,
	).Scan(&stored, &version)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ConnectionSecret{}, thunderdome.ErrConnectionNotFound
	} else if err != nil {
		return thunderdome.ConnectionSecret{}, fmt.Errorf("get connection secret: %w", err)
	}

	secret, err := OpenSecret(stored, version, s.AESHashKey)
	if err != nil {
		s.Logger.Ctx(ctx).Warn("connection secret can't be decrypted, was config.aes_hashkey changed? " + err.Error())
		return thunderdome.ConnectionSecret{}, thunderdome.ErrConnectionReconnectRequired
	}

	return secret, nil
}

// CreateConnection saves a new connection
func (s *Service) CreateConnection(ctx context.Context, c thunderdome.Connection, secret thunderdome.ConnectionSecret,
) (thunderdome.Connection, error) {
	sealed, err := SealSecret(secret, s.AESHashKey)
	if err != nil {
		return thunderdome.Connection{}, err
	}

	created, err := scanConnection(s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.integration_connection
			(user_id, provider, auth_type, name, base_url, api_url, account, secret, secret_version, expires_at, access)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, COALESCE(NULLIF($11, ''), 'read'))
			RETURNING `+connectionColumns,
		c.UserID, c.Provider, c.AuthType, c.Name, c.BaseURL, c.APIURL, c.Account, sealed, SecretVersion, c.ExpiresAt, c.Access,
	))
	if err != nil {
		return created, fmt.Errorf("create connection: %w", err)
	}

	return created, nil
}

// ReplaceSecret swaps the secret of a user's connection, which can then be used again
func (s *Service) ReplaceSecret(ctx context.Context, userID string, connectionID string,
	secret thunderdome.ConnectionSecret, expiresAt *time.Time,
) (thunderdome.Connection, error) {
	sealed, err := SealSecret(secret, s.AESHashKey)
	if err != nil {
		return thunderdome.Connection{}, err
	}

	c, err := scanConnection(s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.integration_connection
			SET secret = $3, secret_version = $4, expires_at = $5, status = 'ok', last_error = '', updated_at = NOW()
			WHERE user_id = $1 AND id = $2
			RETURNING `+connectionColumns,
		userID, connectionID, sealed, SecretVersion, expiresAt,
	))
	if err != nil && !errors.Is(err, thunderdome.ErrConnectionNotFound) {
		err = fmt.Errorf("replace connection secret: %w", err)
	}

	return c, err
}

// SetAccess changes what a user's connection may be used for
func (s *Service) SetAccess(ctx context.Context, userID string, connectionID string, access string,
) (thunderdome.Connection, error) {
	c, err := scanConnection(s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.integration_connection SET access = $3, updated_at = NOW()
			WHERE user_id = $1 AND id = $2
			RETURNING `+connectionColumns,
		userID, connectionID, access,
	))
	if err != nil && !errors.Is(err, thunderdome.ErrConnectionNotFound) {
		err = fmt.Errorf("set connection access: %w", err)
	}

	return c, err
}

// DeleteConnection removes a user's connection
func (s *Service) DeleteConnection(ctx context.Context, userID string, connectionID string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.integration_connection WHERE user_id = $1 AND id = $2`, userID, connectionID)
	if err != nil {
		return fmt.Errorf("delete connection: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete connection rows: %w", err)
	}
	if rows == 0 {
		return thunderdome.ErrConnectionNotFound
	}

	return nil
}

// RecordUse notes that the connection worked
func (s *Service) RecordUse(ctx context.Context, connectionID string, usedFor string) error {
	_, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.integration_connection
			SET status = 'ok', last_used_at = NOW(), last_used_for = $2, last_error = '' WHERE id = $1`,
		connectionID, usedFor)
	if err != nil {
		return fmt.Errorf("record connection use: %w", err)
	}

	return nil
}

// RecordFailure notes why a call failed, and when reconnect is true that the token has to be replaced
func (s *Service) RecordFailure(ctx context.Context, connectionID string, code string, reconnect bool) error {
	_, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.integration_connection
			SET last_error = $2, status = CASE WHEN $3 THEN 'reconnect' ELSE status END WHERE id = $1`,
		connectionID, code, reconnect)
	if err != nil {
		return fmt.Errorf("record connection failure: %w", err)
	}

	return nil
}

// HasConnections reports whether anyone has saved a connection
func (s *Service) HasConnections(ctx context.Context) (bool, error) {
	var exists bool
	err := s.DB.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM thunderdome.integration_connection)`).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("find connections: %w", err)
	}

	return exists, nil
}
