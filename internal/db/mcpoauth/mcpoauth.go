// Package mcpoauth stores the requests, connections and tokens of apps connected to MCP with OAuth
package mcpoauth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the MCP OAuth data service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
	// OrgSSOEnabled is whether organizations may require their SSO of their members
	OrgSSOEnabled bool
}

const requestColumns = `id, client_id, client_name, redirect_uri, state, code_challenge,
	COALESCE(user_id::text, ''), created_date`

func scanRequest(row *sql.Row) (*thunderdome.MCPOAuthRequest, error) {
	r := &thunderdome.MCPOAuthRequest{}
	err := row.Scan(&r.ID, &r.ClientID, &r.ClientName, &r.RedirectURI, &r.State, &r.CodeChallenge, &r.UserID,
		&r.CreatedDate)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrMCPOAuthNotFound
	} else if err != nil {
		return nil, fmt.Errorf("get mcp oauth request query error: %w", err)
	}

	return r, nil
}

// deleteExpired removes what can no longer be used, so abandoned requests and connections don't pile up
func (s *Service) deleteExpired(ctx context.Context) error {
	for _, query := range []string{
		`DELETE FROM thunderdome.mcp_oauth_request WHERE expire_date < NOW()`,
		`DELETE FROM thunderdome.mcp_oauth_token WHERE expire_date < NOW()`,
		// a new grant gets its tokens in the same transaction, so one without any has run out
		`DELETE FROM thunderdome.mcp_oauth_grant g
			WHERE NOT EXISTS (SELECT 1 FROM thunderdome.mcp_oauth_token t WHERE t.grant_id = g.id)`,
	} {
		if _, err := s.DB.ExecContext(ctx, query); err != nil {
			return fmt.Errorf("delete expired mcp oauth query error: %w", err)
		}
	}
	// after the above, so that only an app that is still connected or connecting is held on to
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.mcp_oauth_client c
			WHERE (c.used_date < $1 OR (c.used_date IS NULL AND c.created_date < $2))
			AND NOT EXISTS (SELECT 1 FROM thunderdome.mcp_oauth_grant g WHERE g.client_id = c.id)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.mcp_oauth_request r WHERE r.client_id = c.id)`,
		time.Now().Add(-thunderdome.MCPOAuthIdleClientTTL), time.Now().Add(-thunderdome.MCPOAuthUnusedClientTTL),
	); err != nil {
		return fmt.Errorf("delete unused mcp oauth clients query error: %w", err)
	}

	return nil
}

// CreateClient stores an app that registered itself
func (s *Service) CreateClient(
	ctx context.Context, client thunderdome.MCPOAuthClient,
) (*thunderdome.MCPOAuthClient, error) {
	if err := s.deleteExpired(ctx); err != nil {
		return nil, err
	}
	redirectURIs, err := json.Marshal(client.RedirectURIs)
	if err != nil {
		return nil, fmt.Errorf("create mcp oauth client marshal error: %w", err)
	}
	// it can't be taken for the address of a client metadata document
	client.ID = "dcr_" + rand.Text()
	if err := s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.mcp_oauth_client (id, name, redirect_uris) VALUES ($1, $2, $3) RETURNING created_date`,
		client.ID, client.Name, string(redirectURIs),
	).Scan(&client.CreatedDate); err != nil {
		return nil, fmt.Errorf("create mcp oauth client query error: %w", err)
	}

	return &client, nil
}

// GetClient returns a registered app
func (s *Service) GetClient(ctx context.Context, clientID string) (*thunderdome.MCPOAuthClient, error) {
	client := &thunderdome.MCPOAuthClient{ID: clientID}
	var redirectURIs []byte
	err := s.DB.QueryRowContext(ctx,
		`SELECT name, redirect_uris, created_date FROM thunderdome.mcp_oauth_client WHERE id = $1`, clientID,
	).Scan(&client.Name, &redirectURIs, &client.CreatedDate)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrMCPOAuthNotFound
	} else if err != nil {
		return nil, fmt.Errorf("get mcp oauth client query error: %w", err)
	}
	if err := json.Unmarshal(redirectURIs, &client.RedirectURIs); err != nil {
		return nil, fmt.Errorf("get mcp oauth client unmarshal error: %w", err)
	}

	return client, nil
}

// markClientUsed keeps a registered app from being removed as unused
func markClientUsed(ctx context.Context, tx *sql.Tx, grantID string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.mcp_oauth_client c SET used_date = NOW()
			FROM thunderdome.mcp_oauth_grant g WHERE g.client_id = c.id AND g.id = $1`,
		grantID,
	); err != nil {
		return fmt.Errorf("mark mcp oauth client used query error: %w", err)
	}

	return nil
}

// CreateRequest stores a new request to connect and returns its ID
func (s *Service) CreateRequest(ctx context.Context, r thunderdome.MCPOAuthRequest) (string, error) {
	if err := s.deleteExpired(ctx); err != nil {
		return "", err
	}
	var id string
	err := s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.mcp_oauth_request
			(client_id, client_name, redirect_uri, state, code_challenge, expire_date)
			VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		r.ClientID, r.ClientName, r.RedirectURI, r.State, r.CodeChallenge,
		time.Now().Add(thunderdome.MCPOAuthRequestTTL),
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("create mcp oauth request query error: %w", err)
	}

	return id, nil
}

// GetRequest returns a request nobody has answered
func (s *Service) GetRequest(ctx context.Context, requestID string) (*thunderdome.MCPOAuthRequest, error) {
	return scanRequest(s.DB.QueryRowContext(ctx,
		`SELECT `+requestColumns+` FROM thunderdome.mcp_oauth_request
			WHERE id = $1 AND user_id IS NULL AND expire_date > NOW()`,
		requestID,
	))
}

// ApproveRequest records who approved a request and through which organization's SSO, once
func (s *Service) ApproveRequest(
	ctx context.Context, requestID string, userID string, ssoOrganizationID string,
) (*thunderdome.MCPOAuthRequest, error) {
	return scanRequest(s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.mcp_oauth_request
			SET user_id = $2, sso_organization_id = NULLIF($3, '')::uuid, expire_date = $4
			WHERE id = $1 AND user_id IS NULL AND expire_date > NOW()
			RETURNING `+requestColumns,
		requestID, userID, ssoOrganizationID, time.Now().Add(thunderdome.MCPOAuthCodeTTL),
	))
}

// DeleteRequest removes a request
func (s *Service) DeleteRequest(ctx context.Context, requestID string) error {
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.mcp_oauth_request WHERE id = $1`, requestID,
	); err != nil {
		return fmt.Errorf("delete mcp oauth request query error: %w", err)
	}

	return nil
}

// SaveCode stores the authorization code of an approved request
func (s *Service) SaveCode(ctx context.Context, requestID string, code string) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.mcp_oauth_request SET code_hash = $2 WHERE id = $1 AND user_id IS NOT NULL`,
		requestID, db.HashString(code),
	); err != nil {
		return fmt.Errorf("save mcp oauth code query error: %w", err)
	}

	return nil
}

// GetRequestByCode returns the approved request an authorization code belongs to
func (s *Service) GetRequestByCode(ctx context.Context, code string) (*thunderdome.MCPOAuthRequest, error) {
	return scanRequest(s.DB.QueryRowContext(ctx,
		`SELECT `+requestColumns+` FROM thunderdome.mcp_oauth_request
			WHERE code_hash = $1 AND user_id IS NOT NULL AND expire_date > NOW()`,
		db.HashString(code),
	))
}

func insertTokens(ctx context.Context, tx *sql.Tx, grantID string, accessTokenID string, refreshToken string) error {
	now := time.Now()
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.mcp_oauth_token (hash, grant_id, kind, expire_date)
			VALUES ($2, $1, 'access', $3), ($4, $1, 'refresh', $5)`,
		grantID, db.HashString(accessTokenID), now.Add(thunderdome.MCPOAuthAccessTokenTTL),
		db.HashString(refreshToken), now.Add(thunderdome.MCPOAuthRefreshTokenTTL),
	); err != nil {
		return fmt.Errorf("insert mcp oauth tokens query error: %w", err)
	}

	return nil
}

// CreateGrant uses up an approved request, connecting the app and storing its first tokens
func (s *Service) CreateGrant(ctx context.Context, requestID string, accessTokenID string, refreshToken string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("create mcp oauth grant begin error: %w", err)
	}
	defer tx.Rollback()

	var grantID string
	// deleting the request first means a code can only be exchanged once
	err = tx.QueryRowContext(ctx,
		`WITH r AS (
			DELETE FROM thunderdome.mcp_oauth_request
				WHERE id = $1 AND user_id IS NOT NULL AND expire_date > NOW()
				RETURNING user_id, client_id, client_name, redirect_uri, sso_organization_id
		)
		INSERT INTO thunderdome.mcp_oauth_grant (user_id, client_id, client_name, redirect_uri, sso_organization_id)
			SELECT user_id, client_id, client_name, redirect_uri, sso_organization_id FROM r RETURNING id`,
		requestID,
	).Scan(&grantID)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrMCPOAuthNotFound
	} else if err != nil {
		return fmt.Errorf("create mcp oauth grant query error: %w", err)
	}
	if err := markClientUsed(ctx, tx, grantID); err != nil {
		return err
	}
	if err := insertTokens(ctx, tx, grantID, accessTokenID, refreshToken); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("create mcp oauth grant commit error: %w", err)
	}

	return nil
}

// usableGrantSQL is true of a grant g of user u that may still be used
func (s *Service) usableGrantSQL() string {
	return `COALESCE(u.disabled, FALSE) = FALSE AND NOT ` +
		db.SSOBlockedSQL(s.OrgSSOEnabled, "u.id", "u.email", "g.sso_organization_id")
}

// GetRefreshGrant returns the connection of a refresh token. One that was already used ends the connection, as either
// the app or someone else holds a copy.
func (s *Service) GetRefreshGrant(ctx context.Context, refreshToken string) (*thunderdome.MCPOAuthGrant, error) {
	g := &thunderdome.MCPOAuthGrant{}
	var used bool
	err := s.DB.QueryRowContext(ctx,
		`SELECT g.id, g.user_id, g.client_id, t.used_date IS NOT NULL
			FROM thunderdome.mcp_oauth_token t
			JOIN thunderdome.mcp_oauth_grant g ON g.id = t.grant_id
			JOIN thunderdome.users u ON u.id = g.user_id
			WHERE t.hash = $1 AND t.kind = 'refresh' AND t.expire_date > NOW() AND `+s.usableGrantSQL(),
		db.HashString(refreshToken),
	).Scan(&g.ID, &g.UserID, &g.ClientID, &used)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrMCPOAuthNotFound
	} else if err != nil {
		return nil, fmt.Errorf("get mcp oauth refresh grant query error: %w", err)
	}
	if used {
		if err := s.RevokeGrant(ctx, g.ID, g.ClientID); err != nil {
			return nil, err
		}
		return nil, thunderdome.ErrMCPOAuthNotFound
	}

	return g, nil
}

// RotateTokens uses up a refresh token and stores those that replace it
func (s *Service) RotateTokens(
	ctx context.Context, refreshToken string, accessTokenID string, newRefreshToken string,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("rotate mcp oauth tokens begin error: %w", err)
	}
	defer tx.Rollback()

	var grantID string
	err = tx.QueryRowContext(ctx,
		`UPDATE thunderdome.mcp_oauth_token SET used_date = NOW()
			WHERE hash = $1 AND kind = 'refresh' AND used_date IS NULL AND expire_date > NOW()
			RETURNING grant_id`,
		db.HashString(refreshToken),
	).Scan(&grantID)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrMCPOAuthNotFound
	} else if err != nil {
		return fmt.Errorf("use mcp oauth refresh token query error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.mcp_oauth_grant SET last_used_date = NOW() WHERE id = $1`, grantID,
	); err != nil {
		return fmt.Errorf("update mcp oauth grant query error: %w", err)
	}
	if err := markClientUsed(ctx, tx, grantID); err != nil {
		return err
	}
	if err := insertTokens(ctx, tx, grantID, accessTokenID, newRefreshToken); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("rotate mcp oauth tokens commit error: %w", err)
	}

	return nil
}

// GetAccessTokenUser returns the person an access token acts for
func (s *Service) GetAccessTokenUser(ctx context.Context, accessTokenID string, userID string) (*thunderdome.User, error) {
	user := &thunderdome.User{}
	var stale bool
	err := s.DB.QueryRowContext(ctx,
		`SELECT u.id, u.name, u.email, u.type, u.verified, COALESCE(g.sso_organization_id::text, ''),
				`+db.StaleActivitySQL("u.last_active")+`
			FROM thunderdome.mcp_oauth_token t
			JOIN thunderdome.mcp_oauth_grant g ON g.id = t.grant_id
			JOIN thunderdome.users u ON u.id = g.user_id
			WHERE t.hash = $1 AND t.kind = 'access' AND t.expire_date > NOW() AND g.user_id::text = $2
				AND `+s.usableGrantSQL(),
		db.HashString(accessTokenID), userID,
	).Scan(&user.ID, &user.Name, &user.Email, &user.Type, &user.Verified, &user.SSOOrganizationID, &stale)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrMCPOAuthNotFound
	} else if err != nil {
		return nil, fmt.Errorf("get mcp oauth access token user query error: %w", err)
	}
	user.GravatarHash = db.CreateGravatarHash(user.Email)

	// a minute is close enough for "last used", and saves a write on every call
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.mcp_oauth_grant g SET last_used_date = NOW()
			FROM thunderdome.mcp_oauth_token t
			WHERE t.grant_id = g.id AND t.hash = $1 AND g.last_used_date < NOW() - INTERVAL '1 minute'`,
		db.HashString(accessTokenID),
	); err != nil {
		return nil, fmt.Errorf("update mcp oauth grant last used query error: %w", err)
	}
	if stale {
		db.RecordUserActivity(ctx, s.DB, s.Logger, user.ID)
	}

	return user, nil
}

// RevokeGrant ends an app's connection, and so all of its tokens
func (s *Service) RevokeGrant(ctx context.Context, grantID string, clientID string) error {
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.mcp_oauth_grant WHERE id = $1 AND client_id = $2`, grantID, clientID,
	); err != nil {
		return fmt.Errorf("revoke mcp oauth grant query error: %w", err)
	}

	return nil
}

// RevokeAccessToken ends one access token of the client
func (s *Service) RevokeAccessToken(ctx context.Context, accessTokenID string, clientID string) error {
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.mcp_oauth_token t USING thunderdome.mcp_oauth_grant g
			WHERE g.id = t.grant_id AND t.hash = $1 AND t.kind = 'access' AND g.client_id = $2`,
		db.HashString(accessTokenID), clientID,
	); err != nil {
		return fmt.Errorf("revoke mcp oauth access token query error: %w", err)
	}

	return nil
}

// ListConnections returns the apps a person has connected, the newest first
func (s *Service) ListConnections(ctx context.Context, userID string) ([]*thunderdome.MCPOAuthConnection, error) {
	// one that has run out is only deleted later, and isn't a connection anymore
	rows, err := s.DB.QueryContext(ctx,
		`SELECT g.id, g.client_name, g.redirect_uri, g.created_date, g.last_used_date
			FROM thunderdome.mcp_oauth_grant g
			WHERE g.user_id = $1 AND EXISTS (
				SELECT 1 FROM thunderdome.mcp_oauth_token t WHERE t.grant_id = g.id AND t.expire_date > NOW()
			)
			ORDER BY g.created_date DESC, g.id`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list mcp oauth connections query error: %w", err)
	}
	defer rows.Close()

	connections := make([]*thunderdome.MCPOAuthConnection, 0)
	for rows.Next() {
		c := &thunderdome.MCPOAuthConnection{}
		if err := rows.Scan(&c.ID, &c.ClientName, &c.RedirectURI, &c.CreatedDate, &c.LastUsedDate); err != nil {
			return nil, fmt.Errorf("list mcp oauth connections scan error: %w", err)
		}
		connections = append(connections, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list mcp oauth connections rows error: %w", err)
	}

	return connections, nil
}

// Disconnect ends one of a person's connections, and so all of its tokens
func (s *Service) Disconnect(ctx context.Context, userID string, connectionID string) error {
	res, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.mcp_oauth_grant WHERE id = $1 AND user_id = $2`, connectionID, userID,
	)
	if err != nil {
		return fmt.Errorf("disconnect mcp oauth app query error: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("disconnect mcp oauth app rows error: %w", err)
	} else if n == 0 {
		return thunderdome.ErrMCPOAuthNotFound
	}

	return nil
}
