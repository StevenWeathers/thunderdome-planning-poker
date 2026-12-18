package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestCredentialExpiryAndImport(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}

	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)
	newMember := func(name string, email string, externalID string) string {
		id := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type, verified)
			VALUES ($1, $2, 'REGISTERED', TRUE) RETURNING id`, name, email)
		execSQL(t, d, `INSERT INTO thunderdome.organization_user (organization_id, user_id, role, external_id)
			VALUES ($1, $2, 'MEMBER', NULLIF($3, ''))`, orgID, id, externalID)
		return id
	}
	admin := newMember("Admin", "admin@example.com", "")
	amy := newMember("Amy", "amy@example.com", "E1")
	ben := newMember("Ben", "ben@example.com", "E2")

	day := func(days int) string {
		var date string
		require.NoError(t, d.DB.QueryRow(`SELECT to_char(CURRENT_DATE + $1::int, 'YYYY-MM-DD')`, days).Scan(&date))
		return date
	}
	add := func(t *testing.T, userID string, name string, days int) string {
		t.Helper()
		id, err := teams.MemberCredentialAdd(ctx, orgID, userID, userID, false,
			thunderdome.MemberCredentialInput{Kind: "certification", Name: name, ExpiryDate: day(days)})
		require.NoError(t, err)
		return id
	}
	remind := func(t *testing.T) int {
		t.Helper()
		told, err := teams.MemberCredentialNotifyExpiring(ctx)
		require.NoError(t, err)
		return told
	}

	soon := add(t, amy, "Soon", 40)
	add(t, amy, "Later", 90)
	add(t, ben, "Gone", -1)

	t.Run("reminders go once at 60 and 14 days", func(t *testing.T) {
		assert.Equal(t, 1, remind(t))
		assert.Equal(t, 0, remind(t))
		queued, err := notifications.ItemEmailClaim(ctx, 5, time.Minute, 20)
		require.NoError(t, err)
		require.Len(t, queued, 1)
		assert.Equal(t, "Soon", queued[0].CredentialName)
		assert.Equal(t, day(40), queued[0].CredentialExpiry)
		assert.Equal(t, "integration", queued[0].OrganizationName)
		assert.Equal(t, orgID, queued[0].OwnerOrgID)
		assert.Equal(t, amy, queued[0].ProfileUserID)

		execSQL(t, d, `UPDATE thunderdome.organization_member_credential SET expiry_date = CURRENT_DATE + 14 WHERE id = $1`, soon)
		assert.Equal(t, 1, remind(t))
		assert.Equal(t, 0, remind(t))

		require.NoError(t, teams.MemberCredentialUpdate(ctx, orgID, amy, soon,
			thunderdome.MemberCredentialInput{Kind: "certification", Name: "Soon", ExpiryDate: day(50)}))
		assert.Equal(t, 1, remind(t), "a new expiry is warned of again")
	})

	t.Run("hidden records are only listed when an admin has a hand in them", func(t *testing.T) {
		hidden := false
		require.NoError(t, teams.MemberProfileSave(ctx, orgID, amy, thunderdome.MemberProfileUpdate{ShowCredentials: &hidden}))
		list := func(status string) []string {
			records, total, err := teams.OrganizationCredentialsExpiring(ctx, orgID, status, 20, 0)
			require.NoError(t, err)
			names := make([]string, 0, len(records))
			for _, r := range records {
				names = append(names, r.Name)
			}
			assert.Equal(t, len(names), total)
			return names
		}
		assert.Equal(t, []string{"Gone"}, list(""))
		hidden = true
		require.NoError(t, teams.MemberProfileSave(ctx, orgID, amy, thunderdome.MemberProfileUpdate{ShowCredentials: &hidden}))
		require.NoError(t, teams.MemberCredentialVerify(ctx, orgID, admin, amy, soon, true))
		hidden = false
		require.NoError(t, teams.MemberProfileSave(ctx, orgID, amy, thunderdome.MemberProfileUpdate{ShowCredentials: &hidden}))
		assert.Equal(t, []string{"Gone", "Soon"}, list(""))
		assert.Equal(t, []string{"Soon"}, list("expiring"))
		assert.Equal(t, []string{"Gone"}, list("expired"))

		records, err := teams.OrganizationCredentialExport(ctx, orgID)
		require.NoError(t, err)
		names := make([]string, 0, len(records))
		for _, r := range records {
			names = append(names, r.Record.Name)
		}
		assert.Equal(t, []string{"Soon", "Gone"}, names)
		assert.Equal(t, "E1", records[0].ExternalID)
		assert.True(t, records[0].Verified)
	})

	t.Run("skill import", func(t *testing.T) {
		rows := []thunderdome.SkillImportRow{{Row: 2, Name: "Go", Category: "Languages"}, {Row: 3, Name: "Cloud"}}
		preview, err := teams.OrganizationSkillImport(ctx, orgID, rows, true)
		require.NoError(t, err)
		assert.Equal(t, 2, preview.Added)
		assert.False(t, preview.Applied)
		assert.Zero(t, countRows(t, d, `SELECT count(*) FROM thunderdome.organization_skill WHERE organization_id = $1`, orgID))

		result, err := teams.OrganizationSkillImport(ctx, orgID, rows, false)
		require.NoError(t, err)
		assert.True(t, result.Applied)

		result, err = teams.OrganizationSkillImport(ctx, orgID, []thunderdome.SkillImportRow{
			{Row: 2, Name: "go", Category: "Backend"}, {Row: 3, Name: "Cloud"},
		}, false)
		require.NoError(t, err)
		assert.Equal(t, 1, result.Updated)
		assert.Equal(t, 1, result.Unchanged)
		assert.Zero(t, countRows(t, d, `SELECT count(*) FROM thunderdome.organization_member_skill WHERE user_id = $1`, amy))
	})

	t.Run("record import", func(t *testing.T) {
		row := func(line int, external, email, name string, skills ...string) thunderdome.CredentialImportRow {
			return thunderdome.CredentialImportRow{Row: line, ExternalID: external, Email: email, Skills: skills,
				Record: thunderdome.MemberCredentialInput{Name: name}}
		}
		count := func() int {
			return countRows(t, d, `SELECT count(*) FROM thunderdome.organization_member_credential WHERE organization_id = $1`, orgID)
		}
		before := count()

		result, err := teams.OrganizationCredentialImport(ctx, admin, orgID, []thunderdome.CredentialImportRow{
			row(2, "e1", "", "First aid", "go"),
			row(3, "E1", "ben@example.com", "Mixed"),
			row(4, "", "nobody@example.com", "Lost"),
			row(5, "", "ben@example.com", "Unskilled", "Rust"),
		}, false)
		require.NoError(t, err)
		assert.False(t, result.Applied)
		assert.Equal(t, []thunderdome.OrganizationImportError{
			{Row: 3, Code: thunderdome.ImportMismatch, Value: "E1"},
			{Row: 4, Code: thunderdome.ImportUnknownPerson, Value: "nobody@example.com"},
			{Row: 5, Code: thunderdome.ImportUnknownSkill, Value: "Rust"},
		}, result.Errors)
		assert.Equal(t, before, count(), "a file with errors saves nothing")

		rows := []thunderdome.CredentialImportRow{
			row(2, "e1", "AMY@example.com", "First aid", "go"),
			row(3, "unknown", "ben@example.com", "First aid"),
			row(4, "", "amy@example.com", "first aid"),
		}
		result, err = teams.OrganizationCredentialImport(ctx, admin, orgID, rows, false)
		require.NoError(t, err)
		assert.True(t, result.Applied)
		assert.Equal(t, 2, result.Added)
		assert.Equal(t, 1, result.Unchanged)
		assert.Equal(t, before+2, count())
		assert.Equal(t, 2, countRows(t, d, `SELECT count(*) FROM thunderdome.organization_member_credential
			WHERE organization_id = $1 AND name = 'First aid' AND added_by_admin AND admin_record`, orgID))
		assert.Zero(t, countRows(t, d, `SELECT count(*) FROM thunderdome.organization_member_skill WHERE user_id = $1`, amy))
		assert.Equal(t, 1, countRows(t, d, `SELECT count(*) FROM thunderdome.notification WHERE user_id = $1 AND type = $2`,
			ben, thunderdome.NotificationTypeOrgCredentialAdded))
	})
}
