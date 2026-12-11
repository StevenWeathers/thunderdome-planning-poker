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

// A project can have lookups and workflow rules of its own, below those of the team, department and organization
func TestProjectItemLookups(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	mine := thunderdome.ItemScope{ProjectID: f.teamProject}

	statuses := func(projectID string) []*thunderdome.ItemLookup {
		lookups, err := items.GetProjectItemLookups(ctx, projectID)
		require.NoError(t, err)

		return lookups.Statuses
	}
	create := func(scope thunderdome.ItemScope, name string) (*thunderdome.ItemLookup, error) {
		entry := &thunderdome.ItemLookup{Name: name, Category: thunderdome.ItemCategoryInProgress}
		require.NoError(t, thunderdome.NormalizeItemLookup(entry))

		return entry, items.CreateItemLookup(ctx, scope, thunderdome.ItemLookupStatus, entry)
	}

	t.Run("an entry of the project is offered to it alone", func(t *testing.T) {
		entry, err := create(mine, "QA Review")
		require.NoError(t, err)

		found := findLookup(statuses(f.teamProject), "qa-review")
		require.NotNil(t, found)
		assert.Equal(t, entry.ID, found.ID)
		assert.False(t, found.Inherited)
		assert.False(t, found.IsGlobal)

		assert.Nil(t, findLookup(statuses(f.soloProject), "qa-review"))
		teamLookups, err := items.GetItemLookups(ctx, thunderdome.ItemScope{TeamID: f.team})
		require.NoError(t, err)
		assert.Nil(t, findLookup(teamLookups.Statuses, "qa-review"))

		own, err := items.GetItemLookups(ctx, mine)
		require.NoError(t, err)
		assert.NotNil(t, findLookup(own.Statuses, "qa-review"))
		assert.True(t, findLookup(own.Statuses, "done").Inherited)
	})

	t.Run("a key a parent has is taken, another project may use the same one", func(t *testing.T) {
		_, err := create(mine, "Done")
		assert.ErrorIs(t, err, thunderdome.ErrItemLookupExists)

		_, err = create(mine, "qa review")
		assert.ErrorIs(t, err, thunderdome.ErrItemLookupExists)

		_, err = create(thunderdome.ItemScope{ProjectID: f.soloProject}, "QA Review")
		require.NoError(t, err)
	})

	t.Run("work uses the entry in its own project only", func(t *testing.T) {
		review := findLookup(statuses(f.teamProject), "qa-review").ID
		lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
		require.NoError(t, err)
		story := findLookup(lookups.Types, "story").ID

		in := thunderdome.ItemInput{Title: "Item", TypeID: story, StatusID: review, ActorID: user}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, user, in)
		require.NoError(t, err)
		assert.Equal(t, review, item.StatusID)

		_, err = items.CreateItem(ctx, f.soloProject, user, in)
		assert.Error(t, err)

		assert.ErrorIs(t, items.DeleteItemLookup(ctx, mine, thunderdome.ItemLookupStatus, review),
			thunderdome.ErrItemLookupInUse)
	})

	t.Run("a project hides what it inherits for itself", func(t *testing.T) {
		backlog := findLookup(statuses(f.teamProject), "backlog").ID
		require.NoError(t, items.SetItemLookupHidden(ctx, mine, thunderdome.ItemLookupStatus, backlog, true))

		hidden := findLookup(statuses(f.teamProject), "backlog")
		assert.True(t, hidden.Hidden)
		assert.False(t, hidden.HiddenByParent)
		assert.False(t, findLookup(statuses(f.soloProject), "backlog").Hidden)

		require.NoError(t, items.SetItemLookupHidden(ctx, mine, thunderdome.ItemLookupStatus, backlog, false))
		assert.False(t, findLookup(statuses(f.teamProject), "backlog").Hidden)
	})

	t.Run("a project can't show what a parent hides", func(t *testing.T) {
		wontDo := findLookup(statuses(f.teamProject), "wont-do").ID
		require.NoError(t, items.SetItemLookupHidden(ctx,
			thunderdome.ItemScope{TeamID: f.team}, thunderdome.ItemLookupStatus, wontDo, true))

		require.NoError(t, items.SetItemLookupHidden(ctx, mine, thunderdome.ItemLookupStatus, wontDo, false))

		entry := findLookup(statuses(f.teamProject), "wont-do")
		assert.True(t, entry.Hidden)
		assert.True(t, entry.HiddenByParent)
	})

	t.Run("a project can't hide its way to a list without work in progress or done", func(t *testing.T) {
		for _, entry := range statuses(f.teamProject) {
			if entry.Category == thunderdome.ItemCategoryDone && !entry.Hidden {
				err := items.SetItemLookupHidden(ctx, mine, thunderdome.ItemLookupStatus, entry.ID, true)
				if err != nil {
					assert.ErrorIs(t, err, thunderdome.ErrItemLookupRequired)

					return
				}
			}
		}
		t.Fatal("hiding every done status was allowed")
	})

	t.Run("workflow rules of the project replace those above for a type", func(t *testing.T) {
		lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
		require.NoError(t, err)
		story := findLookup(lookups.Types, "story").ID
		todo := findLookup(lookups.Statuses, "to-do").ID
		doing := findLookup(lookups.Statuses, "in-progress").ID
		review := findLookup(lookups.Statuses, "qa-review").ID

		orgRules := thunderdome.ItemWorkflow{TypeID: story, Transitions: []*thunderdome.ItemWorkflowTransition{
			{FromStatusID: todo, ToStatusID: doing},
		}}
		require.NoError(t, orgRules.Normalize())
		require.NoError(t, items.SetItemWorkflow(ctx, thunderdome.ItemScope{OrganizationID: f.org}, orgRules))

		rules := thunderdome.ItemWorkflow{TypeID: story, Transitions: []*thunderdome.ItemWorkflowTransition{
			{FromStatusID: todo, ToStatusID: review}, {FromStatusID: review, ToStatusID: doing},
		}}
		require.NoError(t, rules.Normalize())
		require.NoError(t, items.SetItemWorkflow(ctx, mine, rules))

		own, err := items.GetProjectItemWorkflows(ctx, f.teamProject)
		require.NoError(t, err)
		require.Len(t, own, 1)
		assert.False(t, own[0].Inherited)
		assert.Len(t, own[0].Transitions, 2)

		other, err := items.GetProjectItemWorkflows(ctx, f.orgProject)
		require.NoError(t, err)
		require.Len(t, other, 1)
		assert.True(t, other[0].Inherited)
		assert.Len(t, other[0].Transitions, 1)

		// the rules of a project can use its own statuses, the team's can't
		teamScope := thunderdome.ItemScope{TeamID: f.team}
		assert.ErrorIs(t, items.SetItemWorkflow(ctx, teamScope, rules), thunderdome.ErrItemWorkflowInvalid)

		require.NoError(t, items.SetItemWorkflow(ctx, mine, thunderdome.ItemWorkflow{TypeID: story}))
		back, err := items.GetProjectItemWorkflows(ctx, f.teamProject)
		require.NoError(t, err)
		require.Len(t, back, 1)
		assert.True(t, back[0].Inherited)
	})

	t.Run("a project that is removed takes its entries and rules along", func(t *testing.T) {
		_, err := d.DB.Exec(`DELETE FROM thunderdome.project WHERE id = $1`, f.teamProject)
		require.NoError(t, err)

		for _, table := range []string{"item_type", "item_status", "item_priority", "item_lookup_hidden",
			"item_workflow_transition", "item_workflow_requirement"} {
			var count int
			require.NoError(t, d.DB.QueryRow(
				`SELECT COUNT(*) FROM thunderdome.`+table+` WHERE project_id = $1`, f.teamProject).Scan(&count))
			assert.Zero(t, count, table)
		}
	})
}
