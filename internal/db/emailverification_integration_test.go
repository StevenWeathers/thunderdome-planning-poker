package db_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/auth"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const verifyTestPassword = "secret123"

// verifyFixture is a database with the auth service, and helpers to make accounts at chosen times
type verifyFixture struct {
	t   *testing.T
	d   *db.Service
	svc *auth.Service
	ctx context.Context
	n   int
}

func newVerifyFixture(t *testing.T) *verifyFixture {
	t.Helper()
	d := testDB(t)

	return &verifyFixture{t: t, d: d, svc: &auth.Service{DB: d.DB, Logger: d.Logger}, ctx: context.Background()}
}

func (f *verifyFixture) exec(query string, args ...any) {
	f.t.Helper()
	_, err := f.d.DB.Exec(query, args...)
	require.NoError(f.t, err)
}

func (f *verifyFixture) reconcile(required bool) {
	f.t.Helper()
	f.svc.RequireVerifiedEmail = required
	require.NoError(f.t, f.svc.ReconcileEmailVerificationPolicy(f.ctx))
}

// neverRequired puts the database back to before the setting was ever turned on, which the server never does
func (f *verifyFixture) neverRequired() {
	f.t.Helper()
	f.exec(`UPDATE thunderdome.auth_policy SET verified_email_enforced_since = NULL`)
	f.svc.RequireVerifiedEmail = false
}

// since is when requiring verified emails was first turned on, nil when it never was
func (f *verifyFixture) since() *time.Time {
	f.t.Helper()
	var since sql.NullTime
	require.NoError(f.t, f.d.DB.QueryRow(
		`SELECT verified_email_enforced_since FROM thunderdome.auth_policy`).Scan(&since))
	if !since.Valid {
		return nil
	}

	return &since.Time
}

// account makes a password account whose credentials were made at the given time
func (f *verifyFixture) account(verified bool, createdDate time.Time) (userID string, email string) {
	f.t.Helper()
	f.n++
	email = fmt.Sprintf("user%d@example.com", f.n)
	hash, err := db.HashSaltPassword(verifyTestPassword)
	require.NoError(f.t, err)

	userID = insertID(f.t, f.d,
		`INSERT INTO thunderdome.users (name, email, type, verified) VALUES ('verify', $1, 'REGISTERED', $2) RETURNING id`,
		email, verified)
	f.exec(`INSERT INTO thunderdome.auth_credential (user_id, email, password, verified, created_date)
		VALUES ($1, $2, $3, $4, $5)`, userID, email, hash, verified, createdDate)

	return userID, email
}

// accountNow makes a password account whose credentials are dated by the database clock, as registering does. The
// policy is dated by it too, so this is the one to use to compare against it, as the test host's clock may differ.
func (f *verifyFixture) accountNow(verified bool) (userID string, email string) {
	f.t.Helper()
	userID, email = f.account(verified, time.Now())
	f.exec(`UPDATE thunderdome.auth_credential SET created_date = NOW() WHERE user_id = $1`, userID)

	return userID, email
}

func (f *verifyFixture) sessions(userID string) int {
	f.t.Helper()
	var n int
	require.NoError(f.t, f.d.DB.QueryRow(
		`SELECT count(*) FROM thunderdome.user_session WHERE user_id = $1`, userID).Scan(&n))

	return n
}

func (f *verifyFixture) verifyRows(userID string) int {
	f.t.Helper()
	var n int
	require.NoError(f.t, f.d.DB.QueryRow(
		`SELECT count(*) FROM thunderdome.user_verify WHERE user_id = $1`, userID).Scan(&n))

	return n
}

func (f *verifyFixture) flags(userID string) (userVerified bool, credentialVerified bool) {
	f.t.Helper()
	require.NoError(f.t, f.d.DB.QueryRow(
		`SELECT u.verified, c.verified FROM thunderdome.users u
			JOIN thunderdome.auth_credential c ON c.user_id = u.id WHERE u.id = $1`, userID,
	).Scan(&userVerified, &credentialVerified))

	return userVerified, credentialVerified
}

func TestEmailVerificationPolicyMigration(t *testing.T) {
	f := newVerifyFixture(t)

	t.Run("starts with one row and enforcement off", func(t *testing.T) {
		var rows int
		require.NoError(t, f.d.DB.QueryRow(`SELECT count(*) FROM thunderdome.auth_policy`).Scan(&rows))

		assert.Equal(t, 1, rows)
		assert.Nil(t, f.since(), "an upgrade must not change who can sign in")
	})

	t.Run("can't hold a second row", func(t *testing.T) {
		_, err := f.d.DB.Exec(`INSERT INTO thunderdome.auth_policy (id) VALUES (true)`)
		assert.Error(t, err)
		_, err = f.d.DB.Exec(`INSERT INTO thunderdome.auth_policy (id) VALUES (false)`)
		assert.Error(t, err)
	})
}

func TestReconcileEmailVerificationPolicy(t *testing.T) {
	f := newVerifyFixture(t)

	t.Run("turning it on stamps once", func(t *testing.T) {
		f.neverRequired()
		f.reconcile(false)
		require.Nil(t, f.since(), "starting with it off stamps nothing")

		f.reconcile(true)
		first := f.since()
		require.NotNil(t, first)

		time.Sleep(20 * time.Millisecond)
		f.reconcile(true)
		f.reconcile(true)

		require.NotNil(t, f.since())
		assert.True(t, first.Equal(*f.since()), "a restart must not move when it started")
	})

	t.Run("turning it off and on again keeps when it first started", func(t *testing.T) {
		f.reconcile(true)
		first := *f.since()

		f.reconcile(false)
		require.NotNil(t, f.since(), "a server started without it must not clear it for the others")
		assert.True(t, first.Equal(*f.since()))

		time.Sleep(20 * time.Millisecond)
		f.reconcile(true)
		require.NotNil(t, f.since())
		assert.True(t, first.Equal(*f.since()))
	})

	t.Run("servers starting together agree", func(t *testing.T) {
		f.neverRequired()
		f.svc.RequireVerifiedEmail = true

		var wg sync.WaitGroup
		errs := make(chan error, 30)
		for range 30 {
			wg.Go(func() {
				errs <- f.svc.ReconcileEmailVerificationPolicy(f.ctx)
			})
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			require.NoError(t, err)
		}

		stamp := f.since()
		require.NotNil(t, stamp)
		f.reconcile(true)
		assert.True(t, stamp.Equal(*f.since()))

		var rows int
		require.NoError(t, f.d.DB.QueryRow(`SELECT count(*) FROM thunderdome.auth_policy`).Scan(&rows))
		assert.Equal(t, 1, rows)
	})

	t.Run("works when the row is missing", func(t *testing.T) {
		f.exec(`DELETE FROM thunderdome.auth_policy`)

		f.reconcile(true)

		assert.NotNil(t, f.since())
	})
}

func TestAuthUserRequiresVerifiedEmail(t *testing.T) {
	f := newVerifyFixture(t)
	hour := time.Hour

	// the policy starts now, so accounts older than it are grandfathered and newer ones are not
	f.reconcile(true)
	stamp := *f.since()
	oldDate, newDate := stamp.Add(-hour), stamp.Add(time.Minute)

	signIn := func(email string) (*thunderdome.User, error) {
		u, _, _, err := f.svc.AuthUser(f.ctx, email, verifyTestPassword)
		return u, err
	}

	t.Run("a new unverified account is refused, and no session is made", func(t *testing.T) {
		userID, email := f.account(false, newDate)

		_, err := signIn(email)

		assert.ErrorIs(t, err, thunderdome.ErrEmailNotVerified)
		assert.Zero(t, f.sessions(userID))
	})

	t.Run("an account from before it started keeps signing in unverified", func(t *testing.T) {
		userID, email := f.account(false, oldDate)

		u, err := signIn(email)

		require.NoError(t, err)
		assert.False(t, u.Verified, "it stays unverified, which the banner is for")
		assert.Equal(t, 1, f.sessions(userID))
	})

	t.Run("a credential made at the very moment it started counts as new", func(t *testing.T) {
		_, email := f.account(false, stamp)

		_, err := signIn(email)

		assert.ErrorIs(t, err, thunderdome.ErrEmailNotVerified)
	})

	t.Run("a verified new account signs in", func(t *testing.T) {
		_, email := f.account(true, newDate)

		u, err := signIn(email)

		require.NoError(t, err)
		assert.True(t, u.Verified)
	})

	t.Run("a wrong password says nothing about verification", func(t *testing.T) {
		userID, email := f.account(false, newDate)

		_, _, _, err := f.svc.AuthUser(f.ctx, email, "not-the-password")

		require.Error(t, err)
		assert.NotErrorIs(t, err, thunderdome.ErrEmailNotVerified)
		assert.EqualError(t, err, "INVALID_PASSWORD")
		assert.Zero(t, f.sessions(userID))
	})

	t.Run("an unknown email says nothing about verification", func(t *testing.T) {
		_, err := signIn("nobody@example.com")

		assert.EqualError(t, err, "USER_NOT_FOUND")
	})

	t.Run("a disabled account is disabled before it is unverified", func(t *testing.T) {
		userID, email := f.account(false, newDate)
		f.exec(`UPDATE thunderdome.users SET disabled = true WHERE id = $1`, userID)

		_, err := signIn(email)

		assert.EqualError(t, err, "USER_DISABLED")
	})

	t.Run("verifying lets them in", func(t *testing.T) {
		userID, email := f.account(false, newDate)
		verifyID := insertID(t, f.d, `INSERT INTO thunderdome.user_verify (user_id) VALUES ($1) RETURNING verify_id`, userID)
		_, err := signIn(email)
		require.ErrorIs(t, err, thunderdome.ErrEmailNotVerified)

		require.NoError(t, f.svc.VerifyUserAccount(f.ctx, verifyID))

		_, err = signIn(email)
		assert.NoError(t, err)
	})

	t.Run("a sign in that needs a second factor is refused before its pending session", func(t *testing.T) {
		userID, email := f.account(false, newDate)
		f.exec(`UPDATE thunderdome.auth_credential SET mfa_enabled = true WHERE user_id = $1`, userID)

		_, err := signIn(email)

		assert.ErrorIs(t, err, thunderdome.ErrEmailNotVerified)
		assert.Zero(t, f.sessions(userID))
	})

	t.Run("a guest who registers after it started is new", func(t *testing.T) {
		guestID := insertID(t, f.d, `INSERT INTO thunderdome.users (name, type, created_date)
			VALUES ('guest', 'GUEST', $1) RETURNING id`, oldDate)
		users := &user.Service{DB: f.d.DB, Logger: f.d.Logger}

		registered, _, err := users.CreateUserRegistered(f.ctx, "Guest", "was.guest@example.com", verifyTestPassword, guestID)
		require.NoError(t, err)
		require.Equal(t, guestID, registered.ID, "registering turns the guest into the account")

		_, err = signIn("was.guest@example.com")
		assert.ErrorIs(t, err, thunderdome.ErrEmailNotVerified)
	})

	t.Run("registering from scratch is new", func(t *testing.T) {
		users := &user.Service{DB: f.d.DB, Logger: f.d.Logger}
		_, _, err := users.CreateUserRegistered(f.ctx, "Fresh", "fresh@example.com", verifyTestPassword, "")
		require.NoError(t, err)
		f.exec(`UPDATE thunderdome.auth_credential SET created_date = $1 WHERE email = 'fresh@example.com'`, newDate)

		_, err = signIn("fresh@example.com")

		assert.ErrorIs(t, err, thunderdome.ErrEmailNotVerified)
	})

	t.Run("nothing is refused while it is off", func(t *testing.T) {
		_, email := f.account(false, newDate)
		f.reconcile(false)
		t.Cleanup(func() { f.reconcile(true) })

		_, err := signIn(email)

		assert.NoError(t, err)
	})
}

func TestEmailVerificationPeriods(t *testing.T) {
	f := newVerifyFixture(t)
	signIn := func(email string) error {
		_, _, _, err := f.svc.AuthUser(f.ctx, email, verifyTestPassword)
		return err
	}

	// turning it off must not be a way in for good: whoever was refused is refused again when it is back on
	f.reconcile(true)
	first := *f.since()
	_, beforeSwitchOff := f.accountNow(false)
	require.ErrorIs(t, signIn(beforeSwitchOff), thunderdome.ErrEmailNotVerified)

	f.reconcile(false)
	_, whileOff := f.accountNow(false)
	require.NoError(t, signIn(whileOff), "nobody is refused while it is off")
	require.NoError(t, signIn(beforeSwitchOff), "nobody is refused while it is off")

	time.Sleep(20 * time.Millisecond)
	f.reconcile(true)

	assert.True(t, first.Equal(*f.since()))
	assert.ErrorIs(t, signIn(beforeSwitchOff), thunderdome.ErrEmailNotVerified, "was refused before it was turned off")
	assert.ErrorIs(t, signIn(whileOff), thunderdome.ErrEmailNotVerified, "registered while it was off, after it first started")

	_, grandfathered := f.account(false, first.Add(-time.Minute))
	assert.NoError(t, signIn(grandfathered), "existed before it was first turned on")

	// a server left without the setting only lets people in itself, the others keep refusing
	other := &auth.Service{DB: f.d.DB, Logger: f.d.Logger}
	require.NoError(t, other.ReconcileEmailVerificationPolicy(f.ctx))
	_, _, _, err := other.AuthUser(f.ctx, beforeSwitchOff, verifyTestPassword)
	assert.NoError(t, err)
	assert.ErrorIs(t, signIn(beforeSwitchOff), thunderdome.ErrEmailNotVerified)
}

func TestAuthUserPasskeyRequiresVerifiedEmail(t *testing.T) {
	f := newVerifyFixture(t)
	f.reconcile(true)
	stamp := *f.since()

	passkeyFor := func(t *testing.T, verified bool, createdDate time.Time) (userID string, credentialID []byte) {
		t.Helper()
		userID, _ = f.account(verified, createdDate)
		credentialID = fmt.Appendf(nil, "credential-%d", f.n)
		_, err := f.svc.AddUserPasskey(f.ctx, userID, "laptop", credentialID, []byte(`{}`))
		require.NoError(t, err)

		return userID, credentialID
	}
	lastUsed := func(t *testing.T, credentialID []byte) sql.NullTime {
		t.Helper()
		var used sql.NullTime
		require.NoError(t, f.d.DB.QueryRow(
			`SELECT last_used_date FROM thunderdome.auth_passkey WHERE credential_id = $1`, credentialID).Scan(&used))

		return used
	}

	t.Run("a new unverified account is refused, with no session and the passkey unused", func(t *testing.T) {
		userID, credentialID := passkeyFor(t, false, stamp.Add(time.Minute))

		_, _, _, err := f.svc.AuthUserPasskey(f.ctx, userID, credentialID, []byte(`{}`))

		assert.ErrorIs(t, err, thunderdome.ErrEmailNotVerified)
		assert.Zero(t, f.sessions(userID))
		assert.False(t, lastUsed(t, credentialID).Valid)
	})

	t.Run("an account from before it started keeps signing in", func(t *testing.T) {
		userID, credentialID := passkeyFor(t, false, stamp.Add(-time.Hour))

		u, _, sessionID, err := f.svc.AuthUserPasskey(f.ctx, userID, credentialID, []byte(`{}`))

		require.NoError(t, err)
		assert.False(t, u.Verified)
		assert.NotEmpty(t, sessionID)
		assert.True(t, lastUsed(t, credentialID).Valid)
	})

	t.Run("a verified new account signs in", func(t *testing.T) {
		userID, credentialID := passkeyFor(t, true, stamp.Add(time.Minute))

		_, _, sessionID, err := f.svc.AuthUserPasskey(f.ctx, userID, credentialID, []byte(`{}`))

		require.NoError(t, err)
		assert.NotEmpty(t, sessionID)
	})

	t.Run("nothing is refused while it is off", func(t *testing.T) {
		userID, credentialID := passkeyFor(t, false, stamp.Add(time.Minute))
		f.reconcile(false)
		t.Cleanup(func() { f.reconcile(true) })

		_, _, _, err := f.svc.AuthUserPasskey(f.ctx, userID, credentialID, []byte(`{}`))

		assert.NoError(t, err)
	})
}

func TestMagicLinkStillVerifiesWhileRequired(t *testing.T) {
	f := newVerifyFixture(t)
	f.reconcile(true)
	userID, email := f.account(false, f.since().Add(time.Minute))

	request, err := f.svc.CreateMagicLink(f.ctx, email, false)
	require.NoError(t, err)
	require.NotNil(t, request)

	u, _, sessionID, err := f.svc.AuthUserMagicLink(f.ctx, request.Token)

	require.NoError(t, err, "opening the link proves the mailbox, so the policy has nothing to add")
	assert.True(t, u.Verified)
	assert.NotEmpty(t, sessionID)
	userVerified, credentialVerified := f.flags(userID)
	assert.True(t, userVerified)
	assert.True(t, credentialVerified)
}

func TestPasswordResetVerifiesTheEmail(t *testing.T) {
	f := newVerifyFixture(t)
	f.reconcile(true)
	userID, email := f.account(false, f.since().Add(time.Minute))
	otherID, otherEmail := f.account(false, f.since().Add(time.Minute))
	_, err := f.svc.CreateSession(f.ctx, userID, true)
	require.NoError(t, err)

	resetID, _, err := f.svc.UserResetRequest(f.ctx, email)
	require.NoError(t, err)
	_, _, err = f.svc.UserResetPassword(f.ctx, resetID, "new-secret123")
	require.NoError(t, err)

	userVerified, credentialVerified := f.flags(userID)
	assert.True(t, userVerified, "the link went to the account's email")
	assert.True(t, credentialVerified)
	assert.Zero(t, f.sessions(userID), "a reset still ends sessions")

	_, _, _, err = f.svc.AuthUser(f.ctx, email, "new-secret123")
	assert.NoError(t, err, "the user who recovered the account is not stuck behind verification")

	otherVerified, otherCredentialVerified := f.flags(otherID)
	assert.False(t, otherVerified, "no one else is verified by it")
	assert.False(t, otherCredentialVerified)
	_, _, _, err = f.svc.AuthUser(f.ctx, otherEmail, verifyTestPassword)
	assert.ErrorIs(t, err, thunderdome.ErrEmailNotVerified)
}

func TestPasswordResetWithBadLinkVerifiesNothing(t *testing.T) {
	f := newVerifyFixture(t)
	userID, _ := f.accountNow(false)

	_, _, err := f.svc.UserResetPassword(f.ctx, "00000000-0000-4000-8000-000000000000", "new-secret123")

	require.Error(t, err)
	userVerified, _ := f.flags(userID)
	assert.False(t, userVerified)
}

func TestResendVerification(t *testing.T) {
	f := newVerifyFixture(t)
	old := time.Now().Add(-time.Hour)

	t.Run("sends a link to an unverified account", func(t *testing.T) {
		userID, email := f.account(false, old)

		u, verifyID, err := f.svc.ResendVerification(f.ctx, email)

		require.NoError(t, err)
		require.NotNil(t, u)
		assert.Equal(t, userID, u.ID)
		assert.Equal(t, email, u.Email)
		assert.Equal(t, "verify", u.Name)
		assert.NotEmpty(t, verifyID)
		assert.Equal(t, 1, f.verifyRows(userID))
	})

	t.Run("the link verifies the account", func(t *testing.T) {
		userID, email := f.account(false, old)
		_, verifyID, err := f.svc.ResendVerification(f.ctx, email)
		require.NoError(t, err)

		require.NoError(t, f.svc.VerifyUserAccount(f.ctx, verifyID))

		userVerified, credentialVerified := f.flags(userID)
		assert.True(t, userVerified)
		assert.True(t, credentialVerified)
	})

	t.Run("finds the account however the email is written", func(t *testing.T) {
		_, email := f.account(false, old)

		u, _, err := f.svc.ResendVerification(f.ctx, "  "+upper(email))

		require.NoError(t, err)
		assert.NotNil(t, u)
	})

	t.Run("sends nothing, and says nothing, for an unknown email", func(t *testing.T) {
		u, verifyID, err := f.svc.ResendVerification(f.ctx, "nobody@example.com")

		assert.NoError(t, err)
		assert.Nil(t, u)
		assert.Empty(t, verifyID)
	})

	t.Run("sends nothing for a verified account", func(t *testing.T) {
		userID, email := f.account(true, old)

		u, _, err := f.svc.ResendVerification(f.ctx, email)

		assert.NoError(t, err)
		assert.Nil(t, u)
		assert.Zero(t, f.verifyRows(userID))
	})

	t.Run("sends nothing for a disabled account", func(t *testing.T) {
		userID, email := f.account(false, old)
		f.exec(`UPDATE thunderdome.users SET disabled = true WHERE id = $1`, userID)

		u, _, err := f.svc.ResendVerification(f.ctx, email)

		assert.NoError(t, err)
		assert.Nil(t, u)
		assert.Zero(t, f.verifyRows(userID))
	})

	t.Run("sends nothing to a guest or an account without a password", func(t *testing.T) {
		insertUser(t, f.d)
		googleID := insertID(t, f.d,
			`INSERT INTO thunderdome.users (name, email, type) VALUES ('g', 'google@example.com', 'REGISTERED') RETURNING id`)
		f.exec(`INSERT INTO thunderdome.auth_identity (user_id, provider, sub, email, verified)
			VALUES ($1, 'google', 'sub', 'google@example.com', true)`, googleID)

		u, _, err := f.svc.ResendVerification(f.ctx, "google@example.com")

		assert.NoError(t, err)
		assert.Nil(t, u)
		assert.Zero(t, f.verifyRows(googleID))
	})

	t.Run("one every 3 minutes", func(t *testing.T) {
		userID, email := f.account(false, old)
		first, _, err := f.svc.ResendVerification(f.ctx, email)
		require.NoError(t, err)
		require.NotNil(t, first)

		second, _, err := f.svc.ResendVerification(f.ctx, email)
		assert.NoError(t, err)
		assert.Nil(t, second, "throttled")
		assert.Equal(t, 1, f.verifyRows(userID))

		f.exec(`UPDATE thunderdome.user_verify SET created_date = NOW() - INTERVAL '4 minutes' WHERE user_id = $1`, userID)
		third, _, err := f.svc.ResendVerification(f.ctx, email)
		assert.NoError(t, err)
		assert.NotNil(t, third)
		assert.Equal(t, 2, f.verifyRows(userID))
	})

	t.Run("the throttle is per account", func(t *testing.T) {
		_, first := f.account(false, old)
		_, second := f.account(false, old)

		a, _, err := f.svc.ResendVerification(f.ctx, first)
		require.NoError(t, err)
		b, _, err := f.svc.ResendVerification(f.ctx, second)
		require.NoError(t, err)

		assert.NotNil(t, a)
		assert.NotNil(t, b)
	})

	t.Run("waits for the account's row lock, which is what keeps requests from both sending", func(t *testing.T) {
		userID, email := f.account(false, old)
		holder, err := f.d.DB.BeginTx(f.ctx, nil)
		require.NoError(t, err)
		defer func() { _ = holder.Rollback() }()
		var locked string
		require.NoError(t, holder.QueryRow(
			`SELECT id FROM thunderdome.users WHERE id = $1 FOR UPDATE`, userID).Scan(&locked))

		type result struct {
			u   *thunderdome.User
			err error
		}
		done := make(chan result, 1)
		go func() {
			u, _, err := f.svc.ResendVerification(f.ctx, email)
			done <- result{u, err}
		}()

		select {
		case <-done:
			require.FailNow(t, "resend went ahead while another request held the account")
		case <-time.After(300 * time.Millisecond):
		}
		require.NoError(t, holder.Rollback())

		select {
		case res := <-done:
			require.NoError(t, res.err)
			assert.NotNil(t, res.u)
		case <-time.After(5 * time.Second):
			require.FailNow(t, "resend never finished once the account was free")
		}
	})

	t.Run("requests at the same moment send one", func(t *testing.T) {
		userID, email := f.account(false, old)

		var wg sync.WaitGroup
		sent := make(chan bool, 25)
		for range 25 {
			wg.Go(func() {
				u, _, err := f.svc.ResendVerification(f.ctx, email)
				if err != nil {
					sent <- false
					return
				}
				sent <- u != nil
			})
		}
		wg.Wait()
		close(sent)

		count := 0
		for ok := range sent {
			if ok {
				count++
			}
		}
		assert.Equal(t, 1, count)
		assert.Equal(t, 1, f.verifyRows(userID))
	})
}

func upper(s string) string {
	out := []byte(s)
	for i, c := range out {
		if c >= 'a' && c <= 'z' {
			out[i] = c - 32
		}
	}

	return string(out)
}

func TestAdminVerifyUser(t *testing.T) {
	f := newVerifyFixture(t)
	old := time.Now().Add(-time.Hour)

	t.Run("verifies the user and clears their pending links", func(t *testing.T) {
		userID, _ := f.account(false, old)
		otherID, _ := f.account(false, old)
		f.exec(`INSERT INTO thunderdome.user_verify (user_id) VALUES ($1), ($1), ($2)`, userID, otherID)

		require.NoError(t, f.svc.AdminVerifyUser(f.ctx, userID))

		userVerified, credentialVerified := f.flags(userID)
		assert.True(t, userVerified)
		assert.True(t, credentialVerified)
		assert.Zero(t, f.verifyRows(userID))
		assert.Equal(t, 1, f.verifyRows(otherID), "another user's links are left")
		otherVerified, _ := f.flags(otherID)
		assert.False(t, otherVerified)
	})

	t.Run("lets a new user in", func(t *testing.T) {
		f.reconcile(true)
		userID, email := f.account(false, f.since().Add(time.Minute))
		_, _, _, err := f.svc.AuthUser(f.ctx, email, verifyTestPassword)
		require.ErrorIs(t, err, thunderdome.ErrEmailNotVerified)

		require.NoError(t, f.svc.AdminVerifyUser(f.ctx, userID))

		_, _, _, err = f.svc.AuthUser(f.ctx, email, verifyTestPassword)
		assert.NoError(t, err)
	})

	t.Run("can be repeated", func(t *testing.T) {
		userID, _ := f.account(true, old)

		assert.NoError(t, f.svc.AdminVerifyUser(f.ctx, userID))
		assert.NoError(t, f.svc.AdminVerifyUser(f.ctx, userID))
	})

	t.Run("verifies a user who has no password account", func(t *testing.T) {
		googleID := insertID(t, f.d,
			`INSERT INTO thunderdome.users (name, email, type) VALUES ('g', 'g2@example.com', 'REGISTERED') RETURNING id`)

		require.NoError(t, f.svc.AdminVerifyUser(f.ctx, googleID))

		var verified bool
		require.NoError(t, f.d.DB.QueryRow(`SELECT verified FROM thunderdome.users WHERE id = $1`, googleID).Scan(&verified))
		assert.True(t, verified)
	})

	t.Run("a guest has no email to verify", func(t *testing.T) {
		guestID := insertUser(t, f.d)

		err := f.svc.AdminVerifyUser(f.ctx, guestID)

		assert.True(t, errors.Is(err, thunderdome.ErrUserNotFound))
		var verified bool
		require.NoError(t, f.d.DB.QueryRow(`SELECT verified FROM thunderdome.users WHERE id = $1`, guestID).Scan(&verified))
		assert.False(t, verified)
	})

	t.Run("an unknown user", func(t *testing.T) {
		err := f.svc.AdminVerifyUser(f.ctx, "00000000-0000-4000-8000-000000000000")

		assert.ErrorIs(t, err, thunderdome.ErrUserNotFound)
	})
}
