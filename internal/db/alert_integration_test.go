package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/alert"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestAlertSchedule(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	alerts := &alert.Service{DB: d.DB, Logger: d.Logger}
	start := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	end := start.Add(2 * time.Hour)

	only := func() *thunderdome.Alert {
		list, count, err := alerts.AlertsList(ctx, 10, 0)
		require.NoError(t, err)
		require.Equal(t, 1, count)
		active, err := alerts.GetActiveAlerts(ctx)
		require.NoError(t, err)
		require.Len(t, active, 1)
		assert.Equal(t, list[0].StartsAt, active[0].StartsAt)
		assert.Equal(t, list[0].EndsAt, active[0].EndsAt)
		return list[0]
	}

	require.NoError(t, alerts.AlertsCreate(ctx, thunderdome.Alert{
		Name: "maintenance", Type: "INFO", Content: "soon", Active: true,
	}))
	created := only()
	assert.Nil(t, created.StartsAt)
	assert.Nil(t, created.EndsAt)

	created.StartsAt, created.EndsAt = &start, &end
	require.NoError(t, alerts.AlertsUpdate(ctx, *created))
	scheduled := only()
	require.NotNil(t, scheduled.StartsAt)
	require.NotNil(t, scheduled.EndsAt)
	assert.True(t, start.Equal(*scheduled.StartsAt))
	assert.True(t, end.Equal(*scheduled.EndsAt))

	scheduled.EndsAt = &start
	assert.ErrorIs(t, alerts.AlertsUpdate(ctx, *scheduled), thunderdome.ErrAlertEndNotAfterStart)
	assert.ErrorIs(t, alerts.AlertsCreate(ctx, *scheduled), thunderdome.ErrAlertEndNotAfterStart)

	scheduled.StartsAt, scheduled.EndsAt = nil, nil
	require.NoError(t, alerts.AlertsUpdate(ctx, *scheduled))
	cleared := only()
	assert.Nil(t, cleared.StartsAt)
	assert.Nil(t, cleared.EndsAt)
}
