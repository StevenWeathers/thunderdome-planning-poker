package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiEmbeddedItems(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	author, reader := insertUser(t, d), insertUser(t, d)
	_, err := d.DB.Exec(`UPDATE thunderdome.users SET name = 'Ada Lovelace' WHERE id = $1`, author)
	require.NoError(t, err)

	orgID := insert(`INSERT INTO thunderdome.organization (name) VALUES ('o') RETURNING id`)
	teamID := insert(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('t', $1) RETURNING id`, orgID)
	otherTeam := insert(`INSERT INTO thunderdome.team (name) VALUES ('other') RETURNING id`)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		teamID, author)
	require.NoError(t, err)
	// someone who reads the organization's wiki without being able to open the team's project
	_, err = d.DB.Exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role)
		VALUES ($1, $2, 'MEMBER')`, orgID, reader)
	require.NoError(t, err)

	newProject := func(key string, team string) string {
		t.Helper()
		return insert(`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ($1, $1, $2) RETURNING id`,
			key, team)
	}
	projectID := newProject("EMB", teamID)
	lookups, err := items.GetProjectItemLookups(ctx, projectID)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(lookups.Statuses), 2)
	create := func(title string, statusID string, labels []string, assignees []string) *thunderdome.Item {
		t.Helper()
		item, err := items.CreateItem(ctx, projectID, author, thunderdome.ItemInput{
			Title: title, TypeID: lookups.Types[0].ID, StatusID: statusID, PriorityID: lookups.Priorities[0].ID,
			Labels: labels, AssigneeIDs: assignees,
		})
		require.NoError(t, err)
		return item
	}
	first := create("First", lookups.Statuses[0].ID, []string{"ops"}, []string{author})
	second := create("Second", lookups.Statuses[1].ID, nil, nil)

	awayProject := newProject("AWAY", otherTeam)
	_, err = items.CreateItem(ctx, awayProject, author, thunderdome.ItemInput{
		Title: "Elsewhere", TypeID: lookups.Types[0].ID, StatusID: lookups.Statuses[0].ID,
	})
	require.NoError(t, err)
	// two of the organization's projects share a key
	otherOrgTeam := insert(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('u', $1) RETURNING id`, orgID)
	newProject("SAME", teamID)
	newProject("SAME", otherOrgTeam)

	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{OrganizationID: orgID})
	require.NoError(t, err)

	keys := func(viewer string, query thunderdome.WikiEmbedQuery) []string {
		t.Helper()
		query.UserID = viewer
		found, err := svc.EmbeddedItems(ctx, wikiID, viewer, query)
		require.NoError(t, err)
		keys := make([]string, 0, len(found))
		for _, item := range found {
			keys = append(keys, item.Key)
		}
		return keys
	}

	t.Run("a project's items are listed in order, with what a table shows", func(t *testing.T) {
		found, err := svc.EmbeddedItems(ctx, wikiID, "", thunderdome.WikiEmbedQuery{Project: "emb"})
		require.NoError(t, err)
		require.Len(t, found, 2)
		assert.Equal(t, first.ItemKey, found[0].Key)
		assert.Equal(t, "First", found[0].Title)
		assert.Equal(t, lookups.Statuses[0].Name, found[0].Status)
		assert.Equal(t, lookups.Priorities[0].Name, found[0].Priority)
		assert.Equal(t, lookups.Types[0].Name, found[0].Type)
		assert.Equal(t, []string{"Ada Lovelace"}, found[0].Assignees)
		assert.Equal(t, []string{}, found[1].Assignees)
		assert.Equal(t, second.ItemKey, found[1].Key)
	})

	t.Run("the filters narrow the items", func(t *testing.T) {
		assert.Equal(t, []string{second.ItemKey}, keys("", thunderdome.WikiEmbedQuery{
			Project: "EMB", Status: lookups.Statuses[1].Name,
		}))
		assert.Equal(t, []string{first.ItemKey}, keys("", thunderdome.WikiEmbedQuery{Project: "EMB", Label: "OPS"}))
		assert.Equal(t, []string{first.ItemKey}, keys("", thunderdome.WikiEmbedQuery{Project: "EMB", Assignee: "ada lovelace"}))
		assert.Equal(t, []string{first.ItemKey}, keys(author, thunderdome.WikiEmbedQuery{Project: "EMB", Assignee: "me"}))
		assert.Empty(t, keys("", thunderdome.WikiEmbedQuery{Project: "EMB", Sprint: "current"}))
		assert.Empty(t, keys("", thunderdome.WikiEmbedQuery{Project: "EMB", Release: "none such"}))
		assert.Len(t, keys("", thunderdome.WikiEmbedQuery{Project: "EMB", Limit: 1}), 1)
	})

	t.Run("open and done are every status of that kind", func(t *testing.T) {
		open := keys("", thunderdome.WikiEmbedQuery{Project: "EMB", Status: "open"})
		done := keys("", thunderdome.WikiEmbedQuery{Project: "EMB", Status: "done"})
		assert.Len(t, open, 2-len(done))
	})

	t.Run("an archived item is left out", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project_item SET archived_at = NOW() WHERE id = $1`, second.ID)
		require.NoError(t, err)
		assert.Equal(t, []string{first.ItemKey}, keys("", thunderdome.WikiEmbedQuery{Project: "EMB"}))
		_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET archived_at = NULL WHERE id = $1`, second.ID)
		require.NoError(t, err)
	})

	t.Run("only those who can open the project get its items, and are not told why not", func(t *testing.T) {
		assert.Equal(t, []string{first.ItemKey, second.ItemKey}, keys(author, thunderdome.WikiEmbedQuery{Project: "EMB"}))
		_, err := svc.EmbeddedItems(ctx, wikiID, reader, thunderdome.WikiEmbedQuery{Project: "EMB"})
		assert.ErrorIs(t, err, thunderdome.ErrWikiEmbedProject, "reads the wiki, can't open the project")
	})

	t.Run("a project that isn't the owner's, is missing, or whose key is shared is not found", func(t *testing.T) {
		for _, key := range []string{"AWAY", "NONE", "SAME", ""} {
			_, err := svc.EmbeddedItems(ctx, wikiID, "", thunderdome.WikiEmbedQuery{Project: key})
			assert.ErrorIs(t, err, thunderdome.ErrWikiEmbedProject, key)
		}
		_, err := svc.EmbeddedItems(ctx, "", "", thunderdome.WikiEmbedQuery{Project: "EMB"})
		assert.ErrorIs(t, err, thunderdome.ErrWikiEmbedProject, "a wiki nobody has written in")
	})

	t.Run("a person building a table is offered the projects they can open, and a project's own names", func(t *testing.T) {
		insert(`INSERT INTO thunderdome.project_sprint (project_id, name) VALUES ($1, 'Sprint 1') RETURNING id`, projectID)
		_, err := d.DB.Exec(`INSERT INTO thunderdome.project_release (project_id, name) VALUES ($1, '1.0')`, projectID)
		require.NoError(t, err)

		options, err := svc.EmbedOptions(ctx, wikiID, author, "emb")
		require.NoError(t, err)
		keys := make([]string, 0)
		for _, found := range options.Projects {
			keys = append(keys, found.Key)
		}
		assert.ElementsMatch(t, []string{"EMB", "SAME"}, keys, "the owner's, and not another owner's")
		assert.Equal(t, projectID, options.ProjectID)
		assert.Equal(t, []string{"Sprint 1"}, options.Sprints)
		assert.Equal(t, []string{"1.0"}, options.Releases)
		assert.Equal(t, []string{"ops"}, options.Labels)
		assert.Equal(t, []string{"Ada Lovelace"}, options.Assignees)

		none, err := svc.EmbedOptions(ctx, wikiID, author, "")
		require.NoError(t, err)
		assert.NotEmpty(t, none.Projects)
		assert.Empty(t, none.ProjectID)
		assert.Empty(t, none.Sprints)

		for _, key := range []string{"AWAY", "NOPE", "SAME"} {
			other, err := svc.EmbedOptions(ctx, wikiID, author, key)
			require.NoError(t, err)
			assert.Empty(t, other.ProjectID, key)
			assert.Empty(t, other.Labels, key)
		}

		stranger, err := svc.EmbedOptions(ctx, wikiID, reader, "EMB")
		require.NoError(t, err)
		assert.Empty(t, stranger.ProjectID, "who can't open the project is offered nothing of it")
		assert.Empty(t, stranger.Labels)
		for _, found := range stranger.Projects {
			assert.NotEqual(t, "EMB", found.Key)
		}
	})

	t.Run("a page's linked items carry what a card shows, for those who can open them", func(t *testing.T) {
		pageID, err := svc.CreatePage(ctx, wikiID, author, nil,
			thunderdome.WikiPageInput{Title: "Plans", BodyHTML: "<p>" + first.ItemKey + "</p>"})
		require.NoError(t, err)
		found, err := svc.LinkedItems(ctx, pageID, author)
		require.NoError(t, err)
		require.Len(t, found, 1)
		assert.Equal(t, lookups.Statuses[0].Name, found[0].Status)
		assert.Equal(t, lookups.Priorities[0].Name, found[0].Priority)
		assert.Equal(t, []string{"Ada Lovelace"}, found[0].Assignees)

		found, err = svc.LinkedItems(ctx, pageID, reader)
		require.NoError(t, err)
		assert.Empty(t, found)
	})
}
