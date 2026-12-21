package apikey

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"go.uber.org/zap"
)

// Service represents the User API key database service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
	// OrgSSOEnabled applies organizations' requirements to sign in through their SSO
	OrgSSOEnabled bool
}

// GenerateAPIKey generates a new API key for a User. ssoOrgID is the organization whose SSO the session or key
// making it came through, empty for none: the key carries it, so it works where that SSO is required and ends with
// it.
func (d *Service) GenerateAPIKey(ctx context.Context, userID string, keyName string, ssoOrgID string) (*thunderdome.APIKey, error) {
	apiPrefix, prefixErr := db.RandomString(8)
	if prefixErr != nil {
		return nil, fmt.Errorf("error generating api prefix: %v", prefixErr)
	}

	apiSecret, secretErr := db.RandomString(32)
	if secretErr != nil {
		return nil, fmt.Errorf("error generating api secret: %v", secretErr)
	}

	rawKey := apiPrefix + "." + apiSecret
	hashedKey := db.HashString(rawKey)
	keyID := apiPrefix + "." + hashedKey

	apiKey := &thunderdome.APIKey{
		ID:          keyID,
		Name:        keyName,
		Key:         rawKey,
		UserID:      userID,
		Prefix:      apiPrefix,
		Active:      true,
		CreatedDate: time.Now(),
	}

	err := d.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.api_key (id, name, user_id, sso_organization_id)
			VALUES ($1, $2, $3, NULLIF($4, '')::uuid) RETURNING created_date;`,
		keyID,
		keyName,
		userID,
		ssoOrgID,
	).Scan(&apiKey.CreatedDate)
	if err != nil {
		return nil, fmt.Errorf("error creating api key: %v", err)
	}

	return apiKey, nil
}

// GetUserAPIKeys gets a list of api keys for a user
func (d *Service) GetUserAPIKeys(ctx context.Context, userID string) ([]*thunderdome.APIKey, error) {
	var keys = make([]*thunderdome.APIKey, 0)
	rows, err := d.DB.QueryContext(ctx,
		"SELECT id, name, user_id, active, created_date, updated_date FROM thunderdome.api_key WHERE user_id = $1 ORDER BY created_date",
		userID,
	)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var ak thunderdome.APIKey
			var key string

			if err := rows.Scan(
				&key,
				&ak.Name,
				&ak.UserID,
				&ak.Active,
				&ak.CreatedDate,
				&ak.UpdatedDate,
			); err != nil {
				d.Logger.Ctx(ctx).Error("GetUserAPIKeys scan error", zap.Error(err))
			} else {
				splitKey := strings.Split(key, ".")
				ak.Prefix = splitKey[0]
				ak.ID = key
				keys = append(keys, &ak)
			}
		}
	}

	return keys, err
}

// UpdateUserAPIKey updates a user api key (active column only)
func (d *Service) UpdateUserAPIKey(ctx context.Context, userID string, keyID string, active bool) ([]*thunderdome.APIKey, error) {
	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.api_key SET active = $3, updated_date = NOW() WHERE id = $1 AND user_id = $2;`,
		keyID, userID, active); err != nil {
		return nil, fmt.Errorf("error updating api key: %v", err)
	}

	keys, keysErr := d.GetUserAPIKeys(ctx, userID)
	if keysErr != nil {
		return nil, fmt.Errorf("error getting users api keys: %v", keysErr)
	}

	return keys, nil
}

// DeleteUserAPIKey removes a users api key
func (d *Service) DeleteUserAPIKey(ctx context.Context, userID string, keyID string) ([]*thunderdome.APIKey, error) {
	if _, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.api_key WHERE id = $1 AND user_id = $2;`,
		keyID, userID); err != nil {
		return nil, fmt.Errorf("error deleting api key: %v", err)
	}

	keys, keysErr := d.GetUserAPIKeys(ctx, userID)
	if keysErr != nil {
		return nil, fmt.Errorf("error getting users api keys: %v", keysErr)
	}

	return keys, nil
}

// GetAPIKeyUser checks to see if the API key exists and returns the User
func (d *Service) GetAPIKeyUser(ctx context.Context, apiKey string) (*thunderdome.User, error) {
	user := &thunderdome.User{}
	var stale bool

	splitKey := strings.Split(apiKey, ".")
	hashedKey := db.HashString(apiKey)
	keyID := splitKey[0] + "." + hashedKey

	err := d.DB.QueryRowContext(ctx, `
		SELECT u.id, u.name, u.email, u.type, u.avatar, u.verified, u.notifications_enabled, COALESCE(u.country, ''), COALESCE(u.locale, ''), COALESCE(u.company, ''), COALESCE(u.job_title, ''), u.created_date, u.updated_date, u.last_active,
			COALESCE(ak.sso_organization_id::text, ''),
			`+db.StaleActivitySQL("u.last_active")+`
		FROM thunderdome.api_key ak
		JOIN thunderdome.users u ON u.id = ak.user_id
		WHERE ak.id = $1 AND ak.active = true AND COALESCE(u.disabled, FALSE) = FALSE
			AND NOT `+db.SSOBlockedSQL(d.OrgSSOEnabled, "u.id", "u.email", "ak.sso_organization_id"),
		keyID,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Type,
		&user.Avatar,
		&user.Verified,
		&user.NotificationsEnabled,
		&user.Country,
		&user.Locale,
		&user.Company,
		&user.JobTitle,
		&user.CreatedDate,
		&user.UpdatedDate,
		&user.LastActive,
		&user.SSOOrganizationID,
		&stale)
	if err != nil {
		return nil, fmt.Errorf("active API Key match not found: %v", err)
	}

	user.GravatarHash = db.CreateGravatarHash(user.Email)
	if stale {
		db.RecordUserActivity(ctx, d.DB, d.Logger, user.ID)
	}

	return user, nil
}

// GetAPIKeys gets a list of api keys
func (d *Service) GetAPIKeys(ctx context.Context, limit int, offset int) []*thunderdome.UserAPIKey {
	var keys = make([]*thunderdome.UserAPIKey, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT apk.id, apk.name, u.id, u.name, u.email, apk.active, apk.created_date, apk.updated_date
		FROM thunderdome.api_key apk
		LEFT JOIN thunderdome.users u ON apk.user_id = u.id
		ORDER BY apk.created_date
		LIMIT $1
		OFFSET $2;`,
		limit,
		offset,
	)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var ak thunderdome.UserAPIKey
			var key string

			if err := rows.Scan(
				&key,
				&ak.Name,
				&ak.UserID,
				&ak.UserName,
				&ak.UserEmail,
				&ak.Active,
				&ak.CreatedDate,
				&ak.UpdatedDate,
			); err != nil {
				d.Logger.Ctx(ctx).Error("apikeys_list scan error", zap.Error(err))
			} else {
				splitKey := strings.Split(key, ".")
				ak.Prefix = splitKey[0]
				ak.ID = key
				keys = append(keys, &ak)
			}
		}
	} else {
		d.Logger.Ctx(ctx).Error("apikeys_list query error", zap.Error(err))
	}

	return keys
}
