package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/admin"
)

func TestBackgroundJobRuns(t *testing.T) {
	d := testDB(t)
	svc := &admin.Service{DB: d.DB}
	ctx := context.Background()

	runs, err := svc.JobRuns(ctx)
	require.NoError(t, err)
	assert.NotNil(t, runs)
	assert.Empty(t, runs)

	require.NoError(t, svc.JobStarted(ctx, "digest"))
	runs, err = svc.JobRuns(ctx)
	require.NoError(t, err)
	require.Len(t, runs, 1)
	assert.Equal(t, "digest", runs[0].Name)
	assert.NotNil(t, runs[0].LastStartedAt)
	assert.Nil(t, runs[0].LastFinishedAt)
	assert.Empty(t, runs[0].LastError)
	assert.Nil(t, runs[0].LastErrorAt)

	require.NoError(t, svc.JobFinished(ctx, "digest", "mail server is down"))
	require.NoError(t, svc.JobStarted(ctx, "digest"))
	require.NoError(t, svc.JobFinished(ctx, "digest", ""))

	runs, err = svc.JobRuns(ctx)
	require.NoError(t, err)
	require.Len(t, runs, 1, "one row per job")
	assert.NotNil(t, runs[0].LastFinishedAt)
	assert.Equal(t, "mail server is down", runs[0].LastError, "a run that works leaves the last error")
	require.NotNil(t, runs[0].LastErrorAt)
	assert.True(t, runs[0].LastErrorAt.Before(*runs[0].LastFinishedAt))

	// a job whose start couldn't be recorded is still listed once it ends
	require.NoError(t, svc.JobFinished(ctx, "sweep", ""))
	runs, err = svc.JobRuns(ctx)
	require.NoError(t, err)
	assert.Len(t, runs, 2)
}
