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

type cloneStub struct {
	WorkItemDataSvc
	err    error
	called bool
	title  string
	itemID string
}

func (s *cloneStub) CloneItem(_ context.Context, _ string, itemID string, _ string, title string,
) (*thunderdome.Item, error) {
	s.called, s.itemID, s.title = true, itemID, title
	return &thunderdome.Item{ID: "new", Title: "Clone of x"}, s.err
}

func TestItemClone(t *testing.T) {
	path := "/api/projects/" + scopeProjectID + "/items/" + scopeItemID + "/clone"
	tests := []struct {
		name   string
		body   string
		member bool
		err    error
		status int
		called bool
		title  string
	}{
		{"a member clones without a body", "", true, nil, http.StatusOK, true, ""},
		{"a member names the clone", `{"title":"  Copy  "}`, true, nil, http.StatusOK, true, "Copy"},
		{"an empty body is the same as none", `{}`, true, nil, http.StatusOK, true, ""},
		{"an outsider can't", "", false, nil, http.StatusForbidden, false, ""},
		{"a title that is too long", `{"title":"` + strings.Repeat("a", 256) + `"}`, true, nil, http.StatusBadRequest, false, ""},
		{"not json", `title`, true, nil, http.StatusBadRequest, false, ""},
		{"no such item", "", true, thunderdome.ErrItemNotFound, http.StatusNotFound, true, ""},
		{"the parent is archived", "", true, thunderdome.ErrItemArchived, http.StatusConflict, true, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &cloneStub{err: tt.err}
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			New(Service{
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
					ProjectDataSvc:  routeProjectStub{member: tt.member},
					WorkItemDataSvc: stub,
				},
			}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.called, stub.called)
			assert.Equal(t, tt.title, stub.title)
			if tt.called {
				assert.Equal(t, scopeItemID, stub.itemID)
			}
		})
	}
}
