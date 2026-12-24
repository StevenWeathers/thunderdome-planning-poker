package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRegistrationUpgradesOnlyGuests(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	users := &user.Service{DB: d.DB, Logger: d.Logger}

	tests := []struct {
		name     string
		userType string
		upgraded bool
	}{
		{"guest", thunderdome.GuestUserType, true},
		{"registered without a password", thunderdome.RegisteredUserType, false},
		{"admin without a password", thunderdome.AdminUserType, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID := insertID(t, d,
				`INSERT INTO thunderdome.users (name, type) VALUES ('existing', $1) RETURNING id`, tt.userType)

			_, _, err := users.CreateUserRegistered(ctx, "New Name", tt.userType+"@example.com", "a-long-password", userID)

			var name string
			var credentials int
			require.NoError(t, d.DB.QueryRow(
				`SELECT name, (SELECT COUNT(*) FROM thunderdome.auth_credential WHERE user_id = id)
				FROM thunderdome.users WHERE id = $1`, userID).Scan(&name, &credentials))
			if tt.upgraded {
				require.NoError(t, err)
				assert.Equal(t, "New Name", name)
				assert.Equal(t, 1, credentials)
			} else {
				assert.Error(t, err)
				assert.Equal(t, "existing", name)
				assert.Zero(t, credentials)
			}
		})
	}
}
