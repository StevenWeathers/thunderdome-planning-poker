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

func TestObjectives(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	objectives := &objective.Service{DB: d.DB, Logger: d.Logger}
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
	orgMember := member("organization_user", "organization_id", f.org, "MEMBER")
	deptAdmin := member("department_user", "department_id", f.dept, "ADMIN")
	teamAdmin := member("team_user", "team_id", f.team, "ADMIN")
	teamMember := member("team_user", "team_id", f.team, "MEMBER")
	otherMember := member("team_user", "team_id", f.team, "MEMBER")
	stranger := insertUser(t, d)

	view := func(userID string) thunderdome.ItemViewer { return thunderdome.ItemViewer{UserID: userID} }
	orgScope := thunderdome.ObjectiveScope{OrganizationID: f.org}
	deptScope := thunderdome.ObjectiveScope{DepartmentID: f.dept}
	teamScope := thunderdome.ObjectiveScope{TeamID: f.team}

	create := func(scope thunderdome.ObjectiveScope, as string, input thunderdome.ObjectiveInput) *thunderdome.Objective {
		t.Helper()
		if input.PeriodStart == "" {
			input.PeriodStart, input.PeriodEnd = "2027-01-01", "2027-03-31"
		}
		require.NoError(t, input.Normalize())
		created, err := objectives.CreateObjective(ctx, scope, view(as), input)
		require.NoError(t, err)

		return created
	}
	createErr := func(scope thunderdome.ObjectiveScope, as string, input thunderdome.ObjectiveInput) error {
		t.Helper()
		if input.PeriodStart == "" {
			input.PeriodStart, input.PeriodEnd = "2027-01-01", "2027-03-31"
		}
		require.NoError(t, input.Normalize())
		_, err := objectives.CreateObjective(ctx, scope, view(as), input)

		return err
	}
	addKR := func(scope thunderdome.ObjectiveScope, objectiveID string, input thunderdome.KeyResultInput,
	) *thunderdome.ObjectiveKeyResult {
		t.Helper()
		require.NoError(t, input.Normalize())
		result, err := objectives.AddKeyResult(ctx, scope, objectiveID, input)
		require.NoError(t, err)

		return result
	}
	list := func(scope thunderdome.ObjectiveScope, as string, filter thunderdome.ObjectiveFilter) map[string]*thunderdome.Objective {
		t.Helper()
		listed, err := objectives.ListObjectives(ctx, scope, view(as), filter)
		require.NoError(t, err)
		byID := make(map[string]*thunderdome.Objective, len(listed))
		for _, o := range listed {
			byID[o.ID] = o
		}

		return byID
	}

	company := create(orgScope, orgAdmin, thunderdome.ObjectiveInput{Title: "Grow the company"})
	division := create(deptScope, deptAdmin, thunderdome.ObjectiveInput{Title: "Grow the division", ParentID: company.ID})
	squad := create(teamScope, teamAdmin, thunderdome.ObjectiveInput{Title: "Grow the squad", ParentID: division.ID,
		OwnerID: teamMember})

	t.Run("an objective belongs to one owner and says where", func(t *testing.T) {
		assert.Equal(t, f.org, company.OrganizationID)
		assert.Equal(t, "integration", company.ScopeName)
		assert.Equal(t, f.dept, division.DepartmentID)
		assert.Equal(t, f.org, division.OrganizationID)
		assert.Equal(t, f.team, squad.TeamID)
		assert.Equal(t, teamMember, squad.OwnerID)
		assert.Equal(t, "Grow the division", squad.ParentTitle)
		assert.Equal(t, thunderdome.ObjectiveStatusOnTrack, squad.Status)

		_, err := objectives.GetObjective(ctx, teamScope, view(teamAdmin), company.ID)
		assert.ErrorIs(t, err, thunderdome.ErrObjectiveNotFound, "an objective is found only in its own scope")
	})

	t.Run("the owner and the parent must be usable", func(t *testing.T) {
		assert.ErrorIs(t, createErr(teamScope, teamAdmin, thunderdome.ObjectiveInput{Title: "a", OwnerID: stranger}),
			thunderdome.ErrObjectiveInvalid, "the owner is in the scope")
		assert.NoError(t, createErr(teamScope, teamAdmin, thunderdome.ObjectiveInput{Title: "a", OwnerID: teamAdmin}))
		assert.ErrorIs(t, createErr(orgScope, orgAdmin, thunderdome.ObjectiveInput{Title: "b", ParentID: squad.ID}),
			thunderdome.ErrObjectiveInvalid, "an organization objective doesn't roll up to a team's")
		assert.ErrorIs(t, createErr(deptScope, deptAdmin, thunderdome.ObjectiveInput{Title: "c", ParentID: squad.ID}),
			thunderdome.ErrObjectiveInvalid, "nor a department's")
		assert.ErrorIs(t, createErr(teamScope, teamAdmin, thunderdome.ObjectiveInput{Title: "d",
			ParentID: "00000000-0000-0000-0000-000000000000"}), thunderdome.ErrObjectiveInvalid, "the parent exists")
		other := insert(`INSERT INTO thunderdome.organization (name) VALUES ('other') RETURNING id`)
		foreign := insert(`INSERT INTO thunderdome.objective (organization_id, title, period_start, period_end)
			VALUES ($1, 'foreign', '2027-01-01', '2027-03-31') RETURNING id`, other)
		assert.ErrorIs(t, createErr(teamScope, teamAdmin, thunderdome.ObjectiveInput{Title: "e", ParentID: foreign}),
			thunderdome.ErrObjectiveInvalid, "the parent is above the owner")
		assert.NoError(t, createErr(teamScope, teamAdmin, thunderdome.ObjectiveInput{Title: "e2", ParentID: division.ID}),
			"a team can roll up to the department it is in")
		assert.NoError(t, createErr(teamScope, orgAdmin, thunderdome.ObjectiveInput{Title: "f", ParentID: company.ID}),
			"an admin above can roll up to what they open")
		exec(`DELETE FROM thunderdome.objective WHERE title IN ('a', 'e2', 'f')`)
	})

	t.Run("an objective can't roll up to itself or below", func(t *testing.T) {
		input := thunderdome.ObjectiveInput{Title: "Grow the company", ParentID: squad.ID,
			PeriodStart: "2027-01-01", PeriodEnd: "2027-03-31"}
		require.NoError(t, input.Normalize())
		_, err := objectives.UpdateObjective(ctx, orgScope, view(orgAdmin), company.ID, input)
		assert.ErrorIs(t, err, thunderdome.ErrObjectiveInvalid)

		input.ParentID = company.ID
		_, err = objectives.UpdateObjective(ctx, orgScope, view(orgAdmin), company.ID, input)
		assert.ErrorIs(t, err, thunderdome.ErrObjectiveInvalid)

		input.ParentID = division.ID
		_, err = objectives.UpdateObjective(ctx, orgScope, view(orgAdmin), company.ID, input)
		assert.ErrorIs(t, err, thunderdome.ErrObjectiveInvalid, "a department's objective is below the organization's")
	})

	t.Run("progress rolls up from key results and child objectives", func(t *testing.T) {
		manual := addKR(teamScope, squad.ID, thunderdome.KeyResultInput{Title: "Signups", Unit: "users",
			StartValue: 0, TargetValue: 10, CurrentValue: 5})
		assert.InDelta(t, 0.5, manual.Progress, 1e-9)
		addKR(orgScope, company.ID, thunderdome.KeyResultInput{Title: "Revenue", StartValue: 0, TargetValue: 10,
			CurrentValue: 10})

		all := list(orgScope, orgAdmin, thunderdome.ObjectiveFilter{})
		assert.InDelta(t, 0.5, all[squad.ID].Progress, 1e-9)
		assert.InDelta(t, 0.5, all[division.ID].Progress, 1e-9, "a department with only a child takes its progress")
		assert.InDelta(t, 0.75, all[company.ID].Progress, 1e-9, "the key result and the child count the same")
		assert.Equal(t, 1, all[company.ID].KeyResultCount)
		assert.Equal(t, 1, all[company.ID].ChildCount)
	})

	t.Run("what the viewer can open is listed, with what it rolls up to", func(t *testing.T) {
		orgView := list(orgScope, orgAdmin, thunderdome.ObjectiveFilter{})
		assert.Contains(t, orgView, company.ID)
		assert.Contains(t, orgView, division.ID)
		assert.Contains(t, orgView, squad.ID)
		assert.False(t, orgView[squad.ID].Context)

		// an organization member sees the organization's objective only, not the teams'
		memberView := list(orgScope, orgMember, thunderdome.ObjectiveFilter{})
		assert.Contains(t, memberView, company.ID)
		assert.NotContains(t, memberView, division.ID)
		assert.NotContains(t, memberView, squad.ID)

		// a team member sees the team's objectives, and those of the department and organization they roll up to
		teamView := list(teamScope, teamMember, thunderdome.ObjectiveFilter{})
		require.Contains(t, teamView, squad.ID)
		assert.Equal(t, division.ID, teamView[squad.ID].ParentID)
		assert.Equal(t, "Grow the division", teamView[squad.ID].ParentTitle)
		require.Contains(t, teamView, division.ID)
		assert.True(t, teamView[division.ID].Context)
		require.Contains(t, teamView, company.ID)
		assert.True(t, teamView[company.ID].Context)
		assert.InDelta(t, 0.5, teamView[squad.ID].Progress, 1e-9)

		// a department admin sees the same, and not what is below the team
		deptView := list(teamScope, deptAdmin, thunderdome.ObjectiveFilter{})
		require.Contains(t, deptView, squad.ID)
		require.Contains(t, deptView, division.ID)
		assert.True(t, deptView[division.ID].Context)
		assert.Equal(t, division.ID, deptView[squad.ID].ParentID)
		assert.Contains(t, deptView, company.ID)

		// an organization member sees the organization's objective, not those of the teams below
		unrelated := list(teamScope, orgMember, thunderdome.ObjectiveFilter{})
		assert.NotContains(t, unrelated, squad.ID)

		assert.Empty(t, list(teamScope, stranger, thunderdome.ObjectiveFilter{}))
		assert.Contains(t, list(orgScope, "", thunderdome.ObjectiveFilter{}), squad.ID, "global admins open everything")
	})

	t.Run("filters by period, owner, team and status", func(t *testing.T) {
		later := create(teamScope, teamAdmin, thunderdome.ObjectiveInput{Title: "Later", PeriodKind: "quarter",
			PeriodStart: "2027-04-01", PeriodEnd: "2027-06-30", OwnerID: otherMember})

		first := list(orgScope, orgAdmin, thunderdome.ObjectiveFilter{PeriodFrom: "2027-01-01", PeriodTo: "2027-03-31"})
		assert.Contains(t, first, squad.ID)
		assert.NotContains(t, first, later.ID)
		second := list(orgScope, orgAdmin, thunderdome.ObjectiveFilter{PeriodFrom: "2027-04-01", PeriodTo: "2027-06-30"})
		assert.Contains(t, second, later.ID)
		assert.NotContains(t, second, squad.ID)
		across := list(orgScope, orgAdmin, thunderdome.ObjectiveFilter{PeriodFrom: "2027-03-31", PeriodTo: "2027-04-01"})
		assert.Contains(t, across, squad.ID, "a period that ends on the day overlaps")
		assert.Contains(t, across, later.ID)

		owned := list(orgScope, orgAdmin, thunderdome.ObjectiveFilter{OwnerID: otherMember})
		assert.Len(t, owned, 1)
		assert.Contains(t, owned, later.ID)

		byTeam := list(orgScope, orgAdmin, thunderdome.ObjectiveFilter{TeamID: f.team})
		assert.Contains(t, byTeam, squad.ID)
		assert.True(t, byTeam[company.ID].Context, "what it rolls up to is context")
		assert.False(t, byTeam[squad.ID].Context)
		assert.Empty(t, list(orgScope, orgAdmin, thunderdome.ObjectiveFilter{TeamID: f.soloTeam}))

		assert.Empty(t, list(orgScope, orgAdmin, thunderdome.ObjectiveFilter{Status: thunderdome.ObjectiveStatusOffTrack}))
	})

	t.Run("only the owner and admins check in", func(t *testing.T) {
		manual := addKR(teamScope, squad.ID, thunderdome.KeyResultInput{Title: "Pages", StartValue: 0, TargetValue: 4})
		check := func(as string, in thunderdome.ObjectiveCheckIn) (*thunderdome.ObjectiveUpdate, error) {
			require.NoError(t, in.Normalize())
			return objectives.CheckIn(ctx, teamScope, view(as), squad.ID, in)
		}

		_, err := check(otherMember, thunderdome.ObjectiveCheckIn{Status: thunderdome.ObjectiveStatusAtRisk})
		assert.ErrorIs(t, err, thunderdome.ErrObjectiveForbidden, "another member can't")
		_, err = check(stranger, thunderdome.ObjectiveCheckIn{Status: thunderdome.ObjectiveStatusAtRisk})
		assert.ErrorIs(t, err, thunderdome.ErrObjectiveForbidden)

		update, err := check(teamMember, thunderdome.ObjectiveCheckIn{Status: thunderdome.ObjectiveStatusAtRisk,
			Note: "behind on pages", Values: []thunderdome.ObjectiveCheckInValue{{KeyResultID: manual.ID, Value: 2}}})
		require.NoError(t, err, "the owner can")
		assert.Equal(t, thunderdome.ObjectiveStatusAtRisk, update.Status)
		require.Len(t, update.KeyResults, 1)
		assert.Equal(t, "Pages", update.KeyResults[0].Title)
		assert.InDelta(t, 0.5, update.Progress, 1e-9, "the progress at the time: (0.5 + 0.5) / 2 key results and a child-less objective")

		_, err = check(teamAdmin, thunderdome.ObjectiveCheckIn{Status: thunderdome.ObjectiveStatusOffTrack, Note: "stuck"})
		require.NoError(t, err, "an admin can")
		_, err = check("", thunderdome.ObjectiveCheckIn{Status: thunderdome.ObjectiveStatusOnTrack})
		require.NoError(t, err, "a global admin can")
		_, err = check(orgAdmin, thunderdome.ObjectiveCheckIn{Status: thunderdome.ObjectiveStatusOnTrack})
		require.NoError(t, err, "an admin above can")
		_, err = check(teamAdmin, thunderdome.ObjectiveCheckIn{Status: thunderdome.ObjectiveStatusOffTrack, Note: "stuck"})
		require.NoError(t, err)

		detail, err := objectives.GetObjective(ctx, teamScope, view(teamMember), squad.ID)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ObjectiveStatusOffTrack, detail.Status)
		assert.Equal(t, "stuck", detail.StatusNote)
		assert.True(t, detail.CanCheckIn)
		require.Len(t, detail.Updates, 5)
		assert.Equal(t, "stuck", detail.Updates[0].Note, "the latest first")
		assert.Equal(t, "behind on pages", detail.Updates[4].Note)

		other, err := objectives.GetObjective(ctx, teamScope, view(otherMember), squad.ID)
		require.NoError(t, err)
		assert.False(t, other.CanCheckIn)

		// the value is kept, and only a manual key result of the objective takes one
		for _, kr := range detail.KeyResults {
			if kr.ID == manual.ID {
				assert.Equal(t, 2.0, kr.CurrentValue)
			}
		}
		_, err = check(teamMember, thunderdome.ObjectiveCheckIn{Status: thunderdome.ObjectiveStatusOnTrack,
			Values: []thunderdome.ObjectiveCheckInValue{{KeyResultID: company.ID, Value: 1}}})
		assert.ErrorIs(t, err, thunderdome.ErrObjectiveInvalid)
		kept, err := objectives.GetObjective(ctx, teamScope, view(teamMember), squad.ID)
		require.NoError(t, err)
		assert.Len(t, kept.Updates, 5, "a check-in that fails records nothing")
	})

	t.Run("key results are limited and belong to the objective", func(t *testing.T) {
		target := create(teamScope, teamAdmin, thunderdome.ObjectiveInput{Title: "Crowded"})
		for range thunderdome.ObjectiveMaxKeyResults {
			addKR(teamScope, target.ID, thunderdome.KeyResultInput{Title: "kr"})
		}
		input := thunderdome.KeyResultInput{Title: "one more"}
		require.NoError(t, input.Normalize())
		_, err := objectives.AddKeyResult(ctx, teamScope, target.ID, input)
		assert.ErrorIs(t, err, thunderdome.ErrObjectiveKeyResultsFull)
		_, err = objectives.AddKeyResult(ctx, orgScope, target.ID, input)
		assert.ErrorIs(t, err, thunderdome.ErrObjectiveNotFound, "not through another owner")

		detail, err := objectives.GetObjective(ctx, teamScope, view(teamAdmin), target.ID)
		require.NoError(t, err)
		require.Len(t, detail.KeyResults, thunderdome.ObjectiveMaxKeyResults)
		require.NoError(t, objectives.DeleteKeyResult(ctx, teamScope, target.ID, detail.KeyResults[0].ID))
		assert.ErrorIs(t, objectives.DeleteKeyResult(ctx, teamScope, target.ID, detail.KeyResults[0].ID),
			thunderdome.ErrObjectiveNotFound)
		assert.ErrorIs(t, objectives.DeleteKeyResult(ctx, orgScope, target.ID, detail.KeyResults[1].ID),
			thunderdome.ErrObjectiveNotFound)
	})

	t.Run("computed key results count linked work", func(t *testing.T) {
		lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
		require.NoError(t, err)
		newItem := func(title string, typeKey string, parentID string) *thunderdome.Item {
			in := thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, typeKey).ID, ParentID: parentID,
				ActorID: author}
			require.NoError(t, in.Normalize())
			item, err := items.CreateItem(ctx, f.teamProject, author, in)
			require.NoError(t, err)

			return item
		}
		finish := func(item *thunderdome.Item) {
			require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, author,
				findLookup(lookups.Statuses, "done").ID, "", ""))
		}

		goal := create(teamScope, teamAdmin, thunderdome.ObjectiveInput{Title: "Ship it"})
		byItems := addKR(teamScope, goal.ID, thunderdome.KeyResultInput{Title: "Tickets", Source: "items", Unit: "tickets"})
		byEpics := addKR(teamScope, goal.ID, thunderdome.KeyResultInput{Title: "Epic", Source: "epics"})
		byRelease := addKR(teamScope, goal.ID, thunderdome.KeyResultInput{Title: "Release", Source: "releases"})
		manual := addKR(teamScope, goal.ID, thunderdome.KeyResultInput{Title: "Hand", TargetValue: 10})
		assert.Equal(t, "%", byItems.Unit)

		one, two := newItem("one", "task", ""), newItem("two", "task", "")
		epic := newItem("epic", "epic", "")
		child1, child2 := newItem("child1", "task", epic.ID), newItem("child2", "task", epic.ID)
		release, err := items.CreateRelease(ctx, f.teamProject, author, thunderdome.ReleaseInput{Name: "1.0"})
		require.NoError(t, err)
		releaseItems := []*thunderdome.Item{newItem("r1", "task", ""), newItem("r2", "task", ""), newItem("r3", "task", "")}
		ids := make([]string, 0, len(releaseItems))
		for _, item := range releaseItems {
			ids = append(ids, item.ID)
		}
		require.NoError(t, items.SetItemsRelease(ctx, f.teamProject, author, ids, release.ID, false, false))

		link := func(as string, keyResult *thunderdome.ObjectiveKeyResult, target string) error {
			return objectives.AddRelated(ctx, teamScope, view(as), goal.ID, keyResult.ID, target)
		}
		require.NoError(t, link(teamAdmin, byItems, one.ID))
		require.NoError(t, link(teamAdmin, byItems, two.ID))
		require.NoError(t, link(teamAdmin, byItems, two.ID), "linking twice is the same")
		require.NoError(t, link(teamAdmin, byEpics, epic.ID))
		require.NoError(t, link(teamAdmin, byRelease, release.ID))

		percent := func(source string) (float64, float64) {
			detail, err := objectives.GetObjective(ctx, teamScope, view(teamAdmin), goal.ID)
			require.NoError(t, err)
			for _, kr := range detail.KeyResults {
				if kr.Source == source {
					return kr.CurrentValue, kr.Progress
				}
			}
			t.Fatalf("no key result of %s", source)
			return 0, 0
		}

		value, progress := percent("items")
		assert.Equal(t, 0.0, value)
		assert.Equal(t, 0.0, progress)
		finish(one)
		value, progress = percent("items")
		assert.InDelta(t, 50, value, 1e-9)
		assert.InDelta(t, 0.5, progress, 1e-9)

		finish(child1)
		value, _ = percent("epics")
		assert.InDelta(t, 50, value, 1e-9, "the work under the epic is what counts")
		finish(child2)
		value, progress = percent("epics")
		assert.InDelta(t, 100, value, 1e-9)
		assert.InDelta(t, 1, progress, 1e-9)

		finish(releaseItems[0])
		value, _ = percent("releases")
		assert.InDelta(t, 100.0/3, value, 1e-6)

		// the objective is the average of its key results: 0.5, 1, 1/3 and a manual one at nothing
		detail, err := objectives.GetObjective(ctx, teamScope, view(teamAdmin), goal.ID)
		require.NoError(t, err)
		assert.InDelta(t, (0.5+1+1.0/3+0)/4, detail.Progress, 1e-6)
		_ = manual

		t.Run("a key result is limited to the kind of work its source counts", func(t *testing.T) {
			assert.ErrorIs(t, link(teamAdmin, manual, one.ID), thunderdome.ErrObjectiveRelatedInvalid, "a manual one counts none")
			assert.ErrorIs(t, link(teamAdmin, byEpics, one.ID), thunderdome.ErrObjectiveRelatedInvalid, "only epics")
			assert.ErrorIs(t, link(teamAdmin, byItems, release.ID), thunderdome.ErrObjectiveRelatedInvalid, "not a release")
			assert.ErrorIs(t, link(teamAdmin, byRelease, one.ID), thunderdome.ErrObjectiveRelatedInvalid)
		})

		t.Run("only work of the owner that the person can open is offered and linked", func(t *testing.T) {
			soloItem := func() string {
				soloLookups, err := items.GetProjectItemLookups(ctx, f.soloProject)
				require.NoError(t, err)
				in := thunderdome.ItemInput{Title: "elsewhere", TypeID: findLookup(soloLookups.Types, "task").ID, ActorID: author}
				require.NoError(t, in.Normalize())
				item, err := items.CreateItem(ctx, f.soloProject, author, in)
				require.NoError(t, err)

				return item.ID
			}()
			assert.ErrorIs(t, link(teamAdmin, byItems, soloItem), thunderdome.ErrObjectiveRelatedInvalid,
				"a project of another team")
			assert.ErrorIs(t, link(stranger, byItems, newItem("hidden", "task", "").ID), thunderdome.ErrObjectiveRelatedInvalid,
				"a person who can't open the project")

			found, err := objectives.ListCandidates(ctx, teamScope, view(teamAdmin), goal.ID, byItems.ID, "CHILD")
			require.NoError(t, err)
			titles := make([]string, 0, len(found))
			for _, candidate := range found {
				titles = append(titles, candidate.Title)
			}
			assert.ElementsMatch(t, []string{"child1", "child2"}, titles, "found by text, and not those already counted")
			found, err = objectives.ListCandidates(ctx, teamScope, view(teamAdmin), goal.ID, byEpics.ID, "")
			require.NoError(t, err)
			require.Len(t, found, 0, "the only epic is counted")
			found, err = objectives.ListCandidates(ctx, teamScope, view(stranger), goal.ID, byItems.ID, "")
			require.NoError(t, err)
			assert.Empty(t, found)
			_, err = objectives.ListCandidates(ctx, teamScope, view(teamAdmin), goal.ID, manual.ID, "")
			assert.ErrorIs(t, err, thunderdome.ErrObjectiveRelatedInvalid)
		})

		t.Run("work a reader can't open is a count only", func(t *testing.T) {
			own, err := objectives.GetObjective(ctx, teamScope, view(teamAdmin), goal.ID)
			require.NoError(t, err)
			for _, kr := range own.KeyResults {
				if kr.Source == "items" {
					assert.Len(t, kr.Linked, 2)
					assert.Equal(t, 0, kr.HiddenCount)
					assert.Equal(t, 2, kr.WorkTotal)
				}
			}

			// the organization's admin and a stranger, both asking through the team's objective
			outsider, err := objectives.GetObjective(ctx, teamScope, view(stranger), goal.ID)
			require.NoError(t, err)
			for _, kr := range outsider.KeyResults {
				if kr.Source == "items" {
					assert.Empty(t, kr.Linked)
					assert.Equal(t, 2, kr.HiddenCount)
					assert.Equal(t, 2, kr.WorkTotal, "the progress counts all of it")
					assert.InDelta(t, 50, kr.CurrentValue, 1e-9)
				}
			}
		})

		t.Run("the objective is shown on the work", func(t *testing.T) {
			onItem, err := objectives.ListItemObjectives(ctx, f.teamProject, one.ID, view(teamMember))
			require.NoError(t, err)
			require.Len(t, onItem, 1)
			assert.Equal(t, goal.ID, onItem[0].ID)
			assert.InDelta(t, detail.Progress, onItem[0].Progress, 1e-6)

			underEpic, err := objectives.ListItemObjectives(ctx, f.teamProject, child1.ID, view(teamMember))
			require.NoError(t, err)
			assert.Len(t, underEpic, 1, "a work item under a counted epic")
			inRelease, err := objectives.ListItemObjectives(ctx, f.teamProject, releaseItems[2].ID, view(teamMember))
			require.NoError(t, err)
			assert.Len(t, inRelease, 1, "a work item in a counted release")
			unrelated, err := objectives.ListItemObjectives(ctx, f.teamProject, newItem("free", "task", "").ID, view(teamMember))
			require.NoError(t, err)
			assert.Empty(t, unrelated)
			hidden, err := objectives.ListItemObjectives(ctx, f.teamProject, one.ID, view(orgMember))
			require.NoError(t, err)
			assert.Empty(t, hidden, "an objective the person can't open is left out")
			wrongProject, err := objectives.ListItemObjectives(ctx, f.soloProject, one.ID, view(teamMember))
			require.NoError(t, err)
			assert.Empty(t, wrongProject)
		})

		t.Run("changing how a key result is measured drops what it counted", func(t *testing.T) {
			input := thunderdome.KeyResultInput{Title: "Tickets", Source: "releases"}
			require.NoError(t, input.Normalize())
			_, err := objectives.UpdateKeyResult(ctx, teamScope, goal.ID, byItems.ID, input)
			require.NoError(t, err)
			onItem, err := objectives.ListItemObjectives(ctx, f.teamProject, one.ID, view(teamMember))
			require.NoError(t, err)
			assert.Empty(t, onItem)

			input = thunderdome.KeyResultInput{Title: "Tickets", Source: "manual", TargetValue: 8, CurrentValue: 2}
			require.NoError(t, input.Normalize())
			updated, err := objectives.UpdateKeyResult(ctx, teamScope, goal.ID, byItems.ID, input)
			require.NoError(t, err)
			assert.InDelta(t, 0.25, updated.Progress, 1e-9)
			_, err = objectives.UpdateKeyResult(ctx, teamScope, squad.ID, byItems.ID, input)
			assert.ErrorIs(t, err, thunderdome.ErrObjectiveNotFound, "not through another objective")
		})

		t.Run("unlinking stops it being counted", func(t *testing.T) {
			require.NoError(t, objectives.RemoveRelated(ctx, teamScope, goal.ID, byRelease.ID, release.ID))
			assert.ErrorIs(t, objectives.RemoveRelated(ctx, teamScope, goal.ID, byRelease.ID, release.ID),
				thunderdome.ErrObjectiveNotFound)
			value, _ := percent("releases")
			assert.Equal(t, 0.0, value)
		})
	})

	t.Run("deleting an objective leaves what rolled up to it as a root", func(t *testing.T) {
		parent := create(orgScope, orgAdmin, thunderdome.ObjectiveInput{Title: "Parent"})
		child := create(orgScope, orgAdmin, thunderdome.ObjectiveInput{Title: "Child", ParentID: parent.ID})
		assert.ErrorIs(t, objectives.DeleteObjective(ctx, teamScope, parent.ID), thunderdome.ErrObjectiveNotFound)
		require.NoError(t, objectives.DeleteObjective(ctx, orgScope, parent.ID))

		detail, err := objectives.GetObjective(ctx, orgScope, view(orgAdmin), child.ID)
		require.NoError(t, err)
		assert.Empty(t, detail.ParentID)
		_, err = objectives.GetObjective(ctx, orgScope, view(orgAdmin), parent.ID)
		assert.ErrorIs(t, err, thunderdome.ErrObjectiveNotFound)
	})

	t.Run("objectives that roll up are listed on the parent", func(t *testing.T) {
		detail, err := objectives.GetObjective(ctx, orgScope, view(orgAdmin), company.ID)
		require.NoError(t, err)
		require.Len(t, detail.Children, 1)
		assert.Equal(t, division.ID, detail.Children[0].ID)
		assert.InDelta(t, detail.Children[0].Progress, 0.5, 1e-9)

		memberDetail, err := objectives.GetObjective(ctx, orgScope, view(orgMember), company.ID)
		require.NoError(t, err)
		assert.Empty(t, memberDetail.Children, "children the person can't open are left out")
		assert.Equal(t, 1, memberDetail.ChildCount, "but are counted")
		assert.InDelta(t, detail.Progress, memberDetail.Progress, 1e-9, "and count towards the progress")
	})

	t.Run("parent options are the owner's and those above it", func(t *testing.T) {
		options, err := objectives.ListParentOptions(ctx, deptScope, view(deptAdmin))
		require.NoError(t, err)
		ids := make([]string, 0, len(options))
		for _, o := range options {
			ids = append(ids, o.ID)
		}
		assert.Contains(t, ids, division.ID)
		assert.NotContains(t, ids, squad.ID, "not what is below")
		assert.Contains(t, ids, company.ID, "what is above")
	})
}
