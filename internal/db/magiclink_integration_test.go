package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/auth"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func insertAccount(t *testing.T, d *db.Service, email string) string {
	t.Helper()

	userID := insertID(t, d,
		`INSERT INTO thunderdome.users (name, email, type) VALUES ('magic', $1, 'REGISTERED') RETURNING id`, email)
	_, err := d.DB.Exec(
		`INSERT INTO thunderdome.auth_credential (user_id, email, password) VALUES ($1, $2, 'unused')`, userID, email)
	require.NoError(t, err)

	return userID
}

func TestMagicLinkAuth(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &auth.Service{DB: d.DB, Logger: d.Logger}

	exec := func(t *testing.T, query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	request := func(t *testing.T, email string) *thunderdome.MagicLinkRequest {
		t.Helper()
		r, err := svc.CreateMagicLink(ctx, email, false)
		require.NoError(t, err)
		return r
	}
	assertInvalid := func(t *testing.T, token string) {
		t.Helper()
		_, _, _, err := svc.AuthUserMagicLink(ctx, token)
		assert.ErrorIs(t, err, thunderdome.ErrMagicLinkInvalid)
	}

	t.Run("link logs in once and verifies the email", func(t *testing.T) {
		userID := insertAccount(t, d, "once@example.com")
		r := request(t, " Once@Example.com ")
		require.NotNil(t, r)
		require.NotEmpty(t, r.Token)
		assert.Equal(t, "once@example.com", r.Email)

		user, cred, sessionID, err := svc.AuthUserMagicLink(ctx, r.Token)
		require.NoError(t, err)
		assert.Equal(t, userID, user.ID)
		assert.True(t, user.Verified)
		assert.False(t, cred.MFAEnabled)
		sessionUser, err := svc.GetSessionUserByID(ctx, sessionID)
		require.NoError(t, err)
		assert.True(t, sessionUser.Verified)

		assertInvalid(t, r.Token)
	})

	t.Run("repeat requests are throttled", func(t *testing.T) {
		insertAccount(t, d, "throttle@example.com")
		require.NotNil(t, request(t, "throttle@example.com"))
		assert.Nil(t, request(t, "throttle@example.com"))

		require.NotNil(t, request(t, "nobody-throttle@example.com"))
		assert.Nil(t, request(t, "nobody-throttle@example.com"))
	})

	t.Run("registration link activates an account despite a recent request", func(t *testing.T) {
		require.NotNil(t, request(t, "activate@example.com"))
		userID := insertAccount(t, d, "activate@example.com")

		token, err := svc.CreateRegistrationMagicLink(ctx, userID, "activate@example.com")
		require.NoError(t, err)

		user, _, _, err := svc.AuthUserMagicLink(ctx, token)
		require.NoError(t, err)
		assert.Equal(t, userID, user.ID)
		assert.True(t, user.Verified)
	})

	t.Run("unknown email gets no token", func(t *testing.T) {
		r := request(t, "nobody@example.com")
		require.NotNil(t, r)
		assert.Empty(t, r.Token)
	})

	t.Run("stripped characters resolve to the stored address", func(t *testing.T) {
		insertAccount(t, d, "victim@example.com")
		r := request(t, "Vic!tim@example.com")
		require.NotNil(t, r)
		assert.NotEmpty(t, r.Token)
		// the link must never go to the address as typed
		assert.Equal(t, "victim@example.com", r.Email)
	})

	t.Run("disabled user gets nothing", func(t *testing.T) {
		userID := insertAccount(t, d, "disabled@example.com")
		exec(t, `UPDATE thunderdome.users SET disabled = true WHERE id = $1`, userID)
		assert.Nil(t, request(t, "disabled@example.com"))
	})

	t.Run("expired link is rejected", func(t *testing.T) {
		userID := insertAccount(t, d, "expired@example.com")
		r := request(t, "expired@example.com")
		exec(t, `UPDATE thunderdome.auth_magic_link SET expire_date = NOW() - INTERVAL '1 second' WHERE user_id = $1`, userID)
		assertInvalid(t, r.Token)
	})

	t.Run("link is rejected after the account email changes", func(t *testing.T) {
		userID := insertAccount(t, d, "old@example.com")
		r := request(t, "old@example.com")
		exec(t, `UPDATE thunderdome.auth_credential SET email = 'new@example.com' WHERE user_id = $1`, userID)
		assertInvalid(t, r.Token)
	})

	t.Run("password change revokes pending links", func(t *testing.T) {
		userID := insertAccount(t, d, "password@example.com")
		hash, err := db.HashSaltPassword("old-password")
		require.NoError(t, err)
		exec(t, `UPDATE thunderdome.auth_credential SET password = $2 WHERE user_id = $1`, userID, hash)
		r := request(t, "password@example.com")
		_, _, err = svc.UserUpdatePassword(ctx, userID, "old-password", "new-password")
		require.NoError(t, err)
		assertInvalid(t, r.Token)
	})

	t.Run("MFA user gets a disabled session", func(t *testing.T) {
		userID := insertAccount(t, d, "mfa@example.com")
		exec(t, `UPDATE thunderdome.auth_credential SET mfa_enabled = true WHERE user_id = $1`, userID)
		r := request(t, "mfa@example.com")

		_, cred, sessionID, err := svc.AuthUserMagicLink(ctx, r.Token)
		require.NoError(t, err)
		assert.True(t, cred.MFAEnabled)
		_, err = svc.GetSessionUserByID(ctx, sessionID)
		assert.Error(t, err)
	})
}
