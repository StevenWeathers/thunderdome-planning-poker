package db_test

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWorkItems(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)

	author := insertUser(t, d)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, author)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	typeID := func(key string) string { return findLookup(lookups.Types, key).ID }
	statusID := func(key string) string { return findLookup(lookups.Statuses, key).ID }

	input := func(title string, typeKey string) thunderdome.ItemInput {
		return thunderdome.ItemInput{Title: title, TypeID: typeID(typeKey)}
	}
	create := func(projectID string, in thunderdome.ItemInput) *thunderdome.Item {
		item, err := items.CreateItem(ctx, projectID, author, in)
		require.NoError(t, err)

		return item
	}
	order := func(projectID string) []string {
		list, _, err := items.ListItems(ctx, projectID, thunderdome.ItemFilter{}, 1000, 0)
		require.NoError(t, err)
		titles := make([]string, 0, len(list))
		for _, item := range list {
			titles = append(titles, item.Title)
		}

		return titles
	}
	clear := func() { exec(`DELETE FROM thunderdome.project_item`) }

	t.Run("numbers are unique per project and never reused", func(t *testing.T) {
		const count = 20
		keys := make(chan string, count)
		var wg sync.WaitGroup
		for range count {
			wg.Go(func() {
				item, err := items.CreateItem(ctx, f.teamProject, author, input("concurrent", "task"))
				if assert.NoError(t, err) {
					keys <- item.ItemKey
				}
			})
		}
		wg.Wait()
		close(keys)
		seen := map[string]bool{}
		for key := range keys {
			seen[key] = true
		}
		assert.Len(t, seen, count)
		assert.True(t, seen["TEAM-1"])
		assert.True(t, seen["TEAM-20"])
		assert.Len(t, order(f.teamProject), count)

		assert.Equal(t, "SOLO-1", create(f.soloProject, input("other project", "task")).ItemKey)

		next := create(f.teamProject, input("next", "task"))
		require.NoError(t, items.DeleteItem(ctx, f.teamProject, next.ID, author, false))
		assert.Equal(t, "TEAM-22", create(f.teamProject, input("after delete", "task")).ItemKey)
		clear()
	})

	t.Run("values are stored and sanitized", func(t *testing.T) {
		in := input("story", "story")
		in.Description = `<p>text</p><script>alert(1)</script>`
		in.PriorityID = findLookup(lookups.Priorities, "high").ID
		in.StoryPoints, in.StartDate, in.EndDate = "5", "2026-01-02", "2026-02-03"
		in.ExternalReferenceID, in.ExternalReferenceLink = "X-1", "https://example.com/X-1"
		in.AssigneeIDs = []string{author}
		item := create(f.teamProject, in)

		assert.Equal(t, "<p>text</p>", item.Description)
		assert.Equal(t, statusID("not-started"), item.StatusID, "the first status offered")
		assert.Equal(t, "2026-01-02", item.StartDate)
		assert.Equal(t, "2026-02-03", item.EndDate)
		assert.Equal(t, in.PriorityID, *item.PriorityID)
		require.Len(t, item.Assignees, 1)
		assert.Equal(t, author, item.Assignees[0].ID)

		// an update keeps the status when none is named and clears what is left out
		updated, err := items.UpdateItem(ctx, f.teamProject, item.ID, input("renamed", "story"))
		require.NoError(t, err)
		assert.Equal(t, "renamed", updated.Title)
		assert.Equal(t, item.ItemKey, updated.ItemKey)
		assert.Equal(t, item.StatusID, updated.StatusID)
		assert.Nil(t, updated.PriorityID)
		assert.Empty(t, updated.StartDate)
		assert.Empty(t, updated.Assignees)
		clear()
	})

	t.Run("hierarchy", func(t *testing.T) {
		epic := create(f.teamProject, input("epic", "epic"))
		child := func(title string, typeKey string, parentID string) (*thunderdome.Item, error) {
			in := input(title, typeKey)
			in.ParentID = parentID

			return items.CreateItem(ctx, f.teamProject, author, in)
		}

		story, err := child("story", "story", epic.ID)
		require.NoError(t, err)
		assert.Equal(t, epic.ItemKey, story.ParentKey)
		sub, err := child("sub", "sub-task", story.ID)
		require.NoError(t, err)
		assert.Equal(t, "story", sub.ParentTitle)

		// what a parent picker asks for: the items one level up
		epics, count, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{Level: "0"}, 10, 0)
		require.NoError(t, err)
		require.Len(t, epics, 1)
		assert.Equal(t, 1, count)
		assert.Equal(t, epic.ID, epics[0].ID)

		_, err = child("skips a level", "sub-task", epic.ID)
		assert.ErrorIs(t, err, thunderdome.ErrItemParentInvalid)
		_, err = child("same level", "bug", story.ID)
		assert.ErrorIs(t, err, thunderdome.ErrItemParentInvalid)
		_, err = child("below the lowest", "sub-task", sub.ID)
		assert.ErrorIs(t, err, thunderdome.ErrItemParentInvalid)
		solo := create(f.soloProject, input("solo epic", "epic"))
		_, err = child("another project's parent", "story", solo.ID)
		assert.ErrorIs(t, err, thunderdome.ErrItemParentInvalid)

		itself := input("epic", "story")
		itself.ParentID = epic.ID
		_, err = items.UpdateItem(ctx, f.teamProject, epic.ID, itself)
		assert.ErrorIs(t, err, thunderdome.ErrItemParentInvalid)

		_, err = items.UpdateItem(ctx, f.teamProject, story.ID, input("story", "epic"))
		assert.ErrorIs(t, err, thunderdome.ErrItemChildrenInvalid)

		require.NoError(t, items.DeleteItem(ctx, f.teamProject, story.ID, author, false))
		orphan, err := items.GetItem(ctx, f.teamProject, sub.ID)
		require.NoError(t, err)
		assert.Nil(t, orphan.ParentID)
		clear()
	})

	t.Run("ranking", func(t *testing.T) {
		a := create(f.teamProject, input("a", "task"))
		b := create(f.teamProject, input("b", "task"))
		c := create(f.teamProject, input("c", "task"))

		require.NoError(t, items.RankItem(ctx, f.teamProject, c.ID, "", a.ID))
		assert.Equal(t, []string{"c", "a", "b"}, order(f.teamProject))
		require.NoError(t, items.RankItem(ctx, f.teamProject, c.ID, a.ID, b.ID))
		assert.Equal(t, []string{"a", "c", "b"}, order(f.teamProject))

		// many moves into the same gap make keys far longer than the old column allowed
		for range 200 {
			require.NoError(t, items.RankItem(ctx, f.teamProject, b.ID, a.ID, ""))
			require.NoError(t, items.RankItem(ctx, f.teamProject, c.ID, a.ID, ""))
		}
		assert.Equal(t, []string{"a", "c", "b"}, order(f.teamProject))
		long, err := items.GetItem(ctx, f.teamProject, c.ID)
		require.NoError(t, err)
		assert.Greater(t, len(long.Rank), 16)

		solo := create(f.soloProject, input("solo", "task"))
		for name, err := range map[string]error{
			"nowhere":           items.RankItem(ctx, f.teamProject, a.ID, "", ""),
			"next to itself":    items.RankItem(ctx, f.teamProject, a.ID, a.ID, ""),
			"another project":   items.RankItem(ctx, f.teamProject, a.ID, solo.ID, ""),
			"neighbors swapped": items.RankItem(ctx, f.teamProject, a.ID, b.ID, c.ID),
		} {
			assert.ErrorIs(t, err, thunderdome.ErrItemRankInvalid, name)
		}
		assert.ErrorIs(t, items.RankItem(ctx, f.teamProject, solo.ID, a.ID, ""), thunderdome.ErrItemNotFound)
		clear()
	})

	t.Run("moving changes status and place together", func(t *testing.T) {
		a := create(f.teamProject, input("a", "task"))
		b := create(f.teamProject, input("b", "task"))
		statusOf := func(id string) string {
			item, err := items.GetItem(ctx, f.teamProject, id)
			require.NoError(t, err)

			return item.StatusID
		}

		require.NoError(t, items.MoveItem(ctx, f.teamProject, b.ID, author, statusID("done"), "", a.ID))
		assert.Equal(t, []string{"b", "a"}, order(f.teamProject))
		assert.Equal(t, statusID("done"), statusOf(b.ID))

		require.NoError(t, items.MoveItem(ctx, f.teamProject, b.ID, author, statusID("in-progress"), "", ""))
		assert.Equal(t, []string{"b", "a"}, order(f.teamProject), "a status alone keeps the place")
		require.NoError(t, items.MoveItem(ctx, f.teamProject, b.ID, author, "", a.ID, ""))
		assert.Equal(t, []string{"a", "b"}, order(f.teamProject))
		assert.Equal(t, statusID("in-progress"), statusOf(b.ID), "a place alone keeps the status")

		// a move that fails changes nothing
		solo := create(f.soloProject, input("solo", "task"))
		assert.ErrorIs(t, items.MoveItem(ctx, f.teamProject, a.ID, author, statusID("done"), solo.ID, ""),
			thunderdome.ErrItemRankInvalid)
		assert.Equal(t, statusID("not-started"), statusOf(a.ID))

		assert.ErrorIs(t, items.MoveItem(ctx, f.soloProject, a.ID, author, statusID("done"), "", ""),
			thunderdome.ErrItemNotFound)
		assert.ErrorIs(t, items.MoveItem(ctx, f.teamProject, a.ID, author, "", "", ""), thunderdome.ErrItemRankInvalid)

		team := thunderdome.ItemScope{TeamID: f.team}
		blocked := statusID("blocked")
		require.NoError(t, items.SetItemLookupHidden(ctx, team, thunderdome.ItemLookupStatus, blocked, true))
		assert.ErrorIs(t, items.MoveItem(ctx, f.teamProject, a.ID, author, blocked, "", ""),
			thunderdome.ErrItemStatusUnavailable)
		require.NoError(t, items.SetItemLookupHidden(ctx, team, thunderdome.ItemLookupStatus, blocked, false))
		clear()
	})

	t.Run("items are reached only through their project", func(t *testing.T) {
		item := create(f.teamProject, input("mine", "task"))

		_, err := items.GetItem(ctx, f.soloProject, item.ID)
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
		_, err = items.UpdateItem(ctx, f.soloProject, item.ID, input("stolen", "task"))
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
		assert.ErrorIs(t, items.DeleteItem(ctx, f.soloProject, item.ID, author, true), thunderdome.ErrItemNotFound)

		other := insertUser(t, d)
		assert.ErrorIs(t, items.DeleteItem(ctx, f.teamProject, item.ID, other, false),
			thunderdome.ErrItemDeleteForbidden)
		assert.NoError(t, items.DeleteItem(ctx, f.teamProject, item.ID, other, true))
		clear()
	})

	t.Run("filters", func(t *testing.T) {
		in := input("Fix login 100%", "bug")
		in.AssigneeIDs = []string{author}
		in.StatusID = statusID("done")
		create(f.teamProject, in)
		create(f.teamProject, input("Write docs", "task"))

		tests := []struct {
			name   string
			filter thunderdome.ItemFilter
			want   []string
		}{
			{"type", thunderdome.ItemFilter{TypeID: typeID("bug")}, []string{"Fix login 100%"}},
			{"status", thunderdome.ItemFilter{StatusID: statusID("done")}, []string{"Fix login 100%"}},
			{"assignee", thunderdome.ItemFilter{AssigneeID: author}, []string{"Fix login 100%"}},
			{"title ignoring case", thunderdome.ItemFilter{Search: "write"}, []string{"Write docs"}},
			{"no wildcards", thunderdome.ItemFilter{Search: "%"}, []string{"Fix login 100%"}},
			{"nothing", thunderdome.ItemFilter{Search: "absent"}, []string{}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				list, count, err := items.ListItems(ctx, f.teamProject, tt.filter, 10, 0)
				require.NoError(t, err)
				titles := make([]string, 0, len(list))
				for _, item := range list {
					titles = append(titles, item.Title)
				}
				assert.Equal(t, tt.want, titles)
				assert.Equal(t, len(tt.want), count)
			})
		}

		list, count, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{Search: "team-"}, 1, 1)
		require.NoError(t, err)
		assert.Equal(t, 2, count)
		assert.Len(t, list, 1)

		open, _, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{Open: true}, 10, 0)
		require.NoError(t, err)
		require.Len(t, open, 1)
		assert.Equal(t, "Write docs", open[0].Title)

		// by rank the other comes first, by change this one once it is saved again
		in.Title, in.StoryPoints = "Fix login again", "3"
		all, _, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{}, 10, 0)
		require.NoError(t, err)
		_, err = items.UpdateItem(ctx, f.teamProject, all[0].ID, in)
		require.NoError(t, err)
		recent, _, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{RecentFirst: true}, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, "Fix login again", recent[0].Title)

		summary, err := items.GetWorkSummary(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ItemProgress{ToDo: 1, Done: 1, Points: 3, DonePoints: 3, Unestimated: 1}, *summary)
		empty, err := items.GetWorkSummary(ctx, f.soloProject)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ItemProgress{}, *empty)
		clear()
	})

	t.Run("assignees need access to the project", func(t *testing.T) {
		outsider := insertUser(t, d)
		orgMember := insertUser(t, d)
		exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			f.org, orgMember)
		orgAdmin := insertUser(t, d)
		exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
			f.org, orgAdmin)
		invited := insertUser(t, d)
		exec(`INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			f.teamProject, invited)

		// the list must agree with the access check
		for _, projectID := range []string{f.orgProject, f.deptProject, f.teamProject} {
			users, err := items.GetItemAssignableUsers(ctx, projectID)
			require.NoError(t, err)
			listed := map[string]bool{}
			for _, u := range users {
				listed[u.ID] = true
			}
			for _, userID := range []string{author, outsider, orgMember, orgAdmin, invited} {
				isMember, _, err := projects.IsUserProjectMember(ctx, userID, projectID)
				require.NoError(t, err)
				assert.Equal(t, isMember, listed[userID], "project %s user %s", projectID, userID)
			}
		}

		in := input("assigned", "task")
		in.AssigneeIDs = []string{outsider}
		_, err := items.CreateItem(ctx, f.teamProject, author, in)
		assert.ErrorIs(t, err, thunderdome.ErrItemAssigneeInvalid)

		in.AssigneeIDs = []string{invited}
		item := create(f.teamProject, in)
		exec(`DELETE FROM thunderdome.project_user WHERE user_id = $1`, invited)

		// someone already assigned stays, but can't be added back once removed
		kept, err := items.UpdateItem(ctx, f.teamProject, item.ID, in)
		require.NoError(t, err)
		assert.Len(t, kept.Assignees, 1)
		_, err = items.UpdateItem(ctx, f.teamProject, item.ID, input("assigned", "task"))
		require.NoError(t, err)
		_, err = items.UpdateItem(ctx, f.teamProject, item.ID, in)
		assert.ErrorIs(t, err, thunderdome.ErrItemAssigneeInvalid)
		clear()
	})

	t.Run("hidden and foreign entries", func(t *testing.T) {
		team := thunderdome.ItemScope{TeamID: f.team}
		item := create(f.teamProject, input("bug", "bug"))
		require.NoError(t, items.SetItemLookupHidden(ctx, team, thunderdome.ItemLookupType, typeID("bug"), true))

		_, err := items.CreateItem(ctx, f.teamProject, author, input("new bug", "bug"))
		assert.ErrorIs(t, err, thunderdome.ErrItemTypeUnavailable)
		_, err = items.UpdateItem(ctx, f.teamProject, item.ID, input("still a bug", "bug"))
		assert.NoError(t, err, "an item keeps what it already uses")

		foreign := newLookup(t, "Solo Only", 5, "")
		require.NoError(t, items.CreateItemLookup(ctx, thunderdome.ItemScope{TeamID: f.soloTeam},
			thunderdome.ItemLookupStatus, foreign))
		in := input("foreign status", "task")
		in.StatusID = foreign.ID
		_, err = items.CreateItem(ctx, f.teamProject, author, in)
		assert.ErrorIs(t, err, thunderdome.ErrItemStatusUnavailable)

		require.NoError(t, items.SetItemLookupHidden(ctx, team, thunderdome.ItemLookupType, typeID("bug"), false))
		clear()
	})

	t.Run("a project can't move away from entries its items use", func(t *testing.T) {
		custom := newLookup(t, "Team Only", 5, "")
		require.NoError(t, items.CreateItemLookup(ctx, thunderdome.ItemScope{TeamID: f.team},
			thunderdome.ItemLookupStatus, custom))
		in := input("custom", "task")
		in.StatusID = custom.ID
		item := create(f.teamProject, in)

		move := &thunderdome.Project{ID: f.teamProject, Name: "moved", TeamID: &f.soloTeam}
		assert.ErrorIs(t, projects.UpdateProject(ctx, move), thunderdome.ErrProjectItemLookupsUnavailable)
		scope, err := projects.GetProjectScope(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Equal(t, f.team, scope.TeamID)

		_, err = items.UpdateItem(ctx, f.teamProject, item.ID, thunderdome.ItemInput{
			Title: "global", TypeID: typeID("task"), StatusID: statusID("done"),
		})
		require.NoError(t, err)
		assert.NoError(t, projects.UpdateProject(ctx, move))
		move.TeamID = &f.team
		require.NoError(t, projects.UpdateProject(ctx, move))
		clear()
	})

	t.Run("an entry being deleted can't be taken into use", func(t *testing.T) {
		team := thunderdome.ItemScope{TeamID: f.team}
		for i := range 10 {
			custom := newLookup(t, "Race "+strings.Repeat("x", i), 5, "")
			require.NoError(t, items.CreateItemLookup(ctx, team, thunderdome.ItemLookupStatus, custom))
			in := input("race", "task")
			in.StatusID = custom.ID

			var createErr, deleteErr error
			var wg sync.WaitGroup
			wg.Go(func() { _, createErr = items.CreateItem(ctx, f.teamProject, author, in) })
			wg.Go(func() {
				deleteErr = items.DeleteItemLookup(ctx, team, thunderdome.ItemLookupStatus, custom.ID)
			})
			wg.Wait()

			if createErr == nil {
				assert.ErrorIs(t, deleteErr, thunderdome.ErrItemLookupInUse)
			} else {
				assert.ErrorIs(t, createErr, thunderdome.ErrItemStatusUnavailable)
				assert.NoError(t, deleteErr)
			}
		}
		clear()
	})

	t.Run("the epic timeline counts the work under each epic and the epics that block", func(t *testing.T) {
		clear()
		first := create(f.teamProject, input("first", "epic"))
		second := create(f.teamProject, input("second", "epic"))
		quiet := create(f.teamProject, input("quiet", "epic"))
		child := func(parentID string, statusKey string) {
			in := input("story", "story")
			in.ParentID = parentID
			in.StatusID = statusID(statusKey)
			create(f.teamProject, in)
		}
		child(first.ID, "done")
		child(first.ID, "not-started")
		child(first.ID, "not-started")
		child(second.ID, "in-progress")
		story := create(f.teamProject, input("loose story", "story"))
		exec(`INSERT INTO thunderdome.project_item_link (source_item_id, target_item_id, link_type) VALUES ($1, $2, 'blocks')`,
			first.ID, second.ID)
		// only epics are drawn, so a story blocking an epic isn't an arrow
		exec(`INSERT INTO thunderdome.project_item_link (source_item_id, target_item_id, link_type) VALUES ($1, $2, 'blocks')`,
			story.ID, quiet.ID)

		timeline, err := items.GetEpicTimeline(ctx, f.teamProject)
		require.NoError(t, err)

		assert.Equal(t, thunderdome.ItemProgress{ToDo: 2, Done: 1}, *timeline.Progress[first.ID])
		assert.Equal(t, thunderdome.ItemProgress{InProgress: 1}, *timeline.Progress[second.ID])
		assert.NotContains(t, timeline.Progress, quiet.ID, "an epic with no work has no progress")
		assert.Equal(t, map[string][]string{second.ID: {first.ID}}, timeline.BlockedBy)

		empty, err := items.GetEpicTimeline(ctx, f.soloProject)
		require.NoError(t, err)
		assert.Empty(t, empty.Progress)
		assert.Empty(t, empty.BlockedBy)
		clear()
	})

	t.Run("the project's items go with it", func(t *testing.T) {
		in := input("assigned", "task")
		in.AssigneeIDs = []string{author}
		create(f.teamProject, in)

		require.NoError(t, projects.DeleteProject(ctx, f.teamProject))
		var count int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item_assignee`).Scan(&count))
		assert.Zero(t, count)
	})
}
