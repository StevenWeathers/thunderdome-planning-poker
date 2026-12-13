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

func TestItemCommentHandlers(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		body    string
		role    string
		err     error
		status  int
		check   func(*testing.T, *commentStub)
	}{
		{name: "replies as the session user", handler: (*Service).handleItemCommentCreate,
			body: `{"content":"<p>a</p>","parentId":"` + scopeLookupID + `"}`, status: http.StatusOK,
			check: func(t *testing.T, s *commentStub) {
				assert.Equal(t, ownerUserID, s.userID)
				assert.Equal(t, scopeLookupID, s.parentID)
				assert.Equal(t, "<p>a</p>", s.content)
			}},
		{name: "needs content", handler: (*Service).handleItemCommentCreate, body: `{}`,
			status: http.StatusBadRequest},
		{name: "parent must be an id", handler: (*Service).handleItemCommentCreate,
			body: `{"content":"a","parentId":"x"}`, status: http.StatusBadRequest},
		{name: "reply to a reply", handler: (*Service).handleItemCommentCreate, body: `{"content":"a"}`,
			err: thunderdome.ErrCommentReplyInvalid, status: http.StatusBadRequest},
		{name: "nothing said", handler: (*Service).handleItemCommentUpdate, body: `{"content":"<p></p>"}`,
			err: thunderdome.ErrCommentEmpty, status: http.StatusBadRequest},
		{name: "someone else's comment", handler: (*Service).handleItemCommentUpdate, body: `{"content":"a"}`,
			err: thunderdome.ErrCommentForbidden, status: http.StatusForbidden},
		{name: "member deletes as themselves", handler: (*Service).handleItemCommentDelete, role: "MEMBER",
			status: http.StatusOK,
			check:  func(t *testing.T, s *commentStub) { assert.False(t, s.isAdmin) }},
		{name: "project admin deletes any", handler: (*Service).handleItemCommentDelete, role: "ADMIN",
			status: http.StatusOK,
			check:  func(t *testing.T, s *commentStub) { assert.True(t, s.isAdmin) }},
		{name: "missing comment", handler: (*Service).handleItemCommentDelete, err: thunderdome.ErrCommentNotFound,
			status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &commentStub{err: tt.err}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			ctx := context.WithValue(context.Background(), contextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, contextKeyUserType, thunderdome.RegisteredUserType)
			ctx = context.WithValue(ctx, contextKeyUserProjectRole, tt.role)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", scopeProjectID)
			req.SetPathValue("itemId", scopeItemID)
			req.SetPathValue("commentId", scopeLookupID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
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
			Config:            &Config{FeatureProject: true},
			Logger:            otelzap.New(zap.NewNop()),
			Cookie:            routeCookieStub{},
			AuthDataSvc:       routeAuthStub{},
			AlertDataSvc:      routeAlertStub{},
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
			ProjectDataSvc:    routeProjectStub{member: member},
			WorkItemDataSvc:   &commentStub{},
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

func TestItemCommentReactionHandlers(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		body    string
		reactID string
		err     error
		status  int
		check   func(*testing.T, *commentStub)
	}{
		{name: "reacts as the session user", handler: (*Service).handleItemCommentReactionAdd,
			body: `{"reaction":" 👍 "}`, status: http.StatusOK,
			check: func(t *testing.T, s *commentStub) {
				assert.Equal(t, ownerUserID, s.userID)
				assert.Equal(t, scopeLookupID, s.commentID)
				assert.Equal(t, "👍", s.reaction)
			}},
		{name: "needs a reaction", handler: (*Service).handleItemCommentReactionAdd, body: `{}`,
			status: http.StatusBadRequest},
		{name: "a reaction of only spaces is none", handler: (*Service).handleItemCommentReactionAdd,
			body: `{"reaction":"   "}`, status: http.StatusBadRequest},
		{name: "reaction too long", handler: (*Service).handleItemCommentReactionAdd, body: `{"reaction":"a"}`,
			err: thunderdome.ErrCommentReactionInvalid, status: http.StatusBadRequest},
		{name: "missing comment", handler: (*Service).handleItemCommentReactionAdd, body: `{"reaction":"a"}`,
			err: thunderdome.ErrCommentNotFound, status: http.StatusNotFound},
		{name: "archived item", handler: (*Service).handleItemCommentReactionAdd, body: `{"reaction":"a"}`,
			err: thunderdome.ErrItemArchived, status: http.StatusConflict},
		{name: "takes back their own", handler: (*Service).handleItemCommentReactionDelete,
			reactID: scopeItemID, status: http.StatusOK,
			check: func(t *testing.T, s *commentStub) {
				assert.Equal(t, ownerUserID, s.userID)
				assert.Equal(t, scopeItemID, s.reactionID)
			}},
		{name: "reaction must be an id", handler: (*Service).handleItemCommentReactionDelete, reactID: "x",
			status: http.StatusBadRequest},
		{name: "not their reaction", handler: (*Service).handleItemCommentReactionDelete, reactID: scopeItemID,
			err: thunderdome.ErrCommentReactionNotFound, status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &commentStub{err: tt.err}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			ctx := context.WithValue(context.Background(), contextKeyUserID, ownerUserID)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", scopeProjectID)
			req.SetPathValue("itemId", scopeItemID)
			req.SetPathValue("commentId", scopeLookupID)
			req.SetPathValue("reactionId", tt.reactID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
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
			Config:            &Config{FeatureProject: true},
			Logger:            otelzap.New(zap.NewNop()),
			Cookie:            routeCookieStub{},
			AuthDataSvc:       routeAuthStub{},
			AlertDataSvc:      routeAlertStub{},
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
			ProjectDataSvc:    tt.projects,
			WorkItemDataSvc:   &commentStub{},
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
