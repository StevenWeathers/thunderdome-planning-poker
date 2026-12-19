package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWorkItemSkills(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)

	newUser := func(name string) string {
		return insert(`INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`, name)
	}
	newMember := func(name string) string {
		id := newUser(name)
		exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			f.org, id)
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, id)
		return id
	}
	actor, ada, hidden, away := newMember("Actor"), newMember("Ada"), newMember("Hidden"), newMember("Away")
	// on the team's project without being in the organization
	outsider := newUser("Outsider")
	exec(`INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.teamProject, outsider)

	skill := func(org, name, status string, unlisted bool) string {
		return insert(`INSERT INTO thunderdome.organization_skill (organization_id, name, status, unlisted)
			VALUES ($1, $2, $3, $4) RETURNING id`, org, name, status, unlisted)
	}
	golang := skill(f.org, "Go", "active", false)
	sql := skill(f.org, "SQL", "active", false)
	retired := skill(f.org, "COBOL", "retired", false)
	pending := skill(f.org, "Welding", "pending", false)
	unlisted := skill(f.org, "Secret", "active", true)
	otherOrg := insert(`INSERT INTO thunderdome.organization (name) VALUES ('other') RETURNING id`)
	foreign := skill(otherOrg, "Go", "active", false)

	has := func(userID, skillID string, learning bool, level int) {
		exec(`INSERT INTO thunderdome.organization_member_skill (organization_id, user_id, skill_id, learning, level)
			VALUES ($1, $2, $3, $4, $5)`, f.org, userID, skillID, learning, level)
	}
	has(ada, golang, false, 4)
	has(ada, sql, true, 0)
	has(hidden, golang, false, 3)
	exec(`INSERT INTO thunderdome.organization_member_profile (organization_id, user_id, show_skills)
		VALUES ($1, $2, FALSE)`, f.org, hidden)
	has(away, golang, false, 2)
	exec(`UPDATE thunderdome.organization_user SET disabled_date = NOW() WHERE organization_id = $1 AND user_id = $2`,
		f.org, away)

	create := func(projectID string, skillIDs ...string) (*thunderdome.Item, error) {
		lookups, err := items.GetProjectItemLookups(ctx, projectID)
		require.NoError(t, err)
		var typeID string
		for _, entry := range lookups.Types {
			if entry.Key == "task" {
				typeID = entry.ID
			}
		}
		input := thunderdome.ItemInput{Title: "Work", TypeID: typeID, SkillIDs: &skillIDs, ActorID: actor}
		require.NoError(t, input.Normalize())
		return items.CreateItem(ctx, projectID, actor, input)
	}
	patch := func(projectID, itemID string, skillIDs ...string) (*thunderdome.Item, error) {
		ids := append([]string{}, skillIDs...)
		return items.PatchItem(ctx, projectID, itemID, thunderdome.ItemPatch{SkillIDs: &ids, ActorID: actor})
	}
	names := func(item *thunderdome.Item) []string {
		found := make([]string, 0)
		for _, s := range item.Skills {
			found = append(found, s.Name)
		}
		return found
	}

	item, err := create(f.teamProject, sql, golang)
	require.NoError(t, err)

	t.Run("an item keeps the skills it needs, in order of name", func(t *testing.T) {
		assert.Equal(t, []string{"Go", "SQL"}, names(item))
		renamed, err := items.PatchItem(ctx, f.teamProject, item.ID,
			thunderdome.ItemPatch{Title: new("Renamed"), ActorID: actor})
		require.NoError(t, err)
		assert.Equal(t, []string{"Go", "SQL"}, names(renamed), "a change that doesn't name skills keeps them")
	})

	t.Run("the choices are the listed skills in use", func(t *testing.T) {
		catalog, err := items.GetProjectItemSkillCatalog(ctx, f.teamProject)
		require.NoError(t, err)
		assert.True(t, catalog.Enabled)
		found := make([]string, 0)
		for _, s := range catalog.Skills {
			found = append(found, s.Name)
		}
		assert.Equal(t, []string{"Go", "SQL"}, found)
	})

	t.Run("pending, retired, unlisted and foreign skills can't be added", func(t *testing.T) {
		for _, id := range []string{retired, pending, unlisted, foreign} {
			_, err := patch(f.teamProject, item.ID, golang, id)
			assert.ErrorIs(t, err, thunderdome.ErrItemSkillInvalid)
		}
	})

	t.Run("a skill retired later stays", func(t *testing.T) {
		exec(`UPDATE thunderdome.organization_skill SET status = 'retired' WHERE id = $1`, sql)
		defer exec(`UPDATE thunderdome.organization_skill SET status = 'active' WHERE id = $1`, sql)
		kept, err := patch(f.teamProject, item.ID, golang, sql)
		require.NoError(t, err)
		require.Len(t, kept.Skills, 2)
		assert.True(t, kept.Skills[1].Retired)
	})

	t.Run("changes are kept in the history", func(t *testing.T) {
		made, err := create(f.teamProject)
		require.NoError(t, err)
		_, err = patch(f.teamProject, made.ID, golang)
		require.NoError(t, err)
		var to string
		require.NoError(t, d.DB.QueryRow(`SELECT new_value->0->>'name' FROM thunderdome.project_item_history
			WHERE item_id = $1 AND field = 'skills'`, made.ID).Scan(&to))
		assert.Equal(t, "Go", to)
	})

	t.Run("holders are members who show their skills, seen only by members", func(t *testing.T) {
		holders := func(viewer string, admin bool) []string {
			found, err := items.GetItemSkillHolders(ctx, f.teamProject, item.ID, viewer, admin)
			require.NoError(t, err)
			said := make([]string, 0)
			for _, h := range found {
				require.Equal(t, ada, h.UserID, "nobody else is shown")
				if h.Learning {
					said = append(said, h.SkillID+" learning")
				} else {
					said = append(said, h.SkillID+" "+h.Level)
				}
			}
			return said
		}
		assert.ElementsMatch(t, []string{golang + " expert", sql + " learning"}, holders(actor, false))
		assert.Empty(t, holders(outsider, false))
		assert.Len(t, holders(outsider, true), 2, "a global admin sees them")
	})

	t.Run("an item of another project is not found", func(t *testing.T) {
		_, err := items.GetItemSkillHolders(ctx, f.orgProject, item.ID, actor, false)
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
	})

	t.Run("nothing is shown without an organization or with profiles off", func(t *testing.T) {
		catalog, err := items.GetProjectItemSkillCatalog(ctx, f.soloProject)
		require.NoError(t, err)
		assert.False(t, catalog.Enabled)
		_, err = create(f.soloProject, golang)
		assert.ErrorIs(t, err, thunderdome.ErrItemSkillInvalid)

		exec(`UPDATE thunderdome.organization SET profiles_enabled = FALSE WHERE id = $1`, f.org)
		defer exec(`UPDATE thunderdome.organization SET profiles_enabled = TRUE WHERE id = $1`, f.org)
		catalog, err = items.GetProjectItemSkillCatalog(ctx, f.teamProject)
		require.NoError(t, err)
		assert.False(t, catalog.Enabled)
		assert.Empty(t, catalog.Skills)
		off, err := patch(f.teamProject, item.ID)
		require.NoError(t, err, "clearing what can't be seen changes nothing")
		assert.Empty(t, off.Skills)
		found, err := items.GetItemSkillHolders(ctx, f.teamProject, item.ID, actor, false)
		require.NoError(t, err)
		assert.Empty(t, found)

		var stored int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item_skill WHERE item_id = $1`,
			item.ID).Scan(&stored))
		assert.Equal(t, 2, stored)
	})

	t.Run("a clone takes the skills still in use", func(t *testing.T) {
		made, err := create(f.teamProject, golang, sql)
		require.NoError(t, err)
		exec(`UPDATE thunderdome.organization_skill SET status = 'retired' WHERE id = $1`, sql)
		defer exec(`UPDATE thunderdome.organization_skill SET status = 'active' WHERE id = $1`, sql)
		clone, err := items.CloneItem(ctx, f.teamProject, made.ID, actor, "")
		require.NoError(t, err)
		assert.Equal(t, []string{"Go"}, names(clone))
	})

	t.Run("a move keeps skills within an organization and drops them outside it", func(t *testing.T) {
		made, err := create(f.teamProject, golang)
		require.NoError(t, err)
		moved, err := items.MoveItemToProject(ctx, f.teamProject, made.ID, actor, f.orgProject,
			thunderdome.ItemMoveMapping{}, false)
		require.NoError(t, err)
		assert.Equal(t, []string{"Go"}, names(moved))

		away, err := items.MoveItemToProject(ctx, f.orgProject, made.ID, actor, f.soloProject,
			thunderdome.ItemMoveMapping{}, false)
		require.NoError(t, err)
		assert.Empty(t, away.Skills)
		var stored int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item_skill WHERE item_id = $1`,
			made.ID).Scan(&stored))
		assert.Zero(t, stored)
	})

	skillHistory := func(projectID, itemID string) int {
		entries, count, err := items.ListItemHistory(ctx, projectID, itemID, 100, 0)
		require.NoError(t, err)
		assert.Len(t, entries, count)
		found := 0
		for _, entry := range entries {
			if entry.Field == thunderdome.ItemHistorySkills {
				found++
			}
		}
		return found
	}

	t.Run("with profiles off, history and clones say nothing about skills", func(t *testing.T) {
		made, err := create(f.teamProject)
		require.NoError(t, err)
		_, err = patch(f.teamProject, made.ID, golang)
		require.NoError(t, err)
		assert.Equal(t, 1, skillHistory(f.teamProject, made.ID))

		exec(`UPDATE thunderdome.organization SET profiles_enabled = FALSE WHERE id = $1`, f.org)
		defer exec(`UPDATE thunderdome.organization SET profiles_enabled = TRUE WHERE id = $1`, f.org)
		assert.Zero(t, skillHistory(f.teamProject, made.ID))
		clone, err := items.CloneItem(ctx, f.teamProject, made.ID, actor, "")
		require.NoError(t, err)
		var stored int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item_skill WHERE item_id = $1`,
			clone.ID).Scan(&stored))
		assert.Zero(t, stored)
	})

	t.Run("an item or project that changes organization forgets its skills", func(t *testing.T) {
		otherProject := insert(`INSERT INTO thunderdome.project (project_key, name, organization_id)
			VALUES ('OTH', 'other', $1) RETURNING id`, otherOrg)

		made, err := create(f.teamProject)
		require.NoError(t, err)
		_, err = patch(f.teamProject, made.ID, golang)
		require.NoError(t, err)
		_, err = items.MoveItemToProject(ctx, f.teamProject, made.ID, actor, otherProject,
			thunderdome.ItemMoveMapping{}, false)
		require.NoError(t, err)
		assert.Zero(t, skillHistory(otherProject, made.ID), "another organization never reads the names")

		reassigned := insert(`INSERT INTO thunderdome.project (project_key, name, organization_id)
			VALUES ('RE', 'reassigned', $1) RETURNING id`, f.org)
		kept, err := create(reassigned, golang)
		require.NoError(t, err)
		_, err = patch(reassigned, kept.ID)
		require.NoError(t, err)
		_, err = patch(reassigned, kept.ID, golang)
		require.NoError(t, err)

		projects := &project.Service{DB: d.DB, Logger: d.Logger}
		require.NoError(t, projects.UpdateProject(ctx,
			&thunderdome.Project{ID: reassigned, Name: "reassigned", OrganizationID: &otherOrg}))
		assert.Zero(t, skillHistory(reassigned, kept.ID))
		var stored int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item_skill WHERE item_id = $1`,
			kept.ID).Scan(&stored))
		assert.Zero(t, stored)
	})

	t.Run("merging skills carries them to items, once", func(t *testing.T) {
		both, err := create(f.teamProject, golang, sql)
		require.NoError(t, err)
		one, err := create(f.teamProject, sql)
		require.NoError(t, err)
		require.NoError(t, teams.OrganizationSkillMerge(ctx, f.org, sql, golang))
		for _, id := range []string{both.ID, one.ID} {
			merged, err := items.GetItem(ctx, f.teamProject, id)
			require.NoError(t, err)
			assert.Equal(t, []string{"Go"}, names(merged))
		}
	})
}
