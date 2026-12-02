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

func TestItemWorkflow(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	user := insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, user)
	require.NoError(t, err)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	story := findLookup(lookups.Types, "story").ID
	bug := findLookup(lookups.Types, "bug").ID
	backlog := findLookup(lookups.Statuses, "backlog").ID
	todo := findLookup(lookups.Statuses, "to-do").ID
	doing := findLookup(lookups.Statuses, "in-progress").ID
	done := findLookup(lookups.Statuses, "done").ID

	create := func(typeID string, statusID string, mutate func(*thunderdome.ItemInput)) (*thunderdome.Item, error) {
		in := thunderdome.ItemInput{Title: "Item", TypeID: typeID, StatusID: statusID, ActorID: user}
		if mutate != nil {
			mutate(&in)
		}
		require.NoError(t, in.Normalize())
		return items.CreateItem(ctx, f.teamProject, user, in)
	}
	orgScope := thunderdome.ItemScope{OrganizationID: f.org}
	save := func(scope thunderdome.ItemScope, w thunderdome.ItemWorkflow) error {
		require.NoError(t, w.Normalize())
		return items.SetItemWorkflow(ctx, scope, w)
	}

	t.Run("without rules items move anywhere", func(t *testing.T) {
		item, err := create(story, backlog, nil)
		require.NoError(t, err)

		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, user, done, "", ""))
	})

	require.NoError(t, save(orgScope, thunderdome.ItemWorkflow{
		TypeID: story,
		Transitions: []*thunderdome.ItemWorkflowTransition{
			{FromStatusID: backlog, ToStatusID: todo}, {FromStatusID: todo, ToStatusID: doing},
			{FromStatusID: doing, ToStatusID: done},
		},
		Requirements: []*thunderdome.ItemWorkflowRequirement{
			{StatusID: done, Fields: []string{thunderdome.ItemFieldStoryPoints, thunderdome.ItemFieldAssignee}},
		},
	}))

	t.Run("the scope lists its workflows and a team sees them as inherited", func(t *testing.T) {
		own, err := items.GetItemWorkflows(ctx, orgScope)
		require.NoError(t, err)
		require.Len(t, own, 1)
		assert.Equal(t, story, own[0].TypeID)
		assert.False(t, own[0].Inherited)
		assert.Len(t, own[0].Transitions, 3)
		require.Len(t, own[0].Requirements, 1)
		assert.Equal(t, []string{"assignee", "storyPoints"}, own[0].Requirements[0].Fields)

		inherited, err := items.GetProjectItemWorkflows(ctx, f.teamProject)
		require.NoError(t, err)
		require.Len(t, inherited, 1)
		assert.True(t, inherited[0].Inherited)
	})

	t.Run("a move off the listed transitions is refused", func(t *testing.T) {
		item, err := create(story, backlog, nil)
		require.NoError(t, err)

		err = items.MoveItem(ctx, f.teamProject, item.ID, user, done, "", "")
		assert.ErrorIs(t, err, thunderdome.ErrItemTransitionNotAllowed)

		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, user, todo, "", ""))
	})

	t.Run("an edit to a status is checked the same way", func(t *testing.T) {
		item, err := create(story, backlog, nil)
		require.NoError(t, err)

		_, err = items.PatchItem(ctx, f.teamProject, item.ID, thunderdome.ItemPatch{StatusID: &done, ActorID: user})
		assert.ErrorIs(t, err, thunderdome.ErrItemTransitionNotAllowed)

		// a patch that keeps the status isn't a move
		title := "Renamed"
		_, err = items.PatchItem(ctx, f.teamProject, item.ID, thunderdome.ItemPatch{Title: &title, ActorID: user})
		require.NoError(t, err)
	})

	t.Run("entering a status needs its fields", func(t *testing.T) {
		item, err := create(story, doing, nil)
		require.NoError(t, err)

		err = items.MoveItem(ctx, f.teamProject, item.ID, user, done, "", "")
		var required *thunderdome.ItemFieldsRequiredError
		require.ErrorAs(t, err, &required)
		assert.Equal(t, []string{"assignee", "storyPoints"}, required.Fields)

		points := "5"
		assignees := []string{user}
		_, err = items.PatchItem(ctx, f.teamProject, item.ID, thunderdome.ItemPatch{
			StatusID: &done, StoryPoints: &points, AssigneeIDs: &assignees, ActorID: user,
		})
		require.NoError(t, err)
	})

	t.Run("a new item needs the fields of its first status", func(t *testing.T) {
		_, err := create(story, done, nil)
		assert.ErrorIs(t, err, thunderdome.ErrItemFieldsRequired)

		_, err = create(story, done, func(in *thunderdome.ItemInput) {
			in.StoryPoints, in.AssigneeIDs = "3", []string{user}
		})
		require.NoError(t, err)
	})

	t.Run("a bulk change follows the rules", func(t *testing.T) {
		item, err := create(story, backlog, nil)
		require.NoError(t, err)

		err = items.ChangeItems(ctx, f.teamProject, []string{item.ID}, thunderdome.ItemBulkChange{StatusID: &done, ActorID: user})
		assert.ErrorIs(t, err, thunderdome.ErrItemTransitionNotAllowed)
	})

	t.Run("other types are not affected", func(t *testing.T) {
		item, err := create(bug, backlog, nil)
		require.NoError(t, err)

		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, user, done, "", ""))
	})

	t.Run("a team's own rules replace its parents' for that type", func(t *testing.T) {
		teamScope := thunderdome.ItemScope{TeamID: f.team}
		require.NoError(t, save(teamScope, thunderdome.ItemWorkflow{
			TypeID: story, Transitions: []*thunderdome.ItemWorkflowTransition{{FromStatusID: backlog, ToStatusID: done}},
		}))

		item, err := create(story, backlog, nil)
		require.NoError(t, err)
		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, user, done, "", ""))

		workflows, err := items.GetItemWorkflows(ctx, teamScope)
		require.NoError(t, err)
		require.Len(t, workflows, 1)
		assert.False(t, workflows[0].Inherited)
		assert.Empty(t, workflows[0].Requirements)

		t.Run("clearing them brings the parents' back", func(t *testing.T) {
			require.NoError(t, save(teamScope, thunderdome.ItemWorkflow{TypeID: story}))

			item, err := create(story, backlog, nil)
			require.NoError(t, err)
			assert.ErrorIs(t, items.MoveItem(ctx, f.teamProject, item.ID, user, done, "", ""),
				thunderdome.ErrItemTransitionNotAllowed)
		})
	})

	t.Run("a workflow can only use types and statuses the scope offers", func(t *testing.T) {
		unknown := "00000000-0000-4000-8000-000000000000"
		assert.ErrorIs(t, save(orgScope, thunderdome.ItemWorkflow{TypeID: unknown}), thunderdome.ErrItemWorkflowInvalid)
		assert.ErrorIs(t, save(orgScope, thunderdome.ItemWorkflow{
			TypeID: story, Transitions: []*thunderdome.ItemWorkflowTransition{{FromStatusID: backlog, ToStatusID: unknown}},
		}), thunderdome.ErrItemWorkflowInvalid)

		// a status of a team the organization doesn't contain
		other := newLookup(t, "Other team only", 5, "todo")
		require.NoError(t, items.CreateItemLookup(ctx, thunderdome.ItemScope{TeamID: f.soloTeam}, thunderdome.ItemLookupStatus, other))
		assert.ErrorIs(t, save(orgScope, thunderdome.ItemWorkflow{
			TypeID: story, Transitions: []*thunderdome.ItemWorkflowTransition{{FromStatusID: backlog, ToStatusID: other.ID}},
		}), thunderdome.ErrItemWorkflowInvalid)
	})

	t.Run("rules are ignored without a subscription where one is required", func(t *testing.T) {
		free := &workitem.Service{
			DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), SubscriptionsEnabled: true,
		}
		workflows, err := free.GetProjectItemWorkflows(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Empty(t, workflows)
	})
}
