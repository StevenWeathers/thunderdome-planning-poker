package http

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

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

func TestWikiMarkdownRoutes(t *testing.T) {
	wikiPath := "/api/organizations/" + scopeOrgID + "/wiki"
	// larger than the limit on JSON requests
	long := strings.Repeat("a", int(2*maxJSONRequestBodyBytes))

	tests := []struct {
		name       string
		role       string
		method     string
		path       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{"saves a long Markdown page", "MEMBER", http.MethodPost, "/pages",
			`{"title":"Plan","format":"markdown","markdown":"` + long + `","bodyHtml":"<p>ignored</p>"}`,
			http.StatusOK, "saved"},
		{"knows no other format", "MEMBER", http.MethodPost, "/pages", `{"title":"Plan","format":"wikitext"}`,
			http.StatusBadRequest, ""},
		{"previews", "MEMBER", http.MethodPost, "/preview", `{"format":"markdown","markdown":"` + long + `"}`,
			http.StatusOK, `rendered`},
		{"converts", "MEMBER", http.MethodPost, "/convert", `{"bodyHtml":"<p>` + long + `</p>"}`,
			http.StatusOK, `{"markdown":"**converted**","lost":["indent"]}`},
		{"takes no more than a megabyte", "MEMBER", http.MethodPost, "/preview",
			`{"markdown":"` + strings.Repeat("a", thunderdome.WikiPageMaxBytes) + `"}`,
			http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE"},
		{"viewers have nothing to preview", "VIEWER", http.MethodPost, "/preview", `{}`, http.StatusForbidden, ""},
		{"viewers have nothing to convert", "VIEWER", http.MethodPost, "/convert", `{}`, http.StatusForbidden, ""},
		{"outsiders get nothing", "", http.MethodPost, "/preview", `{}`, http.StatusForbidden, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiStub{wikiID: "w1"}
			handler := wikiOwnerRouter(wikiOwnerRoles{org: tt.role}, stub, Config{}, false)

			rec := wikiOwnerDo(handler, tt.method, wikiPath+tt.path, tt.body)

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), tt.wantBody)
			if tt.name == "saves a long Markdown page" {
				assert.Equal(t, thunderdome.WikiPageInput{Title: "Plan", Format: "markdown", Markdown: long}, stub.input)
			}
		})
	}
}
