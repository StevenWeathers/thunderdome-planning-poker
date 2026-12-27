package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type releaseStub struct {
	WorkItemDataSvc
	err        error
	input      thunderdome.ReleaseInput
	unfinished string
	target     string
	itemIDs    []string
	children   bool
	isAdmin    bool
}

func (s *releaseStub) ListReleases(context.Context, string) ([]*thunderdome.Release, error) {
	return []*thunderdome.Release{}, s.err
}

func (s *releaseStub) GetRelease(context.Context, string, string) (*thunderdome.Release, error) {
	return &thunderdome.Release{}, s.err
}

func (s *releaseStub) CreateRelease(_ context.Context, _ string, _ string, input thunderdome.ReleaseInput,
) (*thunderdome.Release, error) {
	s.input = input
	return &thunderdome.Release{}, s.err
}

func (s *releaseStub) UpdateRelease(_ context.Context, _ string, _ string, input thunderdome.ReleaseInput,
) (*thunderdome.Release, error) {
	s.input = input
	return &thunderdome.Release{}, s.err
}

func (s *releaseStub) DeleteRelease(context.Context, string, string, string) error { return s.err }

func (s *releaseStub) ShipRelease(_ context.Context, _ string, _ string, _ string, unfinished string,
	target string, _ bool,
) error {
	s.unfinished, s.target = unfinished, target
	return s.err
}

func (s *releaseStub) ReopenRelease(context.Context, string, string) error { return s.err }

func (s *releaseStub) SetItemsRelease(_ context.Context, _ string, _ string, itemIDs []string, _ string,
	includeChildren bool, isAdmin bool,
) error {
	s.itemIDs, s.children, s.isAdmin = itemIDs, includeChildren, isAdmin
	return s.err
}

// the stub project service makes members plain members, so only they and outsiders are told apart here
func TestReleaseRoutes(t *testing.T) {
	validate = validator.New()
	base := "/api/projects/" + scopeProjectID
	release := base + "/releases/" + scopeLookupID
	body := `{"name":"a","unfinished":"keep","itemIds":["` + scopeLookupID + `"]}`
	routes := []struct {
		method, path string
		admin        bool
	}{
		{http.MethodGet, base + "/releases", false},
		{http.MethodGet, release, false},
		{http.MethodPut, base + "/item-release", false},
		{http.MethodPost, base + "/releases", true},
		{http.MethodPut, release, true},
		{http.MethodDelete, release, true},
		{http.MethodPost, release + "/release", true},
		{http.MethodPost, release + "/reopen", true},
	}

	for name, member := range map[string]bool{"member": true, "outsider": false} {
		handler := New(Service{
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
				WorkItemDataSvc: &releaseStub{},
			},
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler

		for _, route := range routes {
			t.Run(name+" "+route.method+" "+route.path, func(t *testing.T) {
				want := http.StatusOK
				if !member || route.admin {
					want = http.StatusForbidden
				}
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(route.method, route.path, strings.NewReader(body)))
				assert.Equal(t, want, rec.Code, rec.Body.String())
			})
		}
	}
}
