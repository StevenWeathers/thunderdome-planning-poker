package wikiimport

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func exportZip(t *testing.T, files map[string]string) *bytes.Reader {
	t.Helper()
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	for name, content := range files {
		file, err := archive.Create(name)
		require.NoError(t, err)
		_, err = file.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())

	return bytes.NewReader(out.Bytes())
}

func exportPage(title string, body string, attached string) string {
	return `<html><head><title>TD : ` + title + `</title></head><body>
		<h1 id="title-heading"><span id="title-text"> Team Docs : ` + title + ` </span></h1>
		<div id="content" class="view"><div class="page-metadata">Created by Sam</div>
		<div id="main-content" class="wiki-content group">` + body + `</div>
		<div class="pageSection group"><h2 id="attachments">Attachments:</h2><div class="greybox">` + attached +
		`</div></div></div></body></html>`
}

func teamExport(t *testing.T) *bytes.Reader {
	t.Helper()

	return exportZip(t, map[string]string{
		"TD/index.html": `<html><body><div class="pageSection"><h2>Available Pages:</h2><ul>
			<li><a href="Home_1.html">Home</a><img src="images/icons/contenttypes/home_page_16.png"/>
				<ul><li><a href="On-call_2.html">On call</a></li><li><a href="3.html">Handbook</a></li></ul>
			</li></ul></div></body></html>`,
		"TD/Home_1.html": exportPage("Home",
			`<p><a href="On-call_2.html">Rota</a> <img src="attachments/1/10.png?version=1" alt="chart"/></p>`,
			`<img src="images/icons/bullet_blue.gif"/> <a href="attachments/1/10.png">chart.png</a> (image/png)<br/>
			<img src="images/icons/bullet_blue.gif"/> <a href="attachments/1/11.pdf">plan.pdf</a> (application/pdf)<br/>`),
		"TD/On-call_2.html":       exportPage("On call", `<p><img src="attachments/1/10.png"/></p>`, ""),
		"TD/3.html":               exportPage("Handbook", "<p>Words</p>", ""),
		"TD/attachments/1/10.png": "png bytes",
		"TD/attachments/1/11.pdf": "pdf bytes",
	})
}

type keeper struct {
	images, files int
	refuse        bool
	err           error
}

func (k *keeper) Image(context.Context, []byte) (string, error) {
	if k.refuse {
		return "", ErrSkip
	}
	k.images++
	return "/img", k.err
}

func (k *keeper) File(_ context.Context, name string, _ []byte) (string, error) {
	if k.refuse {
		return "", ErrSkip
	}
	k.files++
	return "/file/" + name, k.err
}

func options() Options {
	return Options{MaxPages: 10, MaxFileBytes: 1 << 10, PagePath: func(id string) string { return "/wiki/" + id }}
}

func open(t *testing.T, source *bytes.Reader) *Export {
	t.Helper()
	export, err := OpenExport(source, source.Size())
	require.NoError(t, err)

	return export
}

func TestBuild(t *testing.T) {
	store := &keeper{}
	pages, result, err := Build(context.Background(), open(t, teamExport(t)), store, options())
	require.NoError(t, err)

	require.Len(t, pages, 3)
	home, rota, handbook := pages[0], pages[1], pages[2]
	assert.Equal(t, []string{"Home", "On call", "Handbook"}, []string{home.Title, rota.Title, handbook.Title})
	assert.Empty(t, home.ParentID)
	assert.Equal(t, home.ID, rota.ParentID)
	assert.Equal(t, home.ID, handbook.ParentID)
	// the image it shows, the link to the other page, and the file it doesn't show listed after
	assert.Equal(t, `<p><a href="/wiki/`+rota.ID+`">Rota</a> <img src="/img" alt="chart"/></p>`+
		`<ul><li><a href="/file/plan.pdf">plan.pdf</a></li></ul>`, home.BodyHTML)
	assert.Equal(t, 1, store.images, "an image two pages show is stored once")
	assert.Equal(t, 3, result.Pages)
	assert.Equal(t, 1, result.Images)
	assert.Equal(t, 1, result.Files)
}

func TestBuildCountsWhatIsLeftOut(t *testing.T) {
	pages, result, err := Build(context.Background(), open(t, teamExport(t)), &keeper{refuse: true}, options())
	require.NoError(t, err)

	assert.Len(t, pages, 3)
	assert.Equal(t, 1, result.SkippedImages)
	assert.Equal(t, 2, result.SkippedFiles, "the image it couldn't show is tried as a file")
	assert.NotContains(t, pages[0].BodyHTML, "<img")
}

func TestBuildStopsWhenKeepingFails(t *testing.T) {
	_, _, err := Build(context.Background(), open(t, teamExport(t)), &keeper{err: errors.New("disk")}, options())
	assert.ErrorContains(t, err, "disk")
}

func TestExportLimits(t *testing.T) {
	_, _, err := Build(context.Background(), open(t, teamExport(t)), &keeper{}, Options{
		MaxPages: 2, PagePath: options().PagePath,
	})
	assert.ErrorIs(t, err, ErrTooLarge)

	for name, source := range map[string]*bytes.Reader{
		"not a zip":    bytes.NewReader([]byte("hello")),
		"no index":     exportZip(t, map[string]string{"a.txt": "a"}),
		"no page list": exportZip(t, map[string]string{"index.html": "<p>hi</p>"}),
	} {
		t.Run(name, func(t *testing.T) {
			export, err := OpenExport(source, source.Size())
			if err == nil {
				_, err = export.Pages(10)
			}
			assert.ErrorIs(t, err, ErrNotExport)
		})
	}

	export := open(t, teamExport(t))
	_, ok := export.Read("attachments/1/10.png", 3)
	assert.False(t, ok, "larger than allowed")
	_, ok = export.Read(strings.Repeat("../", 3)+"etc/passwd", 100)
	assert.False(t, ok)
}
