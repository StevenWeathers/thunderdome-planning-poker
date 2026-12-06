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

func TestProjectAutomation(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	member := insertUser(t, d)
	outsider := insertUser(t, d)
	insert(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER') RETURNING team_id`,
		f.team, member)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	epic := findLookup(lookups.Types, "epic").ID
	story := findLookup(lookups.Types, "story").ID
	subtask := findLookup(lookups.Types, "sub-task").ID
	todo := findLookup(lookups.Statuses, "to-do").ID
	doing := findLookup(lookups.Statuses, "in-progress").ID
	done := findLookup(lookups.Statuses, "done").ID

	count := 0
	newProject := func() string {
		count++
		return insert(`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ($1, 'automation', $2)
			RETURNING id`, "AU"+string(rune('A'+count)), f.team)
	}
	newItem := func(project string, typeID string, parent string, status string) *thunderdome.Item {
		item, err := items.CreateItem(ctx, project, member,
			thunderdome.ItemInput{Title: "work", TypeID: typeID, ParentID: parent, StatusID: status})
		require.NoError(t, err)
		return item
	}
	get := func(project string, item *thunderdome.Item) *thunderdome.Item {
		got, err := items.GetItem(ctx, project, item.ID)
		require.NoError(t, err)
		return got
	}
	move := func(project string, item *thunderdome.Item, status string) {
		require.NoError(t, items.MoveItem(ctx, project, item.ID, member, status, "", ""))
	}
	setup := func(project string, automation thunderdome.ProjectAutomation) {
		require.NoError(t, automation.Normalize())
		require.NoError(t, items.SetProjectAutomation(ctx, project, automation))
	}
	days := func(n int) *int { return &n }
	// what automation did to an item: the source of each entry for the field, and whether a person made it
	entries := func(item *thunderdome.Item, field string) (sources []string) {
		rows, err := d.DB.Query(`SELECT COALESCE(source, ''), user_id IS NULL FROM thunderdome.project_item_history
			WHERE item_id = $1 AND field = $2 ORDER BY id`, item.ID, field)
		require.NoError(t, err)
		defer rows.Close()
		for rows.Next() {
			var source string
			var nobody bool
			require.NoError(t, rows.Scan(&source, &nobody))
			if nobody {
				sources = append(sources, source)
			} else {
				sources = append(sources, "person")
			}
		}
		return sources
	}

	t.Run("a project starts with everything off", func(t *testing.T) {
		got, err := items.GetProjectAutomation(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ProjectAutomation{}, got)

		_, err = items.GetProjectAutomation(ctx, "11111111-1111-4111-8111-111111111111")
		assert.ErrorIs(t, err, thunderdome.ErrProjectNotFound)
	})

	t.Run("the settings are kept, and the default assignee has to be assignable", func(t *testing.T) {
		project := newProject()
		want := thunderdome.ProjectAutomation{
			ArchiveDoneAfterDays: days(30), CloseParentWhenDone: true, DefaultAssigneeID: member,
		}
		setup(project, want)
		got, err := items.GetProjectAutomation(ctx, project)
		require.NoError(t, err)
		assert.Equal(t, want, got)

		err = items.SetProjectAutomation(ctx, project, thunderdome.ProjectAutomation{DefaultAssigneeID: outsider})
		assert.ErrorIs(t, err, thunderdome.ErrAutomationInvalid)
		got, err = items.GetProjectAutomation(ctx, project)
		require.NoError(t, err)
		assert.Equal(t, want, got, "a refused change leaves the settings as they were")

		setup(project, thunderdome.ProjectAutomation{})
		got, err = items.GetProjectAutomation(ctx, project)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ProjectAutomation{}, got)
	})

	t.Run("a new item with nobody named goes to the default assignee", func(t *testing.T) {
		project := newProject()
		other := newItem(project, story, "", todo)
		assert.Empty(t, other.Assignees, "nothing is set yet")

		setup(project, thunderdome.ProjectAutomation{DefaultAssigneeID: member})
		assigned := newItem(project, story, "", todo)
		require.Len(t, assigned.Assignees, 1)
		assert.Equal(t, member, assigned.Assignees[0].ID)

		named, err := items.CreateItem(ctx, project, member, thunderdome.ItemInput{
			Title: "named", TypeID: story, AssigneeIDs: []string{outsider}})
		// the person named has to be assignable, which the default is not a way around
		assert.Error(t, err)
		assert.Nil(t, named)

		cloned, err := items.CloneItem(ctx, project, other.ID, member, "")
		require.NoError(t, err)
		assert.Empty(t, cloned.Assignees, "a copy of an item without an assignee has none")

		// someone who left the project can't be given work
		_, err = d.DB.Exec(`DELETE FROM thunderdome.team_user WHERE team_id = $1 AND user_id = $2`, f.team, member)
		require.NoError(t, err)
		later := newItemAs(t, items, ctx, project, outsider, story)
		assert.Empty(t, later.Assignees)
		insert(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER') RETURNING team_id`,
			f.team, member)
	})

	t.Run("a parent is closed once everything under it is done, as the automation", func(t *testing.T) {
		project := newProject()
		parent := newItem(project, epic, "", todo)
		first := newItem(project, story, parent.ID, todo)
		second := newItem(project, story, parent.ID, todo)

		move(project, first, done)
		assert.Equal(t, todo, get(project, parent).StatusID, "switched off")

		setup(project, thunderdome.ProjectAutomation{CloseParentWhenDone: true})
		move(project, second, doing)
		move(project, second, done)

		assert.Equal(t, done, get(project, parent).StatusID)
		changes := entries(parent, "status")
		assert.Equal(t, "automation", changes[len(changes)-1])
		assert.Equal(t, "person", entries(second, "status")[len(entries(second, "status"))-1])
	})

	t.Run("it closes two levels up, and only while something isn't open", func(t *testing.T) {
		project := newProject()
		setup(project, thunderdome.ProjectAutomation{CloseParentWhenDone: true})
		top := newItem(project, epic, "", todo)
		middle := newItem(project, story, top.ID, todo)
		leaf := newItem(project, subtask, middle.ID, todo)
		sibling := newItem(project, subtask, middle.ID, todo)

		move(project, leaf, done)
		assert.Equal(t, todo, get(project, middle).StatusID, "a sibling is still open")

		move(project, sibling, done)
		assert.Equal(t, done, get(project, middle).StatusID)
		assert.Equal(t, done, get(project, top).StatusID)

		// an item archived is not waited for
		other := newItem(project, epic, "", todo)
		kept := newItem(project, story, other.ID, todo)
		dropped := newItem(project, story, other.ID, todo)
		require.NoError(t, items.ArchiveItem(ctx, project, dropped.ID, member))
		move(project, kept, done)
		assert.Equal(t, done, get(project, other).StatusID)

		// a parent that is done is left alone, a reopened one isn't closed again by an edit
		move(project, other, todo)
		_, err := items.UpdateItem(ctx, project, kept.ID, thunderdome.ItemInput{
			Title: "renamed", TypeID: story, StatusID: done, ParentID: other.ID, ActorID: member})
		require.NoError(t, err)
		assert.Equal(t, todo, get(project, other).StatusID)
	})

	t.Run("an edit that finishes the last item closes the parent too", func(t *testing.T) {
		project := newProject()
		setup(project, thunderdome.ProjectAutomation{CloseParentWhenDone: true})
		parent := newItem(project, epic, "", todo)
		only := newItem(project, story, parent.ID, todo)

		_, err := items.UpdateItem(ctx, project, only.ID, thunderdome.ItemInput{
			Title: "work", TypeID: story, StatusID: done, ParentID: parent.ID, ActorID: member})
		require.NoError(t, err)
		assert.Equal(t, done, get(project, parent).StatusID)
	})

	t.Run("a workflow that won't let the parent be done is left, and says so", func(t *testing.T) {
		project := newProject()
		setup(project, thunderdome.ProjectAutomation{CloseParentWhenDone: true})
		workflow := thunderdome.ItemWorkflow{
			TypeID: epic,
			Transitions: []*thunderdome.ItemWorkflowTransition{
				{FromStatusID: todo, ToStatusID: doing},
			},
		}
		require.NoError(t, workflow.Normalize())
		require.NoError(t, items.SetItemWorkflow(ctx, thunderdome.ItemScope{TeamID: f.team}, workflow))
		defer func() {
			require.NoError(t, items.SetItemWorkflow(ctx, thunderdome.ItemScope{TeamID: f.team},
				thunderdome.ItemWorkflow{TypeID: epic}))
		}()

		parent := newItem(project, epic, "", todo)
		child := newItem(project, story, parent.ID, todo)
		move(project, child, done)

		assert.Equal(t, todo, get(project, parent).StatusID)
		assert.Equal(t, []string{"automation"}, entries(parent, "statusSkipped"))
		assert.Equal(t, done, get(project, child).StatusID, "the move that was asked for stands")
	})

	t.Run("done work is archived after the days set, with what is under it", func(t *testing.T) {
		project := newProject()
		old := newItem(project, epic, "", todo)
		oldChild := newItem(project, story, old.ID, todo)
		recent := newItem(project, story, "", todo)
		openParent := newItem(project, epic, "", todo)
		openChild := newItem(project, story, openParent.ID, todo)
		for _, item := range []*thunderdome.Item{old, oldChild, recent, openParent} {
			move(project, item, done)
		}
		// everything but what finished a day ago has been done for a month
		_, err := d.DB.Exec(`UPDATE thunderdome.project_item_history h SET created_at = NOW() - INTERVAL '40 days'
			FROM thunderdome.project_item i WHERE i.id = h.item_id AND i.project_id = $1 AND h.item_id <> $2`,
			project, recent.ID)
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.project_item_history SET created_at = NOW() - INTERVAL '1 day'
			WHERE item_id = $1`, recent.ID)
		require.NoError(t, err)

		archived, err := items.ArchiveDoneItems(ctx, project)
		require.NoError(t, err)
		assert.Zero(t, archived, "switched off")

		setup(project, thunderdome.ProjectAutomation{ArchiveDoneAfterDays: days(30)})
		archived, err = items.ArchiveDoneItems(ctx, project)
		require.NoError(t, err)
		assert.Equal(t, 2, archived, "the item and the one under it")

		assert.NotNil(t, get(project, old).ArchivedAt)
		assert.NotNil(t, get(project, oldChild).ArchivedAt, "what is under it is archived with it")
		assert.Nil(t, get(project, recent).ArchivedAt, "not done for long enough")
		assert.Nil(t, get(project, openParent).ArchivedAt, "something under it is open")
		assert.Nil(t, get(project, openChild).ArchivedAt)
		assert.Equal(t, []string{"automation"}, entries(old, "archived"))
		assert.Equal(t, []string{"automation"}, entries(oldChild, "archived"))

		archived, err = items.ArchiveDoneItems(ctx, project)
		require.NoError(t, err)
		assert.Zero(t, archived, "nothing is archived twice")

		// the days go by for the last of it
		_, err = d.DB.Exec(`UPDATE thunderdome.project_item_history SET created_at = NOW() - INTERVAL '40 days'
			WHERE item_id = $1`, recent.ID)
		require.NoError(t, err)
		archived, err = items.ArchiveDoneItems(ctx, project)
		require.NoError(t, err)
		assert.Equal(t, 1, archived)
		assert.NotNil(t, get(project, recent).ArchivedAt)
	})

	t.Run("done work with a child that was done lately waits for it", func(t *testing.T) {
		project := newProject()
		setup(project, thunderdome.ProjectAutomation{ArchiveDoneAfterDays: days(30)})
		parent := newItem(project, epic, "", todo)
		child := newItem(project, story, parent.ID, todo)
		move(project, parent, done)
		move(project, child, done)
		_, err := d.DB.Exec(`UPDATE thunderdome.project_item_history SET created_at = NOW() - INTERVAL '40 days'
			WHERE item_id = $1`, parent.ID)
		require.NoError(t, err)

		archived, err := items.ArchiveDoneItems(ctx, project)
		require.NoError(t, err)
		assert.Zero(t, archived)
	})

	t.Run("only the projects that archive are looked at", func(t *testing.T) {
		project := newProject()
		setup(project, thunderdome.ProjectAutomation{ArchiveDoneAfterDays: days(7)})
		quiet := newProject()
		setup(quiet, thunderdome.ProjectAutomation{CloseParentWhenDone: true})

		ids, err := items.ListAutomationProjects(ctx)
		require.NoError(t, err)
		assert.Contains(t, ids, project)
		assert.NotContains(t, ids, quiet)
	})
}

// newItemAs makes an item as someone, who may not be allowed to
func newItemAs(t *testing.T, items *workitem.Service, ctx context.Context, project string, userID string,
	typeID string,
) *thunderdome.Item {
	t.Helper()
	item, err := items.CreateItem(ctx, project, userID, thunderdome.ItemInput{Title: "work", TypeID: typeID})
	require.NoError(t, err)

	return item
}
