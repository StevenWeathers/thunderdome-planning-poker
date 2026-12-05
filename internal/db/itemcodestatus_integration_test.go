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

func TestCodeStatusRules(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	task := findLookup(lookups.Types, "task").ID
	story := findLookup(lookups.Types, "story").ID
	todo := findLookup(lookups.Statuses, "to-do").ID
	doing := findLookup(lookups.Statuses, "in-progress").ID
	review := findLookup(lookups.Statuses, "in-review").ID
	done := findLookup(lookups.Statuses, "done").ID

	newItem := func(typeID string) *thunderdome.Item {
		item, err := items.CreateItem(ctx, f.teamProject, author,
			thunderdome.ItemInput{Title: "work", TypeID: typeID, StatusID: todo})
		require.NoError(t, err)
		return item
	}
	statusOf := func(item *thunderdome.Item) string {
		got, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		return got.StatusID
	}
	event := func(number string, status string, title string, branch string) thunderdome.CodeEvent {
		return thunderdome.CodeEvent{Kind: thunderdome.CodeLinkPullRequest, Repository: "org/repo", Reference: number,
			URL: "https://git.example.com/org/repo/pull/" + number, Title: title, Status: status, Branch: branch}
	}
	record := func(e thunderdome.CodeEvent) thunderdome.CodeEventResult {
		result, err := items.RecordCodeEvent(ctx, f.teamProject, e)
		require.NoError(t, err)
		return result
	}
	history := func(item *thunderdome.Item, field string) (sources []string) {
		rows, err := d.DB.Query(`SELECT COALESCE(source, ''), user_id IS NULL FROM thunderdome.project_item_history
			WHERE item_id = $1 AND field = $2 ORDER BY id`, item.ID, field)
		require.NoError(t, err)
		defer rows.Close()
		for rows.Next() {
			var source string
			var nobody bool
			require.NoError(t, rows.Scan(&source, &nobody))
			assert.True(t, nobody)
			sources = append(sources, source)
		}
		return sources
	}

	t.Run("a project starts without rules, and a pull request moves nothing", func(t *testing.T) {
		rules, err := items.GetCodeStatusRules(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Empty(t, rules)

		item := newItem(task)
		result := record(event("1", "open", "Work on "+item.ItemKey, ""))
		assert.Equal(t, []string{item.ItemKey}, result.Linked)
		assert.Empty(t, result.Moved)
		assert.Equal(t, todo, statusOf(item))
	})

	t.Run("rules are kept for statuses the project offers only", func(t *testing.T) {
		err := items.SetCodeStatusRules(ctx, f.teamProject, thunderdome.CodeStatusRules{
			"opened": "11111111-1111-4111-8111-111111111111"})
		assert.ErrorIs(t, err, thunderdome.ErrCodeStatusRuleInvalid)

		require.NoError(t, items.SetCodeStatusRules(ctx, f.teamProject, thunderdome.CodeStatusRules{
			"opened": doing, "merged": done, "closed": todo}))
		rules, err := items.GetCodeStatusRules(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.CodeStatusRules{"opened": doing, "merged": done, "closed": todo}, rules)

		_, err = items.GetCodeStatusRules(ctx, "11111111-1111-4111-8111-111111111111")
		assert.ErrorIs(t, err, thunderdome.ErrProjectNotFound)
	})

	t.Run("opening a pull request moves the items it names, as the code host", func(t *testing.T) {
		item := newItem(task)
		result := record(event("10", "open", "Work on "+item.ItemKey, ""))

		assert.Equal(t, []string{item.ItemKey}, result.Moved)
		assert.Equal(t, doing, statusOf(item))
		assert.Equal(t, []string{"codeHost"}, history(item, "status"))
		assert.Equal(t, []string{"codeHost"}, history(item, "codeLinks"))
	})

	t.Run("only a change in the pull request sets a rule off", func(t *testing.T) {
		item := newItem(task)
		record(event("11", "open", item.ItemKey, ""))
		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, author, review, "", ""))

		// the title changes and the same state is told again, a person's move stays
		result := record(event("11", "open", item.ItemKey+" renamed", ""))
		assert.Empty(t, result.Moved)
		assert.Equal(t, review, statusOf(item))

		// it is closed, then opened again
		record(event("11", "closed", item.ItemKey, ""))
		assert.Equal(t, todo, statusOf(item))
		result = record(event("11", "open", item.ItemKey, ""))
		assert.Equal(t, []string{item.ItemKey}, result.Moved)
		assert.Equal(t, doing, statusOf(item))
	})

	t.Run("a draft waits until it is ready for review", func(t *testing.T) {
		item := newItem(task)
		draft := event("12", "open", item.ItemKey, "")
		draft.Draft = true
		assert.Empty(t, record(draft).Moved)
		assert.Equal(t, todo, statusOf(item))

		draft.Draft = false
		assert.Equal(t, []string{item.ItemKey}, record(draft).Moved)
		assert.Equal(t, doing, statusOf(item))
	})

	t.Run("a merged pull request finishes the items it says it finishes, or has in its branch", func(t *testing.T) {
		closes, branch, mentioned := newItem(task), newItem(task), newItem(task)
		result := record(event("13", "merged", "Add votes. Fixes "+closes.ItemKey+", see "+mentioned.ItemKey,
			"feature/"+branch.ItemKey))

		assert.ElementsMatch(t, []string{closes.ItemKey, branch.ItemKey}, result.Moved)
		assert.ElementsMatch(t, []string{closes.ItemKey, branch.ItemKey, mentioned.ItemKey}, result.Linked)
		assert.Equal(t, done, statusOf(closes))
		assert.Equal(t, done, statusOf(branch))
		assert.Equal(t, todo, statusOf(mentioned))
	})

	t.Run("a closed pull request leaves finished work finished", func(t *testing.T) {
		finished := newItem(task)
		require.NoError(t, items.MoveItem(ctx, f.teamProject, finished.ID, author, done, "", ""))
		pending := newItem(task)
		require.NoError(t, items.MoveItem(ctx, f.teamProject, pending.ID, author, review, "", ""))

		result := record(event("14", "closed", finished.ItemKey+" "+pending.ItemKey, ""))

		assert.Equal(t, []string{pending.ItemKey}, result.Moved)
		assert.Equal(t, done, statusOf(finished))
		assert.Equal(t, todo, statusOf(pending))
	})

	t.Run("archived items are linked but not moved", func(t *testing.T) {
		item := newItem(task)
		require.NoError(t, items.ArchiveItem(ctx, f.teamProject, item.ID, author))

		result := record(event("15", "open", item.ItemKey, ""))

		assert.Equal(t, []string{item.ItemKey}, result.Linked)
		assert.Empty(t, result.Moved)
	})

	t.Run("a pull request first told of as merged finishes its items", func(t *testing.T) {
		item := newItem(task)
		assert.Equal(t, []string{item.ItemKey}, record(event("16", "merged", "Closes "+item.ItemKey, "")).Moved)
		assert.Empty(t, record(event("16", "merged", "Closes "+item.ItemKey+" again", "")).Moved)
	})

	t.Run("commits link but never move", func(t *testing.T) {
		item := newItem(task)
		result := record(thunderdome.CodeEvent{Kind: thunderdome.CodeLinkCommit, Repository: "org/repo", Reference: "abc",
			URL: "https://git.example.com/c/abc", Title: "Fixes " + item.ItemKey})

		assert.Equal(t, []string{item.ItemKey}, result.Linked)
		assert.Empty(t, result.Moved)
		assert.Equal(t, todo, statusOf(item))
	})

	t.Run("a move the workflow does not allow is left undone, and says so in the history", func(t *testing.T) {
		orgScope := thunderdome.ItemScope{OrganizationID: f.org}
		workflow := thunderdome.ItemWorkflow{
			TypeID: story,
			Transitions: []*thunderdome.ItemWorkflowTransition{
				{FromStatusID: todo, ToStatusID: doing}, {FromStatusID: doing, ToStatusID: done},
			},
		}
		require.NoError(t, workflow.Normalize())
		require.NoError(t, items.SetItemWorkflow(ctx, orgScope, workflow))

		blocked, allowed := newItem(story), newItem(task)
		require.NoError(t, items.MoveItem(ctx, f.teamProject, blocked.ID, author, doing, "", ""))
		require.NoError(t, items.MoveItem(ctx, f.teamProject, allowed.ID, author, doing, "", ""))
		// the rule for a closed pull request is to-do, which the workflow doesn't allow from in progress
		result := record(event("17", "closed", blocked.ItemKey+" "+allowed.ItemKey, ""))

		assert.Equal(t, []string{blocked.ItemKey}, result.Skipped)
		assert.Equal(t, []string{allowed.ItemKey}, result.Moved)
		assert.Equal(t, doing, statusOf(blocked))
		assert.Equal(t, []string{"codeHost"}, history(blocked, "statusSkipped"))
		assert.Len(t, result.Linked, 2)
	})
}
