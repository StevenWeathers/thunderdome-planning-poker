package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
)

func TestTeamCheckinTimezone(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	created, err := teams.TeamCreate(ctx, insertUser(t, d), "integration", "")
	require.NoError(t, err)
	other, err := teams.TeamCreate(ctx, insertUser(t, d), "other", "")
	require.NoError(t, err)

	get := func(t *testing.T, teamID string) string {
		t.Helper()
		got, err := teams.TeamGetByID(ctx, teamID)
		require.NoError(t, err)

		return got.CheckinTimezone
	}

	assert.Empty(t, get(t, created.ID), "teams start without a default")

	require.NoError(t, teams.TeamUpdateCheckinTimezone(ctx, created.ID, "Asia/Tokyo"))
	assert.Equal(t, "Asia/Tokyo", get(t, created.ID))
	assert.Empty(t, get(t, other.ID))

	require.NoError(t, teams.TeamUpdateCheckinTimezone(ctx, created.ID, ""))
	assert.Empty(t, get(t, created.ID))
}
