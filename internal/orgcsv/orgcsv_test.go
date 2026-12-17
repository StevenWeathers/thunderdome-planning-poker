package orgcsv

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestParse(t *testing.T) {
	yes := true

	t.Run("reads what it writes", func(t *testing.T) {
		rows := []thunderdome.OrganizationReportingRow{{
			Row: 2, Email: "a@x.io", Name: "=Ada", Roles: []string{"Manager", "-Mentor"},
			LeadEmail: "b@x.io", LeadRole: "CTO", Primary: &yes, ExternalID: "E1",
			Contacts: map[string]string{"Work phone": "+1 555"},
		}}
		var out bytes.Buffer
		require.NoError(t, Write(&out, []string{"Work phone"}, rows))
		assert.Contains(t, out.String(), "'=Ada", "a formula is not run by a spreadsheet")

		parsed, err := Parse(out.Bytes())
		require.NoError(t, err)
		assert.Equal(t, rows, parsed)
	})

	t.Run("takes semicolon files and skips rows that change nothing", func(t *testing.T) {
		parsed, err := Parse([]byte("email;Roles;lead_email\na@x.io;;\nb@x.io;Manager;\n"))
		require.NoError(t, err)
		require.Len(t, parsed, 1)
		assert.Equal(t, 3, parsed[0].Row)
		assert.Nil(t, parsed[0].Primary)
	})

	t.Run("refuses a file without emails", func(t *testing.T) {
		for _, data := range []string{"", "Name,Roles\nAda,CTO\n"} {
			_, err := Parse([]byte(data))
			assert.ErrorIs(t, err, thunderdome.ErrOrganizationImportInvalid)
		}
	})

	t.Run("refuses too many rows", func(t *testing.T) {
		data := "Email,Roles\n" + strings.Repeat("a@x.io,CTO\n", thunderdome.OrganizationReportingImportMaxRows+1)
		_, err := Parse([]byte(data))
		assert.ErrorIs(t, err, thunderdome.ErrOrganizationImportTooMany)
	})
}
