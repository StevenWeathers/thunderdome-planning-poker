package wikiapi

import (
	"context"
	"mime"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (s *wikiStub) RenderPage(input thunderdome.WikiPageInput) (string, []string, error) {
	s.input = input
	return "<p>rendered</p>", []string{"html"}, nil
}

func (s *wikiStub) ToMarkdown(bodyHTML string) (string, []string, error) {
	s.input = thunderdome.WikiPageInput{BodyHTML: bodyHTML}
	return "**converted**", []string{"indent"}, nil
}

type wikiTooComplexStub struct {
	*wikiStub
}

func (s *wikiTooComplexStub) RenderPage(thunderdome.WikiPageInput) (string, []string, error) {
	return "", nil, thunderdome.ErrWikiPageTooComplex
}

func TestWikiMarkdownTooComplex(t *testing.T) {
	stub := &wikiStub{wikiID: "w1"}
	service := wikiService(stub)
	service.WikiDataSvc = &wikiTooComplexStub{stub}

	rec := serveProject(service.handleWikiPreview("projectId"), http.MethodPost, `{"format":"markdown"}`,
		"REGISTERED", "MEMBER", map[string]string{"projectId": testProjectID})

	assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	assert.Contains(t, rec.Body.String(), "WIKI_PAGE_TOO_COMPLEX")
}

type wikiDownloadStub struct {
	*wikiStub
	page thunderdome.WikiPage
}

func TestWikiPageDownload(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}

	tests := []struct {
		name     string
		page     thunderdome.WikiPage
		wantName string
		wantBody string
	}{
		{"a Markdown page is its source", thunderdome.WikiPage{
			WikiPageSummary: thunderdome.WikiPageSummary{Title: "Plan"}, Format: "markdown", Markdown: "# as written\n"},
			"Plan.md", "# as written\n"},
		{"an embed is a link in the file", thunderdome.WikiPage{
			WikiPageSummary: thunderdome.WikiPageSummary{Title: "Plan"}, Format: "markdown",
			Markdown: "a\n\n```embed\nhttps://youtu.be/dQw4w9WgXcQ\n```\n"},
			"Plan.md", "a\n\n[https://youtu.be/dQw4w9WgXcQ](https://youtu.be/dQw4w9WgXcQ)\n"},
		{"a rich text page is converted", thunderdome.WikiPage{
			WikiPageSummary: thunderdome.WikiPageSummary{Title: `A/B "test": résumé`}, Format: "rich"},
			"A-B -test- résumé.md", "**converted**"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiDownloadStub{wikiStub: &wikiStub{wikiID: "w1"}, page: tt.page}
			service := wikiService(stub.wikiStub)
			service.WikiDataSvc = stub

			// a viewer may take a copy of what they can read
			rec := serveProject(service.handleGetWikiPageMarkdown("projectId"), http.MethodGet, "", "REGISTERED", "VIEWER", path)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.Equal(t, "text/markdown; charset=utf-8", rec.Header().Get("Content-Type"))
			assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
			disposition, params, err := mime.ParseMediaType(rec.Header().Get("Content-Disposition"))
			require.NoError(t, err)
			assert.Equal(t, "attachment", disposition)
			assert.Equal(t, tt.wantName, params["filename"])
			assert.Equal(t, tt.wantBody, rec.Body.String())
		})
	}
}

func (s *wikiDownloadStub) GetPage(_ context.Context, _ string, _ string) (*thunderdome.WikiPage, error) {
	return &s.page, nil
}
