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

type favoriteStub struct {
	ProjectDataSvc
	member    bool
	role      string
	favorite  bool
	err       error
	setBy     string
	setTo     bool
	listed    thunderdome.ProjectListOptions
	listedFor string
}

func (f *favoriteStub) IsUserProjectMember(context.Context, string, string) (bool, string, error) {
	return f.member, f.role, nil
}

func (f *favoriteStub) IsProjectFavorite(context.Context, string, string) (bool, error) {
	return f.favorite, f.err
}

func (f *favoriteStub) SetProjectFavorite(_ context.Context, _ string, userID string, favorite bool) error {
	f.setBy, f.setTo = userID, favorite
	return f.err
}

func (f *favoriteStub) GetProjectsByTeam(_ context.Context, _ string, viewerID string, _ int, _ int,
	opts thunderdome.ProjectListOptions,
) ([]*thunderdome.Project, int, error) {
	f.listed, f.listedFor = opts, viewerID
	return []*thunderdome.Project{}, 0, nil
}

func (f *favoriteStub) GetUserProjects(_ context.Context, userID string, _ int, _ int,
	opts thunderdome.ProjectListOptions,
) ([]*thunderdome.UserProject, int, error) {
	f.listed, f.listedFor = opts, userID
	return []*thunderdome.UserProject{}, 0, nil
}

func TestProjectFavoriteHandlers(t *testing.T) {
	path := map[string]string{"projectId": testProjectID}

	t.Run("says whether it is one", func(t *testing.T) {
		for _, favorite := range []bool{true, false} {
			svc := projectService(nil)
			svc.ProjectDataSvc = &favoriteStub{favorite: favorite}
			rec := serveProject(svc.handleGetProjectFavorite(), http.MethodGet, "", "REGISTERED", "MEMBER", path)
			assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			want := `"favorite":false`
			if favorite {
				want = `"favorite":true`
			}
			assert.Contains(t, rec.Body.String(), want)
		}
	})

	t.Run("marks and unmarks for the session user", func(t *testing.T) {
		for _, favorite := range []bool{true, false} {
			stub := &favoriteStub{}
			svc := projectService(nil)
			svc.ProjectDataSvc = stub
			rec := serveProject(svc.handleProjectFavorite(favorite), http.MethodPut, "", "REGISTERED", "VIEWER", path)
			assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.Equal(t, testUserID, stub.setBy)
			assert.Equal(t, favorite, stub.setTo)
		}
	})

	t.Run("a bad ID is rejected, and a failure is not told", func(t *testing.T) {
		svc := projectService(nil)
		svc.ProjectDataSvc = &favoriteStub{}
		rec := serveProject(svc.handleProjectFavorite(true), http.MethodPut, "", "REGISTERED", "MEMBER",
			map[string]string{"projectId": "nope"})
		assert.Equal(t, http.StatusBadRequest, rec.Code)

		svc.ProjectDataSvc = &favoriteStub{err: assert.AnError}
		rec = serveProject(svc.handleProjectFavorite(true), http.MethodPut, "", "REGISTERED", "MEMBER", path)
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		assert.NotContains(t, rec.Body.String(), assert.AnError.Error())
	})
}

func TestProjectListFavoriteOptions(t *testing.T) {
	serve := func(h func(*Service) http.HandlerFunc, stub *favoriteStub, userType string, query string) {
		svc := projectService(nil)
		svc.ProjectDataSvc = stub
		req := httptest.NewRequest(http.MethodGet, "/"+query, nil)
		req.SetPathValue("teamId", testEntityID)
		req.SetPathValue("userId", testUserID)
		ctx := context.WithValue(req.Context(), contextKeyUserID, testUserID)
		ctx = context.WithValue(ctx, contextKeyUserType, userType)
		h(svc).ServeHTTP(httptest.NewRecorder(), req.WithContext(ctx))
	}

	t.Run("a team's list puts the session user's favorites first, and only them when asked", func(t *testing.T) {
		stub := &favoriteStub{}
		serve((*Service).handleGetTeamProjects, stub, "REGISTERED", "")
		assert.Equal(t, thunderdome.ProjectListOptions{FavoriteOf: testUserID}, stub.listed)
		assert.Equal(t, testUserID, stub.listedFor)

		stub = &favoriteStub{}
		serve((*Service).handleGetTeamProjects, stub, "REGISTERED", "?favorites=true&archived=true")
		assert.Equal(t, thunderdome.ProjectListOptions{
			FavoriteOf: testUserID, FavoritesOnly: true, IncludeArchived: true,
		}, stub.listed)

		stub = &favoriteStub{}
		serve((*Service).handleGetTeamProjects, stub, "REGISTERED", "?favorites=false")
		assert.False(t, stub.listed.FavoritesOnly)
	})

	t.Run("a global admin sees everything but still has their favorites", func(t *testing.T) {
		stub := &favoriteStub{}
		serve((*Service).handleGetTeamProjects, stub, thunderdome.AdminUserType, "?favorites=true")
		assert.Empty(t, stub.listedFor)
		assert.Equal(t, testUserID, stub.listed.FavoriteOf)
		assert.True(t, stub.listed.FavoritesOnly)
	})

	t.Run("a person's own projects take the same", func(t *testing.T) {
		stub := &favoriteStub{}
		serve((*Service).handleGetUserProjects, stub, "REGISTERED", "?favorites=true")
		assert.Equal(t, testUserID, stub.listedFor)
		assert.True(t, stub.listed.FavoritesOnly)
		assert.Equal(t, testUserID, stub.listed.FavoriteOf)
	})
}

func TestProjectFavoriteRoutes(t *testing.T) {
	base := "/api/projects/" + testProjectID + "/favorite"

	for name, tt := range map[string]struct {
		member bool
		role   string
		want   int
	}{
		"member":   {true, "MEMBER", http.StatusOK},
		"viewer":   {true, thunderdome.EntityViewerUserType, http.StatusOK},
		"outsider": {false, "", http.StatusForbidden},
	} {
		handler := New(Service{
			Config:            &Config{FeatureProject: true},
			Logger:            otelzap.New(zap.NewNop()),
			Cookie:            routeCookieStub{},
			AuthDataSvc:       routeAuthStub{},
			AlertDataSvc:      routeAlertStub{},
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
			ProjectDataSvc:    &favoriteStub{member: tt.member, role: tt.role},
			WorkItemDataSvc:   &commentStub{},
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler

		for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
			t.Run(name+" "+method, func(t *testing.T) {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(method, base, strings.NewReader("")))
				assert.Equal(t, tt.want, rec.Code, rec.Body.String())
			})
		}
	}
}
