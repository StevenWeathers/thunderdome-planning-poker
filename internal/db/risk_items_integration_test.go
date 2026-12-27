package db_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRiskWorkItems(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	orgAdmin := f.member("organization_user", "organization_id", f.org, "ADMIN")
	teamMember := f.member("team_user", "team_id", f.team, "MEMBER")
	org := thunderdome.RiskScope{OrganizationID: f.org}
	team := thunderdome.RiskScope{TeamID: f.team}

	keys := 0
	item := func(projectID string, title string) string {
		keys++

		return insertID(t, f.db, `INSERT INTO thunderdome.project_item (project_id, item_key, rank, status_id, title,
				type_id)
			SELECT $1, $2::varchar, $2::text, (SELECT id FROM thunderdome.item_status LIMIT 1), $3,
				(SELECT id FROM thunderdome.item_type WHERE organization_id IS NULL LIMIT 1)
			RETURNING id`, projectID, "K-"+strconv.Itoa(keys), title)
	}
	orgItem := item(f.orgProject, "org work")
	teamItem := item(f.teamProject, "team work")
	soloItem := item(f.soloProject, "elsewhere")
	archived := item(f.teamProject, "old work")
	f.exec(`UPDATE thunderdome.project_item SET archived_at = NOW() WHERE id = $1`, archived)

	create := func(t *testing.T, scope thunderdome.RiskScope, actor thunderdome.RiskActor) string {
		r, err := f.risks.CreateRisk(ctx, scope, actor, riskInput("Linked", 2, 2))
		require.NoError(t, err)

		return r.ID
	}
	titles := func(items []*thunderdome.RiskItem) []string {
		found := make([]string, 0, len(items))
		for _, i := range items {
			found = append(found, i.Title)
		}

		return found
	}

	t.Run("a scope links work of the projects it holds", func(t *testing.T) {
		tests := []struct {
			name  string
			scope thunderdome.RiskScope
			want  []string
		}{
			{"organization", org, []string{"org work", "team work"}},
			{"department", thunderdome.RiskScope{DepartmentID: f.dept}, []string{"team work"}},
			{"team", team, []string{"team work"}},
			{"project", thunderdome.RiskScope{ProjectID: f.orgProject}, []string{"org work"}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				id := create(t, tt.scope, riskAdmin(orgAdmin))
				found, err := f.risks.ListRiskItemCandidates(ctx, tt.scope, riskAdmin(orgAdmin), id, "")
				require.NoError(t, err)
				assert.ElementsMatch(t, tt.want, titles(found))
				for _, other := range []string{soloItem, archived} {
					assert.ErrorIs(t, f.risks.LinkRiskItem(ctx, tt.scope, riskAdmin(orgAdmin), id, other),
						thunderdome.ErrRiskItemInvalid)
				}
			})
		}
	})

	t.Run("only what the person linking can open, by those who may edit", func(t *testing.T) {
		id := create(t, team, riskWriter(teamMember))
		assert.ErrorIs(t, f.risks.LinkRiskItem(ctx, team, riskWriter(teamMember), id, orgItem),
			thunderdome.ErrRiskItemInvalid)
		viewer := thunderdome.RiskActor{UserID: teamMember}
		assert.ErrorIs(t, f.risks.LinkRiskItem(ctx, team, viewer, id, teamItem), thunderdome.ErrRiskForbidden)
		require.NoError(t, f.risks.LinkRiskItem(ctx, team, riskWriter(teamMember), id, teamItem))
		require.NoError(t, f.risks.LinkRiskItem(ctx, team, riskWriter(teamMember), id, teamItem))

		links, err := f.risks.ListRiskItems(ctx, team, riskWriter(teamMember), id)
		require.NoError(t, err)
		require.Len(t, links.Items, 1)
		assert.Equal(t, f.teamProject, links.Items[0].ProjectID)
		assert.True(t, links.CanLink)
		assert.Zero(t, links.HiddenCount)

		assert.ErrorIs(t, f.risks.UnlinkRiskItem(ctx, team, viewer, id, teamItem), thunderdome.ErrRiskForbidden)
		require.NoError(t, f.risks.UnlinkRiskItem(ctx, team, riskWriter(teamMember), id, teamItem))
		links, err = f.risks.ListRiskItems(ctx, team, riskWriter(teamMember), id)
		require.NoError(t, err)
		assert.Empty(t, links.Items)
	})

	t.Run("work the viewer can't open is only counted, and a work item shows the risks they can read",
		func(t *testing.T) {
			id := create(t, org, riskAdmin(orgAdmin))
			require.NoError(t, f.risks.LinkRiskItem(ctx, org, riskAdmin(orgAdmin), id, teamItem))
			orgMember := f.member("organization_user", "organization_id", f.org, "MEMBER")

			links, err := f.risks.ListRiskItems(ctx, org, riskWriter(orgMember), id)
			require.NoError(t, err)
			assert.Empty(t, links.Items)
			assert.Equal(t, 1, links.HiddenCount)
			assert.False(t, links.CanLink)

			teamRisk := create(t, team, riskWriter(teamMember))
			require.NoError(t, f.risks.LinkRiskItem(ctx, team, riskWriter(teamMember), teamRisk, teamItem))
			mitigated, err := f.risks.ListItemRisks(ctx, f.teamProject, teamItem, riskWriter(teamMember))
			require.NoError(t, err)
			ids := make([]string, 0)
			for _, r := range mitigated {
				ids = append(ids, r.ID)
				assert.False(t, r.CanEdit || r.CanDelete || r.CanMove)
			}
			// the team member is in no role of the organization, whose risk stays unseen
			assert.Equal(t, []string{teamRisk}, ids)

			mitigated, err = f.risks.ListItemRisks(ctx, f.teamProject, teamItem, riskAdmin(orgAdmin))
			require.NoError(t, err)
			assert.Len(t, mitigated, 2)

			none, err := f.risks.ListItemRisks(ctx, f.orgProject, teamItem, riskAdmin(orgAdmin))
			require.NoError(t, err)
			assert.Empty(t, none, "an item is only looked up in its own project")
		})

	t.Run("moving removes the links the destination doesn't allow", func(t *testing.T) {
		id := create(t, org, riskAdmin(orgAdmin))
		require.NoError(t, f.risks.LinkRiskItem(ctx, org, riskAdmin(orgAdmin), id, orgItem))
		require.NoError(t, f.risks.LinkRiskItem(ctx, org, riskAdmin(orgAdmin), id, teamItem))

		targets, err := f.risks.ListRiskMoveTargets(ctx, org, riskAdmin(orgAdmin), id, true)
		require.NoError(t, err)
		removed := map[string]int{}
		for _, target := range targets {
			removed[target.ID] = target.LinksRemoved
		}
		assert.Equal(t, 1, removed[f.team])
		assert.Equal(t, 1, removed[f.orgProject])

		require.NoError(t, f.risks.MoveRisk(ctx, org, riskAdmin(orgAdmin), id, team))
		links, err := f.risks.ListRiskItems(ctx, team, riskAdmin(orgAdmin), id)
		require.NoError(t, err)
		assert.Equal(t, []string{"team work"}, titles(links.Items))
		assert.Zero(t, links.HiddenCount)
	})
}
