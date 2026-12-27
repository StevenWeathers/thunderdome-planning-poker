package projectapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/projectlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type roadmapStub struct {
	lock *thunderdome.ShareLock
	RoadmapDataSvc
	err       error
	scope     thunderdome.RoadmapScope
	input     thunderdome.RoadmapInput
	item      thunderdome.RoadmapItemInput
	viewer    thunderdome.ItemViewer
	text      string
	limit     int
	update    thunderdome.RoadmapUpdateInput
	savedView thunderdome.RoadmapSavedViewInput
	order     []string
	projects  [][]string
	events    []string
	recordErr error
	// health is the latest health the roadmap has, when it has one
	health   string
	watching bool
	watchSet []string
}

func (s *roadmapStub) ListRoadmaps(_ context.Context, scope thunderdome.RoadmapScope) ([]*thunderdome.Roadmap, error) {
	s.scope = scope
	return []*thunderdome.Roadmap{}, s.err
}

func (s *roadmapStub) GetRoadmap(_ context.Context, scope thunderdome.RoadmapScope, _ string) (*thunderdome.Roadmap, error) {
	s.scope = scope
	return &thunderdome.Roadmap{}, s.err
}

func (s *roadmapStub) CreateRoadmap(_ context.Context, scope thunderdome.RoadmapScope, _ string,
	input thunderdome.RoadmapInput,
) (*thunderdome.Roadmap, error) {
	s.scope, s.input = scope, input
	return &thunderdome.Roadmap{}, s.err
}

func (s *roadmapStub) UpdateRoadmap(_ context.Context, scope thunderdome.RoadmapScope, _ string,
	input thunderdome.RoadmapInput,
) (*thunderdome.Roadmap, error) {
	s.scope, s.input = scope, input
	return &thunderdome.Roadmap{}, s.err
}

func (s *roadmapStub) DeleteRoadmap(_ context.Context, scope thunderdome.RoadmapScope, _ string) error {
	s.scope = scope
	return s.err
}

func (s *roadmapStub) ListRoadmapItems(_ context.Context, scope thunderdome.RoadmapScope, _ string,
	viewer thunderdome.ItemViewer,
) ([]*thunderdome.RoadmapItem, error) {
	s.scope, s.viewer = scope, viewer
	return []*thunderdome.RoadmapItem{}, s.err
}

func (s *roadmapStub) AddRoadmapItem(_ context.Context, scope thunderdome.RoadmapScope, _ string, _ string,
	viewer thunderdome.ItemViewer, input thunderdome.RoadmapItemInput,
) (*thunderdome.RoadmapItem, error) {
	s.scope, s.viewer, s.item = scope, viewer, input
	return &thunderdome.RoadmapItem{}, s.err
}

func (s *roadmapStub) RemoveRoadmapItem(_ context.Context, scope thunderdome.RoadmapScope, _ string, _ string) error {
	s.scope = scope
	return s.err
}

func TestRoadmapHandlers(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name     string
		handler  func(*Service, string) http.HandlerFunc
		pathName string
		body     string
		userType string
		noOwner  bool
		err      error
		status   int
		check    func(*testing.T, *roadmapStub)
	}{
		{name: "lists a project's roadmaps", handler: (*Service).handleGetRoadmaps, pathName: "projectId",
			status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) {
				assert.Equal(t, thunderdome.RoadmapScope{ProjectID: scopeProjectID}, s.scope)
			}},
		{name: "lists a team's roadmaps", handler: (*Service).handleGetRoadmaps, pathName: "teamId",
			status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) {
				assert.Equal(t, thunderdome.RoadmapScope{TeamID: scopeProjectID}, s.scope)
			}},
		{name: "lists a department's roadmaps", handler: (*Service).handleGetRoadmaps, pathName: "departmentId",
			status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) {
				assert.Equal(t, thunderdome.RoadmapScope{DepartmentID: scopeProjectID}, s.scope)
			}},
		{name: "lists an organization's roadmaps", handler: (*Service).handleGetRoadmaps, pathName: "orgId",
			status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) {
				assert.Equal(t, thunderdome.RoadmapScope{OrganizationID: scopeProjectID}, s.scope)
			}},
		{name: "owner must be an ID", handler: (*Service).handleGetRoadmaps, pathName: "projectId", noOwner: true,
			status: http.StatusBadRequest},
		{name: "creates with tidied values", handler: (*Service).handleRoadmapCreate, pathName: "teamId",
			body: `{"name":"  2027   H1 "}`, status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) { assert.Equal(t, "2027 H1", s.input.Name) }},
		{name: "needs a name", handler: (*Service).handleRoadmapCreate, pathName: "teamId", body: `{"name":" "}`,
			status: http.StatusBadRequest},
		{name: "name taken", handler: (*Service).handleRoadmapUpdate, pathName: "teamId", body: `{"name":"a"}`,
			err: thunderdome.ErrRoadmapExists, status: http.StatusConflict},
		{name: "missing roadmap", handler: (*Service).handleGetRoadmap, pathName: "teamId",
			err: thunderdome.ErrRoadmapNotFound, status: http.StatusNotFound},
		{name: "deletes", handler: (*Service).handleRoadmapDelete, pathName: "projectId", status: http.StatusOK},
		{name: "lists items for the viewer", handler: (*Service).handleGetRoadmapItems, pathName: "orgId",
			status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) {
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "global admins view every project", handler: (*Service).handleGetRoadmapItems, pathName: "orgId",
			userType: thunderdome.AdminUserType, status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) { assert.True(t, s.viewer.IsAdmin) }},
		{name: "adds a work item", handler: (*Service).handleRoadmapItemAdd, pathName: "orgId",
			body: `{"itemId":"` + scopeLookupID + `"}`, status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) {
				assert.Equal(t, thunderdome.RoadmapItemInput{ItemID: scopeLookupID}, s.item)
			}},
		{name: "adds a release", handler: (*Service).handleRoadmapItemAdd, pathName: "orgId",
			body: `{"releaseId":"` + scopeLookupID + `"}`, status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) {
				assert.Equal(t, thunderdome.RoadmapItemInput{ReleaseID: scopeLookupID}, s.item)
			}},
		{name: "item must be an ID", handler: (*Service).handleRoadmapItemAdd, pathName: "orgId",
			body: `{"itemId":"nope"}`, status: http.StatusBadRequest},
		{name: "item not allowed", handler: (*Service).handleRoadmapItemAdd, pathName: "orgId",
			body: `{"itemId":"` + scopeLookupID + `"}`, err: thunderdome.ErrRoadmapItemInvalid,
			status: http.StatusBadRequest},
		{name: "item already on it", handler: (*Service).handleRoadmapItemAdd, pathName: "orgId",
			body: `{"itemId":"` + scopeLookupID + `"}`, err: thunderdome.ErrRoadmapItemExists,
			status: http.StatusConflict},
		{name: "roadmap full", handler: (*Service).handleRoadmapItemAdd, pathName: "orgId",
			body: `{"itemId":"` + scopeLookupID + `"}`, err: thunderdome.ErrRoadmapFull, status: http.StatusConflict},
		{name: "removes an item", handler: (*Service).handleRoadmapItemRemove, pathName: "orgId",
			status: http.StatusOK},
		{name: "missing item", handler: (*Service).handleRoadmapItemRemove, pathName: "orgId",
			err: thunderdome.ErrRoadmapItemNotFound, status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &roadmapStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), RoadmapDataSvc: stub}
			userType := tt.userType
			if userType == "" {
				userType = thunderdome.RegisteredUserType
			}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, userType)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(tt.body))
			if !tt.noOwner {
				req.SetPathValue(tt.pathName, scopeProjectID)
			}
			req.SetPathValue("roadmapId", scopeLookupID)
			req.SetPathValue("roadmapItemId", scopeLookupID)
			rec := httptest.NewRecorder()

			tt.handler(s, tt.pathName)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}

func (s *roadmapStub) ListRoadmapCandidates(_ context.Context, scope thunderdome.RoadmapScope, _ string,
	viewer thunderdome.ItemViewer, text string, limit int,
) ([]*thunderdome.RoadmapItem, error) {
	s.scope, s.viewer, s.text, s.limit = scope, viewer, text, limit
	return []*thunderdome.RoadmapItem{}, s.err
}

func TestRoadmapCandidates(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name   string
		query  string
		err    error
		status int
		text   string
	}{
		{name: "lists with the text trimmed", query: "?q=%20Login%20", status: http.StatusOK, text: "Login"},
		{name: "lists without text", status: http.StatusOK},
		{name: "text too long", query: "?q=" + strings.Repeat("a", roadmapCandidateTextMaxLength+1),
			status: http.StatusBadRequest},
		{name: "missing roadmap", err: thunderdome.ErrRoadmapNotFound, status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &roadmapStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), RoadmapDataSvc: stub}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/"+tt.query, nil)
			req.SetPathValue("orgId", scopeProjectID)
			req.SetPathValue("roadmapId", scopeLookupID)
			rec := httptest.NewRecorder()

			s.handleGetRoadmapCandidates("orgId")(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.status == http.StatusOK {
				assert.Equal(t, tt.text, stub.text)
				assert.Equal(t, thunderdome.RoadmapCandidatesLimit, stub.limit)
				assert.Equal(t, thunderdome.RoadmapScope{OrganizationID: scopeProjectID}, stub.scope)
			}
		})
	}
}

func (s *roadmapStub) CreateRoadmapUpdate(_ context.Context, scope thunderdome.RoadmapScope, _ string, _ thunderdome.ItemViewer,
	input thunderdome.RoadmapUpdateInput,
) (*thunderdome.RoadmapUpdate, error) {
	s.scope, s.update = scope, input
	return &thunderdome.RoadmapUpdate{}, s.err
}

func (s *roadmapStub) ListRoadmapUpdates(_ context.Context, _ thunderdome.RoadmapScope, _ string, _ thunderdome.ItemViewer,
) ([]*thunderdome.RoadmapUpdate, error) {
	if s.health == "" {
		return []*thunderdome.RoadmapUpdate{}, s.err
	}

	return []*thunderdome.RoadmapUpdate{{Health: s.health}}, s.err
}

func TestRoadmapUpdatePost(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name   string
		body   string
		err    error
		status int
		want   thunderdome.RoadmapUpdateInput
	}{
		{name: "posts the update", body: `{"health":" at_risk ","body":" slipping "}`, status: http.StatusOK,
			want: thunderdome.RoadmapUpdateInput{Health: "at_risk", Body: "slipping"}},
		{name: "health is needed", body: `{"body":"x"}`, status: http.StatusBadRequest},
		{name: "health must be known", body: `{"health":"fine"}`, status: http.StatusBadRequest},
		{name: "missing roadmap", body: `{"health":"on_track"}`, err: thunderdome.ErrRoadmapNotFound,
			status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &roadmapStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), RoadmapDataSvc: stub,
				NotificationDataSvc: &notificationStub{}}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("teamId", scopeProjectID)
			req.SetPathValue("roadmapId", scopeLookupID)
			rec := httptest.NewRecorder()

			s.handleRoadmapUpdatePost("teamId")(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.status == http.StatusOK {
				assert.Equal(t, tt.want, stub.update)
				assert.Equal(t, thunderdome.RoadmapScope{TeamID: scopeProjectID}, stub.scope)
			}
		})
	}
}

func TestRoadmapUpdatePostNotifies(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name   string
		before string
		health string
		admins bool
	}{
		{name: "a first update that is worrying", health: "at_risk", admins: true},
		{name: "a first update saying all is well is no news to admins", health: "on_track"},
		{name: "a change of health", before: "on_track", health: "off_track", admins: true},
		{name: "the same health again is still news to followers", before: "at_risk", health: "at_risk"},
		{name: "back on track", before: "at_risk", health: "on_track", admins: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notes := &notificationStub{}
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()),
				RoadmapDataSvc: &roadmapStub{health: tt.before}, NotificationDataSvc: notes}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/",
				strings.NewReader(`{"health":"`+tt.health+`"}`))
			req.SetPathValue("teamId", scopeProjectID)
			req.SetPathValue("roadmapId", scopeLookupID)
			rec := httptest.NewRecorder()

			s.handleRoadmapUpdatePost("teamId")(rec, req)

			assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.Equal(t, "roadmap", notes.action)
			assert.Equal(t, ownerUserID, notes.userID)
			assert.Equal(t, []string{scopeLookupID, tt.health, strconv.FormatBool(tt.admins)}, notes.ids)
		})
	}
}

func TestRoadmapWatch(t *testing.T) {
	validate = validator.New()

	t.Run("says whether the session user follows the roadmap", func(t *testing.T) {
		stub := &roadmapStub{watching: true}
		s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), RoadmapDataSvc: stub}
		ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
		req.SetPathValue("teamId", scopeProjectID)
		req.SetPathValue("roadmapId", scopeLookupID)
		rec := httptest.NewRecorder()

		s.handleGetRoadmapWatch("teamId")(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"watching":true`)
		assert.Equal(t, thunderdome.RoadmapScope{TeamID: scopeProjectID}, stub.scope)
	})

	for _, watching := range []bool{true, false} {
		t.Run(fmt.Sprintf("sets watching to %v", watching), func(t *testing.T) {
			stub := &roadmapStub{}
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), RoadmapDataSvc: stub}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			req := httptest.NewRequestWithContext(ctx, http.MethodPut, "/", nil)
			req.SetPathValue("teamId", scopeProjectID)
			req.SetPathValue("roadmapId", scopeLookupID)
			rec := httptest.NewRecorder()

			s.handleRoadmapWatch("teamId", watching)(rec, req)

			assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.Equal(t, []string{fmt.Sprintf("%s:%v", ownerUserID, watching)}, stub.watchSet)
		})
	}

	t.Run("a missing roadmap is not found", func(t *testing.T) {
		stub := &roadmapStub{err: thunderdome.ErrRoadmapNotFound}
		s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), RoadmapDataSvc: stub}
		req := httptest.NewRequestWithContext(context.Background(), http.MethodPut, "/", nil)
		req.SetPathValue("teamId", scopeProjectID)
		req.SetPathValue("roadmapId", scopeLookupID)
		rec := httptest.NewRecorder()

		s.handleRoadmapWatch("teamId", true)(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func (s *roadmapStub) IsRoadmapWatched(_ context.Context, scope thunderdome.RoadmapScope, _ string, _ string,
) (bool, error) {
	s.scope = scope
	return s.watching, s.err
}

func (s *roadmapStub) SetRoadmapWatch(_ context.Context, _ thunderdome.RoadmapScope, _ string, userID string,
	watching bool,
) error {
	s.watchSet = append(s.watchSet, fmt.Sprintf("%s:%v", userID, watching))
	return s.err
}

func (s *roadmapStub) GetRoadmapShare(_ context.Context, scope thunderdome.RoadmapScope, _ string,
) (string, *thunderdome.ShareLock, error) {
	s.scope = scope
	return "token", s.lock, s.err
}

func (s *roadmapStub) CreateRoadmapShare(_ context.Context, scope thunderdome.RoadmapScope, _ string) (string, error) {
	s.scope = scope
	return "new-token", s.err
}

func (s *roadmapStub) DeleteRoadmapShare(_ context.Context, scope thunderdome.RoadmapScope, _ string) error {
	s.scope = scope
	return s.err
}

func (s *roadmapStub) GetSharedRoadmap(_ context.Context, token string) (*thunderdome.SharedRoadmap, error) {
	s.text = token
	return &thunderdome.SharedRoadmap{Name: "Plan", Items: []*thunderdome.RoadmapItem{}}, s.err
}

func TestRoadmapShare(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		err     error
		lock    *thunderdome.ShareLock
		status  int
		body    string
	}{
		{name: "gets the token", handler: func(s *Service) http.HandlerFunc { return s.handleGetRoadmapShare("projectId") },
			status: http.StatusOK, body: `"token":"token"`},
		{name: "shares", handler: func(s *Service) http.HandlerFunc { return s.handleRoadmapShareCreate("projectId") },
			status: http.StatusOK, body: `"token":"new-token"`},
		{name: "stops sharing", handler: func(s *Service) http.HandlerFunc { return s.handleRoadmapShareDelete("projectId") },
			status: http.StatusOK},
		{name: "missing roadmap", handler: func(s *Service) http.HandlerFunc { return s.handleRoadmapShareCreate("projectId") },
			err: thunderdome.ErrRoadmapNotFound, status: http.StatusNotFound},
		{name: "shows an admin's lock", handler: func(s *Service) http.HandlerFunc { return s.handleGetRoadmapShare("projectId") },
			lock: &thunderdome.ShareLock{Reason: "leak"}, status: http.StatusOK, body: `"locked":true,"lockReason":"leak"`},
		{name: "refuses to share while locked", handler: func(s *Service) http.HandlerFunc { return s.handleRoadmapShareCreate("projectId") },
			err: thunderdome.ErrPublicLinkLocked, status: http.StatusForbidden, body: "PUBLIC_LINK_LOCKED"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &roadmapStub{err: tt.err, lock: tt.lock}
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), RoadmapDataSvc: stub}
			req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", nil)
			req.SetPathValue("projectId", scopeProjectID)
			req.SetPathValue("roadmapId", scopeLookupID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), tt.body)
			if tt.status == http.StatusOK {
				assert.Equal(t, thunderdome.RoadmapScope{ProjectID: scopeProjectID}, stub.scope)
			}
		})
	}
}

func TestGetSharedRoadmap(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
	}{
		{name: "gives the roadmap without signing in", status: http.StatusOK},
		{name: "unknown token", err: thunderdome.ErrRoadmapNotFound, status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &roadmapStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), RoadmapDataSvc: stub}
			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
			req.SetPathValue("token", "abc")
			rec := httptest.NewRecorder()

			s.handleGetSharedRoadmap()(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, "abc", stub.text)
			if tt.status == http.StatusOK {
				assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			}
		})
	}
}

func (s *roadmapStub) ListRoadmapViews(_ context.Context, scope thunderdome.RoadmapScope, _ string, userID string,
) ([]*thunderdome.RoadmapSavedView, error) {
	s.scope, s.text = scope, userID
	return []*thunderdome.RoadmapSavedView{}, s.err
}

func (s *roadmapStub) CreateRoadmapView(_ context.Context, scope thunderdome.RoadmapScope, _ string, userID string,
	input thunderdome.RoadmapSavedViewInput,
) (*thunderdome.RoadmapSavedView, error) {
	s.scope, s.text, s.savedView = scope, userID, input
	return &thunderdome.RoadmapSavedView{}, s.err
}

func (s *roadmapStub) DeleteRoadmapView(_ context.Context, scope thunderdome.RoadmapScope, _ string, userID string,
	_ string,
) error {
	s.scope, s.text = scope, userID
	return s.err
}

func TestRoadmapViews(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		method  string
		body    string
		err     error
		status  int
		want    thunderdome.RoadmapSavedViewInput
	}{
		{name: "lists the person's views", handler: func(s *Service) http.HandlerFunc { return s.handleGetRoadmapViews("teamId") },
			method: http.MethodGet, status: http.StatusOK},
		{name: "saves a view", handler: func(s *Service) http.HandlerFunc { return s.handleRoadmapViewCreate("teamId") },
			method: http.MethodPost, body: `{"name":" Late ","settings":{"status":"done","q":""}}`, status: http.StatusOK,
			want: thunderdome.RoadmapSavedViewInput{Name: "Late", Settings: map[string]string{"status": "done"}}},
		{name: "refuses an empty view", handler: func(s *Service) http.HandlerFunc { return s.handleRoadmapViewCreate("teamId") },
			method: http.MethodPost, body: `{"name":"x","settings":{}}`, status: http.StatusBadRequest},
		{name: "name taken", handler: func(s *Service) http.HandlerFunc { return s.handleRoadmapViewCreate("teamId") },
			method: http.MethodPost, body: `{"name":"x","settings":{"q":"a"}}`, err: thunderdome.ErrRoadmapViewExists,
			status: http.StatusConflict},
		{name: "removes a view", handler: func(s *Service) http.HandlerFunc { return s.handleRoadmapViewDelete("teamId") },
			method: http.MethodDelete, status: http.StatusOK},
		{name: "missing view", handler: func(s *Service) http.HandlerFunc { return s.handleRoadmapViewDelete("teamId") },
			method: http.MethodDelete, err: thunderdome.ErrRoadmapViewNotFound, status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &roadmapStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), RoadmapDataSvc: stub}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			req := httptest.NewRequestWithContext(ctx, tt.method, "/", strings.NewReader(tt.body))
			req.SetPathValue("teamId", scopeProjectID)
			req.SetPathValue("roadmapId", scopeLookupID)
			req.SetPathValue("viewId", scopeLookupID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.status == http.StatusOK {
				assert.Equal(t, ownerUserID, stub.text)
				assert.Equal(t, thunderdome.RoadmapScope{TeamID: scopeProjectID}, stub.scope)
				if tt.body != "" {
					assert.Equal(t, tt.want, stub.savedView)
				}
			}
		})
	}
}

func (s *roadmapStub) ReorderRoadmapItems(_ context.Context, scope thunderdome.RoadmapScope, _ string, ids []string,
) error {
	s.scope, s.order = scope, ids
	return s.err
}

func (s *roadmapStub) RecordRoadmapEvent(_ context.Context, _ string, _ string, kind string, subject string) error {
	s.events = append(s.events, kind+":"+subject)
	return s.recordErr
}

func (s *roadmapStub) ListRoadmapEvents(_ context.Context, scope thunderdome.RoadmapScope, _ string,
) ([]*thunderdome.RoadmapEvent, error) {
	s.scope = scope
	return []*thunderdome.RoadmapEvent{{Kind: thunderdome.RoadmapEventReordered}}, s.err
}

func (s *roadmapStub) ListRoadmapProjectIDs(_ context.Context, _ string) ([]string, error) {
	if len(s.projects) == 0 {
		return []string{}, nil
	}
	ids := s.projects[0]
	if len(s.projects) > 1 {
		s.projects = s.projects[1:]
	}

	return ids, nil
}

func TestRoadmapItemsReorder(t *testing.T) {
	validate = validator.New()
	first, second := "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"

	tests := []struct {
		name   string
		body   string
		err    error
		status int
		want   []string
	}{
		{name: "puts them in order", body: `{"ids":["` + second + `","` + first + `"]}`, status: http.StatusOK,
			want: []string{second, first}},
		{name: "needs IDs", body: `{}`, status: http.StatusBadRequest},
		{name: "IDs must be IDs", body: `{"ids":["nope"]}`, status: http.StatusBadRequest},
		{name: "not all of what is on it", body: `{"ids":["` + first + `"]}`, err: thunderdome.ErrRoadmapItemInvalid,
			status: http.StatusBadRequest},
		{name: "missing roadmap", body: `{"ids":["` + first + `"]}`, err: thunderdome.ErrRoadmapNotFound,
			status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &roadmapStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), RoadmapDataSvc: stub}
			req := httptest.NewRequestWithContext(context.Background(), http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("orgId", scopeProjectID)
			req.SetPathValue("roadmapId", scopeLookupID)
			rec := httptest.NewRecorder()

			s.handleRoadmapItemsReorder("orgId")(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.status == http.StatusOK {
				assert.Equal(t, tt.want, stub.order)
				assert.Equal(t, []string{"reordered:"}, stub.events)
				assert.Equal(t, thunderdome.RoadmapScope{OrganizationID: scopeProjectID}, stub.scope)
			} else {
				assert.Empty(t, stub.events)
			}
		})
	}
}

func TestRoadmapEvents(t *testing.T) {
	validate = validator.New()

	t.Run("lists the history of the roadmap", func(t *testing.T) {
		stub := &roadmapStub{}
		s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), RoadmapDataSvc: stub}
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
		req.SetPathValue("orgId", scopeProjectID)
		req.SetPathValue("roadmapId", scopeLookupID)
		rec := httptest.NewRecorder()

		s.handleGetRoadmapEvents("orgId")(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Body.String(), thunderdome.RoadmapEventReordered)
		assert.Equal(t, thunderdome.RoadmapScope{OrganizationID: scopeProjectID}, stub.scope)
	})

	t.Run("a history that can't be kept doesn't fail the change", func(t *testing.T) {
		stub := &roadmapStub{recordErr: errors.New("down")}
		s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), RoadmapDataSvc: stub}
		first := "11111111-1111-4111-8111-111111111111"
		req := httptest.NewRequestWithContext(context.Background(), http.MethodPut, "/",
			strings.NewReader(`{"ids":["`+first+`"]}`))
		req.SetPathValue("orgId", scopeProjectID)
		req.SetPathValue("roadmapId", scopeLookupID)
		rec := httptest.NewRecorder()

		s.handleRoadmapItemsReorder("orgId")(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	})
}

type liveEvents struct {
	published map[string]projectlive.Change
}

func (l *liveEvents) Publish(projectID string, _ string, change projectlive.Change) {
	l.published[projectID] = change
}

func TestAnnounceRoadmapChange(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		projects [][]string
		want     []string
	}{
		{name: "tells the projects it had and has", status: http.StatusOK,
			projects: [][]string{{"p1", "p2"}, {"p2", "p3"}}, want: []string{"p1", "p2", "p3"}},
		{name: "says nothing of a failed change", status: http.StatusBadRequest,
			projects: [][]string{{"p1"}, {"p1"}}, want: []string{}},
		{name: "has no one to tell", status: http.StatusOK, want: []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			live := &liveEvents{published: map[string]projectlive.Change{}}
			stub := &roadmapStub{projects: tt.projects}
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), RoadmapDataSvc: stub, Live: live}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil)
			req.SetPathValue("roadmapId", scopeLookupID)
			rec := httptest.NewRecorder()

			s.announceRoadmapChange(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(tt.status) })(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			got := make([]string, 0, len(live.published))
			for id, change := range live.published {
				got = append(got, id)
				assert.Equal(t, roadmapLiveSection, change.Section)
			}
			assert.ElementsMatch(t, tt.want, got)
		})
	}
}
