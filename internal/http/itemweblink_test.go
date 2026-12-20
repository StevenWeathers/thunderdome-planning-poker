package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type webLinkStub struct {
	WorkItemDataSvc
	err     error
	created thunderdome.ItemWebLinkInput
	deleted string
}

func (s *webLinkStub) ListItemWebLinks(context.Context, string, string) ([]*thunderdome.ItemWebLink, error) {
	return []*thunderdome.ItemWebLink{{ID: "w1", URL: "https://example.com", Title: "Example"}}, s.err
}

func (s *webLinkStub) CreateItemWebLink(_ context.Context, _ string, _ string, _ string,
	input thunderdome.ItemWebLinkInput,
) (*thunderdome.ItemWebLink, error) {
	s.created = input
	return &thunderdome.ItemWebLink{ID: "w1", URL: input.URL, Title: input.Title}, s.err
}

func (s *webLinkStub) DeleteItemWebLink(_ context.Context, _ string, _ string, id string, _ string) error {
	s.deleted = id
	return s.err
}

func webLinkHandler(member bool, stub *webLinkStub) http.Handler {
	return New(Service{
		Config: &Config{FeatureProject: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{
			ProjectDataSvc:  routeProjectStub{member: member},
			WorkItemDataSvc: stub,
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func webLinkPath(rest string) string {
	return "/api/projects/" + scopeProjectID + "/items/" + scopeItemID + "/web-links" + rest
}

func TestItemWebLinks(t *testing.T) {
	tests := []struct {
		name    string
		method  string
		path    string
		body    string
		member  bool
		err     error
		status  int
		created thunderdome.ItemWebLinkInput
	}{
		{"a member lists", http.MethodGet, webLinkPath(""), "", true, nil, http.StatusOK, thunderdome.ItemWebLinkInput{}},
		{"an outsider can't list", http.MethodGet, webLinkPath(""), "", false, nil, http.StatusForbidden, thunderdome.ItemWebLinkInput{}},
		{"a member adds", http.MethodPost, webLinkPath(""), `{"url":" https://example.com/a ","title":" Spec "}`, true, nil, http.StatusOK,
			thunderdome.ItemWebLinkInput{URL: "https://example.com/a", Title: "Spec"}},
		{"an outsider can't add", http.MethodPost, webLinkPath(""), `{"url":"https://example.com"}`, false, nil, http.StatusForbidden, thunderdome.ItemWebLinkInput{}},
		{"script is refused", http.MethodPost, webLinkPath(""), `{"url":"javascript:alert(1)","title":"x"}`, true, nil, http.StatusBadRequest, thunderdome.ItemWebLinkInput{}},
		{"no address", http.MethodPost, webLinkPath(""), `{"title":"x"}`, true, nil, http.StatusBadRequest, thunderdome.ItemWebLinkInput{}},
		{"not json", http.MethodPost, webLinkPath(""), `url`, true, nil, http.StatusBadRequest, thunderdome.ItemWebLinkInput{}},
		{"already there", http.MethodPost, webLinkPath(""), `{"url":"https://example.com"}`, true, thunderdome.ErrWebLinkExists, http.StatusConflict,
			thunderdome.ItemWebLinkInput{URL: "https://example.com", Title: "example.com"}},
		{"too many", http.MethodPost, webLinkPath(""), `{"url":"https://example.com"}`, true, thunderdome.ErrWebLinkLimitReached, http.StatusConflict,
			thunderdome.ItemWebLinkInput{URL: "https://example.com", Title: "example.com"}},
		{"item archived", http.MethodPost, webLinkPath(""), `{"url":"https://example.com"}`, true, thunderdome.ErrItemArchived, http.StatusConflict,
			thunderdome.ItemWebLinkInput{URL: "https://example.com", Title: "example.com"}},
		{"a member removes", http.MethodDelete, webLinkPath("/" + scopeProjectID), "", true, nil, http.StatusOK, thunderdome.ItemWebLinkInput{}},
		{"an outsider can't remove", http.MethodDelete, webLinkPath("/" + scopeProjectID), "", false, nil, http.StatusForbidden, thunderdome.ItemWebLinkInput{}},
		{"gone", http.MethodDelete, webLinkPath("/" + scopeProjectID), "", true, thunderdome.ErrWebLinkNotFound, http.StatusNotFound, thunderdome.ItemWebLinkInput{}},
		{"not an ID", http.MethodDelete, webLinkPath("/nope"), "", true, nil, http.StatusBadRequest, thunderdome.ItemWebLinkInput{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &webLinkStub{err: tt.err}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			webLinkHandler(tt.member, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.created, stub.created)
			if tt.method == http.MethodDelete && tt.status == http.StatusOK {
				assert.Equal(t, scopeProjectID, stub.deleted)
			}
		})
	}
}
