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

func TestDiagramWatch(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	diagrams := &diagram.Service{DB: d.DB, Logger: d.Logger}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	newUser := func(name string) string {
		id := insert(`INSERT INTO thunderdome.users (name, email, type, verified)
			VALUES ($1::text, $1::text || '@example.com', 'REGISTERED', true) RETURNING id`, name)
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			f.team, id)
		require.NoError(t, err)

		return id
	}
	publisher, watcher := newUser("publisher"), newUser("watcher")
	outsider := insert(`INSERT INTO thunderdome.users (name, email, type, verified)
		VALUES ('outsider', 'outsider@example.com', 'REGISTERED', true) RETURNING id`)

	created, err := diagrams.CreateDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, publisher, "Flow", thunderdome.DiagramData{})
	require.NoError(t, err)
	listed := func(userID string) []*thunderdome.Notification {
		list, err := notifications.GetUserNotifications(ctx, userID, true, true)
		require.NoError(t, err)

		return list
	}

	t.Run("is only of a diagram of the project", func(t *testing.T) {
		assert.ErrorIs(t, diagrams.SetDiagramWatch(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, created.ID, watcher, true),
			thunderdome.ErrDiagramNotFound)
		_, err := diagrams.IsDiagramWatched(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, created.ID, watcher)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramNotFound)
	})

	t.Run("tells watchers who can open it of a published version", func(t *testing.T) {
		for _, userID := range []string{publisher, watcher, outsider} {
			require.NoError(t, diagrams.SetDiagramWatch(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, userID, true))
			require.NoError(t, diagrams.SetDiagramWatch(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, userID, true))
		}
		watching, err := diagrams.IsDiagramWatched(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, watcher)
		require.NoError(t, err)
		assert.True(t, watching)

		_, err = diagrams.PublishDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, publisher, "", 1)
		require.NoError(t, err)

		assert.Empty(t, listed(publisher), "never the one who published")
		assert.Empty(t, listed(outsider))
		found := listed(watcher)
		require.Len(t, found, 1)
		assert.Equal(t, thunderdome.NotificationTypeDiagramPublished, found[0].Type)
		assert.Equal(t, "Flow", found[0].Data["name"])
		assert.Equal(t, "1", found[0].Data["version"])
		assert.Equal(t, "publisher", found[0].Data["actor"])
		assert.Equal(t, f.teamProject, found[0].Data["projectId"])
	})

	t.Run("is emailed", func(t *testing.T) {
		claimed, err := notifications.ItemEmailClaim(ctx, 3, time.Minute, 10)
		require.NoError(t, err)
		require.Len(t, claimed, 1)
		assert.Equal(t, "Flow", claimed[0].DiagramName)
		assert.Equal(t, created.ID, claimed[0].DiagramID)
		assert.Equal(t, f.teamProject, claimed[0].ProjectID)
		assert.Equal(t, "1", claimed[0].Version)
	})

	t.Run("says nothing to one who stopped watching", func(t *testing.T) {
		require.NoError(t, diagrams.SetDiagramWatch(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, watcher, false))
		_, err := d.DB.Exec(`DELETE FROM thunderdome.notification`)
		require.NoError(t, err)

		_, err = diagrams.PublishDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, created.ID, publisher, "", 1)
		require.NoError(t, err)

		assert.Empty(t, listed(watcher))
	})
}
