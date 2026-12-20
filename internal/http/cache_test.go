package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestImmutableCache(t *testing.T) {
	handler := immutableCache(http.FileServer(http.FS(fstest.MapFS{
		"assets/index-abc123.js": {Data: []byte("export {}")},
	})))

	tests := []struct {
		name         string
		path         string
		status       int
		cacheControl string
	}{
		{"existing asset", "/assets/index-abc123.js", http.StatusOK, "public, max-age=31536000, immutable"},
		{"missing asset", "/assets/index-old456.js", http.StatusNotFound, ""},
		{"directory listing", "/assets/", http.StatusOK, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, tt.path, nil))

			assert.Equal(t, tt.status, rr.Code)
			assert.Equal(t, tt.cacheControl, rr.Header().Get("Cache-Control"))
		})
	}
}

type alertsStub struct {
	AlertDataSvc
}

func (alertsStub) GetActiveAlerts(context.Context) []any {
	return []any{}
}

func TestHandleIndexCacheControl(t *testing.T) {
	s := &Service{Config: &Config{}, AccountServices: AccountServices{AlertDataSvc: alertsStub{}}}
	handler := s.handleIndex(fstest.MapFS{"index.html": {Data: []byte("<html></html>")}}, thunderdome.UIConfig{})
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "no-cache", rr.Header().Get("Cache-Control"))
}

func TestHandleIndexNamesTheInstanceInSharedLinks(t *testing.T) {
	const page = `<meta property="og:url" content="{{.BaseURL}}/"><meta property="og:image" content="{{.BaseURL}}/img/previews/og_main_preview.png">`

	tests := []struct {
		name   string
		config Config
		want   string
	}{
		{
			name:   "a secure domain",
			config: Config{AppDomain: "retros.example.com", SecureProtocol: true},
			want:   `content="https://retros.example.com/"><meta property="og:image" content="https://retros.example.com/img/previews/og_main_preview.png"`,
		},
		{
			name:   "a path prefix",
			config: Config{AppDomain: "example.com", SecureProtocol: true, PathPrefix: "/thunderdome"},
			want:   `content="https://example.com/thunderdome/"><meta property="og:image" content="https://example.com/thunderdome/img/previews/og_main_preview.png"`,
		},
		{
			name:   "localhost with its port",
			config: Config{AppDomain: "localhost", Port: "8080"},
			want:   `content="http://localhost:8080/"><meta property="og:image" content="http://localhost:8080/img/previews/og_main_preview.png"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{Config: &tt.config, AccountServices: AccountServices{AlertDataSvc: alertsStub{}}}
			handler := s.handleIndex(fstest.MapFS{"index.html": {Data: []byte(page)}}, thunderdome.UIConfig{})
			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))

			assert.Contains(t, rr.Body.String(), tt.want)
		})
	}
}
