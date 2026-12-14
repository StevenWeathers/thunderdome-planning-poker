package confluence

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikiimport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// spaceSite is a Confluence with a space of two pages, given a batch at a time
func spaceSite(t *testing.T, download int) *client {
	t.Helper()
	var server *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/content/search", func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("cursor") == "" {
			assert.Equal(t, `type = page AND space = "ENG" ORDER BY title`, r.URL.Query().Get("cql"))
			// the page under comes first
			_, _ = fmt.Fprintf(rw, `{"results":[{"id":"2","title":"On call","ancestors":[{"id":"1"}],
				"body":{"export_view":{"value":%q}}}],
				"_links":{"next":"/rest/api/content/search?cursor=b&limit=25"}}`,
				`<p><a href="`+server.URL+`/display/ENG/Space+home">home</a></p>`)
			return
		}
		body := `<p><a href="/spaces/ENG/pages/2/On+call">rota</a> <a href="https://example.com/x">out</a>` +
			`<img src="` + server.URL + `/download/attachments/1/my%20chart.png?version=2"/>` +
			`<img src="` + server.URL + `/images/icons/bullet.gif"/></p>`
		_, _ = fmt.Fprintf(rw, `{"results":[{"id":"1","title":"Space home","body":{"export_view":{"value":%q}},
			"children":{"attachment":{"results":[{"id":"att9","title":"my chart.png",
			"_links":{"download":"/download/attachments/1/my%%20chart.png"}}]}}}]}`, body)
	})
	mux.HandleFunc("/download/attachments/1/", func(rw http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer t", r.Header.Get("Authorization"))
		rw.WriteHeader(download)
		_, _ = rw.Write([]byte("png"))
	})
	server = httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return &client{api: server.URL + "/rest/api", web: server.URL, credentials: integration.StaticToken("t"),
		http: server.Client()}
}

func TestReadSpace(t *testing.T) {
	c := spaceSite(t, http.StatusOK)
	source, err := c.ReadSpace(context.Background(), "ENG", 10)
	require.NoError(t, err)
	pages, err := source.Pages(10)
	require.NoError(t, err)
	require.Len(t, pages, 2)

	home, rota := pages[0], pages[1]
	assert.Equal(t, []string{"1", "", "2", "1"}, []string{home.Ref, home.Parent, rota.Ref, rota.Parent})
	// the page's own and its attachment's addresses are what the import knows, the icon is gone
	assert.Equal(t, `<p><a href="2">rota</a> <a href="https://example.com/x">out</a>`+
		`<img src="attachment/att9"/></p>`, home.Body)
	assert.Equal(t, `<p><a href="1">home</a></p>`, rota.Body)
	assert.Equal(t, []wikiimport.File{{Ref: "attachment/att9", Name: "my chart.png"}}, home.Files)

	data, ok := source.Read("attachment/att9", 100)
	assert.True(t, ok)
	assert.Equal(t, "png", string(data))
	_, ok = source.Read("https://elsewhere/x", 100)
	assert.False(t, ok, "only what the space has attached")
	require.NoError(t, source.Err())
}

func TestReadSpaceLimits(t *testing.T) {
	_, err := spaceSite(t, http.StatusOK).ReadSpace(context.Background(), "ENG", 1)
	assert.ErrorIs(t, err, wikiimport.ErrTooLarge)

	for name, tt := range map[string]struct {
		status int
		want   error
	}{
		"one not given is left out": {http.StatusNotFound, nil},
		"one asked too often stops": {http.StatusTooManyRequests, wikiimport.ErrUnavailable},
		"a refused token stops":     {http.StatusUnauthorized, thunderdome.ErrConnectionUnauthorized},
	} {
		t.Run(name, func(t *testing.T) {
			source, err := spaceSite(t, tt.status).ReadSpace(context.Background(), "ENG", 10)
			require.NoError(t, err)
			_, ok := source.Read("attachment/att9", 100)
			assert.False(t, ok)
			if tt.want == nil {
				assert.NoError(t, source.Err())
				return
			}
			assert.ErrorIs(t, source.Err(), tt.want)
		})
	}
}

func TestNextPage(t *testing.T) {
	_, _, err := next("https://evil.example/steal?x=1")
	assert.Error(t, err)
	path, params, err := next("/rest/api/content/search?cursor=abc")
	require.NoError(t, err)
	assert.Equal(t, "/content/search", path)
	assert.Equal(t, "abc", params.Get("cursor"))
}
