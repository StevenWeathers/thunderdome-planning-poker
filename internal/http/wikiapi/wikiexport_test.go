package wikiapi

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	exportPageA = "11111111-1111-4111-8111-111111111111"
	exportPageB = "22222222-2222-4222-8222-222222222222"
	exportImage = "44444444-4444-4444-8444-444444444444"
	exportFile  = "55555555-5555-4555-8555-555555555555"
)

type wikiExportStub struct {
	*wikiStub
	pages []*thunderdome.WikiPageSummary
	files []*thunderdome.WikiExportFile
	// bodies are the HTML of pages that have some, by page ID
	bodies map[string]string
}

func (s *wikiExportStub) ListPages(context.Context, string) ([]*thunderdome.WikiPageSummary, error) {
	return s.pages, nil
}

func (s *wikiExportStub) GetPage(_ context.Context, _ string, id string) (*thunderdome.WikiPage, error) {
	for _, page := range s.pages {
		if page.ID != id {
			continue
		}
		found := &thunderdome.WikiPage{WikiPageSummary: *page, Format: thunderdome.WikiFormatMarkdown}
		found.BodyHTML = s.bodies[id]
		if id == exportPageA {
			found.Markdown = "See [more](/projects/p/wiki/" + exportPageB + ") and [gone](/projects/p/wiki/99999999-9999-4999-8999-999999999999)\n\n" +
				"![](/api/projects/p/wiki/files/" + exportImage + ") [plan](/api/projects/p/wiki/attachments/" + exportFile + ")"
		} else {
			found.Format, found.BodyHTML = thunderdome.WikiFormatRich, "<p>rich</p>"
		}
		return found, nil
	}
	return nil, thunderdome.ErrWikiPageNotFound
}

func (s *wikiExportStub) ExportFiles(_ context.Context, _ string, ids []string) ([]*thunderdome.WikiExportFile, error) {
	found := make([]*thunderdome.WikiExportFile, 0)
	for _, file := range s.files {
		if slices.Contains(ids, file.ID) {
			found = append(found, file)
		}
	}

	return found, nil
}

func (s *wikiExportStub) GetAttachment(context.Context, string, string) (*thunderdome.WikiAttachment, []byte, error) {
	return &thunderdome.WikiAttachment{}, []byte("file bytes"), nil
}

func exportStub() *wikiExportStub {
	parent := exportPageA
	return &wikiExportStub{
		wikiStub: &wikiStub{wikiID: "w1"},
		pages: []*thunderdome.WikiPageSummary{
			{ID: exportPageA, Title: "Handbook", Icon: "📘"},
			{ID: exportPageB, ParentID: &parent, Title: "Onboarding"},
		},
		files: []*thunderdome.WikiExportFile{
			{ID: exportImage, Image: true, ContentType: "image/png", Size: 6},
			{ID: exportFile, Name: "Plan v2.pdf", ContentType: "application/pdf", Size: 10},
		},
	}
}

func serveExport(stub *wikiExportStub, role string, query string) *httptest.ResponseRecorder {
	s := wikiService(stub.wikiStub)
	s.WikiDataSvc = stub

	return serveExportWith(s, role, query)
}

func serveExportWith(s *Service, role string, query string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/?"+query, nil)
	req.SetPathValue("projectId", testProjectID)
	ctx := context.WithValue(req.Context(), web.ContextKeyUserID, testUserID)
	ctx = context.WithValue(ctx, web.ContextKeyUserType, "REGISTERED")
	ctx = context.WithValue(ctx, web.ContextKeyUserProjectRole, role)
	rec := httptest.NewRecorder()
	s.handleWikiExport("projectId")(rec, req.WithContext(ctx))

	return rec
}

func zipFiles(t *testing.T, rec *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	body := rec.Body.Bytes()
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	require.NoError(t, err)
	found := make(map[string]string)
	for _, file := range archive.File {
		opened, err := file.Open()
		require.NoError(t, err)
		data, err := io.ReadAll(opened)
		require.NoError(t, err)
		found[file.Name] = string(data)
	}

	return found
}

func names(files map[string]string) []string {
	found := make([]string, 0, len(files))
	for name := range files {
		found = append(found, name)
	}
	slices.Sort(found)

	return found
}

func TestWikiExport(t *testing.T) {
	t.Run("an admin gets the whole wiki, its pages pointed at each other and at the images and files", func(t *testing.T) {
		rec := serveExport(exportStub(), "ADMIN", "")

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "application/zip", rec.Header().Get("Content-Type"))
		assert.Contains(t, rec.Header().Get("Content-Disposition"), "wiki.zip")
		files := zipFiles(t, rec)
		assert.Equal(t, []string{
			"Handbook.md", "Handbook/Onboarding.md",
			"_assets/files/" + exportFile + "/Plan v2.pdf", "_assets/images/" + exportImage + ".png",
		}, names(files))
		assert.Equal(t, "---\ntitle: \"Handbook\"\nicon: \"📘\"\n---\n\n"+
			"See [more](Handbook/Onboarding.md) and gone\n\n"+
			"![](_assets/images/"+exportImage+".png) [plan](_assets/files/"+exportFile+"/Plan%20v2.pdf)", files["Handbook.md"])
		// a rich text page is converted, as its own download is
		assert.Equal(t, "---\ntitle: \"Onboarding\"\n---\n\n**converted**", files["Handbook/Onboarding.md"])
		assert.Equal(t, "pixels", files["_assets/images/"+exportImage+".png"])
		assert.Equal(t, "file bytes", files["_assets/files/"+exportFile+"/Plan v2.pdf"])
	})

	t.Run("a member gets a page and those below it, named after it, and not the wiki", func(t *testing.T) {
		rec := serveExport(exportStub(), "MEMBER", "pageId="+exportPageB)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Header().Get("Content-Disposition"), "Onboarding.zip")
		assert.Equal(t, []string{"Onboarding.md"}, names(zipFiles(t, rec)))

		assert.Equal(t, http.StatusForbidden, serveExport(exportStub(), "MEMBER", "").Code)
		assert.Equal(t, http.StatusOK, serveExport(exportStub(), "VIEWER", "pageId="+exportPageA).Code)
	})

	t.Run("refuses what it can't find or what is too much, before sending any of it", func(t *testing.T) {
		assert.Equal(t, http.StatusBadRequest, serveExport(exportStub(), "ADMIN", "pageId=nope").Code)
		assert.Equal(t, http.StatusNotFound,
			serveExport(exportStub(), "ADMIN", "pageId=99999999-9999-4999-8999-999999999999").Code)
		empty := exportStub()
		empty.pages = nil
		assert.Equal(t, http.StatusNotFound, serveExport(empty, "ADMIN", "").Code)
		none := exportStub()
		none.wikiID = ""
		assert.Equal(t, http.StatusNotFound, serveExport(none, "ADMIN", "").Code)

		big := exportStub()
		big.files[0].Size = thunderdome.WikiExportMaxBytes
		rec := serveExport(big, "ADMIN", "")
		assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
		assert.Contains(t, rec.Body.String(), "WIKI_EXPORT_TOO_LARGE")
	})
}

func TestWikiExportForTools(t *testing.T) {
	t.Run("Notion gets Markdown with the title as its heading, and a summary of what is left out", func(t *testing.T) {
		rec := serveExport(exportStub(), "ADMIN", "format=notion")

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Header().Get("Content-Disposition"), "wiki-notion.zip")
		files := zipFiles(t, rec)
		assert.Equal(t, []string{
			"Handbook.md", "Handbook/Onboarding.md", "_assets/files/" + exportFile + "/Plan v2.pdf",
			"_assets/images/" + exportImage + ".png", "_export-summary.md",
		}, names(files))
		assert.Equal(t, "# 📘 Handbook\n\n"+
			"See [more](Handbook/Onboarding.md) and gone\n\n"+
			"![](_assets/images/"+exportImage+".png) [plan](_assets/files/"+exportFile+"/Plan%20v2.pdf)", files["Handbook.md"])
		assert.Equal(t, "# Onboarding\n\n**converted**", files["Handbook/Onboarding.md"])
		assert.Contains(t, files["_export-summary.md"], "# Export for Notion")
		// what the converter couldn't hold is said by page
		assert.Contains(t, files["_export-summary.md"], "- Onboarding: formatting Markdown has no way to say: indent")
	})

	t.Run("Confluence gets a folder of plain HTML for the importer, each page's images in a folder named like it", func(t *testing.T) {
		stub := exportStub()
		stub.bodies = map[string]string{
			exportPageA: `<p><a href="/projects/p/wiki/` + exportPageB + `">more</a> ` +
				`<img src="/api/projects/p/wiki/files/` + exportImage + `"> ` +
				`<a href="/api/projects/p/wiki/attachments/` + exportFile + `">plan</a></p>`,
		}
		rec := serveExport(stub, "ADMIN", "format=confluence")

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Header().Get("Content-Disposition"), "wiki-confluence.zip")
		files := zipFiles(t, rec)
		// no folders for the tree, and no files, which the importer ignores
		assert.Equal(t, []string{
			"wiki/Export summary.html", "wiki/Handbook.html", "wiki/Handbook/" + exportImage + ".png", "wiki/Onboarding.html",
		}, names(files))
		assert.Contains(t, files["wiki/Handbook.html"], `<img src="Handbook/`+exportImage+`.png"`)
		assert.Contains(t, files["wiki/Handbook.html"], "more <img")
		assert.Contains(t, files["wiki/Handbook.html"], "/> plan")
		assert.Equal(t, "pixels", files["wiki/Handbook/"+exportImage+".png"])
		assert.Equal(t, "<p>rich</p>\n", files["wiki/Onboarding.html"])
		assert.Contains(t, files["wiki/Export summary.html"], "Handbook: 1 links to pages, left as their text")
		assert.Contains(t, files["wiki/Export summary.html"], "Handbook: 1 links to files, left as their text")
	})

	t.Run("holds a tool's export to what the plain one is held to", func(t *testing.T) {
		assert.Equal(t, http.StatusForbidden, serveExport(exportStub(), "MEMBER", "format=notion").Code)
		rec := serveExport(exportStub(), "VIEWER", "format=confluence&pageId="+exportPageB)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Header().Get("Content-Disposition"), "Onboarding-confluence.zip")

		bad := serveExport(exportStub(), "ADMIN", "format=onenote")
		assert.Equal(t, http.StatusBadRequest, bad.Code)
		assert.Contains(t, bad.Body.String(), "WIKI_EXPORT_FORMAT_INVALID")

		big := exportStub()
		big.files[0].Size = thunderdome.WikiExportMaxBytes
		assert.Equal(t, http.StatusRequestEntityTooLarge, serveExport(big, "ADMIN", "format=notion").Code)
	})
}

func (s *wikiExportStub) EmbeddedItems(_ context.Context, _ string, viewerID string,
	query thunderdome.WikiEmbedQuery,
) ([]*thunderdome.WikiEmbeddedItem, error) {
	return []*thunderdome.WikiEmbeddedItem{{Key: query.Project + "-1", Title: "for " + viewerID + " " + query.UserID}}, nil
}

func TestWikiExportSite(t *testing.T) {
	t.Run("an admin gets the whole wiki as a site that needs no app", func(t *testing.T) {
		stub := exportStub()
		stub.bodies = map[string]string{
			exportPageA: `<p><a href="/projects/p/wiki/` + exportPageB + `">more</a></p>` +
				`<p><img src="/api/projects/p/wiki/files/` + exportImage + `"> ` +
				`<a href="/api/projects/p/wiki/attachments/` + exportFile + `">plan</a></p>`,
		}
		rec := serveExport(stub, "ADMIN", "format=html")

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Header().Get("Content-Disposition"), "wiki-html.zip")
		files := zipFiles(t, rec)
		assert.Equal(t, []string{
			"Handbook.html", "Handbook/Onboarding.html", "_assets/files/" + exportFile + "/Plan v2.pdf",
			"_assets/images/" + exportImage + ".png", "_assets/style.css", "index.html",
		}, names(files))
		assert.Contains(t, files["Handbook.html"], `<a href="Handbook/Onboarding.html">more</a>`)
		assert.Contains(t, files["Handbook.html"], `<img src="_assets/images/`+exportImage+`.png"/>`)
		assert.Contains(t, files["Handbook.html"], `<a href="_assets/files/`+exportFile+`/Plan%20v2.pdf">plan</a>`)
		assert.Contains(t, files["Handbook/Onboarding.html"], "<p>rich</p>")
		assert.Equal(t, "pixels", files["_assets/images/"+exportImage+".png"])
	})

	t.Run("blocks are read as the person asking, and a page's subtree is named after it", func(t *testing.T) {
		stub := exportStub()
		stub.bodies = map[string]string{exportPageA: `<pre data-language="work-items">project: TD</pre>`}
		s := wikiService(stub.wikiStub)
		s.WikiDataSvc = stub
		s.Config.FeatureProject = true
		rec := serveExportWith(s, "MEMBER", "format=html&pageId="+exportPageA)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Header().Get("Content-Disposition"), "Handbook-html.zip")
		assert.Contains(t, zipFiles(t, rec)["Handbook.html"], "<td>TD-1</td><td>for "+testUserID+" "+testUserID+"</td>")
	})

	t.Run("is held to the access, size and rate of an export", func(t *testing.T) {
		assert.Equal(t, http.StatusForbidden, serveExport(exportStub(), "MEMBER", "format=html").Code)
		assert.Equal(t, http.StatusNotFound,
			serveExport(exportStub(), "ADMIN", "format=html&pageId=99999999-9999-4999-8999-999999999999").Code)

		big := exportStub()
		big.files[0].Size = thunderdome.WikiExportMaxBytes
		big.bodies = map[string]string{exportPageA: `<img src="/api/projects/p/wiki/files/` + exportImage + `">`}
		assert.Equal(t, http.StatusRequestEntityTooLarge, serveExport(big, "ADMIN", "format=html").Code)

		stub := exportStub()
		s := wikiService(stub.wikiStub)
		s.WikiDataSvc = stub
		s.ExportLimiter = ratelimit.New(1, time.Hour)
		assert.Equal(t, http.StatusOK, serveExportWith(s, "ADMIN", "format=html").Code)
		rec := serveExportWith(s, "ADMIN", "format=html")
		assert.Equal(t, http.StatusTooManyRequests, rec.Code)
		assert.Contains(t, rec.Body.String(), "RATE_LIMITED")
		// only the site is limited
		assert.Equal(t, http.StatusOK, serveExportWith(s, "ADMIN", "").Code)
	})
}
