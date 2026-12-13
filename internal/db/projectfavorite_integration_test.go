package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestProjectFavorites(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)

	// the team's projects are listed newest first, and a person's own by name
	oldest := insert(`INSERT INTO thunderdome.project (project_key, name, team_id, created_at)
		VALUES ('OLD', 'zeta', $1, now() - interval '3 days') RETURNING id`, f.team)
	newest := insert(`INSERT INTO thunderdome.project (project_key, name, team_id, created_at)
		VALUES ('NEW', 'alpha', $1, now() + interval '1 day') RETURNING id`, f.team)
	teamUser := func() string {
		id := insertUser(t, d)
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, id)

		return id
	}
	me, you := teamUser(), teamUser()
	byTeam := func(viewer string, opts thunderdome.ProjectListOptions) []*thunderdome.Project {
		list, count, err := projects.GetProjectsByTeam(ctx, f.team, viewer, 50, 0, opts)
		require.NoError(t, err)
		assert.Equal(t, len(list), count)

		return list
	}
	ids := func(list []*thunderdome.Project) []string {
		out := make([]string, 0, len(list))
		for _, p := range list {
			out = append(out, p.ID)
		}

		return out
	}
	mine := func(opts thunderdome.ProjectListOptions) []*thunderdome.UserProject {
		list, count, err := projects.GetUserProjects(ctx, me, 50, 0, opts)
		require.NoError(t, err)
		assert.Equal(t, len(list), count)

		return list
	}

	t.Run("nothing is a favorite until it is marked", func(t *testing.T) {
		list := byTeam(me, thunderdome.ProjectListOptions{FavoriteOf: me})
		require.Len(t, list, 3)
		assert.Equal(t, []string{newest, f.teamProject, oldest}, ids(list))
		for _, p := range list {
			assert.False(t, p.IsFavorite)
		}
		assert.Empty(t, byTeam(me, thunderdome.ProjectListOptions{FavoriteOf: me, FavoritesOnly: true}))

		favorite, err := projects.IsProjectFavorite(ctx, oldest, me)
		require.NoError(t, err)
		assert.False(t, favorite)
	})

	t.Run("a favorite is only the person's own, once, and comes first in each list", func(t *testing.T) {
		require.NoError(t, projects.SetProjectFavorite(ctx, oldest, me, true))
		require.NoError(t, projects.SetProjectFavorite(ctx, oldest, me, true))
		var rows int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_favorite WHERE project_id = $1`,
			oldest).Scan(&rows))
		assert.Equal(t, 1, rows)

		list := byTeam(me, thunderdome.ProjectListOptions{FavoriteOf: me})
		assert.Equal(t, []string{oldest, newest, f.teamProject}, ids(list))
		assert.True(t, list[0].IsFavorite)
		assert.False(t, list[1].IsFavorite)

		// someone else sees the usual order, and nothing flagged
		list = byTeam(you, thunderdome.ProjectListOptions{FavoriteOf: you})
		assert.Equal(t, []string{newest, f.teamProject, oldest}, ids(list))
		for _, p := range list {
			assert.False(t, p.IsFavorite)
		}
		// and a list made for no one flags no one's
		list = byTeam(me, thunderdome.ProjectListOptions{})
		assert.Equal(t, []string{newest, f.teamProject, oldest}, ids(list))
		assert.False(t, list[2].IsFavorite)

		only := byTeam(me, thunderdome.ProjectListOptions{FavoriteOf: me, FavoritesOnly: true})
		assert.Equal(t, []string{oldest}, ids(only))

		// the page after the favorites carries on in the usual order
		page, count, err := projects.GetProjectsByTeam(ctx, f.team, me, 1, 1, thunderdome.ProjectListOptions{FavoriteOf: me})
		require.NoError(t, err)
		assert.Equal(t, 3, count)
		assert.Equal(t, []string{newest}, ids(page))

		favorite, err := projects.IsProjectFavorite(ctx, oldest, me)
		require.NoError(t, err)
		assert.True(t, favorite)
		favorite, err = projects.IsProjectFavorite(ctx, oldest, you)
		require.NoError(t, err)
		assert.False(t, favorite)
	})

	t.Run("the projects of a person come with their favorites first, by name after", func(t *testing.T) {
		list := mine(thunderdome.ProjectListOptions{})
		require.Len(t, list, 3)
		assert.Equal(t, oldest, list[0].ID)
		assert.True(t, list[0].IsFavorite)
		assert.Equal(t, "alpha", list[1].Name)
		assert.False(t, list[1].IsFavorite)
		assert.Equal(t, "team", list[2].Name)

		only := mine(thunderdome.ProjectListOptions{FavoritesOnly: true})
		require.Len(t, only, 1)
		assert.Equal(t, oldest, only[0].ID)
		assert.Equal(t, "zeta", only[0].Name)
	})

	t.Run("a global admin's list, which isn't limited to what they can open, still has their favorites", func(t *testing.T) {
		admin := insertUser(t, d)
		require.NoError(t, projects.SetProjectFavorite(ctx, newest, admin, true))

		list := byTeam("", thunderdome.ProjectListOptions{FavoriteOf: admin})
		assert.Equal(t, newest, list[0].ID)
		assert.True(t, list[0].IsFavorite)
		assert.Equal(t, []string{newest}, ids(byTeam("", thunderdome.ProjectListOptions{FavoriteOf: admin, FavoritesOnly: true})))
	})

	t.Run("taking it back leaves the others, and taking back what isn't marked is fine", func(t *testing.T) {
		require.NoError(t, projects.SetProjectFavorite(ctx, newest, me, true))
		require.NoError(t, projects.SetProjectFavorite(ctx, oldest, me, false))
		require.NoError(t, projects.SetProjectFavorite(ctx, oldest, me, false))

		assert.Equal(t, []string{newest}, ids(byTeam(me, thunderdome.ProjectListOptions{FavoriteOf: me, FavoritesOnly: true})))
		require.NoError(t, projects.SetProjectFavorite(ctx, oldest, me, true))
	})

	t.Run("an archived project keeps its star, and is listed only with the archived", func(t *testing.T) {
		exec(`UPDATE thunderdome.project SET archived_at = now() WHERE id = $1`, oldest)

		assert.NotContains(t, ids(byTeam(me, thunderdome.ProjectListOptions{FavoriteOf: me})), oldest)
		assert.NotContains(t, ids(byTeam(me, thunderdome.ProjectListOptions{FavoriteOf: me, FavoritesOnly: true})), oldest)
		assert.Len(t, mine(thunderdome.ProjectListOptions{FavoritesOnly: true}), 1)

		with := byTeam(me, thunderdome.ProjectListOptions{FavoriteOf: me, IncludeArchived: true})
		assert.Equal(t, newest, with[0].ID)
		assert.Contains(t, ids(with), oldest)
		for _, p := range with {
			assert.Equal(t, p.ID == oldest || p.ID == newest, p.IsFavorite, p.ID)
		}
		assert.Len(t, mine(thunderdome.ProjectListOptions{FavoritesOnly: true, IncludeArchived: true}), 2)

		favorite, err := projects.IsProjectFavorite(ctx, oldest, me)
		require.NoError(t, err)
		assert.True(t, favorite)

		// restoring brings it back as it was
		exec(`UPDATE thunderdome.project SET archived_at = NULL WHERE id = $1`, oldest)
		assert.Len(t, mine(thunderdome.ProjectListOptions{FavoritesOnly: true}), 2)
	})

	t.Run("a star on a project the person can't open shows nowhere", func(t *testing.T) {
		outsider := insertUser(t, d)
		exec(`INSERT INTO thunderdome.project_favorite (project_id, user_id) VALUES ($1, $2)`, f.teamProject, outsider)

		list, count, err := projects.GetUserProjects(ctx, outsider, 50, 0, thunderdome.ProjectListOptions{FavoritesOnly: true})
		require.NoError(t, err)
		assert.Empty(t, list)
		assert.Zero(t, count)

		// until they are let in
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'VIEWER')`, f.team, outsider)
		list, _, err = projects.GetUserProjects(ctx, outsider, 50, 0, thunderdome.ProjectListOptions{FavoritesOnly: true})
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Equal(t, f.teamProject, list[0].ID)
	})

	t.Run("stars go with the project and with the person", func(t *testing.T) {
		leaving := insertUser(t, d)
		require.NoError(t, projects.SetProjectFavorite(ctx, f.soloProject, leaving, true))
		require.NoError(t, projects.SetProjectFavorite(ctx, newest, leaving, true))
		count := func(where string, id string) (n int) {
			require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_favorite WHERE `+where, id).Scan(&n))

			return n
		}
		assert.Equal(t, 2, count("user_id = $1", leaving))

		exec(`DELETE FROM thunderdome.users WHERE id = $1`, leaving)
		assert.Zero(t, count("user_id = $1", leaving))

		before := count("project_id = $1", newest)
		require.Positive(t, before)
		exec(`DELETE FROM thunderdome.project WHERE id = $1`, newest)
		assert.Zero(t, count("project_id = $1", newest))
	})
}
