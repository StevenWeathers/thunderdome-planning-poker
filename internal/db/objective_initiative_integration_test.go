package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/objective"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestKeyResultsCountInitiatives(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	svc := &objective.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	member := func(table string, column string, id string, role string) string {
		userID := insertUser(t, d)
		exec(`INSERT INTO thunderdome.`+table+` (`+column+`, user_id, role) VALUES ($1, $2, $3)`, id, userID, role)

		return userID
	}
	orgAdmin := member("organization_user", "organization_id", f.org, "ADMIN")
	teamAdmin := member("team_user", "team_id", f.team, "ADMIN")
	teamMember := member("team_user", "team_id", f.team, "MEMBER")
	stranger := insertUser(t, d)
	view := func(userID string) thunderdome.ItemViewer { return thunderdome.ItemViewer{UserID: userID} }
	orgScope := thunderdome.ObjectiveScope{OrganizationID: f.org}
	teamScope := thunderdome.ObjectiveScope{TeamID: f.team}

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	newItem := func(projectID string, title string) *thunderdome.Item {
		in := thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "task").ID, ActorID: author}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, projectID, author, in)
		require.NoError(t, err)

		return item
	}

	initiative := func(scope thunderdome.InitiativeScope, as string, title string, work ...*thunderdome.Item) *thunderdome.Initiative {
		in := thunderdome.InitiativeInput{Title: title, StartDate: "2027-01-01", EndDate: "2027-03-31"}
		require.NoError(t, in.Normalize())
		created, err := svc.CreateInitiative(ctx, scope, view(as), in)
		require.NoError(t, err)
		for _, item := range work {
			exec(`INSERT INTO thunderdome.initiative_item (initiative_id, item_id) VALUES ($1, $2)`, created.ID, item.ID)
		}

		return created
	}
	teamWork := []*thunderdome.Item{newItem(f.teamProject, "t1"), newItem(f.teamProject, "t2")}
	orgWork := newItem(f.orgProject, "o1")
	squad := initiative(thunderdome.InitiativeScope{TeamID: f.team}, teamAdmin, "Squad effort", teamWork...)
	// another team's initiative, which the first team's people can't open
	otherTeam := insert(`INSERT INTO thunderdome.team (name, department_id) VALUES ('other', $1) RETURNING id`, f.dept)
	other := initiative(thunderdome.InitiativeScope{TeamID: otherTeam}, orgAdmin, "Other effort", newItem(f.orgProject, "x1"))
	company := initiative(thunderdome.InitiativeScope{OrganizationID: f.org}, orgAdmin, "Company effort", orgWork)

	in := thunderdome.ObjectiveInput{Title: "Ship it", PeriodStart: "2027-01-01", PeriodEnd: "2027-03-31"}
	require.NoError(t, in.Normalize())
	goal, err := svc.CreateObjective(ctx, orgScope, view(orgAdmin), in)
	require.NoError(t, err)
	kin := thunderdome.KeyResultInput{Title: "Initiatives", Source: thunderdome.KeyResultSourceInitiatives}
	require.NoError(t, kin.Normalize())
	assert.Equal(t, "%", kin.Unit)
	kr, err := svc.AddKeyResult(ctx, orgScope, goal.ID, kin)
	require.NoError(t, err)

	t.Run("initiatives of the owner and below are linked, once", func(t *testing.T) {
		require.NoError(t, svc.AddRelated(ctx, orgScope, view(orgAdmin), goal.ID, kr.ID, squad.ID))
		require.NoError(t, svc.AddRelated(ctx, orgScope, view(orgAdmin), goal.ID, kr.ID, company.ID))
		require.NoError(t, svc.AddRelated(ctx, orgScope, view(orgAdmin), goal.ID, kr.ID, company.ID))
		require.NoError(t, svc.AddRelated(ctx, orgScope, view(orgAdmin), goal.ID, kr.ID, other.ID))

		// a team's objective can't count the organization's initiative, which is above it
		tin := thunderdome.ObjectiveInput{Title: "Team goal", PeriodStart: "2027-01-01", PeriodEnd: "2027-03-31"}
		require.NoError(t, tin.Normalize())
		teamGoal, err := svc.CreateObjective(ctx, teamScope, view(teamAdmin), tin)
		require.NoError(t, err)
		teamKR, err := svc.AddKeyResult(ctx, teamScope, teamGoal.ID, kin)
		require.NoError(t, err)
		assert.ErrorIs(t, svc.AddRelated(ctx, teamScope, view(teamAdmin), teamGoal.ID, teamKR.ID, company.ID),
			thunderdome.ErrObjectiveRelatedInvalid)
		assert.NoError(t, svc.AddRelated(ctx, teamScope, view(teamAdmin), teamGoal.ID, teamKR.ID, squad.ID))
		assert.ErrorIs(t, svc.AddRelated(ctx, orgScope, view(stranger), goal.ID, kr.ID, squad.ID),
			thunderdome.ErrObjectiveRelatedInvalid, "an initiative the person can't open")
	})

	progress := func(as string) (float64, thunderdome.ObjectiveKeyResultDetail) {
		detail, err := svc.GetObjective(ctx, orgScope, view(as), goal.ID)
		require.NoError(t, err)
		require.Len(t, detail.KeyResults, 1)

		return detail.KeyResults[0].CurrentValue, detail.KeyResults[0]
	}

	t.Run("the key result is the share of the linked initiatives' work that is done", func(t *testing.T) {
		value, k := progress(orgAdmin)
		assert.Equal(t, 0.0, value)
		assert.Equal(t, 4, k.WorkTotal)

		require.NoError(t, items.MoveItem(ctx, f.teamProject, teamWork[0].ID, author,
			findLookup(lookups.Statuses, "done").ID, "", ""))
		value, _ = progress(orgAdmin)
		assert.InDelta(t, 25.0, value, 1e-6)

		// the same work in two initiatives counts once
		exec(`INSERT INTO thunderdome.initiative_item (initiative_id, item_id) VALUES ($1, $2)`, company.ID, teamWork[0].ID)
		_, k = progress(orgAdmin)
		assert.Equal(t, 4, k.WorkTotal)
	})

	t.Run("initiatives a reader can't open are a count only", func(t *testing.T) {
		_, own := progress(orgAdmin)
		assert.Len(t, own.Linked, 3)
		for _, linked := range own.Linked {
			if linked.ID == squad.ID {
				assert.Equal(t, f.team, linked.TeamID, "an initiative says where it is")
			}
		}

		// a team member opens the team's and the organization's initiatives and not another team's
		value, restricted := progress(teamMember)
		require.Len(t, restricted.Linked, 2)
		assert.Equal(t, 1, restricted.HiddenCount)
		assert.Equal(t, 4, restricted.WorkTotal)
		assert.InDelta(t, 25.0, value, 1e-6, "all of it counts towards the progress")
	})

	t.Run("an initiative lists the objectives that count it", func(t *testing.T) {
		detail, err := svc.GetInitiative(ctx, thunderdome.InitiativeScope{TeamID: f.team}, view(teamAdmin), squad.ID)
		require.NoError(t, err)
		require.Len(t, detail.Objectives, 2)

		memberDetail, err := svc.GetInitiative(ctx, thunderdome.InitiativeScope{OrganizationID: f.org}, view(orgAdmin), company.ID)
		require.NoError(t, err)
		require.Len(t, memberDetail.Objectives, 1)
		assert.Equal(t, goal.ID, memberDetail.Objectives[0].ID)
	})

	t.Run("changing how a key result is measured drops the initiatives, and unlinking stops the count", func(t *testing.T) {
		require.NoError(t, svc.RemoveRelated(ctx, orgScope, goal.ID, kr.ID, company.ID))
		assert.ErrorIs(t, svc.RemoveRelated(ctx, orgScope, goal.ID, kr.ID, company.ID), thunderdome.ErrObjectiveNotFound)
		_, k := progress(orgAdmin)
		assert.Equal(t, 3, k.WorkTotal)

		manual := thunderdome.KeyResultInput{Title: "Hand", TargetValue: 10}
		require.NoError(t, manual.Normalize())
		_, err := svc.UpdateKeyResult(ctx, orgScope, goal.ID, kr.ID, manual)
		require.NoError(t, err)
		var count int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.objective_key_result_initiative
			WHERE key_result_id = $1`, kr.ID).Scan(&count))
		assert.Zero(t, count)
	})
}
