package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/roadmap"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRoadmapHealthNotifications(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &notification.Service{DB: d.DB, Logger: d.Logger}
	roadmaps := &roadmap.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)

	member := func(role string) string {
		id := insertUser(t, d)
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, $3)`,
			f.team, id, role)
		require.NoError(t, err)
		return id
	}
	admin, poster, plain := member("ADMIN"), member("ADMIN"), member("MEMBER")
	scope := thunderdome.RoadmapScope{TeamID: f.team}
	r, err := roadmaps.CreateRoadmap(ctx, scope, poster, thunderdome.RoadmapInput{Name: "2027"})
	require.NoError(t, err)

	listed := func(id string) []*thunderdome.Notification {
		result, err := svc.GetUserNotifications(ctx, id, true, true)
		require.NoError(t, err)
		return result
	}

	t.Run("the other admins of the owner are told, not the person who posted or members", func(t *testing.T) {
		require.NoError(t, svc.NotifyRoadmapHealth(ctx, r.ID, poster, thunderdome.RoadmapHealthAtRisk))

		told := listed(admin)
		require.Len(t, told, 1)
		assert.Equal(t, thunderdome.NotificationTypeRoadmapHealth, told[0].Type)
		assert.Equal(t, r.ID, *told[0].ReferenceID)
		assert.Equal(t, "2027", told[0].Data["name"])
		assert.Equal(t, thunderdome.RoadmapHealthAtRisk, told[0].Data["health"])
		assert.Equal(t, f.team, told[0].Data["teamId"])
		assert.NotEmpty(t, told[0].Data["actor"])
		assert.Empty(t, listed(poster))
		assert.Empty(t, listed(plain))
	})

	t.Run("a newer change replaces the one before, as unread news", func(t *testing.T) {
		require.NoError(t, svc.MarkNotificationsRead(ctx, admin, []string{listed(admin)[0].ID}))
		require.NoError(t, svc.NotifyRoadmapHealth(ctx, r.ID, poster, thunderdome.RoadmapHealthOffTrack))

		told := listed(admin)
		require.Len(t, told, 1)
		assert.False(t, told[0].Read)
		assert.Equal(t, thunderdome.RoadmapHealthOffTrack, told[0].Data["health"])
	})

	t.Run("it follows the roadmap's name and who still administers its owner", func(t *testing.T) {
		_, err := roadmaps.UpdateRoadmap(ctx, scope, r.ID, thunderdome.RoadmapInput{Name: "2028"})
		require.NoError(t, err)
		assert.Equal(t, "2028", listed(admin)[0].Data["name"])

		_, err = d.DB.Exec(`UPDATE thunderdome.team_user SET role = 'MEMBER' WHERE team_id = $1 AND user_id = $2`,
			f.team, admin)
		require.NoError(t, err)
		assert.Empty(t, listed(admin))
	})

	t.Run("it is left out without projects, and goes with the roadmap", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.team_user SET role = 'ADMIN' WHERE team_id = $1 AND user_id = $2`,
			f.team, admin)
		require.NoError(t, err)
		assert.Len(t, listed(admin), 1)

		without, err := svc.GetUserNotifications(ctx, admin, true, false)
		require.NoError(t, err)
		assert.Empty(t, without)

		require.NoError(t, roadmaps.DeleteRoadmap(ctx, scope, r.ID))
		assert.Empty(t, listed(admin))
	})
}
