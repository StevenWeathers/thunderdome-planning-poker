package orgcsv

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// unzipped reads each CSV file of a zip
func unzipped(t *testing.T, data []byte) map[string][][]string {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	files := map[string][][]string{}
	for _, f := range archive.File {
		r, err := f.Open()
		require.NoError(t, err)
		content, err := io.ReadAll(r)
		require.NoError(t, err)
		require.True(t, strings.HasPrefix(string(content), byteOrderMark), f.Name)
		rows, err := csv.NewReader(bytes.NewReader(content[len(byteOrderMark):])).ReadAll()
		require.NoError(t, err)
		files[f.Name] = rows
	}

	return files
}

func TestWritePeople(t *testing.T) {
	ann := thunderdome.OrganizationPersonRef{UserID: "u1", Name: "=Ann", Email: "ann@x.io", ExternalID: "E1"}
	boss := thunderdome.OrganizationPersonRef{UserID: "u2", Name: "Boss", Email: "boss@x.io"}
	yes, no := true, false
	people := &thunderdome.OrganizationPeople{
		StructureEnabled: true,
		ProfilesEnabled:  true,
		ContactFields:    []string{"@Handle", "Phone"},
		Members: []*thunderdome.OrganizationPerson{{
			OrganizationPersonRef: ann, Disabled: true, Role: "MEMBER", Roles: []string{"Lead", "Buddy"}, JobTitle: "Dev",
			StartDate: "2024-02-01", Bio: "one\ntwo", AskMeAbout: "-Go", Contacts: map[string]string{"Phone": "+1 555"},
		}, {OrganizationPersonRef: boss, Role: "ADMIN"}},
		Teams: []thunderdome.OrganizationPersonTeam{
			{OrganizationPersonRef: ann, OrganizationMember: true, Department: "Eng", Role: "ADMIN", Disabled: true},
			{OrganizationPersonRef: boss, Team: "Ops", Role: "MEMBER"},
		},
		ReportingLines: []thunderdome.OrganizationPersonLead{
			{Person: ann, Lead: boss, LeadRole: "Manager", Primary: &yes},
			{Person: ann, Lead: boss, LeadRole: "Second", Primary: &no},
			{Person: ann, Lead: boss, LeadRole: "Mentor"},
		},
		Skills: []thunderdome.OrganizationPersonSkill{
			{OrganizationPersonRef: ann, Skill: "Go", Level: "expert", Mentor: true},
			{OrganizationPersonRef: ann, Skill: "Zig", Learning: true},
		},
		Certifications: []thunderdome.CredentialExportRow{{
			UserID: "u1", ExternalID: "E1", Email: "ann@x.io", Name: "=Ann", Skills: []string{"Go"}, Verified: true,
			Record: thunderdome.MemberCredentialInput{Kind: "certification", Name: "CKA", Issuer: "CNCF"},
		}},
	}

	t.Run("writes a file of each kind, none of which runs as a formula", func(t *testing.T) {
		var out bytes.Buffer
		require.NoError(t, WritePeople(&out, people))

		assert.Equal(t, map[string][][]string{
			"members.csv": {
				{"User ID", "Email", "External ID", "Name", "Status", "Permission role", "Organization roles", "Job title",
					"Start date", "Bio", "Ask me about", "'@Handle", "Phone"},
				{"u1", "ann@x.io", "E1", "'=Ann", "Disabled", "MEMBER", "Lead; Buddy", "Dev", "2024-02-01", "one\ntwo",
					"'-Go", "", "'+1 555"},
				{"u2", "boss@x.io", "", "Boss", "Active", "ADMIN", "", "", "", "", "", "", ""},
			},
			"teams.csv": {
				{"User ID", "Email", "External ID", "Name", "Organization member", "Department", "Team", "Permission role", "Status"},
				{"u1", "ann@x.io", "E1", "'=Ann", "yes", "Eng", "", "ADMIN", "Disabled"},
				{"u2", "boss@x.io", "", "Boss", "no", "", "Ops", "MEMBER", "Active"},
			},
			"reporting-lines.csv": {
				{"User ID", "Email", "External ID", "Name", "Lead user ID", "Lead email", "Lead external ID", "Lead",
					"Lead role", "Primary"},
				{"u1", "ann@x.io", "E1", "'=Ann", "u2", "boss@x.io", "", "Boss", "Manager", "yes"},
				{"u1", "ann@x.io", "E1", "'=Ann", "u2", "boss@x.io", "", "Boss", "Second", "no"},
				{"u1", "ann@x.io", "E1", "'=Ann", "u2", "boss@x.io", "", "Boss", "Mentor", ""},
			},
			"skills.csv": {
				{"User ID", "Email", "External ID", "Name", "Skill", "Level", "Mentor", "Wants to learn"},
				{"u1", "ann@x.io", "E1", "'=Ann", "Go", "expert", "yes", "no"},
				{"u1", "ann@x.io", "E1", "'=Ann", "Zig", "", "no", "yes"},
			},
			"certifications.csv": {
				{"User ID", "External ID", "Email", "Person", "Type", "Certification", "Issuer", "Earned", "Expires",
					"Credential ID", "Link", "Skills", "Verified"},
				{"u1", "E1", "ann@x.io", "'=Ann", "certification", "CKA", "CNCF", "", "", "", "", "Go", "yes"},
			},
		}, unzipped(t, out.Bytes()))
	})

	t.Run("leaves out the files and columns of features switched off", func(t *testing.T) {
		off := *people
		off.StructureEnabled, off.ProfilesEnabled = false, false

		var out bytes.Buffer
		require.NoError(t, WritePeople(&out, &off))

		files := unzipped(t, out.Bytes())
		assert.Len(t, files, 2)
		assert.Contains(t, files, "teams.csv")
		assert.Equal(t, []string{"User ID", "Email", "External ID", "Name", "Status", "Permission role", "Job title",
			"'@Handle", "Phone"}, files["members.csv"][0])
		assert.Equal(t, []string{"u1", "ann@x.io", "E1", "'=Ann", "Disabled", "MEMBER", "Dev", "", "'+1 555"},
			files["members.csv"][1])
	})

	t.Run("writes only the headers of a file with nothing in it", func(t *testing.T) {
		var out bytes.Buffer
		require.NoError(t, WritePeople(&out, &thunderdome.OrganizationPeople{StructureEnabled: true, ProfilesEnabled: true}))

		for name, rows := range unzipped(t, out.Bytes()) {
			assert.Len(t, rows, 1, name)
		}
	})
}
