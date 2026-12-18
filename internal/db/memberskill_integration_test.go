package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestMemberSkills(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}

	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)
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

	set := func(userID, name string, learning bool, level string, mentor bool) error {
		return teams.MemberSkillSet(ctx, orgID, userID,
			thunderdome.MemberSkillUpdate{Name: name, Learning: learning, Level: level, Mentor: mentor})
	}
	profile := func(t *testing.T, userID, viewer string) *thunderdome.MemberProfile {
		p, err := teams.MemberProfileGet(ctx, orgID, userID, viewer, false)
		require.NoError(t, err)
		return p
	}
	entries := func(t *testing.T, userID, viewer string) []string {
		found := make([]string, 0)
		for _, s := range profile(t, userID, viewer).SkillEntries {
			entry := s.Name + "/" + s.Level
			if s.Learning {
				entry += "/learning"
			}
			if s.Mentor {
				entry += "/mentor"
			}
			if s.Pending {
				entry += "/pending"
			}
			found = append(found, entry)
		}
		return found
	}
	catalog := func(t *testing.T, viewer string) map[string]string {
		c, err := teams.OrganizationSkillCatalog(ctx, orgID, viewer, false)
		require.NoError(t, err)
		found := map[string]string{}
		for _, s := range c.Skills {
			found[s.Name] = s.ID
		}
		return found
	}
	show := func(userID string, shown bool) {
		require.NoError(t, teams.MemberProfileSave(ctx, orgID, userID,
			thunderdome.MemberProfileUpdate{ShowSkills: &shown}))
	}
	directory := func(t *testing.T) map[string][]string {
		list, err := teams.DirectoryList(ctx, thunderdome.DirectoryScope{OrganizationID: orgID}, thunderdome.DirectoryFilter{})
		require.NoError(t, err)
		found := map[string][]string{}
		for _, e := range list {
			found[e.Name] = e.Skills
		}
		return found
	}

	require.NoError(t, set(person, "Go", false, "expert", true))
	require.NoError(t, set(person, "Rust", true, "", false))

	t.Run("a profile holds what someone has and wants to learn, only the former counted", func(t *testing.T) {
		assert.Equal(t, []string{"Go/expert/mentor", "Rust//learning"}, entries(t, person, peer))
		assert.Equal(t, []string{"Go"}, directory(t)["Person"])
		require.NoError(t, set(person, "go", false, "advanced", false))
		assert.Equal(t, []string{"Go/advanced", "Rust//learning"}, entries(t, person, person))
		assert.ErrorIs(t, set(person, "Zig", true, "expert", false), thunderdome.ErrOrganizationSkillInvalid)
	})

	t.Run("hidden skills are hidden from admins and reveal nothing through the catalog", func(t *testing.T) {
		show(peer, false)
		require.NoError(t, set(peer, "Secret craft", false, "", false))
		assert.Empty(t, entries(t, peer, admin))
		assert.Empty(t, directory(t)["Peer"])
		assert.NotContains(t, catalog(t, admin), "Secret craft")
		assert.NotContains(t, catalog(t, person), "Secret craft")
		assert.Contains(t, catalog(t, peer), "Secret craft")

		show(peer, true)
		assert.Contains(t, catalog(t, person), "Secret craft")
		assert.Equal(t, []string{"Secret craft"}, directory(t)["Peer"])
	})

	t.Run("a closed catalog holds new skills for approval, hidden or not", func(t *testing.T) {
		require.NoError(t, teams.OrganizationSkillSettingsSave(ctx, orgID, false))
		require.NoError(t, set(peer, "Welding", false, "", false))
		assert.Contains(t, entries(t, peer, peer), "Welding//pending")
		assert.Contains(t, entries(t, peer, admin), "Welding//pending")
		assert.NotContains(t, entries(t, peer, person), "Welding//pending")
		assert.NotContains(t, directory(t)["Peer"], "Welding")

		show(peer, false)
		require.NoError(t, set(peer, "Juggling", false, "", false))
		assert.NotContains(t, catalog(t, admin), "Juggling")
		show(peer, true)
		assert.Contains(t, entries(t, peer, peer), "Juggling//pending", "showing it asks for approval")
		require.NoError(t, teams.OrganizationSkillSettingsSave(ctx, orgID, true))
	})

	t.Run("merging keeps the higher level, mentoring and having it", func(t *testing.T) {
		require.NoError(t, set(person, "Golang", true, "", false))
		require.NoError(t, set(peer, "Golang", false, "beginner", true))
		require.NoError(t, set(peer, "Go", false, "expert", false))
		ids := catalog(t, admin)
		require.NoError(t, teams.OrganizationSkillMerge(ctx, orgID, ids["Golang"], ids["Go"]))
		assert.Contains(t, entries(t, person, person), "Go/advanced")
		assert.Contains(t, entries(t, peer, peer), "Go/expert/mentor")
		assert.NotContains(t, catalog(t, admin), "Golang")
	})

	t.Run("a retired skill is kept but takes no new use", func(t *testing.T) {
		require.NoError(t, teams.OrganizationSkillStatusSet(ctx, orgID, catalog(t, admin)["Go"],
			thunderdome.OrganizationSkillActive, thunderdome.OrganizationSkillRetired))
		require.NoError(t, set(person, "Go", false, "expert", false))
		assert.ErrorIs(t, set(admin, "Go", false, "", false), thunderdome.ErrOrganizationSkillRetired)
	})

	t.Run("members remove their own, admins anyone's they can see, with a notice", func(t *testing.T) {
		rust := catalog(t, person)["Rust"]
		assert.ErrorIs(t, teams.MemberSkillRemove(ctx, orgID, peer, person, rust, false),
			thunderdome.ErrOrganizationMemberNotFound)
		require.NoError(t, teams.MemberSkillRemove(ctx, orgID, admin, person, rust, false))
		assert.NotContains(t, entries(t, person, person), "Rust//learning")
		var told int
		require.NoError(t, d.DB.QueryRow(`SELECT count(*) FROM thunderdome.notification
			WHERE user_id = $1 AND type = 'ORG_PROFILE_REMOVED'`, person).Scan(&told))
		assert.Equal(t, 1, told)

		show(person, false)
		goSkill := catalog(t, admin)["Go"]
		assert.ErrorIs(t, teams.MemberSkillRemove(ctx, orgID, admin, person, goSkill, false),
			thunderdome.ErrOrganizationSkillNotFound)
		require.NoError(t, teams.MemberSkillRemove(ctx, orgID, person, person, goSkill, false))
	})

	t.Run("copying from the account keeps its choice to hide", func(t *testing.T) {
		newcomer := newMember("Newcomer", "MEMBER")
		require.NoError(t, teams.DirectoryProfileSave(ctx, newcomer, &thunderdome.DirectoryProfile{
			Skills: []string{"Secret craft", "Baking"}, ShowSkills: false,
		}))
		assert.Equal(t, []string{"Secret craft", "Baking"}, profile(t, newcomer, newcomer).AccountSkills)
		require.NoError(t, teams.MemberProfileCopyAccount(ctx, orgID, newcomer))
		assert.ElementsMatch(t, []string{"Secret craft/", "Baking/"}, entries(t, newcomer, newcomer))
		assert.Empty(t, entries(t, newcomer, admin))
		assert.NotContains(t, catalog(t, admin), "Baking")
	})

	t.Run("an account is limited to its skills and a profile to its own", func(t *testing.T) {
		busy := newMember("Busy", "MEMBER")
		for i := range thunderdome.MemberSkillMaxPerMember {
			require.NoError(t, set(busy, "Skill "+string(rune('A'+i/26))+string(rune('a'+i%26)), false, "", false))
		}
		assert.ErrorIs(t, set(busy, "One more", false, "", false), thunderdome.ErrMemberSkillLimit)
	})
}
