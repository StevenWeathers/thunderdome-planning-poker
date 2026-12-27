package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func labelNames(labels []*thunderdome.RiskLabel) []string {
	names := make([]string, 0, len(labels))
	for _, l := range labels {
		names = append(names, l.Name)
	}

	return names
}

func TestRiskLabels(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	adminID := f.member("team_user", "team_id", f.team, "ADMIN")
	f.exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
		f.org, adminID)
	admin := riskAdmin(adminID)
	member := riskWriter(f.member("team_user", "team_id", f.team, "MEMBER"))
	team := thunderdome.RiskScope{TeamID: f.team}
	org := thunderdome.RiskScope{OrganizationID: f.org}
	other := thunderdome.RiskScope{TeamID: f.soloTeam}

	label := func(t *testing.T, scope thunderdome.RiskScope, name string) *thunderdome.RiskLabel {
		l, err := f.risks.CreateRiskLabel(ctx, scope, admin, thunderdome.RiskLabelInput{Name: name, Color: "red"})
		require.NoError(t, err)

		return l
	}
	security := label(t, org, "Security")
	supplier := label(t, team, "Supplier")
	elsewhere := label(t, other, "Elsewhere")

	t.Run("only admins manage labels, each named once where it is defined", func(t *testing.T) {
		_, err := f.risks.CreateRiskLabel(ctx, team, member, thunderdome.RiskLabelInput{Name: "Mine"})
		assert.ErrorIs(t, err, thunderdome.ErrRiskForbidden)
		_, err = f.risks.CreateRiskLabel(ctx, team, admin, thunderdome.RiskLabelInput{Name: "supplier"})
		assert.ErrorIs(t, err, thunderdome.ErrRiskLabelExists)
		assert.ErrorIs(t, f.risks.DeleteRiskLabel(ctx, team, member, supplier.ID), thunderdome.ErrRiskForbidden)
		// a label is changed only where it is defined
		_, err = f.risks.UpdateRiskLabel(ctx, team, admin, security.ID, thunderdome.RiskLabelInput{Name: "Mine"})
		assert.ErrorIs(t, err, thunderdome.ErrRiskLabelNotFound)
	})

	t.Run("a register offers its own labels and those from above", func(t *testing.T) {
		list, err := f.risks.ListRiskLabels(ctx, team, member)
		require.NoError(t, err)
		assert.Equal(t, []string{"Security", "Supplier"}, labelNames(list.Labels))
		assert.False(t, list.CanManage)
		assert.False(t, list.Labels[0].Own)
		assert.True(t, list.Labels[1].Own)

		project, err := f.risks.ListRiskLabels(ctx, thunderdome.RiskScope{ProjectID: f.teamProject}, admin)
		require.NoError(t, err)
		assert.Equal(t, []string{"Security", "Supplier"}, labelNames(project.Labels))

		above, err := f.risks.ListRiskLabels(ctx, org, admin)
		require.NoError(t, err)
		assert.Equal(t, []string{"Security"}, labelNames(above.Labels))
	})

	input := riskInput("Labelled", 2, 2)
	input.LabelIDs = []string{supplier.ID, security.ID}
	risk, err := f.risks.CreateRisk(ctx, team, member, input)
	require.NoError(t, err)

	t.Run("a risk takes the labels its register offers", func(t *testing.T) {
		assert.Equal(t, []string{"Security", "Supplier"}, labelNames(risk.Labels))

		bad := riskInput("Bad", 1, 1)
		bad.LabelIDs = []string{elsewhere.ID}
		_, err := f.risks.CreateRisk(ctx, team, member, bad)
		assert.ErrorIs(t, err, thunderdome.ErrRiskLabelInvalid)

		// left unsaid, labels stay
		kept, err := f.risks.UpdateRisk(ctx, team, member, risk.ID, riskInput("Labelled", 2, 2))
		require.NoError(t, err)
		assert.Len(t, kept.Labels, 2)

		list, err := f.risks.ListRisks(ctx, org, admin, openRisks)
		require.NoError(t, err)
		require.Len(t, list.Risks, 1)
		assert.Equal(t, []string{"Security", "Supplier"}, labelNames(list.Risks[0].Labels))
	})

	t.Run("a move drops the labels the destination doesn't offer, which is said beforehand", func(t *testing.T) {
		targets, err := f.risks.ListRiskMoveTargets(ctx, team, admin, risk.ID, true)
		require.NoError(t, err)
		removed := map[string]int{}
		for _, target := range targets {
			removed[target.ID] = target.LabelsRemoved
		}
		assert.Equal(t, 1, removed[f.org])
		assert.Equal(t, 0, removed[f.teamProject])

		require.NoError(t, f.risks.MoveRisk(ctx, team, admin, risk.ID, org))
		moved, err := f.risks.GetRisk(ctx, org, admin, risk.ID)
		require.NoError(t, err)
		assert.Equal(t, []string{"Security"}, labelNames(moved.Labels))
	})

	t.Run("a deleted label comes off its risks", func(t *testing.T) {
		require.NoError(t, f.risks.DeleteRiskLabel(ctx, org, admin, security.ID))
		got, err := f.risks.GetRisk(ctx, org, admin, risk.ID)
		require.NoError(t, err)
		assert.Empty(t, got.Labels)
	})
}
