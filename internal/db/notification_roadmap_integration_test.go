package db_test

import (
	"context"
	"testing"
	"time"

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
		id := insert(`INSERT INTO thunderdome.users (name, type) VALUES ('roadmap member', 'REGISTERED') RETURNING id`)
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
		require.NoError(t, svc.NotifyRoadmapUpdate(ctx, r.ID, poster, thunderdome.RoadmapHealthAtRisk, true))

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
		require.NoError(t, svc.NotifyRoadmapUpdate(ctx, r.ID, poster, thunderdome.RoadmapHealthOffTrack, true))

		told := listed(admin)
		require.Len(t, told, 1)
		assert.False(t, told[0].Read)
		assert.Equal(t, thunderdome.RoadmapHealthOffTrack, told[0].Data["health"])
	})
	t.Run("it follows the roadmap's name, and who can still see it", func(t *testing.T) {
		_, err := roadmaps.UpdateRoadmap(ctx, scope, r.ID, thunderdome.RoadmapInput{Name: "2028"})
		require.NoError(t, err)
		assert.Equal(t, "2028", listed(admin)[0].Data["name"])

		_, err = d.DB.Exec(`UPDATE thunderdome.team_user SET role = 'MEMBER' WHERE team_id = $1 AND user_id = $2`,
			f.team, admin)
		require.NoError(t, err)
		assert.Len(t, listed(admin), 1, "still on the team, so can see the roadmap")

		_, err = d.DB.Exec(`DELETE FROM thunderdome.team_user WHERE team_id = $1 AND user_id = $2`, f.team, admin)
		require.NoError(t, err)
		assert.Empty(t, listed(admin))
	})

	t.Run("it is left out without projects, and goes with the roadmap", func(t *testing.T) {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'ADMIN')
			ON CONFLICT (team_id, user_id) DO UPDATE SET role = 'ADMIN'`, f.team, admin)
		require.NoError(t, err)
		assert.Len(t, listed(admin), 1)

		without, err := svc.GetUserNotifications(ctx, admin, true, false)
		require.NoError(t, err)
		assert.Empty(t, without)

		require.NoError(t, roadmaps.DeleteRoadmap(ctx, scope, r.ID))
		assert.Empty(t, listed(admin))
	})

	t.Run("those who follow the roadmap are told of every update, and no one else without admins", func(t *testing.T) {
		r, err := roadmaps.CreateRoadmap(ctx, scope, poster, thunderdome.RoadmapInput{Name: "Followed"})
		require.NoError(t, err)
		other := insert(`INSERT INTO thunderdome.users (name, type) VALUES ('other', 'REGISTERED') RETURNING id`)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, other)
		require.NoError(t, err)

		watching, err := roadmaps.IsRoadmapWatched(ctx, scope, r.ID, plain)
		require.NoError(t, err)
		assert.False(t, watching)
		require.NoError(t, roadmaps.SetRoadmapWatch(ctx, scope, r.ID, plain, true))
		require.NoError(t, roadmaps.SetRoadmapWatch(ctx, scope, r.ID, plain, true))
		watching, err = roadmaps.IsRoadmapWatched(ctx, scope, r.ID, plain)
		require.NoError(t, err)
		assert.True(t, watching)
		assert.ErrorIs(t, roadmaps.SetRoadmapWatch(ctx, thunderdome.RoadmapScope{TeamID: f.soloTeam}, r.ID, plain, true),
			thunderdome.ErrRoadmapNotFound)

		require.NoError(t, svc.NotifyRoadmapUpdate(ctx, r.ID, poster, thunderdome.RoadmapHealthOnTrack, false))
		followed := listed(plain)
		require.Len(t, followed, 1)
		assert.Equal(t, thunderdome.RoadmapHealthOnTrack, followed[0].Data["health"])
		assert.Empty(t, listed(admin), "admins are told only of a change of health")
		assert.Empty(t, listed(other))

		require.NoError(t, svc.NotifyRoadmapUpdate(ctx, r.ID, poster, thunderdome.RoadmapHealthAtRisk, true))
		assert.Len(t, listed(admin), 1)

		require.NoError(t, roadmaps.SetRoadmapWatch(ctx, scope, r.ID, plain, false))
		require.NoError(t, svc.NotifyRoadmapUpdate(ctx, r.ID, poster, thunderdome.RoadmapHealthOffTrack, false))
		assert.Equal(t, thunderdome.RoadmapHealthAtRisk, listed(plain)[0].Data["health"],
			"stopped following, so no newer notification")
	})

	t.Run("a follower who can no longer see the roadmap is not told and does not see it", func(t *testing.T) {
		r, err := roadmaps.CreateRoadmap(ctx, scope, poster, thunderdome.RoadmapInput{Name: "Closed"})
		require.NoError(t, err)
		leaver := member("MEMBER")
		require.NoError(t, roadmaps.SetRoadmapWatch(ctx, scope, r.ID, leaver, true))
		require.NoError(t, svc.NotifyRoadmapUpdate(ctx, r.ID, poster, thunderdome.RoadmapHealthAtRisk, false))
		assert.Len(t, listed(leaver), 1)

		_, err = d.DB.Exec(`DELETE FROM thunderdome.team_user WHERE team_id = $1 AND user_id = $2`, f.team, leaver)
		require.NoError(t, err)
		assert.Empty(t, listed(leaver))
	})

	t.Run("an update is emailed to those who verified an email and want roadmaps, with where it is", func(t *testing.T) {
		r, err := roadmaps.CreateRoadmap(ctx, scope, poster, thunderdome.RoadmapInput{Name: "Mailed"})
		require.NoError(t, err)
		wants := member("MEMBER")
		declines := member("MEMBER")
		unverified := member("MEMBER")
		for _, id := range []string{wants, declines, unverified} {
			_, err = d.DB.Exec(`UPDATE thunderdome.users SET email = $2, verified = $3 WHERE id = $1`,
				id, id+"@example.com", id != unverified)
			require.NoError(t, err)
			require.NoError(t, roadmaps.SetRoadmapWatch(ctx, scope, r.ID, id, true))
		}
		require.NoError(t, svc.SetItemEmailPreferences(ctx, declines,
			thunderdome.ItemEmailPreferences{Assigned: true, Mentioned: true, Watched: true, Replies: true}))
		saved, err := svc.GetItemEmailPreferences(ctx, declines)
		require.NoError(t, err)
		assert.False(t, saved.Roadmaps, "what was saved reads back")
		_, err = d.DB.Exec(`UPDATE thunderdome.notification SET email_pending = false`)
		require.NoError(t, err)

		require.NoError(t, svc.NotifyRoadmapUpdate(ctx, r.ID, poster, thunderdome.RoadmapHealthAtRisk, false))

		queued, err := svc.ItemEmailClaim(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		require.Len(t, queued, 1)
		assert.Equal(t, wants+"@example.com", queued[0].UserEmail)
		assert.Equal(t, thunderdome.NotificationTypeRoadmapHealth, queued[0].Type)
		assert.Equal(t, r.ID, queued[0].RoadmapID)
		assert.Equal(t, "Mailed", queued[0].RoadmapName)
		assert.Equal(t, thunderdome.RoadmapHealthAtRisk, queued[0].Health)
		assert.Equal(t, f.team, queued[0].OwnerTeamID)
		assert.Empty(t, queued[0].ItemID)
	})
}
