package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestOrganizationProjectsInTrouble(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)
	day := func(n int) time.Time { return time.Date(2027, 3, n, 12, 0, 0, 0, time.UTC) }
	update := func(projectID string, health string, at time.Time) {
		exec(`INSERT INTO thunderdome.project_update (project_id, health, created_at) VALUES ($1, $2, $3)`,
			projectID, health, at)
	}
	list := func(viewerID string) []string {
		found, err := projects.GetOrganizationProjectsInTrouble(ctx, f.org, viewerID)
		require.NoError(t, err)
		require.NotNil(t, found)
		ids := make([]string, 0, len(found))
		for _, p := range found {
			ids = append(ids, p.ID)
		}

		return ids
	}

	assert.Empty(t, list(""), "a project without an update is not in trouble")

	update(f.orgProject, thunderdome.RoadmapHealthAtRisk, day(3))
	update(f.deptProject, thunderdome.RoadmapHealthOffTrack, day(1))
	update(f.teamProject, thunderdome.RoadmapHealthOffTrack, day(2))
	update(f.soloProject, thunderdome.RoadmapHealthOffTrack, day(4))

	found, err := projects.GetOrganizationProjectsInTrouble(ctx, f.org, "")
	require.NoError(t, err)
	require.Len(t, found, 3, "another owner's project is not the organization's")
	// off track comes before at risk, and then the newest
	assert.Equal(t, []string{f.teamProject, f.deptProject, f.orgProject},
		[]string{found[0].ID, found[1].ID, found[2].ID})
	assert.Equal(t, "TEAM", found[0].ProjectKey)
	assert.Equal(t, "team", found[0].Name)
	assert.Equal(t, thunderdome.RoadmapHealthOffTrack, found[0].Health)
	assert.True(t, day(2).Equal(found[0].HealthDate))

	t.Run("only those the viewer can open", func(t *testing.T) {
		member := insertUser(t, d)
		exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			f.org, member)
		assert.Empty(t, list(member))

		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, member)
		assert.Equal(t, []string{f.teamProject}, list(member))
	})

	t.Run("organization admins and public projects", func(t *testing.T) {
		userWithRole := func(role string) string {
			id := insertUser(t, d)
			exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)`,
				f.org, id, role)
			return id
		}
		assert.Equal(t, []string{f.teamProject, f.deptProject, f.orgProject}, list(userWithRole("ADMIN")))

		exec(`UPDATE thunderdome.project SET is_public = TRUE WHERE id = $1`, f.orgProject)
		assert.Equal(t, []string{f.orgProject}, list(userWithRole("MEMBER")))
	})

	t.Run("the latest update decides", func(t *testing.T) {
		update(f.teamProject, thunderdome.RoadmapHealthOnTrack, day(5))
		update(f.orgProject, thunderdome.RoadmapHealthOffTrack, day(6))
		assert.Equal(t, []string{f.orgProject, f.deptProject}, list(""))
	})

	t.Run("archived projects are left out", func(t *testing.T) {
		exec(`UPDATE thunderdome.project SET archived_at = NOW() WHERE id = $1`, f.orgProject)
		assert.Equal(t, []string{f.deptProject}, list(""))
	})
}
