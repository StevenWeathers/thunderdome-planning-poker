package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/roadmap"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestProjectUpdates(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	notices := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)

	teamUser := func(role string) string {
		id := insert(`INSERT INTO thunderdome.users (name, type) VALUES ('project member', 'REGISTERED') RETURNING id`)
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, $3)`,
			f.team, id, role)
		require.NoError(t, err)
		return id
	}
	admin, poster, member := teamUser("ADMIN"), teamUser("ADMIN"), teamUser("MEMBER")
	outsider := insertUser(t, d)

	t.Run("the latest update is the health, shown on lists, and none means none", func(t *testing.T) {
		list, _, err := projects.GetProjectsByTeam(ctx, f.team, "", 50, 0, thunderdome.ProjectListOptions{})
		require.NoError(t, err)
		require.NotEmpty(t, list)
		assert.Empty(t, list[0].Health)

		first, err := projects.CreateProjectUpdate(ctx, f.teamProject, poster,
			thunderdome.ProjectUpdateInput{Health: thunderdome.RoadmapHealthOnTrack, Body: "kicked off"})
		require.NoError(t, err)
		assert.Equal(t, "project member", first.AuthorName)
		latest, err := projects.CreateProjectUpdate(ctx, f.teamProject, poster,
			thunderdome.ProjectUpdateInput{Health: thunderdome.RoadmapHealthOnHold})
		require.NoError(t, err)

		p, err := projects.GetProjectByID(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.RoadmapHealthOnHold, p.Health)
		mine, _, err := projects.GetUserProjects(ctx, member, 50, 0, thunderdome.ProjectListOptions{})
		require.NoError(t, err)
		require.NotEmpty(t, mine)
		assert.Equal(t, thunderdome.RoadmapHealthOnHold, mine[0].Health)

		updates, err := projects.ListProjectUpdates(ctx, f.teamProject)
		require.NoError(t, err)
		require.Len(t, updates, 2)
		assert.Equal(t, latest.ID, updates[0].ID)

		// deleting the latest leaves the one before
		require.NoError(t, projects.DeleteProjectUpdate(ctx, f.teamProject, latest.ID))
		p, err = projects.GetProjectByID(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.RoadmapHealthOnTrack, p.Health)
	})

	t.Run("an update is of its own project", func(t *testing.T) {
		updates, err := projects.ListProjectUpdates(ctx, f.teamProject)
		require.NoError(t, err)
		require.NotEmpty(t, updates)

		assert.ErrorIs(t, projects.DeleteProjectUpdate(ctx, f.soloProject, updates[0].ID), thunderdome.ErrProjectUpdateNotFound)
		_, err = projects.CreateProjectUpdate(ctx, "00000000-0000-4000-8000-000000000000", poster,
			thunderdome.ProjectUpdateInput{Health: thunderdome.RoadmapHealthOnTrack})
		assert.ErrorIs(t, err, thunderdome.ErrProjectNotFound)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.project_update (project_id, health) VALUES ($1, 'paused')`, f.teamProject)
		assert.Error(t, err, "only the known healths are stored")
	})

	t.Run("followers and admins are told, those who can't open the project are not", func(t *testing.T) {
		require.NoError(t, projects.SetProjectWatch(ctx, f.teamProject, member, true))
		require.NoError(t, projects.SetProjectWatch(ctx, f.teamProject, member, true))
		require.NoError(t, projects.SetProjectWatch(ctx, f.teamProject, outsider, true))
		watching, err := projects.IsProjectWatched(ctx, f.teamProject, member)
		require.NoError(t, err)
		assert.True(t, watching)

		followers, err := projects.ProjectUpdateAudience(ctx, f.teamProject, false)
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{member, outsider}, followers)
		all, err := projects.ProjectUpdateAudience(ctx, f.teamProject, true)
		require.NoError(t, err)
		assert.Subset(t, all, []string{member, outsider, admin, poster})

		require.NoError(t, notices.NotifyProjectUpdate(ctx, f.teamProject, poster, thunderdome.RoadmapHealthAtRisk, all))
		listed := func(id string) []*thunderdome.Notification {
			result, err := notices.GetUserNotifications(ctx, id, true, true)
			require.NoError(t, err)
			return result
		}
		told := listed(member)
		require.Len(t, told, 1)
		assert.Equal(t, thunderdome.NotificationTypeProjectHealth, told[0].Type)
		assert.Equal(t, "team", told[0].Data["name"])
		assert.Equal(t, thunderdome.RoadmapHealthAtRisk, told[0].Data["health"])
		assert.Len(t, listed(admin), 1)
		assert.Empty(t, listed(poster), "who posted is not told")
		assert.Empty(t, listed(outsider), "no access to the project")

		// a newer one replaces it, as unread news
		require.NoError(t, notices.MarkNotificationsRead(ctx, member, []string{told[0].ID}))
		require.NoError(t, notices.NotifyProjectUpdate(ctx, f.teamProject, poster, thunderdome.RoadmapHealthOffTrack, all))
		told = listed(member)
		require.Len(t, told, 1)
		assert.False(t, told[0].Read)
		assert.Equal(t, thunderdome.RoadmapHealthOffTrack, told[0].Data["health"])

		// stopping leaves them out of the audience, and nothing is listed once the project is archived
		require.NoError(t, projects.SetProjectWatch(ctx, f.teamProject, member, false))
		followers, err = projects.ProjectUpdateAudience(ctx, f.teamProject, false)
		require.NoError(t, err)
		assert.NotContains(t, followers, member)
		require.NoError(t, projects.ArchiveProject(ctx, thunderdome.ProjectOwnerFilter{TeamID: f.team}, f.teamProject, admin))
		assert.Empty(t, listed(member))
	})

	t.Run("a roadmap can say it is completed, on hold or cancelled too", func(t *testing.T) {
		roadmaps := &roadmap.Service{DB: d.DB, Logger: d.Logger}
		scope := thunderdome.RoadmapScope{TeamID: f.team}
		r, err := roadmaps.CreateRoadmap(ctx, scope, poster, thunderdome.RoadmapInput{Name: "2029"})
		require.NoError(t, err)
		for _, health := range []string{thunderdome.RoadmapHealthCompleted, thunderdome.RoadmapHealthOnHold, thunderdome.RoadmapHealthCancelled} {
			update, err := roadmaps.CreateRoadmapUpdate(ctx, scope, r.ID, thunderdome.ItemViewer{UserID: poster}, thunderdome.RoadmapUpdateInput{Health: health})
			require.NoError(t, err)
			assert.Equal(t, health, update.Health)
		}
	})
}

func TestProjectHealthEmail(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	notices := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)

	follower := insert(`INSERT INTO thunderdome.users (name, email, verified, type)
		VALUES ('follower', 'follower@thunderdome.dev', true, 'REGISTERED') RETURNING id`)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, follower)
	require.NoError(t, err)
	poster := insertUser(t, d)

	require.NoError(t, notices.NotifyProjectUpdate(ctx, f.teamProject, poster, thunderdome.RoadmapHealthCompleted, []string{follower}))

	queued, err := notices.ItemEmailClaim(ctx, 5, time.Minute, 50)
	require.NoError(t, err)
	var mine []thunderdome.QueuedItemEmail
	for _, q := range queued {
		if q.Type == thunderdome.NotificationTypeProjectHealth && q.UserEmail == "follower@thunderdome.dev" {
			mine = append(mine, q)
		}
	}
	require.Len(t, mine, 1)
	assert.Equal(t, f.teamProject, mine[0].ProjectID)
	assert.Equal(t, "team", mine[0].ProjectName)
	assert.Equal(t, thunderdome.RoadmapHealthCompleted, mine[0].Health)

	t.Run("no email once the person can't open the project", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.notification SET email_pending = true, email_attempts = 0,
			email_last_attempt_date = NULL WHERE user_id = $1`, follower)
		require.NoError(t, err)
		_, err = d.DB.Exec(`DELETE FROM thunderdome.team_user WHERE user_id = $1`, follower)
		require.NoError(t, err)

		queued, err := notices.ItemEmailClaim(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		for _, q := range queued {
			assert.NotEqual(t, "follower@thunderdome.dev", q.UserEmail)
		}
	})
}
