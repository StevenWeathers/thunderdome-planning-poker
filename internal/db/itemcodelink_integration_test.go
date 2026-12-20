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

func TestItemCodeLinks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), AESHashKey: "test-aes-key",
	}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	newItem := func(title string) *thunderdome.Item {
		item, err := items.CreateItem(ctx, f.teamProject, author,
			thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "task").ID})
		require.NoError(t, err)
		return item
	}
	first, second := newItem("first"), newItem("second")
	pr := func(title string, status string, text string) thunderdome.CodeEvent {
		return thunderdome.CodeEvent{Kind: thunderdome.CodeLinkPullRequest, Repository: "org/repo", Reference: "7",
			URL: "https://git.example.com/org/repo/pull/7", Title: title, Status: status, Text: text}
	}

	t.Run("an event links the items it names in its text, branch and keys", func(t *testing.T) {
		event := pr("Add votes", "open", "Closes "+first.ItemKey)
		event.ItemKeys = []string{second.ItemKey, "NOPE-1"}
		done, err := items.RecordCodeEvent(ctx, f.teamProject, event)
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{first.ItemKey, second.ItemKey}, done.Linked)

		list, err := items.ListItemCodeLinks(ctx, f.teamProject, first.ID)
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Equal(t, "open", list[0].Status)
		assert.Equal(t, thunderdome.CodeLinkPullRequest, list[0].Kind)

		var count int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.project_item_history WHERE item_id = $1 AND field = 'codeLinks'`,
			first.ID).Scan(&count))
		assert.Equal(t, 1, count)
	})

	t.Run("the same pull request is updated, not added again", func(t *testing.T) {
		_, err := items.RecordCodeEvent(ctx, f.teamProject, pr("Add votes (v2)", "merged", first.ItemKey))
		require.NoError(t, err)

		list, err := items.ListItemCodeLinks(ctx, f.teamProject, first.ID)
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Equal(t, "merged", list[0].Status)
		assert.Equal(t, "Add votes (v2)", list[0].Title)

		var count int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.project_item_history WHERE item_id = $1 AND field = 'codeLinks'`,
			first.ID).Scan(&count))
		assert.Equal(t, 1, count)
	})

	t.Run("an event without an author keeps the one known", func(t *testing.T) {
		record := func(author string) string {
			event := pr("Add votes (v2)", "merged", first.ItemKey)
			event.Reference, event.Author = "8", author
			_, err := items.RecordCodeEvent(ctx, f.teamProject, event)
			require.NoError(t, err)
			var stored string
			require.NoError(t, d.DB.QueryRow(
				`SELECT author FROM thunderdome.project_item_code_link WHERE item_id = $1 AND reference = '8'`,
				first.ID).Scan(&stored))
			return stored
		}
		assert.Empty(t, record(""))
		assert.Equal(t, "ann", record("ann"))
		assert.Equal(t, "ann", record(""))
	})

	t.Run("an event naming no item of the project links nothing", func(t *testing.T) {
		done, err := items.RecordCodeEvent(ctx, f.teamProject, pr("nothing", "open", "no keys here"))
		require.NoError(t, err)
		assert.Empty(t, done.Linked)
	})

	t.Run("an invalid event is refused", func(t *testing.T) {
		_, err := items.RecordCodeEvent(ctx, f.teamProject, thunderdome.CodeEvent{Kind: "tag"})
		assert.ErrorIs(t, err, thunderdome.ErrCodeEventInvalid)
	})

	t.Run("the webhook secret is made, read back and rotated", func(t *testing.T) {
		_, err := items.GetCodeWebhook(ctx, f.teamProject)
		assert.ErrorIs(t, err, thunderdome.ErrCodeWebhookNotFound)
		_, err = items.GetCodeWebhookSecret(ctx, f.teamProject)
		assert.ErrorIs(t, err, thunderdome.ErrCodeWebhookNotFound)

		made, err := items.RotateCodeWebhook(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Len(t, made.Secret, thunderdome.CodeLinkSecretLength*2)
		stored, err := items.GetCodeWebhookSecret(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Equal(t, made.Secret, stored)

		var raw string
		require.NoError(t, d.DB.QueryRow(
			`SELECT secret FROM thunderdome.project_code_webhook WHERE project_id = $1`, f.teamProject).Scan(&raw))
		assert.NotContains(t, raw, made.Secret)

		rotated, err := items.RotateCodeWebhook(ctx, f.teamProject)
		require.NoError(t, err)
		assert.NotEqual(t, made.Secret, rotated.Secret)
		meta, err := items.GetCodeWebhook(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Empty(t, meta.Secret)

		require.NoError(t, items.DeleteCodeWebhook(ctx, f.teamProject))
		assert.ErrorIs(t, items.DeleteCodeWebhook(ctx, f.teamProject), thunderdome.ErrCodeWebhookNotFound)
	})
}
