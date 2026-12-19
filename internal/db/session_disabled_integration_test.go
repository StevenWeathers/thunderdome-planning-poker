package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDisabledMembersAndSessions(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	games := &poker.Service{DB: d.DB, Logger: d.Logger}
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	storyboards := &storyboard.Service{DB: d.DB, Logger: d.Logger}
	links := &wiki.Service{DB: d.DB, Logger: d.Logger}
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(t *testing.T, query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}

	f := newProjectFixture(insert)
	userID := insertUser(t, d)
	for _, m := range []struct{ table, column, id string }{
		{"organization_user", "organization_id", f.org},
		{"department_user", "department_id", f.dept},
		{"team_user", "team_id", f.team},
		{"team_user", "team_id", f.soloTeam},
	} {
		exec(t, `INSERT INTO thunderdome.`+m.table+` (`+m.column+`, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			m.id, userID)
	}

	// boards the user owns, facilitates and joined: one of their team, one of a project only, one of their own
	type board struct{ kind, id string }
	newBoard := func(kind string, teamID any, joinCode string) board {
		id := insert(`INSERT INTO thunderdome.`+kind+` (name, owner_id, team_id, join_code)
			VALUES ('integration', $1, $2, $3) RETURNING id`, userID, teamID, joinCode)
		// the game list expects every game to have a scale
		if kind == "poker" {
			exec(t, `UPDATE thunderdome.poker SET estimation_scale_id =
				(SELECT id FROM thunderdome.estimation_scale LIMIT 1) WHERE id = $1`, id)
		}
		exec(t, `INSERT INTO thunderdome.`+kind+`_user (`+kind+`_id, user_id) VALUES ($1, $2)`, id, userID)
		exec(t, `INSERT INTO thunderdome.`+kind+`_facilitator (`+kind+`_id, user_id) VALUES ($1, $2)`, id, userID)
		return board{kind, id}
	}
	kinds := []string{"poker", "retro", "storyboard"}
	var teamBoards, projectBoards, ownBoards, soloBoards []board
	for _, kind := range kinds {
		teamBoards = append(teamBoards, newBoard(kind, f.team, "code"))
		b := newBoard(kind, nil, "")
		exec(t, `INSERT INTO thunderdome.project_`+kind+` (project_id, `+kind+`_id) VALUES ($1, $2)`,
			f.orgProject, b.id)
		projectBoards = append(projectBoards, b)
		ownBoards = append(ownBoards, newBoard(kind, nil, "code"))
		soloBoards = append(soloBoards, newBoard(kind, f.soloTeam, ""))
	}

	confirm := map[string]func(string, string) error{
		"poker": games.ConfirmFacilitator, "retro": retros.RetroConfirmFacilitator,
		"storyboard": storyboards.ConfirmStoryboardFacilitator,
	}
	sessionTypes := map[string]thunderdome.SessionType{
		"poker": thunderdome.SessionTypePoker, "retro": thunderdome.SessionTypeRetro,
		"storyboard": thunderdome.SessionTypeStoryboard,
	}
	linkKinds := map[string]string{
		"poker": thunderdome.WikiLinkGame, "retro": thunderdome.WikiLinkRetro,
		"storyboard": thunderdome.WikiLinkStoryboard,
	}

	listed := func(t *testing.T) []string {
		t.Helper()
		var ids []string
		g, gameCount, err := games.GetGamesByUser(userID, 50, 0)
		require.NoError(t, err)
		for _, x := range g {
			ids = append(ids, x.ID)
		}
		r, retroCount, err := retros.RetroGetByUser(userID, 50, 0)
		require.NoError(t, err)
		for _, x := range r {
			ids = append(ids, x.ID)
		}
		s, boardCount, err := storyboards.GetStoryboardsByUser(userID, 50, 0)
		require.NoError(t, err)
		for _, x := range s {
			ids = append(ids, x.ID)
		}
		assert.Equal(t, len(ids), gameCount+retroCount+boardCount, "counts agree with the lists")
		return ids
	}

	// check asserts which of the boards the user is stopped from taking part in
	check := func(t *testing.T, blocked ...[]board) {
		t.Helper()
		stopped := map[string]bool{}
		for _, set := range blocked {
			for _, b := range set {
				stopped[b.id] = true
			}
		}
		mine := listed(t)
		targets, err := storyboards.GetStoryboardTransferTargets(ctx, userID)
		require.NoError(t, err)
		var offered []string
		for _, x := range targets {
			offered = append(offered, x.ID)
		}
		linkable, _, err := projects.GetLinkableSessions(ctx, thunderdome.ProjectSessionStoryboard, f.teamProject,
			userID, "", 50, 0)
		require.NoError(t, err)
		for _, x := range linkable {
			offered = append(offered, x.ID)
		}
		for _, set := range [][]board{teamBoards, projectBoards, ownBoards, soloBoards} {
			for _, b := range set {
				scope, err := teams.ViewerSessionScope(ctx, sessionTypes[b.kind], b.id, userID)
				require.NoError(t, err)
				assert.Equal(t, stopped[b.id], scope != nil && scope.Disabled, "%s %s disabled", b.kind, b.id)
				assert.Equal(t, !stopped[b.id], confirm[b.kind](b.id, userID) == nil, "%s facilitator", b.kind)
				if stopped[b.id] {
					assert.NotContains(t, mine, b.id, "%s list", b.kind)
					assert.NotContains(t, offered, b.id, "%s offered", b.kind)
				} else {
					assert.Contains(t, mine, b.id, "%s list", b.kind)
				}
			}
		}
		// a title is only kept back where the board can't be opened at all
		for _, b := range teamBoards {
			resolved, err := links.ResolveLinks(ctx, []thunderdome.WikiLinkRef{{Kind: linkKinds[b.kind], ID: b.id}},
				userID)
			require.NoError(t, err)
			require.Len(t, resolved, 1)
			assert.Equal(t, !stopped[b.id], resolved[0].Title != "", "%s link", b.kind)
		}
	}
	whileDisabled := func(t *testing.T, table, id string, assertions func()) {
		t.Helper()
		column := table[:len(table)-len("_user")] + "_id"
		set := `UPDATE thunderdome.` + table + ` SET disabled_date = CASE WHEN $3 THEN NOW() END
			WHERE ` + column + ` = $1 AND user_id = $2`
		exec(t, set, id, userID, true)
		defer exec(t, set, id, userID, false)
		assertions()
	}

	check(t)
	t.Run("organization", func(t *testing.T) {
		whileDisabled(t, "organization_user", f.org, func() { check(t, teamBoards, projectBoards) })
	})
	t.Run("department", func(t *testing.T) {
		// the organization's project isn't the department's
		whileDisabled(t, "department_user", f.dept, func() { check(t, teamBoards) })
	})
	t.Run("team", func(t *testing.T) {
		whileDisabled(t, "team_user", f.team, func() { check(t, teamBoards) })
	})
	t.Run("team outside an organization", func(t *testing.T) {
		whileDisabled(t, "team_user", f.soloTeam, func() { check(t, soloBoards) })
	})
	t.Run("admins above keep their authority", func(t *testing.T) {
		exec(t, `UPDATE thunderdome.organization_user SET role = 'ADMIN' WHERE user_id = $1`, userID)
		defer exec(t, `UPDATE thunderdome.organization_user SET role = 'MEMBER' WHERE user_id = $1`, userID)
		whileDisabled(t, "team_user", f.team, func() { check(t) })
	})
	check(t)
}
