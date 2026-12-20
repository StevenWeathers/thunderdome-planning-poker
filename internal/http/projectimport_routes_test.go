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

// routeAdminStub is someone who administers the project and the team that owns it
type routeAdminStub struct{ ProjectDataSvc }

func (routeAdminStub) IsUserProjectMember(context.Context, string, string) (bool, string, error) {
	return true, thunderdome.AdminUserType, nil
}

func (routeAdminStub) GetProjectContext(context.Context, string, string) (*thunderdome.ProjectContext, error) {
	return &thunderdome.ProjectContext{CanManage: true}, nil
}

// the whole router, so that no route can skip what its handler asks for
func importRoutes(subscriptions bool, subscribed bool, stub *importSvcStub) http.Handler {
	return New(Service{
		Config: &Config{FeatureProject: true, SubscriptionsEnabled: subscriptions, AllowCsvImport: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			SubscriptionDataSvc: imageSubscriptionStub{subscribed: subscribed},
			AuthDataSvc:         routeAuthStub{},
			AlertDataSvc:        routeAlertStub{},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{
			IntegrationSvc: stub,
			ProjectDataSvc: routeAdminStub{},
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

// Importing a Jira project is for projects whose owner is subscribed. Starting one and running one are where that is
// asked, and nothing the project's admin can reach gets round it.
func TestProjectImportNeedsASubscribedOwner(t *testing.T) {
	base := "/api/projects/" + scopeProjectID + "/imports"
	started := `{"connectionId":"` + childID + `","containerKey":"ABC"}`

	tests := []struct {
		name          string
		method        string
		path          string
		body          string
		subscriptions bool
		subscribed    bool
		want          int
		reaches       bool
	}{
		{name: "starting, owner subscribed", method: http.MethodPost, path: base, body: started,
			subscriptions: true, subscribed: true, want: http.StatusCreated, reaches: true},
		{name: "starting, owner not subscribed", method: http.MethodPost, path: base, body: started,
			subscriptions: true, want: http.StatusForbidden},
		{name: "starting, an instance without subscriptions", method: http.MethodPost, path: base, body: started,
			want: http.StatusCreated, reaches: true},
		{name: "running, owner subscribed", method: http.MethodPost, path: base + "/" + childID + "/run",
			subscriptions: true, subscribed: true, want: http.StatusOK, reaches: true},
		{name: "running, owner not subscribed", method: http.MethodPost, path: base + "/" + childID + "/run",
			subscriptions: true, want: http.StatusForbidden},
		{name: "running, an instance without subscriptions", method: http.MethodPost,
			path: base + "/" + childID + "/run", want: http.StatusOK, reaches: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &importSvcStub{}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			importRoutes(tt.subscriptions, tt.subscribed, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.want, rec.Code, rec.Body.String())
			// a refused request never gets as far as the import
			assert.Equal(t, tt.reaches, len(stub.started)+len(stub.run) > 0)
			if !tt.reaches {
				assert.Contains(t, rec.Body.String(), "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED")
			}
		})
	}

	// an owner whose subscription has ended can still look at, finish with and cancel what it has, so that nothing is
	// stuck. None of these can start or run anything.
	for _, route := range []struct{ method, path, body string }{
		{http.MethodGet, base + "/current", ""},
		{http.MethodGet, base + "/" + childID, ""},
		{http.MethodDelete, base + "/" + childID, ""},
	} {
		t.Run("not subscribed can still "+route.method+" "+route.path[len(base):], func(t *testing.T) {
			stub := &importSvcStub{}
			rec := httptest.NewRecorder()

			importRoutes(true, false, stub).ServeHTTP(rec, httptest.NewRequest(route.method, route.path, nil))

			assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.Empty(t, stub.started)
			assert.Empty(t, stub.run)
		})
	}
}

// A file of issues is far larger than the JSON bodies the limit on API bodies is for. It reaches the import, and only for
// the owner of a project that is subscribed.
func TestProjectImportFileGoesThroughTheRouter(t *testing.T) {
	path := "/api/projects/" + scopeProjectID + "/imports/file?format=csv"
	file := "title\n" + strings.Repeat("An issue\n", 9_000)

	t.Run("owner subscribed", func(t *testing.T) {
		stub := &importSvcStub{}
		rec := httptest.NewRecorder()

		importRoutes(true, true, stub).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(file)))

		assert.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		assert.Len(t, stub.fileItems, 9_000)
	})

	t.Run("owner not subscribed", func(t *testing.T) {
		stub := &importSvcStub{}
		rec := httptest.NewRecorder()

		importRoutes(true, false, stub).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(file)))

		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Empty(t, stub.fileItems)
	})
}

func (s routeAdminStub) IsProjectArchived(context.Context, string) (bool, error) { return false, nil }
