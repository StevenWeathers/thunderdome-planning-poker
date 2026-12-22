package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWorkItemSprints(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	input := func(title string, typeKey string, parentID string, points string) thunderdome.ItemInput {
		in := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, typeKey).ID, ParentID: parentID, StoryPoints: points,
			ActorID: author,
		}
		require.NoError(t, in.Normalize())

		return in
	}
	create := func(in thunderdome.ItemInput) *thunderdome.Item {
		item, err := items.CreateItem(ctx, f.teamProject, author, in)
		require.NoError(t, err)

		return item
	}
	newSprint := func(name string) *thunderdome.Sprint {
		sprint, err := items.CreateSprint(ctx, f.teamProject, author, thunderdome.SprintInput{Name: name})
		require.NoError(t, err)

		return sprint
	}
	sprintOf := func(item *thunderdome.Item) string {
		found, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)

		return found.SprintName
	}
	set := func(sprintID string, children bool, list ...*thunderdome.Item) {
		ids := make([]string, 0, len(list))
		for _, item := range list {
			ids = append(ids, item.ID)
		}
		require.NoError(t, items.SetItemsSprint(ctx, f.teamProject, author, ids, sprintID, children, "", ""))
	}
	found := func(sprint *thunderdome.Sprint) *thunderdome.Sprint {
		result, err := items.GetSprint(ctx, f.teamProject, sprint.ID)
		require.NoError(t, err)

		return result
	}
	move := func(item *thunderdome.Item, status string) {
		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, author,
			findLookup(lookups.Statuses, status).ID, "", ""))
	}
	titles := func(filter thunderdome.ItemFilter) []string {
		list, count, err := items.ListItems(ctx, f.teamProject, filter, 100, 0)
		require.NoError(t, err)
		assert.Len(t, list, count)
		result := make([]string, 0, len(list))
		for _, item := range list {
			result = append(result, item.Title)
		}

		return result
	}
	// what was recorded of an item in a sprint: whether it was there at the start and at the end
	record := func(sprint *thunderdome.Sprint, item *thunderdome.Item) (atStart bool, atEnd bool) {
		require.NoError(t, d.DB.QueryRow(
			`SELECT at_start, at_end FROM thunderdome.project_sprint_item WHERE sprint_id = $1 AND item_id = $2`,
			sprint.ID, item.ID,
		).Scan(&atStart, &atEnd))

		return atStart, atEnd
	}

	one := newSprint("Sprint 1")
	two := newSprint("Sprint 2")

	epic := create(input("epic", "epic", "", "100"))
	story := create(input("story", "story", epic.ID, "8"))
	sub := create(input("sub", "sub-task", story.ID, "3"))
	bare := create(input("bare", "story", "", ""))
	loose := create(input("loose", "story", "", "?"))
	stays := create(input("stays", "story", "", "5"))

	t.Run("names are unique, sprints belong to a project", func(t *testing.T) {
		_, err := items.CreateSprint(ctx, f.teamProject, author, thunderdome.SprintInput{Name: "SPRINT 1"})
		assert.ErrorIs(t, err, thunderdome.ErrSprintExists)
		other, err := items.CreateSprint(ctx, f.soloProject, author, thunderdome.SprintInput{Name: "Sprint 1"})
		require.NoError(t, err)

		assert.ErrorIs(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{bare.ID}, other.ID, false, "", ""),
			thunderdome.ErrSprintInvalid)
		_, err = items.GetSprint(ctx, f.teamProject, other.ID)
		assert.ErrorIs(t, err, thunderdome.ErrSprintNotFound)
		assert.Equal(t, thunderdome.SprintPlanned, found(one).State)
	})

	t.Run("counts each piece of work once", func(t *testing.T) {
		set(one.ID, true, epic)
		assert.Equal(t, "Sprint 1", sprintOf(sub))
		// the epic's 100 and the story's 8 give way to the sub-task's 3, and neither is unestimated
		assert.Equal(t, thunderdome.ItemProgress{ToDo: 3, Points: 3}, found(one).Progress)

		// without the story, its sub-task is still under the epic
		set("", false, story)
		assert.Equal(t, thunderdome.ItemProgress{ToDo: 2, Points: 3}, found(one).Progress)
		// without the sub-task the story's own points count
		set(one.ID, false, story)
		set("", false, sub)
		assert.Equal(t, thunderdome.ItemProgress{ToDo: 2, Points: 8}, found(one).Progress)
		set(one.ID, false, sub)

		set(one.ID, false, bare, loose, stays)
		assert.Equal(t, 2, found(one).Progress.Unestimated)
		assert.Equal(t, 8.0, found(one).Progress.Points)
	})

	t.Run("new sub-items start in their parent's sprint, saving without one keeps it", func(t *testing.T) {
		child := create(input("child", "sub-task", story.ID, ""))
		assert.Equal(t, "Sprint 1", sprintOf(child))
		require.NoError(t, items.DeleteItem(ctx, f.teamProject, child.ID, author, true))

		_, err := items.UpdateItem(ctx, f.teamProject, stays.ID, input("stays", "story", "", "5"))
		require.NoError(t, err)
		assert.Equal(t, "Sprint 1", sprintOf(stays))
	})

	t.Run("the backlog holds the unfinished that aren't planned", func(t *testing.T) {
		later := create(input("later", "story", "", ""))
		finished := create(input("finished", "story", "", ""))
		move(finished, "done")

		assert.Equal(t, []string{"later"}, titles(thunderdome.ItemFilter{Backlog: true}))
		assert.Contains(t, titles(thunderdome.ItemFilter{SprintID: thunderdome.ItemFilterNoSprint}), "finished")

		// ranked as it is moved
		require.NoError(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{later.ID}, two.ID, false,
			"", epic.ID))
		assert.Equal(t, []string{"later"}, titles(thunderdome.ItemFilter{SprintID: two.ID}))
		list, _, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{}, 1, 0)
		require.NoError(t, err)
		assert.Equal(t, "later", list[0].Title)
		assert.ErrorIs(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{later.ID, bare.ID}, two.ID, false,
			"", epic.ID), thunderdome.ErrItemRankInvalid)
	})

	added := create(input("added", "story", "", "2"))

	t.Run("one sprint runs at a time, from dates in order", func(t *testing.T) {
		assert.ErrorIs(t, items.StartSprint(ctx, f.teamProject, one.ID, "2027-01-01", ""),
			thunderdome.ErrSprintInvalid)
		assert.ErrorIs(t, completeSprint(items, ctx, f.teamProject, one.ID, author,
			thunderdome.SprintUnfinishedBacklog, ""), thunderdome.ErrSprintNotActive)
		require.NoError(t, items.StartSprint(ctx, f.teamProject, one.ID, "2027-01-01", "2027-01-14"))
		assert.Equal(t, thunderdome.SprintActive, found(one).State)
		assert.ErrorIs(t, items.StartSprint(ctx, f.teamProject, two.ID, "2027-01-15", "2027-01-28"),
			thunderdome.ErrSprintActive)
		_, err := items.UpdateSprint(ctx, f.teamProject, one.ID, thunderdome.SprintInput{Name: "Sprint 1"})
		assert.ErrorIs(t, err, thunderdome.ErrSprintInvalid, "a running sprint keeps its dates")

		sprints, err := items.ListSprints(ctx, f.teamProject, "")
		require.NoError(t, err)
		assert.Equal(t, []string{"Sprint 1", "Sprint 2"}, []string{sprints[0].Name, sprints[1].Name})
	})

	set(one.ID, false, added)
	set("", false, loose)
	move(sub, "done")
	move(stays, "done")
	move(added, "in-progress")

	t.Run("completing records the sprint and moves the unfinished on", func(t *testing.T) {
		complete := func(unfinished string, target string) error {
			return completeSprint(items, ctx, f.teamProject, one.ID, author, unfinished, target)
		}
		assert.ErrorIs(t, complete(thunderdome.SprintUnfinishedMove, one.ID), thunderdome.ErrSprintInvalid)
		require.NoError(t, complete(thunderdome.SprintUnfinishedMove, two.ID))

		for _, item := range []*thunderdome.Item{epic, story, bare, added} {
			assert.Equal(t, "Sprint 2", sprintOf(item), item.Title)
		}
		assert.Equal(t, "Sprint 1", sprintOf(sub))
		assert.Equal(t, "Sprint 1", sprintOf(stays))

		for item, want := range map[*thunderdome.Item][2]bool{
			sub: {true, true}, added: {false, true}, loose: {true, false},
		} {
			atStart, atEnd := record(one, item)
			assert.Equal(t, want, [2]bool{atStart, atEnd}, item.Title)
		}

		sprint := found(one)
		assert.Equal(t, thunderdome.SprintCompleted, sprint.State)
		// epic, story, sub, bare, stays and added, with the sub-task's, stays' and added's points
		assert.Equal(t, thunderdome.ItemProgress{
			ToDo: 3, InProgress: 1, Done: 2, Points: 10, DonePoints: 8, Unestimated: 1,
		}, sprint.Progress)
	})

	t.Run("reports what was committed, completed, added and removed", func(t *testing.T) {
		report, err := items.ListSprintReport(ctx, f.teamProject, one.ID)
		require.NoError(t, err)
		byTitle := make(map[string]*thunderdome.SprintReportItem, len(report))
		for _, item := range report {
			byTitle[item.Title] = item
		}
		assert.Len(t, byTitle, 7)

		points := func(value float64) *float64 { return &value }
		want := func(title string, atStart bool, atEnd bool, done bool, start *float64, end *float64) {
			item := byTitle[title]
			require.NotNil(t, item, title)
			assert.Equal(t, []any{atStart, atEnd, done, start, end},
				[]any{item.AtStart, item.AtEnd, item.Done, item.StartPoints, item.EndPoints}, title)
		}
		// the story's points are skipped for its sub-task's
		want("sub", true, true, true, points(3), points(3))
		want("story", true, true, false, nil, nil)
		want("stays", true, true, true, points(5), points(5))
		want("added", false, true, false, nil, points(2))
		want("loose", true, false, false, nil, nil)

		_, err = items.ListSprintReport(ctx, f.teamProject, two.ID)
		assert.ErrorIs(t, err, thunderdome.ErrSprintNotCompleted)
		_, err = items.ListSprintReport(ctx, f.soloProject, one.ID)
		assert.ErrorIs(t, err, thunderdome.ErrSprintNotFound)
	})

	t.Run("a completed sprint's figures don't change", func(t *testing.T) {
		before := found(one).Progress
		in := input("stays", "story", "", "50")
		_, err := items.UpdateItem(ctx, f.teamProject, stays.ID, in)
		require.NoError(t, err)
		move(sub, "to-do")
		// an item may leave it, and a reopened one is in the backlog again
		assert.Contains(t, titles(thunderdome.ItemFilter{Backlog: true}), "sub")
		set("", false, stays)
		assert.Equal(t, before, found(one).Progress)

		assert.ErrorIs(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{stays.ID}, one.ID, false, "", ""),
			thunderdome.ErrSprintCompleted)
		_, err = items.UpdateSprint(ctx, f.teamProject, one.ID, thunderdome.SprintInput{Name: "Renamed"})
		assert.ErrorIs(t, err, thunderdome.ErrSprintCompleted)
		assert.ErrorIs(t, items.StartSprint(ctx, f.teamProject, one.ID, "2027-02-01", "2027-02-14"),
			thunderdome.ErrSprintCompleted)
		// a new sub-item doesn't join it
		move(sub, "done")
		set("", false, story)
		set("", false, sub)
		assert.Equal(t, "", sprintOf(create(input("after", "sub-task", story.ID, ""))))
	})

	t.Run("reopening brings back what its completion moved on", func(t *testing.T) {
		three := newSprint("Sprint 3")
		four := newSprint("Sprint 4")
		finished := create(input("kept", "story", "", "1"))
		open := create(input("open", "story", "", "2"))
		moved := create(input("moved", "story", "", "4"))
		set(three.ID, false, finished, open, moved)
		require.NoError(t, items.StartSprint(ctx, f.teamProject, three.ID, "2027-03-01", "2027-03-14"))
		move(finished, "done")
		reopen := func(sprint *thunderdome.Sprint) error {
			return items.ReopenSprint(ctx, f.teamProject, sprint.ID, author)
		}
		assert.ErrorIs(t, reopen(three), thunderdome.ErrSprintNotCompleted)

		require.NoError(t, completeSprint(items, ctx, f.teamProject, three.ID, author,
			thunderdome.SprintUnfinishedMove, four.ID))
		// one is moved on by hand afterwards
		set("", false, moved)
		require.NoError(t, reopen(three))

		sprint := found(three)
		assert.Equal(t, thunderdome.SprintActive, sprint.State)
		assert.Nil(t, sprint.CompletedAt)
		assert.Equal(t, thunderdome.ItemProgress{ToDo: 1, Done: 1, Points: 3, DonePoints: 1}, sprint.Progress)
		assert.Equal(t, "Sprint 3", sprintOf(open))
		assert.Equal(t, "", sprintOf(moved), "moved since")
		atStart, atEnd := record(three, open)
		assert.Equal(t, [2]bool{true, false}, [2]bool{atStart, atEnd})

		// to the backlog this time, then not while another runs
		require.NoError(t, completeSprint(items, ctx, f.teamProject, three.ID, author,
			thunderdome.SprintUnfinishedBacklog, ""))
		require.NoError(t, items.StartSprint(ctx, f.teamProject, four.ID, "2027-03-15", "2027-03-28"))
		assert.ErrorIs(t, reopen(three), thunderdome.ErrSprintActive)
		assert.Equal(t, thunderdome.SprintCompleted, found(three).State)
		assert.Equal(t, "", sprintOf(open))
		require.NoError(t, completeSprint(items, ctx, f.teamProject, four.ID, author,
			thunderdome.SprintUnfinishedBacklog, ""))
		require.NoError(t, reopen(three))
		assert.Equal(t, "Sprint 3", sprintOf(open))

		// what went to a sprint that has since run stays with it
		five := newSprint("Sprint 5")
		require.NoError(t, completeSprint(items, ctx, f.teamProject, three.ID, author,
			thunderdome.SprintUnfinishedMove, five.ID))
		require.NoError(t, items.StartSprint(ctx, f.teamProject, five.ID, "2027-04-01", "2027-04-14"))
		move(open, "done")
		require.NoError(t, completeSprint(items, ctx, f.teamProject, five.ID, author,
			thunderdome.SprintUnfinishedBacklog, ""))
		require.NoError(t, reopen(three))
		assert.Equal(t, "Sprint 5", sprintOf(open))
		require.NoError(t, completeSprint(items, ctx, f.teamProject, three.ID, author,
			thunderdome.SprintUnfinishedBacklog, ""))
	})

	t.Run("completing to the backlog, then deleting, keeps the items", func(t *testing.T) {
		require.NoError(t, items.StartSprint(ctx, f.teamProject, two.ID, "2027-01-15", "2027-01-28"))
		require.NoError(t, completeSprint(items, ctx, f.teamProject, two.ID, author,
			thunderdome.SprintUnfinishedBacklog, ""))
		assert.Equal(t, "", sprintOf(bare))
		entries, _, err := items.ListItemHistory(ctx, f.teamProject, bare.ID, 1, 0)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ItemHistorySprint, entries[0].Field)
		assert.Equal(t, "Sprint 2", entries[0].From[0].Name)

		require.NoError(t, items.DeleteSprint(ctx, f.teamProject, one.ID, author))
		assert.Equal(t, "", sprintOf(stays))
		assert.ErrorIs(t, items.DeleteSprint(ctx, f.teamProject, one.ID, author), thunderdome.ErrSprintNotFound)
	})
}

// completeSprint is for tests that don't care what a completion couldn't drop
func completeSprint(items *workitem.Service, ctx context.Context, projectID string, sprintID string, userID string,
	unfinished string, targetID string,
) error {
	_, err := items.CompleteSprint(ctx, projectID, sprintID, userID, unfinished, targetID)

	return err
}
