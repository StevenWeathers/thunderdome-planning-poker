package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/sketchboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSketchboardApproval(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	boards := &sketchboard.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	person := func() string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('person', 'REGISTERED') RETURNING id`)
	}
	author, reviewer, outsider := person(), person(), person()
	for _, user := range []string{author, reviewer} {
		insertID(t, d, `INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')
			RETURNING user_id`, f.team, user)
	}
	team, org := thunderdome.SketchboardScope{TeamID: f.team}, thunderdome.SketchboardScope{OrganizationID: f.org}

	b, err := boards.CreateSketchboard(ctx, team, author, thunderdome.SketchboardInput{Name: "Signed"},
		thunderdome.SketchboardContent{})
	require.NoError(t, err)
	_, err = boards.PublishSketchboard(ctx, team, b.ID, author, "", b.Revision)
	require.NoError(t, err)
	told := func(user string, kind string) int {
		var count int
		require.NoError(t, d.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM thunderdome.notification
			WHERE user_id = $1 AND reference_id = $2 AND type = $3`, user, b.ID, kind).Scan(&count))
		return count
	}
	status := func() string {
		versions, err := boards.ListSketchboardVersions(ctx, team, b.ID)
		require.NoError(t, err)
		require.Len(t, versions, 1)
		return versions[0].ApprovalStatus
	}

	assert.Empty(t, status())
	for _, asked := range [][]string{{author}, {outsider}, {}} {
		assert.ErrorIs(t, boards.RequestSketchboardApproval(ctx, team, b.ID, author, 1, asked),
			thunderdome.ErrSketchboardApprovalInvalid)
	}
	assert.ErrorIs(t, boards.RequestSketchboardApproval(ctx, team, b.ID, author, 2, []string{reviewer}),
		thunderdome.ErrSketchboardVersionNotFound)
	assert.ErrorIs(t, boards.RequestSketchboardApproval(ctx, org, b.ID, author, 1, []string{reviewer}),
		thunderdome.ErrSketchboardVersionNotFound)

	require.NoError(t, boards.RequestSketchboardApproval(ctx, team, b.ID, author, 1, []string{reviewer}))
	assert.Equal(t, "in_review", status())
	assert.Equal(t, 1, told(reviewer, thunderdome.NotificationTypeSketchboardApprovalRequested))

	assert.ErrorIs(t, boards.DecideSketchboardApproval(ctx, team, b.ID, author, 1, "approved", ""),
		thunderdome.ErrSketchboardApproverNotFound)
	assert.ErrorIs(t, boards.DecideSketchboardApproval(ctx, team, b.ID, reviewer, 1, "changes_requested", " "),
		thunderdome.ErrSketchboardApprovalInvalid)
	require.NoError(t, boards.DecideSketchboardApproval(ctx, team, b.ID, reviewer, 1, "approved", ""))
	assert.Equal(t, "approved", status())
	assert.Equal(t, 1, told(author, thunderdome.NotificationTypeSketchboardApproved))

	assert.ErrorIs(t, boards.RemoveSketchboardApprover(ctx, team, b.ID, 1, reviewer, false),
		thunderdome.ErrSketchboardApprovalForbidden)
	require.NoError(t, boards.RemoveSketchboardApprover(ctx, team, b.ID, 1, reviewer, true))
	approval, err := boards.GetSketchboardApproval(ctx, team, b.ID, 1)
	require.NoError(t, err)
	assert.Empty(t, approval.Approvers)
}
