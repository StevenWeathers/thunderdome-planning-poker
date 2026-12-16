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

func TestInitiatives(t *testing.T) {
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
	// a second team of the department, which the team's people can't open
	otherTeam := insert(`INSERT INTO thunderdome.team (name, department_id) VALUES ('other', $1) RETURNING id`, f.dept)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'ADMIN')`, otherTeam, orgAdmin)

	view := func(userID string) thunderdome.ItemViewer { return thunderdome.ItemViewer{UserID: userID} }
	orgScope := thunderdome.InitiativeScope{OrganizationID: f.org}
	teamScope := thunderdome.InitiativeScope{TeamID: f.team}

	input := func(title string) thunderdome.InitiativeInput {
		in := thunderdome.InitiativeInput{Title: title, StartDate: "2027-01-01", EndDate: "2027-03-31"}
		require.NoError(t, in.Normalize())

		return in
	}
	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	newItem := func(projectID string, title string, typeKey string, parentID string, points string) *thunderdome.Item {
		t.Helper()
		in := thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, typeKey).ID, ParentID: parentID,
			StoryPoints: points, ActorID: author}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, projectID, author, in)
		require.NoError(t, err)

		return item
	}
	finish := func(projectID string, item *thunderdome.Item) {
		require.NoError(t, items.MoveItem(ctx, projectID, item.ID, author, findLookup(lookups.Statuses, "done").ID, "", ""))
	}

	company, err := svc.CreateInitiative(ctx, orgScope, view(orgAdmin), input("Platform move"))
	require.NoError(t, err)
	squad, err := svc.CreateInitiative(ctx, teamScope, view(teamAdmin), input("Squad effort"))
	require.NoError(t, err)

	t.Run("an initiative belongs to one owner and says where", func(t *testing.T) {
		assert.Equal(t, f.org, company.OrganizationID)
		assert.Equal(t, f.team, squad.TeamID)
		assert.Equal(t, thunderdome.InitiativeStatusPlanned, squad.Status)
		_, err := svc.GetInitiative(ctx, teamScope, view(teamAdmin), company.ID)
		assert.ErrorIs(t, err, thunderdome.ErrInitiativeNotFound, "found only in its own scope")
	})

	t.Run("the person accountable must be in the owner", func(t *testing.T) {
		in := input("Owned")
		in.OwnerID = stranger
		_, err := svc.CreateInitiative(ctx, teamScope, view(teamAdmin), in)
		assert.ErrorIs(t, err, thunderdome.ErrInitiativeInvalid)
		in.OwnerID = teamMember
		created, err := svc.CreateInitiative(ctx, teamScope, view(teamAdmin), in)
		require.NoError(t, err)
		assert.Equal(t, teamMember, created.OwnerID)

		in.Status, in.Title = thunderdome.InitiativeStatusAtRisk, "Renamed"
		updated, err := svc.UpdateInitiative(ctx, teamScope, view(teamAdmin), created.ID, in)
		require.NoError(t, err)
		assert.Equal(t, "Renamed", updated.Title)
		assert.Equal(t, thunderdome.InitiativeStatusAtRisk, updated.Status)
		assert.ErrorIs(t, svc.DeleteInitiative(ctx, orgScope, created.ID), thunderdome.ErrInitiativeNotFound)
		require.NoError(t, svc.DeleteInitiative(ctx, teamScope, created.ID))
	})

	// work from two projects: a team's and the organization's
	epic := newItem(f.teamProject, "epic", "epic", "", "")
	child1 := newItem(f.teamProject, "child1", "task", epic.ID, "3")
	child2 := newItem(f.teamProject, "child2", "task", epic.ID, "5")
	orgItem := newItem(f.orgProject, "org task", "task", "", "8")

	t.Run("work from several projects is grouped and its progress rolls up", func(t *testing.T) {
		require.NoError(t, svc.AddInitiativeItem(ctx, orgScope, view(orgAdmin), company.ID, epic.ID, ""))
		require.NoError(t, svc.AddInitiativeItem(ctx, orgScope, view(orgAdmin), company.ID, orgItem.ID, ""))
		require.NoError(t, svc.AddInitiativeItem(ctx, orgScope, view(orgAdmin), company.ID, orgItem.ID, ""), "twice is the same")

		list := func(as string) *thunderdome.Initiative {
			t.Helper()
			listed, err := svc.ListInitiatives(ctx, orgScope, view(as), thunderdome.InitiativeFilter{})
			require.NoError(t, err)
			for _, i := range listed {
				if i.ID == company.ID {
					return i
				}
			}

			return nil
		}
		got := list(orgAdmin)
		require.NotNil(t, got)
		assert.Equal(t, 2, got.ItemCount)
		assert.Equal(t, 3, got.WorkTotal, "the epic stands for the work under it")
		assert.Equal(t, 0, got.WorkDone)

		finish(f.teamProject, child1)
		finish(f.orgProject, orgItem)
		got = list(orgAdmin)
		assert.Equal(t, 2, got.WorkDone)
		assert.InDelta(t, 2.0/3, got.Progress, 1e-9)
		finish(f.teamProject, child2)
		assert.InDelta(t, 1.0, list(orgAdmin).Progress, 1e-9)
	})

	t.Run("work a reader can't open is a count only", func(t *testing.T) {
		own, err := svc.GetInitiative(ctx, orgScope, view(orgAdmin), company.ID)
		require.NoError(t, err)
		assert.Len(t, own.Items, 2)
		assert.Equal(t, 0, own.HiddenCount)

		// a team member opens the team's project and not the organization's
		restricted, err := svc.GetInitiative(ctx, orgScope, view(teamMember), company.ID)
		require.NoError(t, err)
		require.Len(t, restricted.Items, 1)
		assert.Equal(t, epic.ID, restricted.Items[0].ID)
		assert.Equal(t, 1, restricted.HiddenCount)
		assert.Equal(t, 3, restricted.WorkTotal, "all of it counts towards progress")
		assert.InDelta(t, 1.0, restricted.Progress, 1e-9)

		_, err = svc.GetInitiative(ctx, orgScope, view(stranger), company.ID)
		assert.ErrorIs(t, err, thunderdome.ErrInitiativeNotFound, "nothing of an owner the person isn't in")
	})

	t.Run("only work of the owner that the person can open is offered and added", func(t *testing.T) {
		found, err := svc.ListInitiativeCandidates(ctx, teamScope, view(teamAdmin), squad.ID, "CHILD")
		require.NoError(t, err)
		titles := make([]string, 0, len(found))
		for _, candidate := range found {
			titles = append(titles, candidate.Title)
		}
		assert.ElementsMatch(t, []string{"child1", "child2"}, titles, "found by text")

		soloItem := newItem(f.soloProject, "elsewhere", "task", "", "")
		assert.ErrorIs(t, svc.AddInitiativeItem(ctx, teamScope, view(teamAdmin), squad.ID, soloItem.ID, ""),
			thunderdome.ErrInitiativeItemInvalid, "a project of another team")
		assert.ErrorIs(t, svc.AddInitiativeItem(ctx, teamScope, view(stranger), squad.ID, child1.ID, ""),
			thunderdome.ErrInitiativeItemInvalid, "a person who can't open the project")
		assert.ErrorIs(t, svc.AddInitiativeItem(ctx, orgScope, view(orgAdmin), squad.ID, child1.ID, ""),
			thunderdome.ErrInitiativeNotFound, "not through another owner")
	})

	t.Run("the planning board has a column per team with capacity", func(t *testing.T) {
		require.NoError(t, svc.AddInitiativeItem(ctx, teamScope, view(teamAdmin), squad.ID, child1.ID, f.team))
		require.NoError(t, svc.AddInitiativeItem(ctx, teamScope, view(teamAdmin), squad.ID, child2.ID, ""))
		require.NoError(t, svc.PlaceInitiativeItem(ctx, teamScope, view(teamAdmin), squad.ID, child2.ID, f.team))

		// the team's sprint of the quarter gives 6 points once allocation is taken from each person's 10
		sprint := insert(`INSERT INTO thunderdome.project_sprint (project_id, name, start_date, end_date, team_id)
			VALUES ($1, 'S1', '2027-01-05', '2027-01-19', $2) RETURNING id`, f.teamProject, f.team)
		exec(`INSERT INTO thunderdome.project_sprint_capacity (sprint_id, user_id, points, allocation_percent)
			VALUES ($1, $2, 10, 60)`, sprint, teamMember)

		plan, err := svc.GetInitiativePlan(ctx, teamScope, view(teamAdmin), "2027-01-01", "2027-03-31")
		require.NoError(t, err)
		require.Len(t, plan.Columns, 1)
		col := plan.Columns[0]
		assert.Equal(t, f.team, col.TeamID)
		assert.InDelta(t, 6.0, col.Capacity, 1e-9)
		assert.InDelta(t, 8.0, col.Planned, 1e-9, "3 and 5 points")
		assert.True(t, col.Over)
		require.Len(t, col.Initiatives, 1)
		assert.Equal(t, squad.ID, col.Initiatives[0].ID)
		assert.Equal(t, 2, col.Initiatives[0].ItemCount)

		// outside the period nothing is planned
		later, err := svc.GetInitiativePlan(ctx, teamScope, view(teamAdmin), "2027-04-01", "2027-06-30")
		require.NoError(t, err)
		assert.Empty(t, later.Columns[0].Initiatives)
		assert.Zero(t, later.Columns[0].Capacity)

		_, err = svc.GetInitiativePlan(ctx, teamScope, view(teamAdmin), "", "")
		assert.ErrorIs(t, err, thunderdome.ErrInitiativeInvalid)
	})

	t.Run("capacity is what the sprints give in the period, once availability is taken from it", func(t *testing.T) {
		// a sprint of 10 working days, Monday 5 to Friday 16 April 2027, giving 10 points
		sprint := insert(`INSERT INTO thunderdome.project_sprint (project_id, name, start_date, end_date, team_id)
			VALUES ($1, 'S2', '2027-04-05', '2027-04-16', $2) RETURNING id`, f.teamProject, f.team)
		exec(`INSERT INTO thunderdome.project_sprint_capacity (sprint_id, user_id, points, allocation_percent)
			VALUES ($1, $2, 10, 100)`, sprint, teamMember)
		capacity := func(from string, to string) float64 {
			plan, err := svc.GetInitiativePlan(ctx, teamScope, view(teamAdmin), from, to)
			require.NoError(t, err)
			require.Len(t, plan.Columns, 1)

			return plan.Columns[0].Capacity
		}

		assert.InDelta(t, 10.0, capacity("2027-04-01", "2027-04-30"), 1e-9, "all of the sprint")
		assert.InDelta(t, 5.0, capacity("2027-04-12", "2027-04-30"), 1e-9, "the last week of it, half the days")
		assert.InDelta(t, 10.0, capacity("2027-04-01", "2027-06-30"), 1e-9, "a sprint counts once")

		// a holiday of the team in the days counted, and the person's time off, come out of what they give
		exec(`INSERT INTO thunderdome.calendar_holiday (team_id, name, holiday_date) VALUES ($1, 'Founders', '2027-04-14')`,
			f.team)
		assert.InDelta(t, 4.0, capacity("2027-04-12", "2027-04-30"), 1e-9, "4 of the 5 days")
		assert.InDelta(t, 9.0, capacity("2027-04-01", "2027-04-30"), 1e-9, "9 of the 10 days")
		exec(`INSERT INTO thunderdome.user_time_off (user_id, start_date, end_date) VALUES ($1, '2027-04-15', '2027-04-15')`,
			teamMember)
		assert.InDelta(t, 3.0, capacity("2027-04-12", "2027-04-30"), 1e-9, "and a day of their own")

		// as does the share of their time that goes to planned work, and the days they work
		exec(`INSERT INTO thunderdome.user_availability (user_id, working_days, focus_percent) VALUES ($1, 62, 50)`,
			teamMember)
		assert.InDelta(t, 1.5, capacity("2027-04-12", "2027-04-30"), 1e-9)

		assert.Zero(t, capacity("2027-05-01", "2027-05-31"), "no sprint in the period")
	})

	t.Run("placing initiatives and items", func(t *testing.T) {
		orgPlan, err := svc.GetInitiativePlan(ctx, orgScope, view(orgAdmin), "2027-01-01", "2027-03-31")
		require.NoError(t, err)
		assert.Len(t, orgPlan.Columns, 2, "an organization admin opens the teams of its departments")
		unplaced := make([]string, 0)
		for _, i := range orgPlan.Unplaced {
			unplaced = append(unplaced, i.ID)
		}
		assert.Contains(t, unplaced, company.ID, "an initiative in no column is listed apart")

		require.NoError(t, svc.PlaceInitiativeTeam(ctx, orgScope, view(orgAdmin), company.ID, otherTeam))
		require.NoError(t, svc.PlaceInitiativeTeam(ctx, orgScope, view(orgAdmin), company.ID, otherTeam), "twice is the same")
		assert.ErrorIs(t, svc.PlaceInitiativeTeam(ctx, orgScope, view(orgAdmin), company.ID, f.soloTeam),
			thunderdome.ErrInitiativeTeamInvalid, "a team that isn't the owner's")
		assert.ErrorIs(t, svc.PlaceInitiativeTeam(ctx, orgScope, view(orgAdmin), squad.ID, otherTeam),
			thunderdome.ErrInitiativeNotFound)
		assert.ErrorIs(t, svc.PlaceInitiativeTeam(ctx, teamScope, view(teamAdmin), squad.ID, otherTeam),
			thunderdome.ErrInitiativeTeamInvalid, "a team the person can't open")

		orgPlan, err = svc.GetInitiativePlan(ctx, orgScope, view(orgAdmin), "2027-01-01", "2027-03-31")
		require.NoError(t, err)
		for _, c := range orgPlan.Columns {
			if c.TeamID == otherTeam {
				require.Len(t, c.Initiatives, 1)
				assert.Equal(t, company.ID, c.Initiatives[0].ID)
			}
		}

		require.NoError(t, svc.PlaceInitiativeItem(ctx, orgScope, view(orgAdmin), company.ID, orgItem.ID, otherTeam))
		require.NoError(t, svc.RemoveInitiativeTeam(ctx, orgScope, company.ID, otherTeam))
		detail, err := svc.GetInitiative(ctx, orgScope, view(orgAdmin), company.ID)
		require.NoError(t, err)
		assert.Empty(t, detail.TeamIDs, "taking it out of the column takes its work too")

		// a team member sees the team's column only
		memberPlan, err := svc.GetInitiativePlan(ctx, orgScope, view(teamMember), "2027-01-01", "2027-03-31")
		require.NoError(t, err)
		require.Len(t, memberPlan.Columns, 1)
		assert.Equal(t, f.team, memberPlan.Columns[0].TeamID)
	})

	t.Run("removing work and deleting", func(t *testing.T) {
		require.NoError(t, svc.RemoveInitiativeItem(ctx, orgScope, company.ID, orgItem.ID))
		assert.ErrorIs(t, svc.RemoveInitiativeItem(ctx, orgScope, company.ID, orgItem.ID), thunderdome.ErrInitiativeNotFound)
		require.NoError(t, svc.DeleteInitiative(ctx, orgScope, company.ID))
		assert.ErrorIs(t, svc.DeleteInitiative(ctx, orgScope, company.ID), thunderdome.ErrInitiativeNotFound)
		var count int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item WHERE id = $1`, orgItem.ID).Scan(&count))
		assert.Equal(t, 1, count, "the work stays")
	})

	t.Run("a filter narrows the list", func(t *testing.T) {
		listed, err := svc.ListInitiatives(ctx, teamScope, view(teamAdmin),
			thunderdome.InitiativeFilter{PeriodFrom: "2027-04-01"})
		require.NoError(t, err)
		assert.Empty(t, listed)
		listed, err = svc.ListInitiatives(ctx, teamScope, view(teamAdmin),
			thunderdome.InitiativeFilter{Status: thunderdome.InitiativeStatusPlanned})
		require.NoError(t, err)
		assert.NotEmpty(t, listed)
		assert.Empty(t, mustList(t, svc, teamScope, stranger))
	})
}

func mustList(t *testing.T, svc *objective.Service, scope thunderdome.InitiativeScope, as string) []*thunderdome.Initiative {
	t.Helper()
	listed, err := svc.ListInitiatives(context.Background(), scope, thunderdome.ItemViewer{UserID: as},
		thunderdome.InitiativeFilter{})
	require.NoError(t, err)

	return listed
}
