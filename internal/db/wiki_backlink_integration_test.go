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

func TestWikiBacklinks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	author := insertUser(t, d)
	newWiki := func() string {
		teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('t') RETURNING id`)
		wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: teamID})
		require.NoError(t, err)
		return wikiID
	}
	wikiID, otherWiki := newWiki(), newWiki()
	create := func(wikiID string, input thunderdome.WikiPageInput) string {
		t.Helper()
		id, err := svc.CreatePage(ctx, wikiID, author, nil, input)
		require.NoError(t, err)
		return id
	}
	rich := func(title string, body string) thunderdome.WikiPageInput {
		return thunderdome.WikiPageInput{Title: title, BodyHTML: body}
	}
	linkers := func(pageID string) []string {
		t.Helper()
		page, err := svc.GetPage(ctx, wikiID, pageID)
		require.NoError(t, err)
		titles := make([]string, 0, len(page.Backlinks))
		for _, link := range page.Backlinks {
			titles = append(titles, link.Title)
		}
		return titles
	}

	target := create(wikiID, rich("Target", "<p>here</p>"))
	assert.Equal(t, []string{}, linkers(target))
	address := "/team/t/wiki/" + target

	create(wikiID, rich("Rich", `<p><a href="`+address+`">Target</a></p>`))
	create(wikiID, thunderdome.WikiPageInput{Title: "Markdown", Format: thunderdome.WikiFormatMarkdown,
		Markdown: "[Target](/thunderdome" + address + "#part)"})
	create(wikiID, rich("Written out", `<p>`+address+` and href="`+address+`"</p>`))
	create(wikiID, rich("Longer", `<p><a href="`+address+`0">x</a></p>`))
	create(otherWiki, rich("Elsewhere", `<p><a href="`+address+`">Target</a></p>`))
	trashed := create(wikiID, rich("Trashed", `<p><a href="`+address+`">Target</a></p>`))
	require.NoError(t, svc.DeletePage(ctx, wikiID, trashed, author, true))
	_, err := svc.GetPage(ctx, wikiID, target)
	require.NoError(t, err)

	assert.Equal(t, []string{"Markdown", "Rich"}, linkers(target))
}
