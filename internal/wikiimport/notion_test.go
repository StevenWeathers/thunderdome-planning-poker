package wikiimport

import (
	"archive/zip"
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	homeID = "11111111111111111111111111111111"
	subID  = "22222222222222222222222222222222"
	rowID  = "33333333333333333333333333333333"
)

func notionFiles() map[string]string {
	return map[string]string{
		"Home " + homeID + ".md": "# Team Home\n\nSee [the sub page](Home%20" + homeID + "/Sub%20page%20" + subID + ".md) and " +
			"[the plan](Home%20" + homeID + "/plan.pdf).\n\n![chart](Home%20" + homeID + "/chart.png)\n\n- [x] done\n- [ ] todo\n",
		"Home " + homeID + "/Sub page " + subID + ".md": "# Sub page\n\nBack to [home](../Home%20" + homeID + ".md#top).\n\n```go\nfmt.Println()\n```\n",
		"Home " + homeID + "/chart.png":                 "png bytes",
		"Home " + homeID + "/plan.pdf":                  "pdf bytes",
		"Tasks " + rowID + ".csv":                       "Name,Status\nWrite,Open\n",
		"Tasks " + rowID + "_all.csv":                   "Name,Status\nWrite,Open\n",
		"Tasks " + rowID + "/Write " + rowID + ".md":    "# Write\n\nStatus: Open\nOwner: Sam | Lee\n\nThe body.\n",
	}
}

func openNotion(t *testing.T, files map[string]string) *NotionExport {
	t.Helper()
	source := exportZip(t, files)
	export, err := OpenNotion(source, source.Size())
	require.NoError(t, err)
	t.Cleanup(export.Close)

	return export
}

func TestNotionExportPages(t *testing.T) {
	store := &keeper{}
	export := openNotion(t, notionFiles())

	pages, result, err := Build(context.Background(), export, store, options())
	require.NoError(t, err)

	require.Len(t, pages, 3)
	byTitle := map[string]string{}
	parents := map[string]string{}
	bodies := map[string]string{}
	for _, page := range pages {
		byTitle[page.Title] = page.ID
		parents[page.Title] = page.ParentID
		bodies[page.Title] = page.BodyHTML
	}
	assert.Empty(t, parents["Team Home"], "the heading is the title")
	assert.Equal(t, byTitle["Team Home"], parents["Sub page"], "in the folder of its parent")
	assert.Empty(t, parents["Write"], "a database's page has no page above it")

	home := bodies["Team Home"]
	assert.Contains(t, home, `<a href="/wiki/`+byTitle["Sub page"]+`">the sub page</a>`)
	assert.Contains(t, home, `<a href="/file/plan.pdf">the plan</a>`)
	assert.Contains(t, home, `<img src="/img" alt="chart"`)
	assert.Contains(t, home, `role="checkbox"`)
	assert.Contains(t, bodies["Sub page"], `<a href="/wiki/`+byTitle["Team Home"]+`">home</a>`)
	assert.Contains(t, bodies["Sub page"], `<pre data-language="go">`)
	// a database page keeps its properties
	assert.Contains(t, bodies["Write"], "<td>Status</td>")
	assert.Contains(t, bodies["Write"], "Sam | Lee")
	assert.Contains(t, bodies["Write"], "The body.")

	assert.Equal(t, []string{"Tasks"}, result.SkippedDatabases, "the table and its copy are one database")
	assert.Equal(t, 1, result.Images)
	assert.Equal(t, 1, result.Files)
}

func TestNotionExportInsideAnotherZip(t *testing.T) {
	var inner bytes.Buffer
	archive := zip.NewWriter(&inner)
	for name, content := range notionFiles() {
		file, err := archive.Create(name)
		require.NoError(t, err)
		_, err = file.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())
	var outer bytes.Buffer
	wrapper := zip.NewWriter(&outer)
	file, err := wrapper.Create("Export-1-Part-1.zip")
	require.NoError(t, err)
	_, err = file.Write(inner.Bytes())
	require.NoError(t, err)
	require.NoError(t, wrapper.Close())

	export, err := OpenNotion(bytes.NewReader(outer.Bytes()), int64(outer.Len()))
	require.NoError(t, err)
	defer export.Close()
	pages, err := export.Pages(10)
	require.NoError(t, err)
	assert.Len(t, pages, 3)
}

func TestNotionExportHTML(t *testing.T) {
	export := openNotion(t, map[string]string{
		"Docs " + homeID + ".html": `<html><body><article><header><h1 class="page-title">Docs</h1></header>` +
			`<div class="page-body"><p>Hello <a href="Docs%20` + homeID + `/Next%20` + subID + `.html">next</a></p>` +
			`<aside>Careful</aside></div></article></body></html>`,
		"Docs " + homeID + "/Next " + subID + ".html": `<html><body><article><header><h1 class="page-title">Next</h1>` +
			`</header><div class="page-body"><p>Words</p></div></article></body></html>`,
	})

	pages, _, err := Build(context.Background(), export, &keeper{}, options())
	require.NoError(t, err)

	require.Len(t, pages, 2)
	assert.Equal(t, "Docs", pages[0].Title)
	assert.Contains(t, pages[0].BodyHTML, `<a href="/wiki/`+pages[1].ID+`">next</a>`)
	assert.Contains(t, pages[0].BodyHTML, `<blockquote data-callout="note">Careful</blockquote>`)
	assert.Equal(t, pages[0].ID, pages[1].ParentID)
}

func TestNotionExportLimits(t *testing.T) {
	for name, source := range map[string]*bytes.Reader{
		"not a zip":     bytes.NewReader([]byte("hello")),
		"no pages":      exportZip(t, map[string]string{"a.txt": "a"}),
		"only a folder": exportZip(t, map[string]string{"x/y.csv": "a,b"}),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := OpenNotion(source, source.Size())
			assert.ErrorIs(t, err, ErrNotNotionExport)
		})
	}

	_, err := openNotion(t, notionFiles()).Pages(2)
	assert.ErrorIs(t, err, ErrTooLarge)

	_, ok := openNotion(t, notionFiles()).Read("../../etc/passwd", 100)
	assert.False(t, ok)
}
