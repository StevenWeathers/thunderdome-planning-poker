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
				ProjectDataSvc:  &favoriteStub{member: tt.member, role: tt.role},
				WorkItemDataSvc: &commentStub{},
			},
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
