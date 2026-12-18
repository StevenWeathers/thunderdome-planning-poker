package orgcsv

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestCredentialsRoundTrip(t *testing.T) {
	record := thunderdome.MemberCredentialInput{
		Kind: "course", Name: "=HYPERLINK(\"x\")", Issuer: "+Acme", EarnedDate: "2024-01-02", ExpiryDate: "2026-01-02",
		CredentialNumber: "-42", URL: "https://example.com/a",
	}
	var file bytes.Buffer
	require.NoError(t, WriteCredentials(&file, []thunderdome.CredentialExportRow{{
		ExternalID: "@E1", Email: "a@example.com", Name: "\tAmy", Record: record, Skills: []string{"Go", "Cloud"},
	}}))
	for _, unsafe := range []string{",=", ",+", ",-", ",@", ",\t"} {
		assert.NotContains(t, file.String(), unsafe)
	}

	rows, err := ParseCredentials(file.Bytes())
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.CredentialImportRow{{
		Row: 2, ExternalID: "@E1", Email: "a@example.com", Skills: []string{"Go", "Cloud"}, Record: record,
	}}, rows)
}

func TestParseProfileFiles(t *testing.T) {
	skills, err := ParseSkills([]byte("name;category\nGo;Languages\n;\nCloud;\n"))
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.SkillImportRow{{Row: 2, Name: "Go", Category: "Languages"}, {Row: 4, Name: "Cloud"}}, skills)

	_, err = ParseSkills([]byte("category\nLanguages\n"))
	assert.ErrorIs(t, err, thunderdome.ErrOrganizationImportInvalid)
	_, err = ParseCredentials([]byte("certification\nCKA\n"))
	assert.ErrorIs(t, err, thunderdome.ErrOrganizationImportInvalid)
}
