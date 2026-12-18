package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgcsv"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestOrganizationContacts(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	directory := &team.Service{DB: d.DB, Logger: d.Logger}
	newUser := func(name string) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, email, type) VALUES ($1, $2, 'REGISTERED') RETURNING id`, name, name+"@x.io")
	}
	admin, ann, bob, out := newUser("admin"), newUser("ann"), newUser("bob"), newUser("out")

	org, err := orgs.OrganizationCreate(ctx, admin, "contacts", "")
	require.NoError(t, err)
	for _, id := range []string{ann, bob} {
		_, err = orgs.OrganizationAddUser(ctx, org.ID, id, "MEMBER")
		require.NoError(t, err)
	}
	fields, err := orgs.OrganizationContactFieldList(ctx, org.ID)
	require.NoError(t, err)
	require.Len(t, fields, 6)
	field := map[string]*thunderdome.ContactField{}
	for _, f := range fields {
		field[f.Name] = f
	}
	email, mobile, chat := field["Work email"], field["Mobile"], field["Chat handle"]
	mobile.MemberEditable, chat.Visibility = true, thunderdome.ContactVisibleAdmins
	require.NoError(t, orgs.OrganizationContactFieldSave(ctx, mobile))
	require.NoError(t, orgs.OrganizationContactFieldSave(ctx, chat))

	save := func(actor, user string, isAdmin bool, changes ...thunderdome.MemberContactChange) error {
		return orgs.OrganizationMemberContactsSave(ctx, actor, org.ID, user, isAdmin, thunderdome.MemberContactUpdate{Fields: changes})
	}
	change := func(f *thunderdome.ContactField, value string, hidden bool) thunderdome.MemberContactChange {
		return thunderdome.MemberContactChange{FieldID: f.ID, Value: value, Hidden: hidden}
	}
	seen := func(viewer, subject string) (map[string]string, bool) {
		entries, err := directory.DirectoryList(ctx, thunderdome.DirectoryScope{OrganizationID: org.ID},
			thunderdome.DirectoryFilter{ViewerID: viewer, IDs: []string{subject}})
		require.NoError(t, err)
		require.Len(t, entries, 1)
		values := map[string]string{}
		for _, c := range entries[0].Contacts {
			values[c.Name] = c.Value
		}
		return values, entries[0].CanEditContacts
	}

	t.Run("refuses a member changing a locked field or the external ID", func(t *testing.T) {
		assert.ErrorIs(t, save(ann, ann, false, change(email, "a@x.io", false)), thunderdome.ErrContactFieldLocked)
		id := "E1"
		assert.ErrorIs(t, orgs.OrganizationMemberContactsSave(ctx, ann, org.ID, ann, false,
			thunderdome.MemberContactUpdate{ExternalID: &id}), thunderdome.ErrContactFieldLocked)
		assert.ErrorIs(t, save(ann, ann, false, change(mobile, "call me", false)), thunderdome.ErrContactValueInvalid)
		assert.ErrorIs(t, save(admin, out, true, change(mobile, "555", false)), thunderdome.ErrOrganizationMemberNotFound)
	})

	require.NoError(t, save(admin, ann, true,
		change(email, "ann@work.io", false), change(chat, "@ann", false)))
	require.NoError(t, save(ann, ann, false, change(mobile, "555 0100", true)))

	t.Run("tidies new values and leaves ones stored before", func(t *testing.T) {
		require.NoError(t, save(admin, bob, true, change(mobile, "+۹۸ ۲۱ ۱۲۳۴ ۵۶۷۸", false)))
		values, _ := seen(admin, bob)
		assert.Equal(t, "+98 21 1234 5678", values["Mobile"])

		_, err := d.DB.Exec(`UPDATE thunderdome.organization_user_contact SET value = 'ask reception'
			WHERE user_id = $1 AND field_id = $2`, bob, mobile.ID)
		require.NoError(t, err)
		require.NoError(t, save(admin, bob, true,
			change(mobile, "ask reception", false), change(email, "bob@work.io", false)))
		assert.ErrorIs(t, save(admin, bob, true, change(mobile, "ask at reception", false)), thunderdome.ErrContactValueInvalid)
	})

	t.Run("shows each field to those who may see it", func(t *testing.T) {
		values, edit := seen(bob, ann)
		assert.Equal(t, map[string]string{"Work email": "ann@work.io"}, values)
		assert.False(t, edit)
		values, edit = seen(ann, ann)
		assert.Len(t, values, 3)
		assert.True(t, edit)
		values, edit = seen(admin, ann)
		assert.Len(t, values, 3)
		assert.True(t, edit)
		values, edit = seen(out, ann)
		assert.Empty(t, values)
		assert.False(t, edit)
	})

	t.Run("keeps the member's choice to hide when an admin saves, until the field is locked", func(t *testing.T) {
		require.NoError(t, save(admin, ann, true, change(mobile, "555 0199", false)))
		values, _ := seen(bob, ann)
		assert.NotContains(t, values, "Mobile")

		mobile.MemberEditable = false
		require.NoError(t, orgs.OrganizationContactFieldSave(ctx, mobile))
		values, _ = seen(bob, ann)
		assert.Equal(t, "555 0199", values["Mobile"])

		contacts, err := orgs.OrganizationMemberContacts(ctx, org.ID, ann, false)
		require.NoError(t, err)
		assert.Equal(t, "admin", contacts.Fields[0].UpdatedByName)
	})

	t.Run("keeps names unique and apart from the file's columns", func(t *testing.T) {
		add := func(name string) error {
			return orgs.OrganizationContactFieldSave(ctx, &thunderdome.ContactField{
				OrganizationID: org.ID, Name: name, Type: "text", Visibility: "members",
			})
		}
		assert.ErrorIs(t, add("mobile"), thunderdome.ErrDuplicateContactField)
		assert.ErrorIs(t, add("External ID"), thunderdome.ErrContactFieldReserved)
	})

	load := func(file string) *thunderdome.OrganizationImportResult {
		rows, err := orgcsv.Parse([]byte(file))
		require.NoError(t, err)
		result, err := orgs.OrganizationReportingImport(ctx, admin, org.ID, rows, false)
		require.NoError(t, err)
		return result
	}
	externalID := func(user string) string {
		contacts, err := orgs.OrganizationMemberContacts(ctx, org.ID, user, true)
		require.NoError(t, err)
		return contacts.ExternalID
	}

	t.Run("imports contact details and external IDs", func(t *testing.T) {
		result := load("Email,External ID,Work email,Nickname\nann@x.io,E1,a@work.io,Annie\nbob@x.io,E2,,\n")
		assert.Empty(t, result.Errors)
		assert.Equal(t, 2, result.ContactChanges)
		assert.Equal(t, []string{"Nickname"}, result.IgnoredColumns)
		assert.Equal(t, "E1", externalID(ann))
		values, _ := seen(bob, ann)
		assert.Equal(t, "a@work.io", values["Work email"])
	})

	t.Run("matches on external ID before email and rejects a row naming two people", func(t *testing.T) {
		assert.Empty(t, load("Email,External ID,Work email\n,e2,bob@work.io\nnobody@x.io,E1,\n").Errors)
		values, _ := seen(admin, bob)
		assert.Equal(t, "bob@work.io", values["Work email"])

		result := load("Email,External ID,Work email\nann@x.io,E2,\nann@x.io,,not an email\nbob@x.io,,one@x.io\nbob@x.io,,two@x.io\n")
		codes := []string{}
		for _, e := range result.Errors {
			codes = append(codes, e.Code)
		}
		assert.Equal(t, []string{
			thunderdome.ImportMismatch, thunderdome.ImportInvalidValue, thunderdome.ImportConflictingValue,
		}, codes)
		assert.False(t, result.Applied)
	})

	t.Run("changes nothing when its own export is imported", func(t *testing.T) {
		names, rows, err := orgs.OrganizationReportingExport(ctx, org.ID)
		require.NoError(t, err)
		assert.Contains(t, names, "Work email")
		for i := range rows {
			rows[i].Row = i + 2
		}
		result, err := orgs.OrganizationReportingImport(ctx, admin, org.ID, rows, false)
		require.NoError(t, err)
		assert.Empty(t, result.Errors)
		assert.Zero(t, result.ContactChanges)
	})

	t.Run("about fields follow the rules of contact ones", func(t *testing.T) {
		pronouns := &thunderdome.ContactField{
			OrganizationID: org.ID, Name: "Pronouns", Type: "text", Visibility: "members", MemberEditable: true,
			Section: thunderdome.ContactSectionAbout,
		}
		require.NoError(t, orgs.OrganizationContactFieldSave(ctx, pronouns))
		assert.Equal(t, thunderdome.ContactSectionContact, email.Section)

		// a save that names no section keeps the one a field has
		kept := *pronouns
		kept.Section = ""
		require.NoError(t, orgs.OrganizationContactFieldSave(ctx, &kept))
		assert.Equal(t, thunderdome.ContactSectionAbout, kept.Section)

		entry := func(viewer string) *thunderdome.DirectoryEntry {
			entries, err := directory.DirectoryList(ctx, thunderdome.DirectoryScope{OrganizationID: org.ID},
				thunderdome.DirectoryFilter{ViewerID: viewer, IDs: []string{ann}})
			require.NoError(t, err)
			require.Len(t, entries, 1)
			return entries[0]
		}
		assert.True(t, entry(ann).CanEditAbout)
		assert.True(t, entry(admin).CanEditAbout)
		assert.False(t, entry(bob).CanEditAbout)

		require.NoError(t, save(ann, ann, false, change(pronouns, "they/them", false)))
		assert.Contains(t, entry(bob).Contacts, thunderdome.DirectoryContact{
			FieldID: pronouns.ID, Name: "Pronouns", Type: "text", Value: "they/them",
			Section: thunderdome.ContactSectionAbout,
		})
		require.NoError(t, save(ann, ann, false, change(pronouns, "they/them", true)))
		values, _ := seen(bob, ann)
		assert.NotContains(t, values, "Pronouns")

		names, rows, err := orgs.OrganizationReportingExport(ctx, org.ID)
		require.NoError(t, err)
		assert.Contains(t, names, "Pronouns")
		exported := []string{}
		for _, row := range rows {
			exported = append(exported, row.Contacts["Pronouns"])
		}
		assert.Contains(t, exported, "they/them")
		assert.Empty(t, load("Email,Pronouns\nbob@x.io,she/her\n").Errors)
		values, _ = seen(ann, bob)
		assert.Equal(t, "she/her", values["Pronouns"])
	})

	t.Run("removes details when the person leaves", func(t *testing.T) {
		require.NoError(t, orgs.OrganizationRemoveUser(ctx, org.ID, ann))
		var n int
		require.NoError(t, d.DB.QueryRow(`SELECT count(*) FROM thunderdome.organization_user_contact WHERE user_id = $1`, ann).Scan(&n))
		assert.Zero(t, n)
	})
}
