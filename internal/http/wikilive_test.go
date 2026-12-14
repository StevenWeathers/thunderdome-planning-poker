package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type liveStub struct{ version int }

func (s *liveStub) Join(_ http.ResponseWriter, _ *http.Request, _ string, _ string, version int, _ string) {
	s.version = version
}

type livePageStub struct {
	wikiStub
	format string
}

func (s *livePageStub) GetPage(context.Context, string, string) (*thunderdome.WikiPage, error) {
	return &thunderdome.WikiPage{Version: 5, Format: s.format}, nil
}

func TestWikiLive(t *testing.T) {
	tests := []struct {
		name        string
		role        string
		format      string
		query       string
		wantStatus  int
		wantVersion int
	}{
		{name: "joins with the saved version", role: "MEMBER", wantStatus: http.StatusOK, wantVersion: 5},
		{name: "joins with an older version held", role: "MEMBER", query: "?version=3", wantStatus: http.StatusOK,
			wantVersion: 3},
		{name: "a later version held counts as the saved one", role: "MEMBER", query: "?version=9",
			wantStatus: http.StatusOK, wantVersion: 5},
		{name: "viewers can't join", role: "VIEWER", wantStatus: http.StatusForbidden},
		{name: "a Markdown page is written alone", role: "MEMBER", format: thunderdome.WikiFormatMarkdown,
			wantStatus: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &livePageStub{wikiStub: wikiStub{wikiID: "w1"}, format: tt.format}
			live := &liveStub{}
			s := wikiService(&stub.wikiStub)
			s.WikiDataSvc, s.wikiLive = stub, live

			rec := serveProject(func(w http.ResponseWriter, r *http.Request) {
				r.URL.RawQuery = httptest.NewRequest(http.MethodGet, "/"+tt.query, nil).URL.RawQuery
				s.handleWikiLive("projectId")(w, r)
			}, http.MethodGet, "", "REGISTERED", tt.role,
				map[string]string{"projectId": testProjectID, "pageId": testPageID})

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Equal(t, tt.wantVersion, live.version)
		})
	}
}
