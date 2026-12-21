package db_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/apikey"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/auth"
	mcpoauthdb "github.com/StevenWeathers/thunderdome-planning-poker/internal/db/mcpoauth"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
)

// activity is a user's last_active and updated_date, as ages so the database's clock is the only one used
func activity(t *testing.T, d *db.Service, userID string) (lastActive time.Duration, updated time.Duration) {
	t.Helper()

	var active, changed float64
	require.NoError(t, d.DB.QueryRow(
		`SELECT EXTRACT(EPOCH FROM NOW() - last_active), EXTRACT(EPOCH FROM NOW() - updated_date)
		FROM thunderdome.users WHERE id = $1`, userID).Scan(&active, &changed))

	return time.Duration(active * float64(time.Second)), time.Duration(changed * float64(time.Second))
}

func lastActiveAgo(t *testing.T, d *db.Service, userID string, ago string) {
	t.Helper()

	_, err := d.DB.Exec(`UPDATE thunderdome.users
		SET last_active = NOW() - $2::interval, updated_date = NOW() - INTERVAL '30 days' WHERE id = $1`, userID, ago)
	require.NoError(t, err)
}

// signedIn is a new registered user with a session and an API key
type signedIn struct {
	userID, sessionID, apiKey string
	auths                     *auth.Service
	keys                      *apikey.Service
}

func newSignedIn(t *testing.T, d *db.Service) signedIn {
	t.Helper()
	ctx := context.Background()
	userID := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type, verified)
		VALUES ('integration', 'active@example.com', 'REGISTERED', TRUE) RETURNING id`)

	auths := &auth.Service{DB: d.DB, Logger: d.Logger}
	sessionID, err := auths.CreateSession(ctx, userID, true)
	require.NoError(t, err)

	keys := &apikey.Service{DB: d.DB, Logger: d.Logger}
	key, err := keys.GenerateAPIKey(ctx, userID, "integration", "")
	require.NoError(t, err)

	return signedIn{userID: userID, sessionID: sessionID, apiKey: key.Key, auths: auths, keys: keys}
}

// signIns is each way of signing the user in, as a function that authenticates once
func signIns(t *testing.T, d *db.Service, in signedIn) map[string]func() error {
	t.Helper()
	ctx := context.Background()

	oauth := &mcpoauthdb.Service{DB: d.DB, Logger: d.Logger}
	clientID := insertID(t, d, `INSERT INTO thunderdome.mcp_oauth_grant (user_id, client_id, client_name, redirect_uri)
		VALUES ($1, 'https://app.example.com/client.json', 'Test App', 'https://app.example.com/callback')
		RETURNING id`, in.userID)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.mcp_oauth_token (hash, grant_id, kind, expire_date)
		VALUES ($1, $2, 'access', NOW() + INTERVAL '1 hour')`, db.HashString("access-token"), clientID)
	require.NoError(t, err)

	return map[string]func() error{
		"a session": func() error {
			_, err := in.auths.GetSessionUserByID(ctx, in.sessionID)
			return err
		},
		"an API key": func() error {
			_, err := in.keys.GetAPIKeyUser(ctx, in.apiKey)
			return err
		},
		"an MCP access token": func() error {
			_, err := oauth.GetAccessTokenUser(ctx, "access-token", in.userID)
			return err
		},
	}
}

func TestSigningInRecordsActivityHourly(t *testing.T) {
	d := testDB(t)
	in := newSignedIn(t, d)
	userID := in.userID

	for name, signIn := range signIns(t, d, in) {
		t.Run(name, func(t *testing.T) {
			lastActiveAgo(t, d, userID, "2 hours")
			require.NoError(t, signIn())
			active, updated := activity(t, d, userID)
			assert.Less(t, active, time.Minute, "activity over an hour old is replaced")
			assert.Greater(t, updated, 29*24*time.Hour, "updated_date is left alone")

			lastActiveAgo(t, d, userID, "30 minutes")
			require.NoError(t, signIn())
			active, _ = activity(t, d, userID)
			assert.Greater(t, active, 29*time.Minute, "recent activity is not written again")
		})
	}
}

type sessionCookies string

func (c sessionCookies) ValidateSessionCookie(http.ResponseWriter, *http.Request) (string, error) {
	return string(c), nil
}

func (c sessionCookies) ValidateUserCookie(http.ResponseWriter, *http.Request) (string, error) {
	return "", nil
}

// The middleware must let a request through whether or not its activity could be recorded
func TestUserOnlyRecordsActivityWithoutFailingTheRequest(t *testing.T) {
	d := testDB(t)
	in := newSignedIn(t, d)
	userID := in.userID

	guard := &access.Guard{
		Options: access.Options{ExternalAPIEnabled: true}, Logger: d.Logger,
		Cookies: sessionCookies(in.sessionID), Sessions: in.auths, APIKeys: in.keys,
	}
	handler := guard.UserOnly(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	serve := func(apiKey string) int {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set(access.APIKeyHeader, apiKey)
		rec := httptest.NewRecorder()
		handler(rec, req)
		return rec.Code
	}
	requests := map[string]string{"a session": "", "an API key": in.apiKey}

	for name, apiKey := range requests {
		t.Run(name+" records activity", func(t *testing.T) {
			lastActiveAgo(t, d, userID, "2 hours")
			assert.Equal(t, http.StatusNoContent, serve(apiKey))
			active, _ := activity(t, d, userID)
			assert.Less(t, active, time.Minute)
		})
	}

	lastActiveAgo(t, d, userID, "2 hours")
	_, err := d.DB.Exec(`CREATE FUNCTION thunderdome.refuse_activity() RETURNS trigger LANGUAGE plpgsql
			AS $$ BEGIN RAISE EXCEPTION 'refused'; END $$;
		CREATE TRIGGER refuse_activity BEFORE UPDATE OF last_active ON thunderdome.users
			FOR EACH ROW EXECUTE FUNCTION thunderdome.refuse_activity()`)
	require.NoError(t, err)

	for name, apiKey := range requests {
		t.Run(name+" is let through when the write fails", func(t *testing.T) {
			assert.Equal(t, http.StatusNoContent, serve(apiKey))
			active, _ := activity(t, d, userID)
			assert.Greater(t, active, time.Hour)
		})
	}
}
