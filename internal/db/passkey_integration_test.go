package db_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/auth"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestPasskeys(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &auth.Service{DB: d.DB, Logger: d.Logger}

	t.Run("a registration challenge works once, for its own user", func(t *testing.T) {
		userID := insertAccount(t, d, "challenge@example.com")
		otherID := insertAccount(t, d, "challenge-other@example.com")
		data := []byte(`{"challenge":"abc"}`)

		token, err := svc.CreatePasskeyChallenge(ctx, userID, data)
		require.NoError(t, err)

		// a failed attempt must not use the challenge up for someone else's
		_, err = svc.ConsumePasskeyChallenge(ctx, token, otherID)
		assert.ErrorIs(t, err, thunderdome.ErrPasskeyInvalid, "another user")

		got, err := svc.ConsumePasskeyChallenge(ctx, token, userID)
		require.NoError(t, err)
		assert.JSONEq(t, string(data), string(got))

		_, err = svc.ConsumePasskeyChallenge(ctx, token, userID)
		assert.ErrorIs(t, err, thunderdome.ErrPasskeyInvalid, "used")
	})

	t.Run("a user has one registration waiting, which expires", func(t *testing.T) {
		userID := insertAccount(t, d, "one-challenge@example.com")

		first, err := svc.CreatePasskeyChallenge(ctx, userID, []byte(`{"challenge":"first"}`))
		require.NoError(t, err)
		second, err := svc.CreatePasskeyChallenge(ctx, userID, []byte(`{"challenge":"second"}`))
		require.NoError(t, err)

		var waiting int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.auth_passkey_challenge WHERE user_id = $1`, userID).Scan(&waiting))
		assert.Equal(t, 1, waiting, "starting again replaces the earlier one")
		_, err = svc.ConsumePasskeyChallenge(ctx, first, userID)
		assert.ErrorIs(t, err, thunderdome.ErrPasskeyInvalid, "replaced")

		_, err = d.DB.Exec(`UPDATE thunderdome.auth_passkey_challenge SET expire_date = NOW() - INTERVAL '1 minute'
			WHERE user_id = $1`, userID)
		require.NoError(t, err)
		_, err = svc.ConsumePasskeyChallenge(ctx, second, userID)
		assert.ErrorIs(t, err, thunderdome.ErrPasskeyInvalid, "expired")
	})

	t.Run("a login challenge is used once, and recorded only until it would expire", func(t *testing.T) {
		require.NoError(t, svc.UsePasskeyLoginChallenge(ctx, "login-challenge"))
		assert.ErrorIs(t, svc.UsePasskeyLoginChallenge(ctx, "login-challenge"), thunderdome.ErrPasskeyInvalid)
		assert.NoError(t, svc.UsePasskeyLoginChallenge(ctx, "another-challenge"))

		var expires time.Time
		require.NoError(t, d.DB.QueryRow(`SELECT expire_date FROM thunderdome.auth_passkey_login_used
			WHERE challenge_hash = $1`, db.HashString("login-challenge")).Scan(&expires))
		assert.WithinDuration(t, time.Now().Add(thunderdome.PasskeyChallengeTTL), expires, time.Minute)

		// expired records are swept by the next use
		_, err := d.DB.Exec(`UPDATE thunderdome.auth_passkey_login_used SET expire_date = NOW() - INTERVAL '1 minute'`)
		require.NoError(t, err)
		require.NoError(t, svc.UsePasskeyLoginChallenge(ctx, "a-third-challenge"))
		var left int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.auth_passkey_login_used`).Scan(&left))
		assert.Equal(t, 1, left)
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

	t.Run("an admin setting the password recovers the account as a reset does", func(t *testing.T) {
		userID := insertAccount(t, d, "admin-reset@example.com")
		other := insertAccount(t, d, "admin-reset-other@example.com")
		_, err := svc.AddUserPasskey(ctx, userID, "Attacker", []byte("admin-reset-cred"), []byte(`{}`))
		require.NoError(t, err)
		_, err = svc.AddUserPasskey(ctx, other, "Theirs", []byte("admin-reset-other-cred"), []byte(`{}`))
		require.NoError(t, err)
		session, err := svc.CreateSession(ctx, userID, true)
		require.NoError(t, err)
		othersSession, err := svc.CreateSession(ctx, other, true)
		require.NoError(t, err)
		_, err = svc.CreatePasskeyChallenge(ctx, userID, []byte(`{}`))
		require.NoError(t, err)

		name, email, err := svc.UserRecoverPassword(ctx, userID, "a-new-Password1")
		require.NoError(t, err)
		assert.Equal(t, "admin-reset@example.com", email)
		assert.NotEmpty(t, name)

		list, err := svc.GetUserPasskeys(ctx, userID)
		require.NoError(t, err)
		assert.Empty(t, list)
		_, err = svc.GetSessionUserByID(ctx, session)
		assert.Error(t, err, "their sessions end")
		var waiting int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.auth_passkey_challenge WHERE user_id = $1`, userID).Scan(&waiting))
		assert.Zero(t, waiting)
		user, _, _, err := svc.AuthUser(ctx, "admin-reset@example.com", "a-new-Password1")
		require.NoError(t, err, "the new password works")
		assert.Equal(t, userID, user.ID)

		list, err = svc.GetUserPasskeys(ctx, other)
		require.NoError(t, err)
		assert.Len(t, list, 1, "another user's passkeys stay")
		_, err = svc.GetSessionUserByID(ctx, othersSession)
		assert.NoError(t, err)

		_, _, err = svc.UserRecoverPassword(ctx, "3b8e2a52-3a53-4d7e-bf5c-0f6c5f0e9a11", "a-new-Password1")
		assert.Error(t, err, "unknown user")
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

func TestPasskeyRegistrationReauth(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &auth.Service{DB: d.DB, Logger: d.Logger, AESHashkey: "test-key"}
	const secret = "JBSWY3DPEHPK3PXP"

	withPassword := func(t *testing.T, email string, password string) string {
		t.Helper()
		userID := insertAccount(t, d, email)
		hash, err := db.HashSaltPassword(password)
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.auth_credential SET password = $2 WHERE user_id = $1`, userID, hash)
		require.NoError(t, err)
		return userID
	}

	t.Run("the password is checked", func(t *testing.T) {
		userID := withPassword(t, "reauth@example.com", "correct-Horse1")

		assert.NoError(t, svc.ReauthPasskeyRegistration(ctx, userID, "correct-Horse1", ""))
		assert.ErrorIs(t, svc.ReauthPasskeyRegistration(ctx, userID, "wrong", ""), thunderdome.ErrPasskeyReauth)
		assert.ErrorIs(t, svc.ReauthPasskeyRegistration(ctx, userID, "", ""), thunderdome.ErrPasskeyReauth)
	})

	t.Run("2FA users also give a passcode, and wrong passwords don't use up attempts", func(t *testing.T) {
		userID := withPassword(t, "reauth-mfa@example.com", "correct-Horse1")
		require.NoError(t, svc.MFASetupValidate(ctx, userID, secret, code(t, secret)))

		assert.NoError(t, svc.ReauthPasskeyRegistration(ctx, userID, "correct-Horse1", code(t, secret)))
		assert.ErrorIs(t, svc.ReauthPasskeyRegistration(ctx, userID, "correct-Horse1", "000000"), thunderdome.ErrPasskeyReauth)
		for range thunderdome.MFAMaxAttempts * 2 {
			assert.ErrorIs(t, svc.ReauthPasskeyRegistration(ctx, userID, "wrong", "000000"), thunderdome.ErrPasskeyReauth)
		}
		assert.NoError(t, svc.ReauthPasskeyRegistration(ctx, userID, "correct-Horse1", code(t, secret)))
	})

	t.Run("passcode guesses lock the user out", func(t *testing.T) {
		userID := withPassword(t, "reauth-lock@example.com", "correct-Horse1")
		require.NoError(t, svc.MFASetupValidate(ctx, userID, secret, code(t, secret)))

		var err error
		for range thunderdome.MFAMaxAttempts {
			err = svc.ReauthPasskeyRegistration(ctx, userID, "correct-Horse1", "000000")
		}
		assert.ErrorIs(t, err, thunderdome.ErrMFAAttemptsExceeded)
		assert.ErrorIs(t, svc.ReauthPasskeyRegistration(ctx, userID, "correct-Horse1", code(t, secret)),
			thunderdome.ErrMFAAttemptsExceeded, "even a right code waits")
	})

	t.Run("an account without a password needs 2FA", func(t *testing.T) {
		userID := withPassword(t, "reauth-nopass@example.com", "")

		assert.ErrorIs(t, svc.ReauthPasskeyRegistration(ctx, userID, "", ""), thunderdome.ErrPasskeyNeedsPassword)

		require.NoError(t, svc.MFASetupValidate(ctx, userID, secret, code(t, secret)))
		assert.NoError(t, svc.ReauthPasskeyRegistration(ctx, userID, "", code(t, secret)))
	})
}
