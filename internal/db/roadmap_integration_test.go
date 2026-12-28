package db_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/roadmap"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRoadmap(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	roadmaps := &roadmap.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	teamMember := insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.team, teamMember)
	require.NoError(t, err)

	newItem := func(projectID string, title string) string {
		lookups, err := items.GetProjectItemLookups(ctx, projectID)
		require.NoError(t, err)
		item, err := items.CreateItem(ctx, projectID, author,
			thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "task").ID})
		require.NoError(t, err)
		return item.ID
	}
	teamItem := newItem(f.teamProject, "team work")
	deptItem := newItem(f.deptProject, "department work")
	soloItem := newItem(f.soloProject, "solo work")
	release, err := items.CreateRelease(ctx, f.teamProject, author, thunderdome.ReleaseInput{
		Name: "v1", StartDate: "2027-01-01", TargetDate: "2027-03-31",
	})
	require.NoError(t, err)

	teamScope := thunderdome.RoadmapScope{TeamID: f.team}
	orgScope := thunderdome.RoadmapScope{OrganizationID: f.org}
	deptScope := thunderdome.RoadmapScope{DepartmentID: f.dept}
	projectScope := thunderdome.RoadmapScope{ProjectID: f.teamProject}
	admin := thunderdome.ItemViewer{UserID: author, IsAdmin: true}
	member := thunderdome.ItemViewer{UserID: teamMember}
	stranger := thunderdome.ItemViewer{UserID: insertUser(t, d)}
	create := func(scope thunderdome.RoadmapScope, name string) *thunderdome.Roadmap {
		r, err := roadmaps.CreateRoadmap(ctx, scope, author, thunderdome.RoadmapInput{Name: name})
		require.NoError(t, err)
		return r
	}

	t.Run("a roadmap belongs to one owner, with unique names ignoring case", func(t *testing.T) {
		r := create(teamScope, "Plan")
		assert.Equal(t, f.team, r.TeamID)
		assert.Empty(t, r.OrganizationID)
		assert.Zero(t, r.ItemCount)

		_, err := roadmaps.CreateRoadmap(ctx, teamScope, author, thunderdome.RoadmapInput{Name: "plan"})
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapExists)
		// another owner may reuse the name
		assert.Equal(t, f.org, create(orgScope, "Plan").OrganizationID)

		listed, err := roadmaps.ListRoadmaps(ctx, teamScope)
		require.NoError(t, err)
		require.Len(t, listed, 1)
		assert.Equal(t, r.ID, listed[0].ID)
	})

	t.Run("a roadmap can't be reached through another owner", func(t *testing.T) {
		r := create(deptScope, "Department plan")
		_, err := roadmaps.GetRoadmap(ctx, teamScope, r.ID)
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapNotFound)
		_, err = roadmaps.UpdateRoadmap(ctx, teamScope, r.ID, thunderdome.RoadmapInput{Name: "x"})
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapNotFound)
		assert.ErrorIs(t, roadmaps.DeleteRoadmap(ctx, teamScope, r.ID), thunderdome.ErrRoadmapNotFound)

		updated, err := roadmaps.UpdateRoadmap(ctx, deptScope, r.ID,
			thunderdome.RoadmapInput{Name: "Renamed", Description: "why"})
		require.NoError(t, err)
		assert.Equal(t, "Renamed", updated.Name)
		assert.NoError(t, roadmaps.DeleteRoadmap(ctx, deptScope, r.ID))
	})

	t.Run("work items and releases of the owner's projects go on a roadmap in order", func(t *testing.T) {
		r := create(orgScope, "Org items")
		for _, input := range []thunderdome.RoadmapItemInput{{ItemID: teamItem}, {ItemID: deptItem},
			{ReleaseID: release.ID}} {
			_, err := roadmaps.AddRoadmapItem(ctx, orgScope, r.ID, author, admin, input)
			require.NoError(t, err)
		}

		listed, err := roadmaps.ListRoadmapItems(ctx, orgScope, r.ID, admin)
		require.NoError(t, err)
		require.Len(t, listed, 3)
		assert.Equal(t, []string{"team work", "department work", "v1"},
			[]string{listed[0].Title, listed[1].Title, listed[2].Title})
		assert.Equal(t, thunderdome.RoadmapItemKindItem, listed[0].Kind)
		assert.Equal(t, "TEAM-1", listed[0].ItemKey)
		assert.Equal(t, f.teamProject, listed[0].ProjectID)
		require.NotNil(t, listed[0].Status)
		assert.Equal(t, "todo", listed[0].StatusCategory)
		assert.Equal(t, thunderdome.RoadmapItemKindRelease, listed[2].Kind)
		assert.Equal(t, "2027-01-01", listed[2].StartDate)
		assert.Equal(t, "2027-03-31", listed[2].EndDate)
		assert.False(t, listed[0].Restricted)

		got, err := roadmaps.GetRoadmap(ctx, orgScope, r.ID)
		require.NoError(t, err)
		assert.Equal(t, 3, got.ItemCount)
	})
	t.Run("what is on a roadmap is put in order, all of it once", func(t *testing.T) {
		r := create(projectScope, "Order")
		var places []string
		for _, id := range []string{teamItem, newItem(f.teamProject, "second"), newItem(f.teamProject, "third")} {
			added, err := roadmaps.AddRoadmapItem(ctx, projectScope, r.ID, author, admin, thunderdome.RoadmapItemInput{ItemID: id})
			require.NoError(t, err)
			places = append(places, added.ID)
		}
		titles := func() []string {
			listed, err := roadmaps.ListRoadmapItems(ctx, projectScope, r.ID, admin)
			require.NoError(t, err)
			out := make([]string, 0, len(listed))
			for _, item := range listed {
				out = append(out, item.Title)
			}
			return out
		}
		assert.Equal(t, []string{"team work", "second", "third"}, titles())

		require.NoError(t, roadmaps.ReorderRoadmapItems(ctx, projectScope, r.ID, []string{places[2], places[0], places[1]}))
		assert.Equal(t, []string{"third", "team work", "second"}, titles())

		assert.ErrorIs(t, roadmaps.ReorderRoadmapItems(ctx, projectScope, r.ID, places[:2]), thunderdome.ErrRoadmapItemInvalid)
		assert.ErrorIs(t, roadmaps.ReorderRoadmapItems(ctx, projectScope, r.ID, []string{places[0], places[0], places[1]}),
			thunderdome.ErrRoadmapItemInvalid)
		assert.ErrorIs(t, roadmaps.ReorderRoadmapItems(ctx, teamScope, r.ID, places), thunderdome.ErrRoadmapNotFound)
		assert.Equal(t, []string{"third", "team work", "second"}, titles())

		projects, err := roadmaps.ListRoadmapProjectIDs(ctx, r.ID)
		require.NoError(t, err)
		assert.Equal(t, []string{f.teamProject}, projects)
	})

	t.Run("a person's saved views are theirs, named once, and limited", func(t *testing.T) {
		r := create(projectScope, "Views")
		other := thunderdome.RoadmapSavedViewInput{Name: "Done", Settings: map[string]string{"status": "done"}}
		saved, err := roadmaps.CreateRoadmapView(ctx, projectScope, r.ID, author, other)
		require.NoError(t, err)
		assert.Equal(t, "Done", saved.Name)

		_, err = roadmaps.CreateRoadmapView(ctx, projectScope, r.ID, author,
			thunderdome.RoadmapSavedViewInput{Name: "done", Settings: map[string]string{"kind": "release"}})
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapViewExists)
		// someone else may use the name, and doesn't see the other's
		_, err = roadmaps.CreateRoadmapView(ctx, projectScope, r.ID, teamMember, other)
		require.NoError(t, err)

		mine, err := roadmaps.ListRoadmapViews(ctx, projectScope, r.ID, author)
		require.NoError(t, err)
		require.Len(t, mine, 1)
		assert.Equal(t, map[string]string{"status": "done"}, mine[0].Settings)

		_, err = roadmaps.ListRoadmapViews(ctx, teamScope, r.ID, author)
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapNotFound)
		_, err = roadmaps.CreateRoadmapView(ctx, teamScope, r.ID, author, other)
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapNotFound)

		assert.ErrorIs(t, roadmaps.DeleteRoadmapView(ctx, projectScope, r.ID, teamMember, saved.ID),
			thunderdome.ErrRoadmapViewNotFound)
		require.NoError(t, roadmaps.DeleteRoadmapView(ctx, projectScope, r.ID, author, saved.ID))
		mine, err = roadmaps.ListRoadmapViews(ctx, projectScope, r.ID, author)
		require.NoError(t, err)
		assert.Empty(t, mine)

		for i := range thunderdome.RoadmapViewMaxPerUser {
			_, err := roadmaps.CreateRoadmapView(ctx, projectScope, r.ID, author, thunderdome.RoadmapSavedViewInput{
				Name: fmt.Sprintf("view %d", i), Settings: map[string]string{"q": "x"},
			})
			require.NoError(t, err)
		}
		_, err = roadmaps.CreateRoadmapView(ctx, projectScope, r.ID, author,
			thunderdome.RoadmapSavedViewInput{Name: "one more", Settings: map[string]string{"q": "x"}})
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapViewLimitReached)
	})

	t.Run("a share link gives anyone a cut down roadmap, until it is stopped", func(t *testing.T) {
		r := create(projectScope, "Shared")
		_, err := roadmaps.AddRoadmapItem(ctx, projectScope, r.ID, author, admin, thunderdome.RoadmapItemInput{ItemID: teamItem})
		require.NoError(t, err)
		_, err = roadmaps.CreateRoadmapUpdate(ctx, projectScope, r.ID, thunderdome.ItemViewer{UserID: author},
			thunderdome.RoadmapUpdateInput{Health: thunderdome.RoadmapHealthAtRisk, Body: "late"})
		require.NoError(t, err)

		token, _, err := roadmaps.GetRoadmapShare(ctx, projectScope, r.ID)
		require.NoError(t, err)
		assert.Empty(t, token)

		token, err = roadmaps.CreateRoadmapShare(ctx, projectScope, r.ID)
		require.NoError(t, err)
		assert.Len(t, token, thunderdome.RoadmapShareTokenLength)

		shared, err := roadmaps.GetSharedRoadmap(ctx, token)
		require.NoError(t, err)
		assert.Equal(t, "Shared", shared.Name)
		assert.Equal(t, thunderdome.RoadmapHealthAtRisk, shared.Health)
		require.NotNil(t, shared.LatestUpdate)
		assert.Equal(t, "late", shared.LatestUpdate.Body)
		assert.Empty(t, shared.LatestUpdate.AuthorName)
		require.Len(t, shared.Items, 1)
		item := shared.Items[0]
		assert.Equal(t, "team work", item.Title)
		assert.True(t, item.Restricted)
		assert.Empty(t, item.ProjectID)
		assert.Empty(t, item.ProjectName)
		assert.Empty(t, item.ItemID)
		assert.Nil(t, item.Type)
		assert.False(t, item.CanEdit)

		// another roadmap's owner can't read or stop it, and a new link replaces the old
		_, _, err = roadmaps.GetRoadmapShare(ctx, teamScope, r.ID)
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapNotFound)
		assert.ErrorIs(t, roadmaps.DeleteRoadmapShare(ctx, teamScope, r.ID), thunderdome.ErrRoadmapNotFound)
		next, err := roadmaps.CreateRoadmapShare(ctx, projectScope, r.ID)
		require.NoError(t, err)
		assert.NotEqual(t, token, next)
		_, err = roadmaps.GetSharedRoadmap(ctx, token)
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapNotFound)

		require.NoError(t, roadmaps.DeleteRoadmapShare(ctx, projectScope, r.ID))
		_, err = roadmaps.GetSharedRoadmap(ctx, next)
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapNotFound)
		_, err = roadmaps.GetSharedRoadmap(ctx, "short")
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapNotFound)
	})

	t.Run("status updates give the roadmap its health, newest first", func(t *testing.T) {
		r := create(projectScope, "Health")
		assert.Empty(t, r.Health)

		for _, input := range []thunderdome.RoadmapUpdateInput{
			{Health: thunderdome.RoadmapHealthOnTrack, Body: "all well"},
			{Health: thunderdome.RoadmapHealthAtRisk, Body: "slipping"},
		} {
			posted, err := roadmaps.CreateRoadmapUpdate(ctx, projectScope, r.ID, thunderdome.ItemViewer{UserID: author}, input)
			require.NoError(t, err)
			assert.Equal(t, input.Body, posted.Body)
		}

		got, err := roadmaps.GetRoadmap(ctx, projectScope, r.ID)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.RoadmapHealthAtRisk, got.Health)

		updates, err := roadmaps.ListRoadmapUpdates(ctx, projectScope, r.ID, thunderdome.ItemViewer{UserID: author})
		require.NoError(t, err)
		require.Len(t, updates, 2)
		assert.Equal(t, "slipping", updates[0].Body)
		assert.NotEmpty(t, updates[0].AuthorName)

		_, err = roadmaps.CreateRoadmapUpdate(ctx, teamScope, r.ID, thunderdome.ItemViewer{UserID: author},
			thunderdome.RoadmapUpdateInput{Health: thunderdome.RoadmapHealthOnTrack})
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapNotFound)
	})

	t.Run("progress of epics and releases, and what blocks what", func(t *testing.T) {
		lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
		require.NoError(t, err)
		epic, err := items.CreateItem(ctx, f.teamProject, author,
			thunderdome.ItemInput{Title: "epic", TypeID: findLookup(lookups.Types, "epic").ID})
		require.NoError(t, err)
		for _, status := range []string{"to-do", "in-progress", "to-do"} {
			_, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{
				Title: "child " + status, TypeID: findLookup(lookups.Types, "story").ID, ParentID: epic.ID,
				StatusID: findLookup(lookups.Statuses, status).ID,
			})
			require.NoError(t, err)
		}
		blocked := newItem(f.teamProject, "blocked")
		_, err = d.DB.Exec(`INSERT INTO thunderdome.project_item_link (source_item_id, target_item_id, link_type)
			VALUES ($1, $2, 'blocks')`, teamItem, blocked)
		require.NoError(t, err)

		r := create(projectScope, "Progress")
		var places = map[string]string{}
		for name, input := range map[string]thunderdome.RoadmapItemInput{
			"epic": {ItemID: epic.ID}, "blocker": {ItemID: teamItem}, "blocked": {ItemID: blocked},
		} {
			added, err := roadmaps.AddRoadmapItem(ctx, projectScope, r.ID, author, admin, input)
			require.NoError(t, err)
			places[name] = added.ID
		}

		listed, err := roadmaps.ListRoadmapItems(ctx, projectScope, r.ID, admin)
		require.NoError(t, err)
		byTitle := map[string]*thunderdome.RoadmapItem{}
		for _, item := range listed {
			byTitle[item.Title] = item
		}
		require.NotNil(t, byTitle["epic"].Progress)
		assert.Equal(t, 2, byTitle["epic"].Progress.ToDo)
		assert.Equal(t, 1, byTitle["epic"].Progress.InProgress)
		assert.Nil(t, byTitle["team work"].Progress)
		assert.Equal(t, []string{places["blocker"]}, byTitle["blocked"].BlockedBy)
		assert.Empty(t, byTitle["team work"].BlockedBy)
	})

	t.Run("work items give their priority and who they are assigned to", func(t *testing.T) {
		prioritized := newItem(f.teamProject, "prioritized")
		_, err := d.DB.Exec(`UPDATE thunderdome.project_item SET priority_id =
			(SELECT id FROM thunderdome.item_priority WHERE organization_id IS NULL AND team_id IS NULL
				ORDER BY priority_level LIMIT 1) WHERE id = $1`, prioritized)
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET labels = ARRAY['b-side', 'Alpha'] WHERE id = $1`, prioritized)
		require.NoError(t, err)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.project_item_assignee (item_id, user_id) VALUES ($1, $2)`,
			prioritized, author)
		require.NoError(t, err)

		r := create(projectScope, "Who and how urgent")
		for _, id := range []string{prioritized, teamItem} {
			_, err = roadmaps.AddRoadmapItem(ctx, projectScope, r.ID, author, admin, thunderdome.RoadmapItemInput{ItemID: id})
			require.NoError(t, err)
		}

		listed, err := roadmaps.ListRoadmapItems(ctx, projectScope, r.ID, admin)
		require.NoError(t, err)
		byTitle := map[string]*thunderdome.RoadmapItem{}
		for _, item := range listed {
			byTitle[item.Title] = item
		}
		require.NotNil(t, byTitle["prioritized"].Priority)
		assert.NotEmpty(t, byTitle["prioritized"].Priority.Name)
		assert.Len(t, byTitle["prioritized"].Assignees, 1)
		assert.Equal(t, []string{"Alpha", "b-side"}, byTitle["prioritized"].Labels)
		assert.Empty(t, byTitle["team work"].Labels)
		assert.Nil(t, byTitle["team work"].Priority)
		assert.Empty(t, byTitle["team work"].Assignees)
	})

	t.Run("what is done to a roadmap is kept, newest first, and limited", func(t *testing.T) {
		r := create(projectScope, "History")
		_, err := roadmaps.ListRoadmapEvents(ctx, deptScope, r.ID)
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapNotFound)

		require.NoError(t, roadmaps.RecordRoadmapEvent(ctx, r.ID, author, thunderdome.RoadmapEventCreated, "History"))
		require.NoError(t, roadmaps.RecordRoadmapEvent(ctx, r.ID, "", thunderdome.RoadmapEventReordered, ""))

		events, err := roadmaps.ListRoadmapEvents(ctx, projectScope, r.ID)
		require.NoError(t, err)
		require.Len(t, events, 2)
		assert.Equal(t, thunderdome.RoadmapEventReordered, events[0].Kind)
		assert.Empty(t, events[0].ActorName)
		assert.Equal(t, thunderdome.RoadmapEventCreated, events[1].Kind)
		assert.Equal(t, "History", events[1].Subject)
		assert.NotEmpty(t, events[1].ActorName)

		for range thunderdome.RoadmapEventsKept + 2 {
			require.NoError(t, roadmaps.RecordRoadmapEvent(ctx, r.ID, author, thunderdome.RoadmapEventShared, ""))
		}
		var kept int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.roadmap_event WHERE roadmap_id = $1`, r.ID).Scan(&kept))
		assert.Equal(t, thunderdome.RoadmapEventsKept, kept)
	})

	t.Run("who may change the dates follows the project's rules", func(t *testing.T) {
		r := create(teamScope, "Editable")
		for _, input := range []thunderdome.RoadmapItemInput{{ItemID: teamItem}, {ReleaseID: release.ID}} {
			_, err := roadmaps.AddRoadmapItem(ctx, teamScope, r.ID, author, admin, input)
			require.NoError(t, err)
		}
		teamAdmin := insertUser(t, d)
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
			f.team, teamAdmin)
		require.NoError(t, err)
		viewerOnly := insertUser(t, d)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'VIEWER')`,
			f.team, viewerOnly)
		require.NoError(t, err)

		canEdit := func(viewer thunderdome.ItemViewer) []bool {
			listed, err := roadmaps.ListRoadmapItems(ctx, teamScope, r.ID, viewer)
			require.NoError(t, err)
			require.Len(t, listed, 2)
			return []bool{listed[0].CanEdit, listed[1].CanEdit}
		}

		// a work item, then a release
		assert.Equal(t, []bool{true, true}, canEdit(admin), "global admins change everything")
		assert.Equal(t, []bool{true, true}, canEdit(thunderdome.ItemViewer{UserID: teamAdmin}))
		assert.Equal(t, []bool{true, false}, canEdit(member), "members change work items, not releases")
		assert.Equal(t, []bool{false, false}, canEdit(thunderdome.ItemViewer{UserID: viewerOnly}))
	})

	t.Run("a viewer who can't open a project sees only the key, title, dates and status", func(t *testing.T) {
		r := create(orgScope, "Restricted")
		_, err := roadmaps.AddRoadmapItem(ctx, orgScope, r.ID, author, admin, thunderdome.RoadmapItemInput{ItemID: deptItem})
		require.NoError(t, err)
		_, err = roadmaps.AddRoadmapItem(ctx, orgScope, r.ID, author, admin, thunderdome.RoadmapItemInput{ItemID: teamItem})
		require.NoError(t, err)

		listed, err := roadmaps.ListRoadmapItems(ctx, orgScope, r.ID, member)
		require.NoError(t, err)
		require.Len(t, listed, 2)
		hidden, open := listed[0], listed[1]
		assert.True(t, hidden.Restricted)
		assert.Equal(t, "department work", hidden.Title)
		assert.Equal(t, "DEPT-1", hidden.ItemKey)
		assert.Equal(t, "todo", hidden.StatusCategory)
		assert.Empty(t, hidden.ItemID)
		assert.Empty(t, hidden.ProjectID)
		assert.Empty(t, hidden.ProjectName)
		assert.Nil(t, hidden.Type)
		assert.Nil(t, hidden.Status)
		assert.False(t, open.Restricted)
		assert.Equal(t, teamItem, open.ItemID)
	})

	t.Run("an item must be of the owner's projects and one the person can open", func(t *testing.T) {
		r := create(teamScope, "Team items")
		for name, input := range map[string]thunderdome.RoadmapItemInput{
			"another team's item":      {ItemID: soloItem},
			"the department's item":    {ItemID: deptItem},
			"neither item nor release": {},
			"both":                     {ItemID: teamItem, ReleaseID: release.ID},
			"unknown item":             {ItemID: "00000000-0000-0000-0000-000000000000"},
		} {
			_, err := roadmaps.AddRoadmapItem(ctx, teamScope, r.ID, author, admin, input)
			assert.ErrorIs(t, err, thunderdome.ErrRoadmapItemInvalid, name)
		}

		// organization roadmaps hold what is in the organization's departments and teams, not a team outside it
		orgRoadmap := create(orgScope, "Scope check")
		_, err := roadmaps.AddRoadmapItem(ctx, orgScope, orgRoadmap.ID, author, admin,
			thunderdome.RoadmapItemInput{ItemID: soloItem})
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapItemInvalid)

		_, err = roadmaps.AddRoadmapItem(ctx, teamScope, r.ID, author, stranger, thunderdome.RoadmapItemInput{ItemID: teamItem})
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapItemInvalid)

		_, err = roadmaps.AddRoadmapItem(ctx, deptScope, r.ID, author, admin, thunderdome.RoadmapItemInput{ItemID: teamItem})
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapNotFound)
	})

	t.Run("a project roadmap holds that project's items only, and an item goes on once", func(t *testing.T) {
		r := create(projectScope, "Project plan")
		added, err := roadmaps.AddRoadmapItem(ctx, projectScope, r.ID, author, member, thunderdome.RoadmapItemInput{ItemID: teamItem})
		require.NoError(t, err)
		assert.Equal(t, "team work", added.Title)

		_, err = roadmaps.AddRoadmapItem(ctx, projectScope, r.ID, author, member, thunderdome.RoadmapItemInput{ItemID: teamItem})
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapItemExists)
		_, err = roadmaps.AddRoadmapItem(ctx, projectScope, r.ID, author, admin, thunderdome.RoadmapItemInput{ItemID: deptItem})
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapItemInvalid)
	})

	t.Run("items come off a roadmap and stay in their project, deleting either side tidies up", func(t *testing.T) {
		r := create(teamScope, "Removal")
		added, err := roadmaps.AddRoadmapItem(ctx, teamScope, r.ID, author, admin, thunderdome.RoadmapItemInput{ItemID: teamItem})
		require.NoError(t, err)
		releaseOn, err := roadmaps.AddRoadmapItem(ctx, teamScope, r.ID, author, admin,
			thunderdome.RoadmapItemInput{ReleaseID: release.ID})
		require.NoError(t, err)

		assert.ErrorIs(t, roadmaps.RemoveRoadmapItem(ctx, orgScope, r.ID, added.ID), thunderdome.ErrRoadmapItemNotFound)
		require.NoError(t, roadmaps.RemoveRoadmapItem(ctx, teamScope, r.ID, added.ID))
		assert.ErrorIs(t, roadmaps.RemoveRoadmapItem(ctx, teamScope, r.ID, added.ID), thunderdome.ErrRoadmapItemNotFound)
		_, err = items.GetItem(ctx, f.teamProject, teamItem)
		assert.NoError(t, err)

		require.NoError(t, items.DeleteRelease(ctx, f.teamProject, release.ID, author))
		listed, err := roadmaps.ListRoadmapItems(ctx, teamScope, r.ID, admin)
		require.NoError(t, err)
		assert.Empty(t, listed, "the deleted release (%s) is gone from the roadmap", releaseOn.ID)

		require.NoError(t, roadmaps.DeleteRoadmap(ctx, teamScope, r.ID))
		_, err = roadmaps.ListRoadmapItems(ctx, teamScope, r.ID, admin)
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapNotFound)
	})
}

func TestRoadmapCandidates(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	roadmaps := &roadmap.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	teamMember := insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.team, teamMember)
	require.NoError(t, err)

	newItem := func(projectID string, title string) string {
		lookups, err := items.GetProjectItemLookups(ctx, projectID)
		require.NoError(t, err)
		item, err := items.CreateItem(ctx, projectID, author,
			thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "task").ID})
		require.NoError(t, err)
		return item.ID
	}
	login := newItem(f.teamProject, "Login page")
	newItem(f.teamProject, "Billing")
	newItem(f.deptProject, "Department login")
	newItem(f.soloProject, "Solo login")
	_, err = items.CreateRelease(ctx, f.teamProject, author, thunderdome.ReleaseInput{Name: "Login release"})
	require.NoError(t, err)

	scope := thunderdome.RoadmapScope{OrganizationID: f.org}
	r, err := roadmaps.CreateRoadmap(ctx, scope, author, thunderdome.RoadmapInput{Name: "Plan"})
	require.NoError(t, err)
	titles := func(viewer thunderdome.ItemViewer, text string) []string {
		found, err := roadmaps.ListRoadmapCandidates(ctx, scope, r.ID, viewer, text, 20)
		require.NoError(t, err)
		names := make([]string, 0, len(found))
		for _, candidate := range found {
			names = append(names, candidate.Title)
		}
		return names
	}
	admin := thunderdome.ItemViewer{UserID: author, IsAdmin: true}
	member := thunderdome.ItemViewer{UserID: teamMember}

	t.Run("lists the owner's releases then work items, from projects the viewer can open", func(t *testing.T) {
		assert.Equal(t, []string{"Login release"},
			titles(admin, "release"))
		assert.ElementsMatch(t, []string{"Login release", "Login page", "Billing", "Department login"}, titles(admin, ""))
		// the department's project is not open to a team member, and the solo team's is outside the organization
		assert.ElementsMatch(t, []string{"Login release", "Login page", "Billing"}, titles(member, ""))
	})

	t.Run("finds by key or title ignoring case, and skips what is on the roadmap", func(t *testing.T) {
		assert.ElementsMatch(t, []string{"Login release", "Login page", "Department login"}, titles(admin, " LOGIN "))
		assert.Equal(t, []string{"Login page"}, titles(admin, "team-1"))

		_, err := roadmaps.AddRoadmapItem(ctx, scope, r.ID, author, admin, thunderdome.RoadmapItemInput{ItemID: login})
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{"Login release", "Department login"}, titles(admin, "login"))
	})

	t.Run("is limited for each kind", func(t *testing.T) {
		found, err := roadmaps.ListRoadmapCandidates(ctx, scope, r.ID, admin, "", 1)
		require.NoError(t, err)
		assert.Len(t, found, 2)
	})

	t.Run("needs a roadmap of the owner", func(t *testing.T) {
		_, err := roadmaps.ListRoadmapCandidates(ctx, thunderdome.RoadmapScope{TeamID: f.team}, r.ID, admin, "", 20)
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapNotFound)
	})
}
