package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestOrganizationSkillCatalog(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}

	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)
	otherOrgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('other') RETURNING id`)
	newMember := func(name, role string) string {
		id := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`, name)
		_, err := d.DB.Exec(
			`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)`,
			orgID, id, role)
		require.NoError(t, err)
		return id
	}
	admin := newMember("Admin", "ADMIN")
	person := newMember("Person", "MEMBER")
	peer := newMember("Peer", "MEMBER")

	create := func(userID, name, category string) (*thunderdome.OrganizationSkill, error) {
		skill := &thunderdome.OrganizationSkill{Name: name, Category: category}
		return skill, teams.OrganizationSkillCreate(ctx, orgID, userID, false, skill)
	}
	names := func(viewer string) []string {
		catalog, err := teams.OrganizationSkillCatalog(ctx, orgID, viewer, false)
		require.NoError(t, err)
		found := make([]string, 0)
		for _, s := range catalog.Skills {
			found = append(found, s.Name+"/"+s.Category+"/"+s.Status)
		}
		return found
	}

	golang, err := create(person, "Go", "Languages")
	require.NoError(t, err)

	t.Run("an open catalog takes a member's skill at once, under a name used once", func(t *testing.T) {
		assert.Equal(t, thunderdome.OrganizationSkillActive, golang.Status)
		_, err := create(peer, "gO", "")
		assert.ErrorIs(t, err, thunderdome.ErrDuplicateOrganizationSkill)
		rust, err := create(peer, "Rust", "languages")
		require.NoError(t, err)
		assert.Equal(t, "Languages", rust.Category, "a category keeps the casing it has")
	})

	require.NoError(t, teams.OrganizationSkillSettingsSave(ctx, orgID, false))

	var mine, theirs *thunderdome.OrganizationSkill
	t.Run("a closed catalog holds a member's skill for approval, seen by them and admins only", func(t *testing.T) {
		mine, err = create(person, "Welding", "Making")
		require.NoError(t, err)
		assert.Equal(t, thunderdome.OrganizationSkillPending, mine.Status)
		theirs, err = create(peer, "welding", "")
		require.NoError(t, err, "a pending name isn't given away to someone else")
		_, err = create(person, "Welding", "")
		assert.ErrorIs(t, err, thunderdome.ErrDuplicateOrganizationSkill)

		assert.Contains(t, names(person), "Welding/Making/pending")
		assert.NotContains(t, names(person), "welding//pending")
		catalog, err := teams.OrganizationSkillCatalog(ctx, orgID, admin, false)
		require.NoError(t, err)
		assert.True(t, catalog.IsAdmin)
		assert.False(t, catalog.OpenCatalog)
		var suggesters []string
		for _, s := range catalog.Skills {
			if s.Status == thunderdome.OrganizationSkillPending {
				suggesters = append(suggesters, s.SuggestedByName)
			}
		}
		assert.ElementsMatch(t, []string{"Person", "Peer"}, suggesters)
	})

	t.Run("approval puts a skill in use, a second of the same name can only be merged", func(t *testing.T) {
		approve := func(id string) error {
			return teams.OrganizationSkillStatusSet(ctx, orgID, id,
				thunderdome.OrganizationSkillPending, thunderdome.OrganizationSkillActive)
		}
		require.NoError(t, approve(mine.ID))
		assert.ErrorIs(t, approve(theirs.ID), thunderdome.ErrDuplicateOrganizationSkill)
		require.NoError(t, teams.OrganizationSkillMerge(ctx, orgID, theirs.ID, mine.ID))
		assert.ElementsMatch(t, []string{"Go/Languages/active", "Rust/Languages/active", "Welding/Making/active"}, names(admin))
		assert.ErrorIs(t, teams.OrganizationSkillMerge(ctx, orgID, mine.ID, mine.ID), thunderdome.ErrOrganizationSkillInvalid)
	})

	t.Run("a retired skill is hidden from members and takes no new use", func(t *testing.T) {
		require.NoError(t, teams.OrganizationSkillStatusSet(ctx, orgID, golang.ID,
			thunderdome.OrganizationSkillActive, thunderdome.OrganizationSkillRetired))
		assert.NotContains(t, names(person), "Go/Languages/retired")
		assert.Contains(t, names(admin), "Go/Languages/retired")
		_, err := create(person, "go", "")
		assert.ErrorIs(t, err, thunderdome.ErrOrganizationSkillRetired)
		assert.ErrorIs(t, teams.OrganizationSkillMerge(ctx, orgID, mine.ID, golang.ID), thunderdome.ErrOrganizationSkillInvalid)
	})

	t.Run("rejecting a pending skill removes it and tells who suggested it", func(t *testing.T) {
		pending, err := create(person, "Juggling", "")
		require.NoError(t, err)
		assert.ErrorIs(t, teams.OrganizationSkillReject(ctx, orgID, admin, mine.ID),
			thunderdome.ErrOrganizationSkillNotFound, "only a pending skill is rejected")
		require.NoError(t, teams.OrganizationSkillReject(ctx, orgID, admin, pending.ID))
		assert.NotContains(t, names(admin), "Juggling//pending")
		var told int
		require.NoError(t, d.DB.QueryRow(
			`SELECT count(*) FROM thunderdome.notification WHERE user_id = $1 AND type = 'ORG_SKILL_REJECTED'
			AND data->>'skill' = 'Juggling'`, person).Scan(&told))
		assert.Equal(t, 1, told)
	})

	t.Run("another organization's admins can't reach a skill", func(t *testing.T) {
		assert.ErrorIs(t, teams.OrganizationSkillUpdate(ctx, otherOrgID, mine.ID, "Taken", ""),
			thunderdome.ErrOrganizationSkillNotFound)
		assert.ErrorIs(t, teams.OrganizationSkillStatusSet(ctx, otherOrgID, mine.ID,
			thunderdome.OrganizationSkillActive, thunderdome.OrganizationSkillRetired),
			thunderdome.ErrOrganizationSkillNotFound)
	})

	t.Run("categories are renamed and joined, and the starter catalog skips what is there", func(t *testing.T) {
		require.NoError(t, teams.OrganizationSkillCategoryRename(ctx, orgID, "Languages", "languages"))
		assert.Contains(t, names(admin), "Rust/languages/active")
		require.NoError(t, teams.OrganizationSkillCategoryRename(ctx, orgID, "Making", "LANGUAGES"))
		assert.Contains(t, names(admin), "Welding/languages/active")

		require.NoError(t, teams.OrganizationSkillStarterAdd(ctx, orgID))
		require.NoError(t, teams.OrganizationSkillStarterAdd(ctx, orgID))
		all := names(admin)
		// the starter catalog's Go is already there, retired
		assert.Len(t, all, len(thunderdome.StarterOrganizationSkills)+2)
		assert.Contains(t, all, "Java/languages/active")
	})
}
