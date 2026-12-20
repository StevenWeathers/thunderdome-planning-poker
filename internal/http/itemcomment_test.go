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

type commentStub struct {
	WorkItemDataSvc
	err        error
	userID     string
	parentID   string
	content    string
	isAdmin    bool
	commentID  string
	reaction   string
	reactionID string
}

func (s *commentStub) ListItemComments(context.Context, string, string) ([]*thunderdome.ItemComment, error) {
	return []*thunderdome.ItemComment{}, s.err
}

func (s *commentStub) CreateItemComment(_ context.Context, _ string, _ string, userID string, parentID string,
	content string,
) (*thunderdome.ItemComment, error) {
	s.userID, s.parentID, s.content = userID, parentID, content
	return &thunderdome.ItemComment{}, s.err
}

func (s *commentStub) UpdateItemComment(_ context.Context, _ string, _ string, _ string, userID string,
	content string,
) (*thunderdome.ItemComment, error) {
	s.userID, s.content = userID, content
	return &thunderdome.ItemComment{}, s.err
}

func (s *commentStub) DeleteItemComment(_ context.Context, _ string, _ string, _ string, userID string,
	isAdmin bool,
) error {
	s.userID, s.isAdmin = userID, isAdmin
	return s.err
}

func TestItemCommentRoutes(t *testing.T) {
	base := "/api/projects/" + scopeProjectID + "/items/" + scopeItemID + "/comments"
	routes := []struct{ method, path string }{
		{http.MethodGet, base},
		{http.MethodPost, base},
		{http.MethodPut, base + "/" + scopeLookupID},
		{http.MethodDelete, base + "/" + scopeLookupID},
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
				WorkItemDataSvc: &commentStub{},
			},
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler

		want := http.StatusOK
		if !member {
			want = http.StatusForbidden
		}
		for _, route := range routes {
			t.Run(name+" "+route.method+" "+route.path, func(t *testing.T) {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(route.method, route.path, strings.NewReader(`{"content":"a"}`)))
				assert.Equal(t, want, rec.Code, rec.Body.String())
			})
		}
	}
}

func (s *commentStub) ReactToItemComment(_ context.Context, _ string, _ string, commentID string, userID string,
	reaction string,
) error {
	s.userID, s.commentID, s.reaction = userID, commentID, reaction
	return s.err
}

func (s *commentStub) RemoveItemCommentReaction(_ context.Context, _ string, _ string, commentID string,
	userID string, reactionID string,
) error {
	s.userID, s.commentID, s.reactionID = userID, commentID, reactionID
	return s.err
}

type reactionViewerProjectStub struct{ routeProjectStub }

func (reactionViewerProjectStub) IsUserProjectMember(context.Context, string, string) (bool, string, error) {
	return true, thunderdome.EntityViewerUserType, nil
}

func TestItemCommentReactionRoutes(t *testing.T) {
	base := "/api/projects/" + scopeProjectID + "/items/" + scopeItemID + "/comments/" + scopeLookupID + "/reactions"
	routes := []struct{ method, path, body string }{
		{http.MethodPost, base, `{"reaction":"👍"}`},
		{http.MethodDelete, base + "/" + scopeItemID, ""},
	}

	for name, tt := range map[string]struct {
		projects ProjectDataSvc
		want     int
	}{
		"member":   {routeProjectStub{member: true}, http.StatusOK},
		"viewer":   {reactionViewerProjectStub{}, http.StatusForbidden},
		"outsider": {routeProjectStub{member: false}, http.StatusForbidden},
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
				ProjectDataSvc:  tt.projects,
				WorkItemDataSvc: &commentStub{},
			},
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler

		for _, route := range routes {
			t.Run(name+" "+route.method, func(t *testing.T) {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(route.method, route.path, strings.NewReader(route.body)))
				assert.Equal(t, tt.want, rec.Code, rec.Body.String())
			})
		}
	}
}
