package db_test

import (
	"context"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestMemberCredentials(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}

	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)
	newMember := func(name string, role string) string {
		id := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`, name)
		execSQL(t, d, `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)`,
			orgID, id, role)
		return id
	}
	admin, amy, ben := newMember("Admin", "ADMIN"), newMember("Amy", "MEMBER"), newMember("Ben", "MEMBER")

	scope := thunderdome.DirectoryScope{OrganizationID: orgID}
	records := func(t *testing.T, userID, viewerID string) map[string]*thunderdome.MemberCredential {
		t.Helper()
		p, err := teams.MemberProfileGet(ctx, orgID, userID, viewerID, false)
		require.NoError(t, err)
		found := map[string]*thunderdome.MemberCredential{}
		for _, c := range p.Credentials {
			found[c.Name] = c
		}
		return found
	}
	holders := func(t *testing.T, certification, viewerID string) []string {
		t.Helper()
		entries, _, err := teams.DirectoryPage(ctx, scope,
			thunderdome.DirectoryFilter{Certification: certification, ViewerID: viewerID})
		require.NoError(t, err)
		names := make([]string, 0)
		for _, e := range entries {
			names = append(names, e.Name)
		}
		return names
	}
	options := func(t *testing.T, viewerID string) []string {
		t.Helper()
		o, err := teams.DirectoryFilterOptions(ctx, scope, viewerID, false)
		require.NoError(t, err)
		return o.Certifications
	}
	notices := func(userID, kind string) int {
		return countRows(t, d, `SELECT count(*) FROM thunderdome.notification WHERE user_id = $1 AND type = $2`,
			userID, kind)
	}
	show := func(t *testing.T, shown bool) {
		t.Helper()
		require.NoError(t, teams.MemberProfileSave(ctx, orgID, amy, thunderdome.MemberProfileUpdate{ShowCredentials: &shown}))
	}

	require.NoError(t, teams.MemberSkillSet(ctx, orgID, amy, thunderdome.MemberSkillUpdate{Name: "Cloud"}))
	skillID := insertID(t, d, `SELECT id FROM thunderdome.organization_skill WHERE organization_id = $1`, orgID)

	own := thunderdome.MemberCredentialInput{
		Kind: "certification", Name: "cka", EarnedDate: "2024-01-02", SkillIDs: []string{skillID},
	}
	ownID, err := teams.MemberCredentialAdd(ctx, orgID, amy, amy, false, own)
	require.NoError(t, err)
	_, err = teams.MemberCredentialAdd(ctx, orgID, amy, amy, false,
		thunderdome.MemberCredentialInput{Kind: "course", Name: "Old", ExpiryDate: "2000-01-01"})
	require.NoError(t, err)

	t.Run("a known certification gives records its spelling", func(t *testing.T) {
		known := &thunderdome.OrganizationCredential{Kind: "certification", Name: "CKA"}
		require.NoError(t, teams.OrganizationCredentialSave(ctx, orgID, known))
		assert.ErrorIs(t, teams.OrganizationCredentialSave(ctx, orgID,
			&thunderdome.OrganizationCredential{Kind: "other", Name: "Cka"}), thunderdome.ErrDuplicateOrganizationCredential)

		found := records(t, amy, ben)
		require.Contains(t, found, "CKA")
		assert.Equal(t, []thunderdome.CredentialSkill{{ID: skillID, Name: "Cloud"}}, found["CKA"].Skills)
		assert.True(t, found["Old"].Expired)

		known.Name = "Certified Kubernetes Administrator"
		require.NoError(t, teams.OrganizationCredentialSave(ctx, orgID, known))
		assert.Contains(t, records(t, amy, ben), known.Name)
		require.NoError(t, teams.OrganizationCredentialDelete(ctx, orgID, known.ID))
		assert.Contains(t, records(t, amy, ben), known.Name, "records outlive the known entry")
	})
	const name = "Certified Kubernetes Administrator"
	own.Name = name

	t.Run("expired records are left out of the directory", func(t *testing.T) {
		assert.Equal(t, []string{"Amy"}, holders(t, name, ben))
		assert.Empty(t, holders(t, "Old", ben))
		assert.Equal(t, []string{name}, options(t, ben))
	})

	t.Run("only admins add for others", func(t *testing.T) {
		_, err := teams.MemberCredentialAdd(ctx, orgID, ben, amy, false,
			thunderdome.MemberCredentialInput{Kind: "other", Name: "Nope"})
		assert.ErrorIs(t, err, thunderdome.ErrOrganizationMemberNotFound)
		assert.ErrorIs(t, teams.MemberCredentialDelete(ctx, orgID, ben, amy, ownID, false),
			thunderdome.ErrOrganizationMemberNotFound)
		assert.ErrorIs(t, teams.MemberCredentialDelete(ctx, orgID, admin, amy, ownID, false),
			thunderdome.ErrCredentialNotFound, "admins only delete what admins added")
	})

	addedID, err := teams.MemberCredentialAdd(ctx, orgID, admin, amy, false,
		thunderdome.MemberCredentialInput{Kind: "other", Name: "First Aid"})
	require.NoError(t, err)
	assert.Equal(t, 1, notices(amy, thunderdome.NotificationTypeOrgCredentialAdded))

	t.Run("hiding leaves admins only what they added or verified", func(t *testing.T) {
		show(t, false)
		assert.Len(t, records(t, amy, amy), 3)
		assert.Empty(t, records(t, amy, ben))
		assert.Len(t, records(t, amy, admin), 1)
		assert.Contains(t, records(t, amy, admin), "First Aid")
		assert.Empty(t, holders(t, "First Aid", ben))
		assert.Equal(t, []string{"Amy"}, holders(t, "First Aid", admin))
		assert.Empty(t, holders(t, name, admin))
		assert.Empty(t, options(t, ben))
		assert.Equal(t, []string{"First Aid"}, options(t, admin))
		assert.ErrorIs(t, teams.MemberCredentialVerify(ctx, orgID, admin, amy, ownID, true),
			thunderdome.ErrCredentialNotFound, "a hidden record can't be verified")
		show(t, true)
	})

	t.Run("changing a verified record clears the mark and tells admins", func(t *testing.T) {
		require.NoError(t, teams.MemberCredentialVerify(ctx, orgID, admin, amy, ownID, true))
		assert.NotNil(t, records(t, amy, ben)[name].VerifiedAt)

		require.NoError(t, teams.MemberCredentialUpdate(ctx, orgID, amy, ownID, own))
		assert.NotNil(t, records(t, amy, ben)[name].VerifiedAt, "nothing changed")
		assert.Zero(t, notices(admin, thunderdome.NotificationTypeOrgCredentialChanged))

		changed := own
		changed.CredentialNumber = "123"
		require.NoError(t, teams.MemberCredentialUpdate(ctx, orgID, amy, ownID, changed))
		assert.Nil(t, records(t, amy, ben)[name].VerifiedAt)
		assert.Equal(t, 1, notices(admin, thunderdome.NotificationTypeOrgCredentialChanged))

		// having verified it, admins still see it to verify it again
		show(t, false)
		assert.Contains(t, records(t, amy, admin), name)
		show(t, true)

		assert.ErrorIs(t, teams.MemberCredentialUpdate(ctx, orgID, ben, ownID, changed), thunderdome.ErrCredentialNotFound)
	})

	t.Run("merged skills stay related", func(t *testing.T) {
		into := &thunderdome.OrganizationSkill{Name: "Platform"}
		require.NoError(t, teams.OrganizationSkillCreate(ctx, orgID, admin, false, into))
		require.NoError(t, teams.OrganizationSkillMerge(ctx, orgID, skillID, into.ID))
		assert.Equal(t, []thunderdome.CredentialSkill{{ID: into.ID, Name: "Platform"}}, records(t, amy, ben)[name].Skills)

		_, err := teams.MemberCredentialAdd(ctx, orgID, amy, amy, false,
			thunderdome.MemberCredentialInput{Kind: "other", Name: "Bad", SkillIDs: []string{skillID}})
		assert.ErrorIs(t, err, thunderdome.ErrCredentialInvalid)
		assert.NotContains(t, records(t, amy, amy), "Bad")
	})

	t.Run("a hidden skill can't get around approval through a record", func(t *testing.T) {
		require.NoError(t, teams.OrganizationSkillSettingsSave(ctx, orgID, false))
		hidden := false
		require.NoError(t, teams.MemberProfileSave(ctx, orgID, ben, thunderdome.MemberProfileUpdate{ShowSkills: &hidden}))
		require.NoError(t, teams.MemberSkillSet(ctx, orgID, ben, thunderdome.MemberSkillUpdate{Name: "Unapproved"}))
		unlisted := insertID(t, d, `SELECT id FROM thunderdome.organization_skill WHERE name = 'Unapproved'`)

		_, err := teams.MemberCredentialAdd(ctx, orgID, ben, ben, false,
			thunderdome.MemberCredentialInput{Kind: "other", Name: "Sneaky", SkillIDs: []string{unlisted}})
		assert.ErrorIs(t, err, thunderdome.ErrCredentialInvalid)
	})

	t.Run("admins delete what they added", func(t *testing.T) {
		require.NoError(t, teams.MemberCredentialDelete(ctx, orgID, admin, amy, addedID, false))
		assert.Equal(t, 1, notices(amy, thunderdome.NotificationTypeOrgCredentialRemoved))
	})

	t.Run("limit", func(t *testing.T) {
		execSQL(t, d, `INSERT INTO thunderdome.organization_member_credential (organization_id, user_id, kind, name)
			SELECT $1, $2, 'other', 'n' || i FROM generate_series(1, $3) i`, orgID, ben, thunderdome.CredentialMaxPerMember)
		_, err := teams.MemberCredentialAdd(ctx, orgID, ben, ben, false,
			thunderdome.MemberCredentialInput{Kind: "other", Name: "one more"})
		assert.ErrorIs(t, err, thunderdome.ErrCredentialLimit)
	})

	t.Run("leaving removes the records", func(t *testing.T) {
		execSQL(t, d, `DELETE FROM thunderdome.organization_user WHERE organization_id = $1 AND user_id = $2`, orgID, amy)
		assert.Zero(t, countRows(t, d, `SELECT count(*) FROM thunderdome.organization_member_credential WHERE user_id = $1`, amy))
		assert.Zero(t, countRows(t, d, `SELECT count(*) FROM thunderdome.organization_member_credential_skill`))
	})

	t.Run("down", func(t *testing.T) {
		require.NoError(t, goose.DownTo(d.DB, "migrations", 20261218121550, goose.WithAllowMissing()))
		require.NoError(t, goose.Up(d.DB, "migrations", goose.WithAllowMissing()))
	})
}
