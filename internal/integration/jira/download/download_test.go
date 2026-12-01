package download

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func authorize(req *http.Request) { req.Header.Set("Authorization", "Bearer secret") }

type seen struct{ path, authorization string }

func TestGet(t *testing.T) {
	var requests []seen
	// the file host Jira Cloud sends attachments to, which has its own address
	files := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, seen{"files" + r.URL.Path, r.Header.Get("Authorization")})
		_, _ = w.Write([]byte("the file"))
	}))
	defer files.Close()
	site := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, seen{"site" + r.URL.Path, r.Header.Get("Authorization")})
		switch r.URL.Path {
		case "/direct":
			_, _ = w.Write([]byte("direct"))
		case "/attachment":
			http.Redirect(w, r, files.URL+"/binary", http.StatusSeeOther)
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		case "/big":
			_, _ = w.Write(bytes.Repeat([]byte("a"), 100))
		case "/gone":
			w.WriteHeader(http.StatusNotFound)
		case "/denied":
			w.WriteHeader(http.StatusUnauthorized)
		case "/broken":
			w.WriteHeader(http.StatusBadGateway)
		default:
			w.WriteHeader(http.StatusTeapot)
		}
	}))
	defer site.Close()
	address, err := url.Parse(site.URL)
	require.NoError(t, err)
	get := func(path string) ([]byte, error) {
		requests = nil
		return Get(context.Background(), site.Client(), authorize, address, site.URL+path, 50)
	}

	data, err := get("/direct")
	require.NoError(t, err)
	assert.Equal(t, "direct", string(data))
	assert.Equal(t, []seen{{"site/direct", "Bearer secret"}}, requests, "Jira's own site is given the token")

	// sent on to another host, which is given the file's address but never the token
	data, err = get("/attachment")
	require.NoError(t, err)
	assert.Equal(t, "the file", string(data))
	assert.Equal(t, []seen{{"site/attachment", "Bearer secret"}, {"files/binary", ""}}, requests)

	_, err = get("/big")
	assert.ErrorIs(t, err, thunderdome.ErrFetchTooLarge)
	_, err = get("/gone")
	assert.ErrorIs(t, err, thunderdome.ErrFetchUnavailable)
	assert.False(t, IsTemporary(err))
	_, err = get("/denied")
	assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
	assert.False(t, IsTemporary(err))
	_, err = get("/broken")
	assert.True(t, IsTemporary(err))
	_, err = get("/loop")
	assert.ErrorIs(t, err, thunderdome.ErrFetchUnavailable)

	// addresses of another site aren't fetched at all, whatever they are
	for _, elsewhere := range []string{files.URL + "/binary", "http://example.com/x", "file:///etc/passwd", "//example.com/x"} {
		requests = nil
		_, err = Get(context.Background(), site.Client(), authorize, address, elsewhere, 50)
		assert.ErrorIs(t, err, thunderdome.ErrFetchForeign, elsewhere)
		assert.Empty(t, requests)
	}

	// and when Jira is down, it is worth trying again
	site.Close()
	_, err = get("/direct")
	assert.True(t, IsTemporary(err))
}

func TestGetWontFollowAJiraDowngradeOrAnUnsafeAddress(t *testing.T) {
	site := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/plain":
			http.Redirect(w, r, "http://files.example.com/file", http.StatusFound)
		case "/scheme":
			http.Redirect(w, r, "ftp://files.example.com/file", http.StatusFound)
		}
	}))
	defer site.Close()
	address, err := url.Parse(site.URL)
	require.NoError(t, err)

	for _, path := range []string{"/plain", "/scheme"} {
		_, err := Get(context.Background(), site.Client(), authorize, address, site.URL+path, 50)
		assert.ErrorIs(t, err, thunderdome.ErrFetchUnavailable, path)
	}
}
