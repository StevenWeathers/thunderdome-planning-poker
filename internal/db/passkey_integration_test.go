package db_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/auth"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestPasskeys(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &auth.Service{DB: d.DB, Logger: d.Logger}

	t.Run("challenge works once, for its own ceremony and user", func(t *testing.T) {
		userID := insertAccount(t, d, "challenge@example.com")
		otherID := insertAccount(t, d, "challenge-other@example.com")
		data := []byte(`{"challenge":"abc"}`)

		token, err := svc.CreatePasskeyChallenge(ctx, "register", userID, data)
		require.NoError(t, err)

		_, err = svc.ConsumePasskeyChallenge(ctx, token, "login", userID)
		assert.ErrorIs(t, err, thunderdome.ErrPasskeyInvalid, "another ceremony")
		_, err = svc.ConsumePasskeyChallenge(ctx, token, "register", "")
		assert.ErrorIs(t, err, thunderdome.ErrPasskeyInvalid, "no user")

		// a failed attempt must not use the challenge up for someone else's
		_, err = svc.ConsumePasskeyChallenge(ctx, token, "register", otherID)
		assert.ErrorIs(t, err, thunderdome.ErrPasskeyInvalid, "another user")

		got, err := svc.ConsumePasskeyChallenge(ctx, token, "register", userID)
		require.NoError(t, err)
		assert.JSONEq(t, string(data), string(got))

		_, err = svc.ConsumePasskeyChallenge(ctx, token, "register", userID)
		assert.ErrorIs(t, err, thunderdome.ErrPasskeyInvalid, "used")
	})

	t.Run("login challenge has no user and expires", func(t *testing.T) {
		token, err := svc.CreatePasskeyChallenge(ctx, "login", "", []byte(`{}`))
		require.NoError(t, err)
		_, err = d.DB.Exec(
			`UPDATE thunderdome.auth_passkey_challenge SET expire_date = NOW() - INTERVAL '1 minute'`)
		require.NoError(t, err)

		_, err = svc.ConsumePasskeyChallenge(ctx, token, "login", "")
		assert.ErrorIs(t, err, thunderdome.ErrPasskeyInvalid)
	})

	t.Run("passkeys are added, listed and deleted by their owner", func(t *testing.T) {
		userID := insertAccount(t, d, "keys@example.com")
		otherID := insertAccount(t, d, "keys-other@example.com")

		added, err := svc.AddUserPasskey(ctx, userID, "Laptop", []byte("cred-1"), []byte(`{"id":"1"}`))
		require.NoError(t, err)
		assert.NotEmpty(t, added.ID)

		_, err = svc.AddUserPasskey(ctx, otherID, "Copy", []byte("cred-1"), []byte(`{"id":"1"}`))
		assert.ErrorIs(t, err, thunderdome.ErrPasskeyExists)

		list, err := svc.GetUserPasskeys(ctx, userID)
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Equal(t, "Laptop", list[0].Name)
		assert.Nil(t, list[0].LastUsedDate)
		assert.JSONEq(t, `{"id":"1"}`, string(list[0].Credential))

		other, err := svc.GetUserPasskeys(ctx, otherID)
		require.NoError(t, err)
		assert.Empty(t, other)

		assert.ErrorIs(t, svc.DeleteUserPasskey(ctx, otherID, added.ID), thunderdome.ErrPasskeyNotFound)
		require.NoError(t, svc.DeleteUserPasskey(ctx, userID, added.ID))
		assert.ErrorIs(t, svc.DeleteUserPasskey(ctx, userID, added.ID), thunderdome.ErrPasskeyNotFound)
	})

	t.Run("a user can only register so many", func(t *testing.T) {
		userID := insertAccount(t, d, "limit@example.com")
		for i := range thunderdome.MaxUserPasskeys {
			_, err := svc.AddUserPasskey(ctx, userID, "Key", []byte(fmt.Sprintf("limit-%d", i)), []byte(`{}`))
			require.NoError(t, err)
		}

		_, err := svc.AddUserPasskey(ctx, userID, "One more", []byte("limit-over"), []byte(`{}`))
		assert.ErrorIs(t, err, thunderdome.ErrPasskeyLimit)
	})

	t.Run("login creates an enabled session even with MFA and saves the credential", func(t *testing.T) {
		userID := insertAccount(t, d, "login@example.com")
		_, err := d.DB.Exec(`UPDATE thunderdome.auth_credential SET mfa_enabled = true WHERE user_id = $1`, userID)
		require.NoError(t, err)
		_, err = svc.AddUserPasskey(ctx, userID, "Phone", []byte("login-cred"), []byte(`{"signCount":0}`))
		require.NoError(t, err)

		user, _, sessionID, err := svc.AuthUserPasskey(ctx, userID, []byte("login-cred"), []byte(`{"signCount":5}`))
		require.NoError(t, err)
		assert.Equal(t, userID, user.ID)
		sessionUser, err := svc.GetSessionUserByID(ctx, sessionID)
		require.NoError(t, err)
		assert.Equal(t, userID, sessionUser.ID)

		list, err := svc.GetUserPasskeys(ctx, userID)
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.JSONEq(t, `{"signCount":5}`, string(list[0].Credential))
		assert.NotNil(t, list[0].LastUsedDate)
	})

	t.Run("login is refused for a disabled user or an unknown passkey", func(t *testing.T) {
		userID := insertAccount(t, d, "disabled-key@example.com")
		_, err := svc.AddUserPasskey(ctx, userID, "Key", []byte("disabled-cred"), []byte(`{}`))
		require.NoError(t, err)

		_, _, _, err = svc.AuthUserPasskey(ctx, userID, []byte("someone-elses"), []byte(`{}`))
		assert.ErrorIs(t, err, thunderdome.ErrPasskeyInvalid)

		_, err = d.DB.Exec(`UPDATE thunderdome.users SET disabled = true WHERE id = $1`, userID)
		require.NoError(t, err)
		_, _, _, err = svc.AuthUserPasskey(ctx, userID, []byte("disabled-cred"), []byte(`{}`))
		assert.ErrorIs(t, err, thunderdome.ErrPasskeyInvalid)
	})

	t.Run("passkeys go with their user", func(t *testing.T) {
		userID := insertAccount(t, d, "gone@example.com")
		_, err := svc.AddUserPasskey(ctx, userID, "Key", []byte("gone-cred"), []byte(`{}`))
		require.NoError(t, err)

		_, err = d.DB.Exec(`DELETE FROM thunderdome.users WHERE id = $1`, userID)
		require.NoError(t, err)

		var count int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.auth_passkey WHERE credential_id = 'gone-cred'`).Scan(&count))
		assert.Zero(t, count)
	})
}

func TestPasskeyAccountSafety(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &auth.Service{DB: d.DB, Logger: d.Logger}

	t.Run("a password reset removes the passkeys", func(t *testing.T) {
		userID := insertAccount(t, d, "reset-keys@example.com")
		_, err := svc.AddUserPasskey(ctx, userID, "Attacker", []byte("reset-cred"), []byte(`{}`))
		require.NoError(t, err)

		resetID, _, err := svc.UserResetRequest(ctx, "reset-keys@example.com")
		require.NoError(t, err)
		_, _, err = svc.UserResetPassword(ctx, resetID, "a-new-Password1")
		require.NoError(t, err)

		list, err := svc.GetUserPasskeys(ctx, userID)
		require.NoError(t, err)
		assert.Empty(t, list)
	})

	t.Run("a user without an email account has no passkey access", func(t *testing.T) {
		userID := insertID(t, d,
			`INSERT INTO thunderdome.users (name, email, type) VALUES ('google', 'google-key@example.com', 'REGISTERED') RETURNING id`)
		_, err := svc.AddUserPasskey(ctx, userID, "Key", []byte("google-cred"), []byte(`{}`))
		require.NoError(t, err)

		_, _, _, err = svc.AuthUserPasskey(ctx, userID, []byte("google-cred"), []byte(`{}`))
		assert.ErrorIs(t, err, thunderdome.ErrPasskeyInvalid)

		has, err := svc.HasPasskeyAccount(ctx, userID)
		require.NoError(t, err)
		assert.False(t, has)
		has, err = svc.HasPasskeyAccount(ctx, insertAccount(t, d, "has-account@example.com"))
		require.NoError(t, err)
		assert.True(t, has)
	})

	t.Run("only so many ceremonies can be waiting", func(t *testing.T) {
		_, err := d.DB.Exec(`DELETE FROM thunderdome.auth_passkey_challenge`)
		require.NoError(t, err)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.auth_passkey_challenge (token_hash, kind, session_data)
			SELECT 'fill-' || g, 'login', '{}' FROM generate_series(1, $1) g`, thunderdome.MaxPendingPasskeyChallenges)
		require.NoError(t, err)

		_, err = svc.CreatePasskeyChallenge(ctx, "login", "", []byte(`{}`))
		assert.ErrorIs(t, err, thunderdome.ErrPasskeyBusy)

		// room is made as they expire
		_, err = d.DB.Exec(`UPDATE thunderdome.auth_passkey_challenge SET expire_date = NOW() - INTERVAL '1 minute'`)
		require.NoError(t, err)
		_, err = svc.CreatePasskeyChallenge(ctx, "login", "", []byte(`{}`))
		assert.NoError(t, err)
	})
}

func TestDeleteUserSessionsExcept(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &auth.Service{DB: d.DB, Logger: d.Logger}
	userID := insertAccount(t, d, "sessions@example.com")
	other := insertAccount(t, d, "sessions-other@example.com")

	keep, err := svc.CreateSession(ctx, userID, true)
	require.NoError(t, err)
	gone, err := svc.CreateSession(ctx, userID, true)
	require.NoError(t, err)
	othersSession, err := svc.CreateSession(ctx, other, true)
	require.NoError(t, err)

	require.NoError(t, svc.DeleteUserSessionsExcept(ctx, userID, keep))
	_, err = svc.GetSessionUserByID(ctx, keep)
	assert.NoError(t, err)
	_, err = svc.GetSessionUserByID(ctx, gone)
	assert.Error(t, err)
	_, err = svc.GetSessionUserByID(ctx, othersSession)
	assert.NoError(t, err, "another user's session stays")

	require.NoError(t, svc.DeleteUserSessionsExcept(ctx, userID, ""))
	_, err = svc.GetSessionUserByID(ctx, keep)
	assert.Error(t, err)
}
