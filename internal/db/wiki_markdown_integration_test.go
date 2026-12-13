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

func TestWikiMarkdownPages(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, _ := newFileStore(t)
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	scope := thunderdome.WikiScope{TeamID: f.team}
	wikiID, err := svc.EnsureWiki(ctx, scope)
	require.NoError(t, err)

	image, err := svc.CreateImage(ctx, scope, wikiID, author,
		thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}, 1000)
	require.NoError(t, err)
	source := "# Plan\n\n- [x] done\n\n![shown](/api/teams/" + f.team + "/wiki/files/" + image + ")\n\n<script>alert(1)</script>\n"
	input := thunderdome.WikiPageInput{Title: "Plan", Format: thunderdome.WikiFormatMarkdown, Markdown: source}
	require.NoError(t, input.Normalize())

	pageID, err := svc.CreatePage(ctx, wikiID, author, nil, input)
	require.NoError(t, err)

	page, err := svc.GetPage(ctx, wikiID, pageID)
	require.NoError(t, err)
	assert.Equal(t, "markdown", page.Format)
	assert.Equal(t, source, page.Markdown, "the source is kept as written")
	assert.Contains(t, page.BodyHTML, "<h1>Plan</h1>")
	assert.Contains(t, page.BodyHTML, `aria-checked="true"`)
	assert.Contains(t, page.BodyHTML, image)
	assert.NotContains(t, page.BodyHTML, "<script", "what is rendered is sanitized")

	// saving it as rich text drops the source, which the version before keeps
	require.NoError(t, svc.UpdatePage(ctx, wikiID, pageID, author, 1,
		thunderdome.WikiPageInput{Title: "Plan", BodyHTML: "<p>rich</p>"}))
	page, err = svc.GetPage(ctx, wikiID, pageID)
	require.NoError(t, err)
	assert.Equal(t, []string{"rich", "", "<p>rich</p>"}, []string{page.Format, page.Markdown, page.BodyHTML})

	first, err := svc.GetVersion(ctx, wikiID, pageID, 1)
	require.NoError(t, err)
	assert.Equal(t, "markdown", first.Format)
	assert.Equal(t, source, first.Markdown)

	require.NoError(t, svc.UpdatePage(ctx, wikiID, pageID, author, 2, input))
	page, err = svc.GetPage(ctx, wikiID, pageID)
	require.NoError(t, err)
	assert.Equal(t, source, page.Markdown)
	second, err := svc.GetVersion(ctx, wikiID, pageID, 3)
	require.NoError(t, err)
	assert.Equal(t, "markdown", second.Format)
}
