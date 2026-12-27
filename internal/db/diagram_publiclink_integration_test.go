package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/diagram"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/publiclink"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestDiagramPublicLinkLock checks what admins see of diagrams' public links, and their lock on sharing one
func TestDiagramPublicLinkLock(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	links := &publiclink.Service{DB: d.DB}
	diagrams := &diagram.Service{DB: d.DB, Logger: d.Logger}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	user := func(name string) string {
		return insert(`INSERT INTO thunderdome.users (name, type, email, verified)
			VALUES ($1, 'REGISTERED', $2, TRUE) RETURNING id`, name, name+"@example.com")
	}
	f := newProjectFixture(insert)
	admin, teamAdmin, member := user("admin"), user("teamadmin"), user("member")
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role)
		VALUES ($1, $2, 'ADMIN'), ($1, $3, 'MEMBER')`, f.soloTeam, teamAdmin, member)
	require.NoError(t, err)

	made, err := diagrams.CreateDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, teamAdmin, "Network", thunderdome.DiagramData{
		Nodes: []thunderdome.DiagramNode{}, Edges: []thunderdome.DiagramEdge{},
	})
	require.NoError(t, err)
	list := func() []*thunderdome.PublicLink {
		items, count, err := links.ListPublicLinks(ctx,
			thunderdome.PublicLinkFilter{Type: thunderdome.PublicLinkDiagram, Search: "netw"}, 20, 0)
		require.NoError(t, err)
		require.Equal(t, len(items), count)

		return items
	}
	assert.Empty(t, list(), "not shared yet")

	_, err = diagrams.PublishDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, made.ID, teamAdmin, "", 1)
	require.NoError(t, err)
	token, err := diagrams.CreateDiagramShare(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, made.ID, 0)
	require.NoError(t, err)
	require.Len(t, list(), 1)
	assert.Equal(t, thunderdome.PublicLink{Type: thunderdome.PublicLinkDiagram, ID: made.ID, Name: "Network",
		OwnerType: thunderdome.PublicLinkOwnerTeam, OwnerName: "solo", Token: token}, *list()[0])

	require.NoError(t, links.LockPublicLink(ctx, thunderdome.PublicLinkDiagram, made.ID, admin, "spam"))
	notice, err := notifications.NotifyPublicLinkLocked(ctx, thunderdome.PublicLinkDiagram, made.ID, admin)
	require.NoError(t, err)
	assert.Equal(t, "Network", notice.Name)
	require.Len(t, notice.Recipients, 1, "those who manage it, not every member")
	assert.Equal(t, teamAdmin, notice.Recipients[0].ID)
	_, err = diagrams.GetSharedDiagram(ctx, token)
	assert.ErrorIs(t, err, thunderdome.ErrDiagramNotFound)

	// the lock stays when the link is taken away, and is still listed
	require.NoError(t, diagrams.DeleteDiagramShare(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, made.ID))
	require.Len(t, list(), 1)
	assert.Equal(t, "spam", list()[0].Lock.Reason)

	require.NoError(t, links.UnlockPublicLink(ctx, thunderdome.PublicLinkDiagram, made.ID))
	assert.Empty(t, list())
}
