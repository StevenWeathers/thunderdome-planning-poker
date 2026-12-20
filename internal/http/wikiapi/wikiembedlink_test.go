package wikiapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/embed"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func embedPolicy(t *testing.T, services ...string) *embed.Policy {
	t.Helper()
	policy, err := embed.New(services)
	require.NoError(t, err)

	return policy
}

func TestResolveWikiEmbed(t *testing.T) {
	tests := []struct {
		name     string
		policy   *embed.Policy
		link     string
		wantCode int
		wantBody string
	}{
		{"a link of an allowed service", embedPolicy(t), "https://youtu.be/dQw4w9WgXcQ", http.StatusOK,
			`"embedUrl":"https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ"`},
		{"a service the instance left out", embedPolicy(t, "loom"), "https://youtu.be/dQw4w9WgXcQ",
			http.StatusBadRequest, "WIKI_EMBED_UNSUPPORTED"},
		{"embeds turned off", &embed.Policy{}, "https://youtu.be/dQw4w9WgXcQ", http.StatusBadRequest,
			"WIKI_EMBED_UNSUPPORTED"},
		{"no policy at all", nil, "https://youtu.be/dQw4w9WgXcQ", http.StatusBadRequest, "WIKI_EMBED_UNSUPPORTED"},
		{"a frame of anywhere else", embedPolicy(t), "https://evil.example/embed", http.StatusBadRequest,
			"WIKI_EMBED_UNSUPPORTED"},
		{"a script", embedPolicy(t), "javascript:alert(1)", http.StatusBadRequest, "WIKI_EMBED_UNSUPPORTED"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := wikiService(&wikiStub{})
			s.Config.WikiEmbeds = tt.policy
			req := httptest.NewRequest(http.MethodGet, "/?url="+url.QueryEscape(tt.link), nil)
			rec := httptest.NewRecorder()
			s.handleResolveWikiEmbed()(rec, req)

			assert.Equal(t, tt.wantCode, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}

type wikiEmbedPageStub struct {
	WikiDataSvc
	body string
}

func (s *wikiEmbedPageStub) GetSharedPage(context.Context, string, string) (*thunderdome.SharedWikiPage, error) {
	return &thunderdome.SharedWikiPage{Title: "Plan", WikiID: "wiki", BodyHTML: s.body}, nil
}

func TestSharedWikiPageEmbeds(t *testing.T) {
	body := `<pre data-language="embed">https://youtu.be/dQw4w9WgXcQ</pre><pre data-language="embed">https://vimeo.com/1</pre>`
	serve := func(policy *embed.Policy) string {
		s := wikiService(&wikiStub{})
		s.WikiDataSvc = &wikiEmbedPageStub{body: body}
		s.Config.WikiEmbeds = policy
		rec := serveProject(s.handleGetSharedWikiPage(), http.MethodGet, "", "", "", map[string]string{"token": "token"})
		require.Equal(t, http.StatusOK, rec.Code)

		return rec.Body.String()
	}

	t.Run("an allowed embed is given its address, and the others are not", func(t *testing.T) {
		got := serve(embedPolicy(t, "youtube"))
		assert.Contains(t, got, `"embedUrl":"https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ"`)
		assert.NotContains(t, got, "player.vimeo.com")
	})
	t.Run("with embeds off there are none", func(t *testing.T) {
		assert.Contains(t, serve(&embed.Policy{}), `"embeds":[]`)
	})
}
