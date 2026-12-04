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

func TestUserUpdatePassword(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &auth.Service{DB: d.DB, Logger: d.Logger}

	withPassword := func(t *testing.T, email string, password string) string {
		t.Helper()
		userID := insertAccount(t, d, email)
		hash, err := db.HashSaltPassword(password)
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.auth_credential SET password = $2 WHERE user_id = $1`, userID, hash)
		require.NoError(t, err)
		return userID
	}
	canLogIn := func(email string, password string) bool {
		_, _, _, err := svc.AuthUser(ctx, email, password)
		return err == nil
	}

	tests := []struct {
		name     string
		email    string
		password string
		current  string
		wantErr  error
	}{
		{name: "the right current password changes it", email: "change@example.com", password: "old-Password1",
			current: "old-Password1"},
		{name: "a wrong current password is refused", email: "change-wrong@example.com", password: "old-Password1",
			current: "guess", wantErr: thunderdome.ErrPasswordIncorrect},
		{name: "no current password is refused", email: "change-none@example.com", password: "old-Password1",
			wantErr: thunderdome.ErrPasswordIncorrect},
		{name: "an account without a password is told to set one", email: "change-nopass@example.com",
			wantErr: thunderdome.ErrPasswordNotSet},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID := withPassword(t, tt.email, tt.password)

			_, email, err := svc.UserUpdatePassword(ctx, userID, tt.current, "new-Password1")

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.False(t, canLogIn(tt.email, "new-Password1"), "the password is unchanged")
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.email, email)
			assert.True(t, canLogIn(tt.email, "new-Password1"))
			assert.False(t, canLogIn(tt.email, tt.password))
		})
	}

	t.Run("a user with no email account has no password to change", func(t *testing.T) {
		userID := insertUser(t, d)

		_, _, err := svc.UserUpdatePassword(ctx, userID, "", "new-Password1")
		assert.ErrorIs(t, err, thunderdome.ErrPasswordNotSet)
	})
}
