package orgcsv

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRisks(t *testing.T) {
	closedAt := time.Date(2027, 3, 4, 10, 0, 0, 0, time.UTC)
	var out bytes.Buffer
	require.NoError(t, WriteRisks(&out, []*thunderdome.Risk{{
		Title: "=cmd()", Description: "why, and how", Likelihood: 3, Impact: 5, Score: 15, Band: "high",
		Response: "accept", MitigationPlan: "plan", OwnerName: "Freya", ReviewDate: "2027-05-01", ClosedAt: &closedAt,
		Labels: []*thunderdome.RiskLabel{{Name: "Security"}, {Name: "Supplier"}},
		Source: thunderdome.RiskSource{Name: "Platform"}, CreatedAt: closedAt,
	}}))

	assert.Contains(t, out.String(), "'=cmd()", "a formula is not run by a spreadsheet")
	assert.Contains(t, out.String(), "Platform")

	rows, err := ParseRisks(out.Bytes())
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.RiskImportRow{{
		Row: 2, Title: "=cmd()", Description: "why, and how", Likelihood: "3", Impact: "5", Response: "accept",
		MitigationPlan: "plan", Owner: "Freya", ReviewDate: "2027-05-01", Status: "Closed",
		Labels: []string{"Security", "Supplier"},
	}}, rows, "what is exported is read back")

	t.Run("a file needs the title and ratings", func(t *testing.T) {
		_, err := ParseRisks([]byte("Title,Likelihood\nA,1\n"))
		assert.ErrorIs(t, err, thunderdome.ErrRiskImportInvalid)
	})

	t.Run("and holds no more risks than a register", func(t *testing.T) {
		file := "Title,Likelihood,Impact\n" + strings.Repeat("A,1,1\n", thunderdome.RisksMax+1)
		_, err := ParseRisks([]byte(file))
		assert.ErrorIs(t, err, thunderdome.ErrRiskImportTooMany)
	})
}
