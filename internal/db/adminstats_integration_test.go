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

	before, err := (&admin.Service{DB: d.DB, Logger: d.Logger}).GetAppStats(ctx)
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

	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('org') RETURNING id`)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('team') RETURNING id`)
	projectID := insertID(t, d, `INSERT INTO thunderdome.project (name, project_key, team_id)
		VALUES ('p', 'STA', $1) RETURNING id`, teamID)
	statusID := insertID(t, d, `SELECT id FROM thunderdome.item_status LIMIT 1`)
	customTypeID := insertID(t, d, `INSERT INTO thunderdome.item_type (name, type_key, organization_id)
		VALUES ('Secret Name', 'secret', $1) RETURNING id`, orgID)
	bugTypeID := insertID(t, d, `SELECT id FROM thunderdome.item_type WHERE type_key = 'bug' AND organization_id IS NULL`)
	for i, typeID := range []string{customTypeID, customTypeID, bugTypeID} {
		insertID(t, d, `INSERT INTO thunderdome.project_item (project_id, item_key, rank, status_id, title, type_id, created_by)
			VALUES ($1, $2::varchar, $2::text, $3, 'item', $4, $5) RETURNING id`, projectID, "STA-"+string(rune('1'+i)), statusID, typeID, userID)
	}

	// a fresh service has an empty cache, so it sees the new rows
	svc := &admin.Service{DB: d.DB, Logger: d.Logger}
	after, err := svc.GetAppStats(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, after.RegisteredUserLast30DaysCount)
	assert.Equal(t, 1, after.IntegrationConnectionCount)
	assert.Equal(t, map[string]int{"linear": 1}, after.IntegrationConnectionsByProvider)
	assert.Equal(t, 3, after.WorkItemCount)
	assert.Equal(t, map[string]int{"bug": 1}, after.WorkItemCountsByType, "custom type names are not exposed")
	assert.Equal(t, 1, after.CustomItemTypeCount)
	assert.Equal(t, 2, after.CustomTypeWorkItemCount)

	_, err = d.DB.Exec(`DELETE FROM thunderdome.integration_connection`)
	require.NoError(t, err)
	cached, err := svc.GetAppStats(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, cached.IntegrationConnectionCount, "served from the cache within the TTL")
}
