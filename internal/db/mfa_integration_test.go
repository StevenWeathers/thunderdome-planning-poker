package db_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/auth"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestMFAAttemptLimit(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &auth.Service{DB: d.DB, Logger: d.Logger, AESHashkey: "test-key"}
	const secret = "JBSWY3DPEHPK3PXP"

	mfaUser := func(t *testing.T, email string) string {
		t.Helper()
		userID := insertAccount(t, d, email)
		require.NoError(t, svc.MFASetupValidate(ctx, userID, secret, code(t, secret)))
		return userID
	}
	pending := func(t *testing.T, userID string) string {
		t.Helper()
		sessionID, err := svc.CreateSession(ctx, userID, false)
		require.NoError(t, err)
		return sessionID
	}
	lifetime := func(t *testing.T, sessionID string) time.Duration {
		t.Helper()
		var seconds float64
		require.NoError(t, d.DB.QueryRow(
			`SELECT EXTRACT(EPOCH FROM expire_date - NOW()) FROM thunderdome.user_session WHERE session_id = $1`,
			sessionID).Scan(&seconds))
		return time.Duration(seconds) * time.Second
	}
	expireLockout := func(t *testing.T, userID string) {
		t.Helper()
		_, err := d.DB.Exec(
			`UPDATE thunderdome.user_mfa SET locked_until = NOW() - INTERVAL '1 second' WHERE user_id = $1`, userID)
		require.NoError(t, err)
	}
	guess := func(sessionID string) error {
		return svc.MFATokenValidate(ctx, sessionID, "not-a-code")
	}

	t.Run("pending session is short lived until the passcode is entered", func(t *testing.T) {
		sessionID := pending(t, mfaUser(t, "lifetime@example.com"))
		assert.InDelta(t, 5*time.Minute, lifetime(t, sessionID), float64(10*time.Second))

		require.NoError(t, svc.MFATokenValidate(ctx, sessionID, code(t, secret)))
		assert.InDelta(t, 7*24*time.Hour, lifetime(t, sessionID), float64(10*time.Second))
	})

	t.Run("fifth wrong passcode locks out, even after logging in again", func(t *testing.T) {
		userID := mfaUser(t, "lockout@example.com")
		sessionID := pending(t, userID)
		for range 4 {
			assert.EqualError(t, guess(sessionID), "INVALID_AUTHENTICATOR_TOKEN")
		}
		var lockout *thunderdome.MFALockoutError
		require.ErrorAs(t, guess(sessionID), &lockout)
		assert.ErrorIs(t, lockout, thunderdome.ErrMFAAttemptsExceeded)
		assert.Equal(t, "lockout@example.com", lockout.Email)
		assert.Equal(t, "magic", lockout.UserName)
		// the session is gone
		assert.Error(t, svc.MFATokenValidate(ctx, sessionID, code(t, secret)))

		again := pending(t, userID)
		err := svc.MFATokenValidate(ctx, again, code(t, secret))
		assert.ErrorIs(t, err, thunderdome.ErrMFAAttemptsExceeded)
		// only the attempt that started the lockout reports it for emailing
		assert.NotErrorAs(t, err, &lockout)

		expireLockout(t, userID)
		assert.NoError(t, svc.MFATokenValidate(ctx, pending(t, userID), code(t, secret)))
	})

	t.Run("each lockout is longer than the last until a correct passcode", func(t *testing.T) {
		userID := mfaUser(t, "progressive@example.com")
		lockOut := func(t *testing.T) int {
			t.Helper()
			sessionID := pending(t, userID)
			for range 4 {
				assert.EqualError(t, guess(sessionID), "INVALID_AUTHENTICATOR_TOKEN")
			}
			var lockout *thunderdome.MFALockoutError
			require.ErrorAs(t, guess(sessionID), &lockout)
			return lockout.Minutes
		}

		for _, minutes := range []int{15, 60, 240, 1440, 1440} {
			assert.Equal(t, minutes, lockOut(t))
			expireLockout(t, userID)
		}

		require.NoError(t, svc.MFATokenValidate(ctx, pending(t, userID), code(t, secret)))
		assert.Equal(t, 15, lockOut(t))
	})

	t.Run("wrong passcodes don't expire with time", func(t *testing.T) {
		userID := mfaUser(t, "slow@example.com")
		for range 4 {
			assert.EqualError(t, guess(pending(t, userID)), "INVALID_AUTHENTICATOR_TOKEN")
		}
		_, err := d.DB.Exec(`DELETE FROM thunderdome.user_session WHERE user_id = $1`, userID)
		require.NoError(t, err)

		assert.ErrorIs(t, guess(pending(t, userID)), thunderdome.ErrMFAAttemptsExceeded)
	})

	t.Run("correct passcode resets the count", func(t *testing.T) {
		userID := mfaUser(t, "reset@example.com")
		for range 2 {
			sessionID := pending(t, userID)
			for range 4 {
				assert.EqualError(t, guess(sessionID), "INVALID_AUTHENTICATOR_TOKEN")
			}
			assert.NoError(t, svc.MFATokenValidate(ctx, sessionID, code(t, secret)))
		}
	})

	t.Run("concurrent guesses can't exceed the limit", func(t *testing.T) {
		sessionID := pending(t, mfaUser(t, "concurrent@example.com"))

		var wg sync.WaitGroup
		var mu sync.Mutex
		checked := 0
		for range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := guess(sessionID); err != nil && err.Error() == "INVALID_AUTHENTICATOR_TOKEN" {
					mu.Lock()
					defer mu.Unlock()
					checked++
				}
			}()
		}
		wg.Wait()

		assert.LessOrEqual(t, checked, thunderdome.MFAMaxAttempts-1)
	})
}

func code(t *testing.T, secret string) string {
	t.Helper()
	passcode, err := totp.GenerateCode(secret, time.Now())
	require.NoError(t, err)
	return passcode
}
