package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
)

func TestSingleKeyShortcutsSetting(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	users := &user.Service{DB: d.DB, Logger: d.Logger}
	userID := insertUser(t, d)
	disabled := func() bool {
		found, err := users.GetUserByID(ctx, userID)
		require.NoError(t, err)
		require.NotNil(t, found.SingleKeyShortcutsDisabled)

		return *found.SingleKeyShortcutsDisabled
	}

	assert.False(t, disabled(), "shortcuts are on unless turned off")
	require.NoError(t, users.SetSingleKeyShortcutsDisabled(ctx, userID, true))
	assert.True(t, disabled())
	require.NoError(t, users.SetSingleKeyShortcutsDisabled(ctx, userID, false))
	assert.False(t, disabled())
}
