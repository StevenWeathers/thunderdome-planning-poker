package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/auth"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// what an admin removing a user's MFA relies on
func TestAdminMFARemove(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &auth.Service{DB: d.DB, Logger: d.Logger, AESHashkey: "test-key"}
	users := &user.Service{DB: d.DB, Logger: d.Logger}
	const secret = "JBSWY3DPEHPK3PXP"

	userID := insertAccount(t, d, "lost-authenticator@example.com")
	require.NoError(t, svc.MFASetupValidate(ctx, userID, secret, code(t, secret)))
	passkey, err := svc.AddUserPasskey(ctx, userID, "Laptop", []byte("credential-id"), []byte(`{}`))
	require.NoError(t, err)
	signedIn, err := svc.CreateSession(ctx, userID, true)
	require.NoError(t, err)
	awaitingCode, err := svc.CreateSession(ctx, userID, false)
	require.NoError(t, err)

	before, err := users.GetUserByID(ctx, userID)
	require.NoError(t, err)
	require.NotNil(t, before.MFAEnabled)
	assert.True(t, *before.MFAEnabled)

	require.NoError(t, svc.MFARemove(ctx, userID))
	require.NoError(t, svc.DeleteUserSessionsExcept(ctx, userID, ""))

	after, err := users.GetUserByID(ctx, userID)
	require.NoError(t, err)
	assert.False(t, *after.MFAEnabled)

	var sessions int
	require.NoError(t, d.DB.QueryRow(
		`SELECT COUNT(*) FROM thunderdome.user_session WHERE session_id IN ($1, $2)`, signedIn, awaitingCode,
	).Scan(&sessions))
	assert.Zero(t, sessions)

	var password string
	require.NoError(t, d.DB.QueryRow(
		`SELECT password FROM thunderdome.auth_credential WHERE user_id = $1`, userID).Scan(&password))
	assert.Equal(t, "unused", password, "the password stays")

	passkeys, err := svc.GetUserPasskeys(ctx, userID)
	require.NoError(t, err)
	require.Len(t, passkeys, 1)
	assert.Equal(t, passkey.ID, passkeys[0].ID)

	_, err = users.GetUserByID(ctx, "3b8e2a52-3a53-4d7e-bf5c-0f6c5f0e9a11")
	assert.ErrorIs(t, err, thunderdome.ErrUserNotFound)
}
