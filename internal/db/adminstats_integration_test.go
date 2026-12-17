package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/admin"
)

func TestAppStatsFeatureCounts(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &admin.Service{DB: d.DB, Logger: d.Logger}

	before, err := svc.GetAppStats(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, before.WorkItemCount)
	assert.Equal(t, int64(0), before.AttachmentStorageBytes)
	assert.NotNil(t, before.WorkItemCountsByType)
	assert.NotNil(t, before.IntegrationConnectionsByProvider)

	userID := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type)
		VALUES ('stats', 'stats@example.com', 'REGISTERED') RETURNING id`)
	insertID(t, d, `INSERT INTO thunderdome.integration_connection
		(user_id, provider, name, base_url, api_url, secret, secret_version)
		VALUES ($1, 'linear', 'l', 'https://linear.app', 'https://api.linear.app', 'x', 1) RETURNING id`, userID)

	// the result is cached briefly, so a fresh service sees the new rows
	svc = &admin.Service{DB: d.DB, Logger: d.Logger}
	after, err := svc.GetAppStats(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, after.RegisteredUserLast30DaysCount)
	assert.Equal(t, 1, after.IntegrationConnectionCount)
	assert.Equal(t, map[string]int{"linear": 1}, after.IntegrationConnectionsByProvider)

	_, err = d.DB.Exec(`DELETE FROM thunderdome.integration_connection`)
	require.NoError(t, err)
	cached, err := svc.GetAppStats(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, cached.IntegrationConnectionCount, "served from the cache within the TTL")
}
