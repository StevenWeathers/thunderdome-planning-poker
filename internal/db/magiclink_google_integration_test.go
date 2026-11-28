package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/auth"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestMagicLinkGoogleUsers(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &auth.Service{DB: d.DB, Logger: d.Logger}

	googleUser := func(t *testing.T, email string) string {
		t.Helper()
		user, _, err := svc.OauthAuthUser(ctx, "google", "sub-"+email, email, true, "google", "")
		require.NoError(t, err)
		return user.ID
	}
	request := func(t *testing.T, email string, includeGoogle bool) *thunderdome.MagicLinkRequest {
		t.Helper()
		r, err := svc.CreateMagicLink(ctx, email, includeGoogle)
		require.NoError(t, err)
		require.NotNil(t, r)
		return r
	}
	resetThrottle := func(t *testing.T) {
		t.Helper()
		_, err := d.DB.Exec(`DELETE FROM thunderdome.auth_magic_link`)
		require.NoError(t, err)
	}
	login := func(t *testing.T, token string) string {
		t.Helper()
		user, _, sessionID, err := svc.AuthUserMagicLink(ctx, token)
		require.NoError(t, err)
		_, err = svc.GetSessionUserByID(ctx, sessionID)
		require.NoError(t, err)
		return user.ID
	}

	t.Run("link reaches the existing Google account, repeatedly", func(t *testing.T) {
		userID := googleUser(t, "Only@example.com")

		r := request(t, "only@example.com", true)
		assert.Equal(t, "only@example.com", r.Email)
		assert.Equal(t, userID, login(t, r.Token))
		assert.Equal(t, userID, login(t, request(t, "only@example.com", true).Token))

		// Google sign in still reaches it if links stop being required
		assert.Equal(t, userID, googleUser(t, "Only@example.com"))
		// the empty password it was given can't be used, password login requires 6 characters
		var credentials int
		require.NoError(t, d.DB.QueryRow(
			`SELECT count(*) FROM thunderdome.auth_credential WHERE user_id = $1`, userID).Scan(&credentials))
		assert.Equal(t, 1, credentials)
	})

	t.Run("Google users are separate unless included", func(t *testing.T) {
		googleUser(t, "separate@example.com")

		assert.Empty(t, request(t, "separate@example.com", false).Token)
	})

	t.Run("address keeps the characters Google stores", func(t *testing.T) {
		userID := googleUser(t, "o'brien@example.com")
		other := insertAccount(t, d, "obrien@example.com")

		r := request(t, "O'Brien@example.com", true)
		assert.Equal(t, "o'brien@example.com", r.Email)
		assert.Equal(t, userID, login(t, r.Token))

		resetThrottle(t)
		r = request(t, "obrien@example.com", true)
		assert.Equal(t, other, login(t, r.Token))
	})

	t.Run("email account takes precedence over a Google account", func(t *testing.T) {
		googleUser(t, "both@example.com")
		userID := insertAccount(t, d, "both@example.com")

		assert.Equal(t, userID, login(t, request(t, "both@example.com", true).Token))
	})

	t.Run("unverified Google email is not matched", func(t *testing.T) {
		_, _, err := svc.OauthAuthUser(ctx, "google", "sub-unverified", "unverified@example.com", false, "google", "")
		require.NoError(t, err)

		assert.Empty(t, request(t, "unverified@example.com", true).Token)
		exists, err := svc.HasGoogleAccount(ctx, "unverified@example.com")
		require.NoError(t, err)
		assert.False(t, exists)
	})
}
