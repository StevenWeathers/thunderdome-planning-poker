package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
)

func TestEmailChangeRequiresBothAddresses(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &user.Service{DB: d.DB, Logger: d.Logger}
	userID := insertAccount(t, d, "current@example.com")
	insertAccount(t, d, "taken@example.com")

	email := func(t *testing.T) (userEmail string, credentialEmail string, verified bool) {
		t.Helper()
		require.NoError(t, d.DB.QueryRow(
			`SELECT u.email, c.email, u.verified FROM thunderdome.users u
				JOIN thunderdome.auth_credential c ON c.user_id = u.id WHERE u.id = $1`, userID,
		).Scan(&userEmail, &credentialEmail, &verified))
		return
	}

	changeID, err := svc.RequestEmailChange(ctx, userID)
	require.NoError(t, err)

	// the ID sent to the current address can't apply a change by itself
	_, err = svc.ConfirmEmailChange(ctx, userID, changeID)
	assert.Error(t, err)

	_, err = svc.StartNewEmailVerification(ctx, userID, changeID, "taken@example.com")
	assert.Error(t, err)

	token, err := svc.StartNewEmailVerification(ctx, userID, changeID, "New@example.com")
	require.NoError(t, err)
	assert.NotEqual(t, changeID, token)
	userEmail, credentialEmail, _ := email(t)
	assert.Equal(t, "current@example.com", userEmail)
	assert.Equal(t, "current@example.com", credentialEmail)

	// each link works once, and the new address can't redirect the change elsewhere
	_, err = svc.StartNewEmailVerification(ctx, userID, changeID, "other@example.com")
	assert.Error(t, err)
	_, err = svc.StartNewEmailVerification(ctx, userID, token, "other@example.com")
	assert.Error(t, err)

	// another account can't use the token
	_, err = svc.ConfirmEmailChange(ctx, insertAccount(t, d, "someone@example.com"), token)
	assert.Error(t, err)

	_, err = d.DB.Exec(`INSERT INTO thunderdome.user_reset (user_id) VALUES ($1)`, userID)
	require.NoError(t, err)

	newEmail, err := svc.ConfirmEmailChange(ctx, userID, token)
	require.NoError(t, err)
	assert.Equal(t, "new@example.com", newEmail)
	userEmail, credentialEmail, verified := email(t)
	assert.Equal(t, "new@example.com", userEmail)
	assert.Equal(t, "new@example.com", credentialEmail)
	assert.True(t, verified)

	var resets int
	require.NoError(t, d.DB.QueryRow(
		`SELECT count(*) FROM thunderdome.user_reset WHERE user_id = $1`, userID).Scan(&resets))
	assert.Zero(t, resets, "reset links sent to the old address are revoked")

	_, err = svc.ConfirmEmailChange(ctx, userID, token)
	assert.Error(t, err)
}
