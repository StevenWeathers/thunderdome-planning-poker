package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSkillGaps(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)

	newUser := func(name string) string {
		return insert(`INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`, name)
	}
	newMember := func(name string, teams ...string) string {
		id := newUser(name)
		exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			f.org, id)
		for _, teamID := range teams {
			exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, id)
		}
		return id
	}
	actor, ada, grace := newMember("Actor", f.team), newMember("Ada", f.team), newMember("Grace", f.team)
	// in the organization, so assignable to its team's project only through the project itself
	elsewhere := newMember("Elsewhere")
	exec(`INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.teamProject, elsewhere)
	hidden, away := newMember("Hidden", f.team), newMember("Away", f.team)
	outsider := newUser("Outsider")
	exec(`INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.teamProject, outsider)

	skill := func(name string) string {
		return insert(`INSERT INTO thunderdome.organization_skill (organization_id, name) VALUES ($1, $2)
			RETURNING id`, f.org, name)
	}
	two, one, learned, nobody, done := skill("A two"), skill("B one"), skill("C learned"), skill("D nobody"),
		skill("E done")
	has := func(userID, skillID string, learning bool) {
		level := 2
		if learning {
			level = 0
		}
		exec(`INSERT INTO thunderdome.organization_member_skill (organization_id, user_id, skill_id, learning, level)
			VALUES ($1, $2, $3, $4, $5)`, f.org, userID, skillID, learning, level)
	}
	has(ada, two, false)
	has(grace, two, false)
	has(ada, one, false)
	has(grace, one, true)
	has(elsewhere, one, false)
	has(ada, learned, true)
	// none of these count
	for _, userID := range []string{hidden, away} {
		has(userID, nobody, false)
	}
	exec(`INSERT INTO thunderdome.organization_member_profile (organization_id, user_id, show_skills)
		VALUES ($1, $2, FALSE)`, f.org, hidden)
	exec(`UPDATE thunderdome.organization_user SET disabled_date = NOW() WHERE organization_id = $1 AND user_id = $2`,
		f.org, away)

	sprint, err := items.CreateSprint(ctx, f.teamProject, actor,
		thunderdome.SprintInput{Name: "Team sprint", TeamID: f.team})
	require.NoError(t, err)
	whole, err := items.CreateSprint(ctx, f.teamProject, actor, thunderdome.SprintInput{Name: "Whole sprint"})
	require.NoError(t, err)
	release, err := items.CreateRelease(ctx, f.teamProject, actor, thunderdome.ReleaseInput{Name: "1.0"})
	require.NoError(t, err)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	var typeID, doneID string
	for _, entry := range lookups.Types {
		if entry.Key == "task" {
			typeID = entry.ID
		}
	}
	for _, entry := range lookups.Statuses {
		if entry.Category == thunderdome.ItemCategoryDone {
			doneID = entry.ID
		}
	}
	create := func(title string, skillIDs ...string) *thunderdome.Item {
		input := thunderdome.ItemInput{Title: title, TypeID: typeID, SkillIDs: &skillIDs, ActorID: actor}
		require.NoError(t, input.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, actor, input)
		require.NoError(t, err)
		return item
	}
	open := create("Open", two, one, learned, nobody)
	finished := create("Finished", done)
	exec(`UPDATE thunderdome.project_item SET status_id = $1 WHERE id = $2`, doneID, finished.ID)

	place := func(column, id string) {
		exec(`UPDATE thunderdome.project_item SET sprint_id = NULL, release_id = NULL WHERE project_id = $1`,
			f.teamProject)
		exec(`UPDATE thunderdome.project_item SET `+column+` = $1 WHERE id IN ($2, $3)`, id, open.ID, finished.ID)
	}
	coverage := func(gaps *thunderdome.SkillGaps) map[string]string {
		found := map[string]string{}
		for _, gap := range gaps.Gaps {
			found[gap.ID] = gap.Coverage
			require.Len(t, gap.Items, 1)
			assert.Equal(t, open.ItemKey, gap.Items[0].ItemKey)
		}
		return found
	}

	t.Run("a team's sprint counts that team", func(t *testing.T) {
		place("sprint_id", sprint.ID)
		gaps, err := items.GetSprintSkillGaps(ctx, f.teamProject, sprint.ID, actor, false)
		require.NoError(t, err)
		assert.True(t, gaps.Enabled)
		assert.Equal(t, 4, gaps.Needed, "finished work needs nothing")
		assert.Equal(t, map[string]string{one: "one", learned: "learners", nobody: "none"}, coverage(gaps))
	})

	t.Run("a sprint of the whole project and a release count everyone assignable", func(t *testing.T) {
		wider := map[string]string{learned: "learners", nobody: "none"}
		place("sprint_id", whole.ID)
		gaps, err := items.GetSprintSkillGaps(ctx, f.teamProject, whole.ID, actor, false)
		require.NoError(t, err)
		assert.Equal(t, wider, coverage(gaps))

		place("release_id", release.ID)
		gaps, err = items.GetReleaseSkillGaps(ctx, f.teamProject, release.ID, actor, false)
		require.NoError(t, err)
		assert.Equal(t, wider, coverage(gaps))
	})

	t.Run("only the organization's members are told", func(t *testing.T) {
		gaps, err := items.GetReleaseSkillGaps(ctx, f.teamProject, release.ID, outsider, false)
		require.NoError(t, err)
		assert.False(t, gaps.Enabled)
		assert.Empty(t, gaps.Gaps)

		gaps, err = items.GetReleaseSkillGaps(ctx, f.teamProject, release.ID, outsider, true)
		require.NoError(t, err)
		assert.True(t, gaps.Enabled)
	})

	t.Run("another project's sprint and release are not found", func(t *testing.T) {
		_, err := items.GetSprintSkillGaps(ctx, f.orgProject, sprint.ID, actor, false)
		assert.ErrorIs(t, err, thunderdome.ErrSprintNotFound)
		_, err = items.GetReleaseSkillGaps(ctx, f.orgProject, release.ID, actor, false)
		assert.ErrorIs(t, err, thunderdome.ErrReleaseNotFound)
	})

	t.Run("hidden with profiles off", func(t *testing.T) {
		exec(`UPDATE thunderdome.organization SET profiles_enabled = FALSE WHERE id = $1`, f.org)
		gaps, err := items.GetReleaseSkillGaps(ctx, f.teamProject, release.ID, actor, false)
		require.NoError(t, err)
		assert.False(t, gaps.Enabled)
		assert.Empty(t, gaps.Gaps)
	})
}
