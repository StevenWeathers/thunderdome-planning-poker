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
	target string,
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

func TestReleaseHandlers(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		body    string
		err     error
		status  int
		check   func(*testing.T, *releaseStub)
		role    string
	}{
		{name: "creates with tidied values", handler: (*Service).handleProjectReleaseCreate,
			body: `{"name":"  Version   2 ","targetDate":"2027-01-31"}`, status: http.StatusOK,
			check: func(t *testing.T, s *releaseStub) { assert.Equal(t, "Version 2", s.input.Name) }},
		{name: "needs a name", handler: (*Service).handleProjectReleaseCreate, body: `{"name":" "}`,
			status: http.StatusBadRequest},
		{name: "dates in order", handler: (*Service).handleProjectReleaseUpdate,
			body: `{"name":"a","startDate":"2027-02-01","targetDate":"2027-01-01"}`, status: http.StatusBadRequest},
		{name: "name taken", handler: (*Service).handleProjectReleaseCreate, body: `{"name":"a"}`,
			err: thunderdome.ErrReleaseExists, status: http.StatusConflict},
		{name: "missing release", handler: (*Service).handleGetProjectRelease, err: thunderdome.ErrReleaseNotFound,
			status: http.StatusNotFound},
		{name: "releases moving the unfinished", handler: (*Service).handleProjectReleaseShip,
			body: `{"unfinished":"move","targetReleaseId":"` + scopeLookupID + `"}`, status: http.StatusOK,
			check: func(t *testing.T, s *releaseStub) {
				assert.Equal(t, "move", s.unfinished)
				assert.Equal(t, scopeLookupID, s.target)
			}},
		{name: "moving needs somewhere to go", handler: (*Service).handleProjectReleaseShip,
			body: `{"unfinished":"move"}`, status: http.StatusBadRequest},
		{name: "must say what happens to the unfinished", handler: (*Service).handleProjectReleaseShip, body: `{}`,
			status: http.StatusBadRequest},
		{name: "released already", handler: (*Service).handleProjectReleaseShip, body: `{"unfinished":"keep"}`,
			err: thunderdome.ErrReleaseReleased, status: http.StatusConflict},
		{name: "adds items with those under them", handler: (*Service).handleProjectItemRelease,
			body:   `{"itemIds":["` + scopeLookupID + `"],"releaseId":"` + scopeLookupID + `","includeChildren":true}`,
			status: http.StatusOK,
			check: func(t *testing.T, s *releaseStub) {
				assert.Equal(t, []string{scopeLookupID}, s.itemIDs)
				assert.True(t, s.children)
				assert.False(t, s.isAdmin)
			}},
		{name: "project admins may take items out of a released release", handler: (*Service).handleProjectItemRelease,
			body: `{"itemIds":["` + scopeLookupID + `"]}`, role: thunderdome.AdminUserType, status: http.StatusOK,
			check: func(t *testing.T, s *releaseStub) { assert.True(t, s.isAdmin) }},
		{name: "members may not take items out of a released release", handler: (*Service).handleProjectItemRelease,
			body: `{"itemIds":["` + scopeLookupID + `"]}`, err: thunderdome.ErrReleaseRemoveForbidden,
			status: http.StatusForbidden},
		{name: "needs items", handler: (*Service).handleProjectItemRelease, body: `{"itemIds":[]}`,
			status: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &releaseStub{err: tt.err}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			ctx := context.WithValue(context.Background(), contextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, contextKeyUserType, thunderdome.RegisteredUserType)
			ctx = context.WithValue(ctx, contextKeyUserProjectRole, tt.role)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", scopeProjectID)
			req.SetPathValue("releaseId", scopeLookupID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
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
			Config:            &Config{FeatureProject: true},
			Logger:            otelzap.New(zap.NewNop()),
			Cookie:            routeCookieStub{},
			AuthDataSvc:       routeAuthStub{},
			AlertDataSvc:      routeAlertStub{},
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
			ProjectDataSvc:    routeProjectStub{member: member},
			WorkItemDataSvc:   &releaseStub{},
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
