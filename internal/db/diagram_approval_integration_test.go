package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/diagram"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDiagramApproval(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	diagrams := &diagram.Service{DB: d.DB, Logger: d.Logger}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	newUser := func(name string, member bool) string {
		id := insert(`INSERT INTO thunderdome.users (name, email, type, verified)
			VALUES ($1::text, $1::text || '@example.com', 'REGISTERED', true) RETURNING id`, name)
		if member {
			_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
				f.team, id)
			require.NoError(t, err)
		}

		return id
	}
	asker, first, second := newUser("asker", true), newUser("first", true), newUser("second", true)
	outsider := newUser("outsider", false)

	created, err := diagrams.CreateDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, asker, "Design", thunderdome.DiagramData{})
	require.NoError(t, err)
	_, err = diagrams.PublishDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, asker, "", 1)
	require.NoError(t, err)
	_, err = diagrams.PublishDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, asker, "", 1)
	require.NoError(t, err)

	status := func() []string {
		versions, err := diagrams.ListDiagramVersions(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID)
		require.NoError(t, err)

		return []string{versions[1].Approval, versions[0].Approval}
	}
	told := func(userID string) []string {
		list, err := notifications.GetUserNotifications(ctx, userID, true, true)
		require.NoError(t, err)
		kinds := make([]string, 0, len(list))
		for _, n := range list {
			assert.Equal(t, "Design", n.Data["name"])
			assert.Equal(t, "1", n.Data["version"])
			kinds = append(kinds, n.Type)
		}

		return kinds
	}
	ask := func(ids ...string) error {
		return diagrams.RequestDiagramApproval(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, asker, 1, ids)
	}

	assert.ErrorIs(t, ask(asker), thunderdome.ErrDiagramApprovalInvalid, "not oneself")
	assert.ErrorIs(t, ask(outsider), thunderdome.ErrDiagramApprovalInvalid, "only who can open it")
	assert.ErrorIs(t, diagrams.RequestDiagramApproval(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, asker, 9, []string{first}),
		thunderdome.ErrDiagramVersionNotFound)
	assert.ErrorIs(t, diagrams.RequestDiagramApproval(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, created.ID, asker, 1, []string{first}),
		thunderdome.ErrDiagramVersionNotFound)

	require.NoError(t, ask(first, second, first))
	assert.Equal(t, []string{"in_review", ""}, status(), "a sign off belongs to one version")
	assert.Equal(t, []string{thunderdome.NotificationTypeDiagramApprovalRequested}, told(first))
	claimed, err := notifications.ItemEmailClaim(ctx, 3, time.Minute, 10)
	require.NoError(t, err)
	require.Len(t, claimed, 2)
	assert.Equal(t, "Design", claimed[0].DiagramName)
	assert.Equal(t, "1", claimed[0].Version)

	assert.ErrorIs(t, diagrams.DecideDiagramApproval(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, asker, 1,
		thunderdome.DiagramApprove, ""), thunderdome.ErrDiagramApproverNotFound)
	assert.ErrorIs(t, diagrams.DecideDiagramApproval(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, first, 1,
		thunderdome.DiagramRequestChanges, " "), thunderdome.ErrDiagramApprovalInvalid, "changes need a note")

	require.NoError(t, diagrams.DecideDiagramApproval(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, first, 1,
		thunderdome.DiagramRequestChanges, "Add the queue"))
	require.NoError(t, diagrams.DecideDiagramApproval(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, second, 1,
		thunderdome.DiagramApprove, ""))
	assert.Equal(t, "changes_requested", status()[0])
	assert.ElementsMatch(t, []string{thunderdome.NotificationTypeDiagramChangesRequested,
		thunderdome.NotificationTypeDiagramApproved}, told(asker))

	assert.ErrorIs(t, diagrams.RemoveDiagramApprover(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, 1, first, false),
		thunderdome.ErrDiagramApprovalForbidden)
	require.NoError(t, diagrams.DecideDiagramApproval(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, first, 1,
		thunderdome.DiagramApprove, ""))
	assert.Equal(t, "approved", status()[0])

	// asking again keeps what was decided
	require.NoError(t, ask(first))
	approval, err := diagrams.GetDiagramApproval(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, 1)
	require.NoError(t, err)
	list := approval.Approvers
	require.Len(t, list, 2)

	rule := func(min int) error {
		return diagrams.SetDiagramApprovalRule(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, 1, min)
	}
	assert.ErrorIs(t, rule(21), thunderdome.ErrDiagramApprovalInvalid)
	require.NoError(t, ask(newUser("third", true)))
	assert.Equal(t, "in_review", status()[0], "everyone by default")
	require.NoError(t, rule(2))
	assert.Equal(t, "approved", status()[0])
	require.NoError(t, rule(3))
	assert.Equal(t, "in_review", status()[0])
	require.NoError(t, rule(20))
	require.NoError(t, diagrams.RemoveDiagramApprover(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, 1,
		approval.Approvers[0].UserID, true))
	require.NoError(t, rule(1))
	require.NoError(t, diagrams.DecideDiagramApproval(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, second, 1,
		thunderdome.DiagramRequestChanges, "No"))
	assert.Equal(t, "changes_requested", status()[0], "asking for changes holds it back whatever is needed")
	require.NoError(t, rule(0))
	approval, err = diagrams.GetDiagramApproval(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, 1)
	require.NoError(t, err)
	for _, approver := range approval.Approvers {
		require.NoError(t, diagrams.RemoveDiagramApprover(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, 1, approver.UserID, true))
	}
	assert.Equal(t, thunderdome.DiagramApprove, list[0].Decision)
	assert.NotNil(t, list[0].DecidedAt)

	assert.ErrorIs(t, diagrams.RemoveDiagramApprover(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, 1, second, true),
		thunderdome.ErrDiagramApproverNotFound)
	assert.Equal(t, "", status()[0])
}
