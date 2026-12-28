package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRiskImport(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	writer := f.member("team_user", "team_id", f.team, "MEMBER")
	owner := f.member("team_user", "team_id", f.team, "MEMBER")
	f.exec(`UPDATE thunderdome.users SET name = 'Freya Stone' WHERE id = $1`, owner)
	admin := riskAdmin(f.member("team_user", "team_id", f.team, "ADMIN"))
	scope := thunderdome.RiskScope{TeamID: f.team}
	_, err := f.risks.CreateRiskLabel(ctx, scope, admin, thunderdome.RiskLabelInput{Name: "Security"})
	require.NoError(t, err)

	row := func(line int, title string) thunderdome.RiskImportRow {
		return thunderdome.RiskImportRow{Row: line, Title: title, Likelihood: "4", Impact: "2"}
	}
	full := row(2, "Full")
	full.Description, full.Response, full.MitigationPlan = "why", "Mitigate", "plan"
	full.Owner, full.ReviewDate, full.Labels = "freya stone", "2027-05-01", []string{"security"}
	closed := row(3, "Old")
	closed.Status = "Closed"
	rating := row(5, "Rating")
	rating.Likelihood = "6"
	stranger := row(6, "Stranger")
	stranger.Owner = "Nobody"
	label := row(7, "Label")
	label.Labels = []string{"Unheard"}
	date := row(8, "Date")
	date.ReviewDate = "01/05/2027"

	result, err := f.risks.ImportRisks(ctx, scope, riskWriter(writer),
		[]thunderdome.RiskImportRow{full, closed, row(4, " "), rating, stranger, label, date})
	require.NoError(t, err)
	assert.Equal(t, 2, result.Imported)
	assert.Equal(t, []thunderdome.RiskImportError{
		{Row: 4, Code: thunderdome.RiskImportMissingTitle},
		{Row: 5, Code: thunderdome.RiskImportInvalidValue, Value: "Likelihood"},
		{Row: 6, Code: thunderdome.RiskImportUnknownOwner, Value: "Nobody"},
		{Row: 7, Code: thunderdome.RiskImportUnknownLabel, Value: "Unheard"},
		{Row: 8, Code: thunderdome.RiskImportInvalidValue, Value: "Review Date"},
	}, result.Errors)

	list, err := f.risks.ListRisks(ctx, scope, riskWriter(writer),
		thunderdome.RiskFilter{State: thunderdome.RiskStateAll})
	require.NoError(t, err)
	require.Len(t, list.Risks, 2)
	got := list.Risks[0]
	assert.Equal(t, "Full", got.Title)
	assert.Equal(t, owner, got.OwnerID)
	assert.Equal(t, thunderdome.RiskResponseMitigate, got.Response)
	assert.Equal(t, []string{"Security"}, labelNames(got.Labels))
	assert.Nil(t, got.ClosedAt)
	assert.NotNil(t, list.Risks[1].ClosedAt)

	t.Run("text that can't be stored is reported, not an error", func(t *testing.T) {
		latin := row(2, "Caf\xe9 closes")
		nul := row(3, "Fine")
		nul.Description = "a\x00b"

		result, err := f.risks.ImportRisks(ctx, scope, riskWriter(writer), []thunderdome.RiskImportRow{latin, nul})
		require.NoError(t, err)
		assert.Zero(t, result.Imported)
		assert.Equal(t, []thunderdome.RiskImportError{
			{Row: 2, Code: thunderdome.RiskImportInvalidValue, Value: "Title"},
			{Row: 3, Code: thunderdome.RiskImportInvalidValue, Value: "Description"},
		}, result.Errors)
	})

	t.Run("only those who may add import", func(t *testing.T) {
		_, err := f.risks.ImportRisks(ctx, thunderdome.RiskScope{OrganizationID: f.org}, riskWriter(writer),
			[]thunderdome.RiskImportRow{row(2, "No")})
		assert.ErrorIs(t, err, thunderdome.ErrRiskForbidden)
	})
}
