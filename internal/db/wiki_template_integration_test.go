package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiTemplateUpdate(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, _ := newFileStore(t)
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	scope := thunderdome.WikiScope{ProjectID: f.teamProject}
	wikiID, err := svc.EnsureWiki(ctx, scope)
	require.NoError(t, err)
	otherWiki, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.orgProject})
	require.NoError(t, err)
	pageID, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: "Plan", BodyHTML: "<p>start</p>"})
	require.NoError(t, err)
	first, err := svc.CreateTemplate(ctx, wikiID, pageID, "Retro notes")
	require.NoError(t, err)
	second, err := svc.CreateTemplate(ctx, wikiID, pageID, "Standup")
	require.NoError(t, err)

	t.Run("changes the name and the body, sanitized as a page's is", func(t *testing.T) {
		require.NoError(t, svc.UpdateTemplate(ctx, wikiID, first, "Retro",
			thunderdome.WikiPageInput{Title: "Retro", Format: "rich", BodyHTML: `<p>new</p><script>alert(1)</script>`}))

		template, err := svc.GetTemplate(ctx, wikiID, first)
		require.NoError(t, err)
		assert.Equal(t, "Retro", template.Name)
		assert.Equal(t, "<p>new</p>", template.BodyHTML)
		assert.Equal(t, "rich", template.Format)
	})

	t.Run("can be written in Markdown, which is rendered", func(t *testing.T) {
		require.NoError(t, svc.UpdateTemplate(ctx, wikiID, first, "Retro",
			thunderdome.WikiPageInput{Title: "Retro", Format: "markdown", Markdown: "# Heading"}))

		template, err := svc.GetTemplate(ctx, wikiID, first)
		require.NoError(t, err)
		assert.Equal(t, "markdown", template.Format)
		assert.Equal(t, "# Heading", template.Markdown)
		assert.Contains(t, template.BodyHTML, "<h1")
	})

	t.Run("can't take the name of another, in any case, but keeps its own", func(t *testing.T) {
		err := svc.UpdateTemplate(ctx, wikiID, first, "STANDUP", thunderdome.WikiPageInput{Title: "x", Format: "rich"})
		assert.ErrorIs(t, err, thunderdome.ErrWikiTemplateNameTaken)
		assert.NoError(t, svc.UpdateTemplate(ctx, wikiID, second, "standup", thunderdome.WikiPageInput{Title: "x", Format: "rich"}))
	})

	t.Run("changes only the wiki's own templates", func(t *testing.T) {
		err := svc.UpdateTemplate(ctx, otherWiki, first, "Stolen", thunderdome.WikiPageInput{Title: "x", Format: "rich"})
		assert.ErrorIs(t, err, thunderdome.ErrWikiTemplateNotFound)
		err = svc.UpdateTemplate(ctx, wikiID, "99999999-9999-4999-8999-999999999999", "x",
			thunderdome.WikiPageInput{Title: "x", Format: "rich"})
		assert.ErrorIs(t, err, thunderdome.ErrWikiTemplateNotFound)

		template, err := svc.GetTemplate(ctx, wikiID, first)
		require.NoError(t, err)
		assert.Equal(t, "Retro", template.Name)
	})

	t.Run("holds the files it shows, and lets go of those it no longer does", func(t *testing.T) {
		picture := thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}
		kept, err := svc.CreateImage(ctx, scope, wikiID, author, picture, 1000)
		require.NoError(t, err)
		dropped, err := svc.CreateImage(ctx, scope, wikiID, author, picture, 1000)
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.wiki_file SET created_at = NOW() - INTERVAL '2 days' WHERE wiki_id = $1`, wikiID)
		require.NoError(t, err)
		address := "/api/projects/" + f.teamProject + "/wiki/files/"
		require.NoError(t, svc.UpdateTemplate(ctx, wikiID, first, "Retro", thunderdome.WikiPageInput{
			Title: "Retro", Format: "rich", BodyHTML: `<p><img src="` + address + dropped + `"></p>`,
		}))
		require.NoError(t, svc.UpdateTemplate(ctx, wikiID, first, "Retro", thunderdome.WikiPageInput{
			Title: "Retro", Format: "rich", BodyHTML: `<p><img src="` + address + kept + `"></p>`,
		}))

		// an upload sweeps the wiki
		_, err = svc.CreateImage(ctx, scope, wikiID, author, picture, 1000)
		require.NoError(t, err)

		_, err = svc.GetImage(ctx, wikiID, kept)
		assert.NoError(t, err)
		_, err = svc.GetImage(ctx, wikiID, dropped)
		assert.ErrorIs(t, err, thunderdome.ErrImageNotFound)
	})
}
