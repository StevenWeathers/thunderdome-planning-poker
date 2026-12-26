package sketchboardapi

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	ownerID = "6f1f3d3e-0000-4000-8000-000000000001"
	boardID = "6f1f3d3e-0000-4000-8000-000000000002"
)

type stubData struct {
	SketchboardDataSvc
	board   thunderdome.Sketchboard
	deleted bool
	scope   thunderdome.SketchboardScope
}

func (s *stubData) GetSketchboard(_ context.Context, scope thunderdome.SketchboardScope, _ string, _ int) (*thunderdome.Sketchboard, error) {
	s.scope = scope
	board := s.board
	return &board, nil
}

func (s *stubData) DeleteSketchboard(context.Context, thunderdome.SketchboardScope, string) error {
	s.deleted = true
	return nil
}

func (s *stubData) SaveSketchboardElements(context.Context, thunderdome.SketchboardScope, string, string, thunderdome.SketchboardChange) (int, error) {
	return 0, thunderdome.ErrSketchboardFull
}

func request(method string, body string, values map[any]any) *http.Request {
	r := httptest.NewRequest(method, "/", strings.NewReader(body))
	r.SetPathValue("teamId", ownerID)
	r.SetPathValue("orgId", ownerID)
	r.SetPathValue("sketchboardId", boardID)
	ctx := r.Context()
	for key, value := range values {
		ctx = context.WithValue(ctx, key, value)
	}

	return r.WithContext(ctx)
}

func TestDeleteIsForTheCreatorAndOwnerAdmins(t *testing.T) {
	admin, member := thunderdome.AdminUserType, "MEMBER"
	teamRoles := func(team, org *string) *thunderdome.UserTeamRoleInfo {
		return &thunderdome.UserTeamRoleInfo{TeamRole: team, OrganizationRole: org}
	}
	tests := []struct {
		name   string
		path   string
		values map[any]any
		status int
	}{
		{"its creator", "teamId", map[any]any{web.ContextKeyUserID: "creator", web.ContextKeyUserTeamRoles: teamRoles(&member, nil)}, http.StatusOK},
		{"another member", "teamId", map[any]any{web.ContextKeyUserID: "other", web.ContextKeyUserTeamRoles: teamRoles(&member, &member)}, http.StatusForbidden},
		{"a team admin", "teamId", map[any]any{web.ContextKeyUserID: "other", web.ContextKeyUserTeamRoles: teamRoles(&admin, nil)}, http.StatusOK},
		{"an admin of the organization above the team", "teamId", map[any]any{web.ContextKeyUserID: "other", web.ContextKeyUserTeamRoles: teamRoles(nil, &admin)}, http.StatusOK},
		{"an organization member", "orgId", map[any]any{web.ContextKeyUserID: "other", web.ContextKeyOrgRole: member}, http.StatusForbidden},
		{"an organization admin", "orgId", map[any]any{web.ContextKeyUserID: "other", web.ContextKeyOrgRole: admin}, http.StatusOK},
		{"an application admin", "orgId", map[any]any{web.ContextKeyUserID: "other", web.ContextKeyUserType: admin}, http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &stubData{board: thunderdome.Sketchboard{ID: boardID, CreatedBy: "creator"}}
			s := &Service{Logger: otelzap.New(zap.NewNop()), SketchboardDataSvc: data}
			w := httptest.NewRecorder()

			s.handleDelete(tt.path)(w, request(http.MethodDelete, "", tt.values))

			assert.Equal(t, tt.status, w.Code)
			assert.Equal(t, tt.status == http.StatusOK, data.deleted)
		})
	}
}

func TestSaveElements(t *testing.T) {
	element := `{"id":"a1","type":"rect","x":0,"y":0,"w":1,"h":1,"angle":0,"z":1,"style":"clean"}`
	tests := []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{"not JSON", "{", http.StatusBadRequest, ""},
		{"nothing to change", "{}", http.StatusBadRequest, "SKETCHBOARD_INVALID"},
		{"a full board", `{"upsert":[` + element + `]}`, http.StatusConflict, "SKETCHBOARD_FULL"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{Logger: otelzap.New(zap.NewNop()), SketchboardDataSvc: &stubData{}}
			w := httptest.NewRecorder()

			s.handleSaveElements("orgId")(w, request(http.MethodPatch, tt.body, nil))

			assert.Equal(t, tt.status, w.Code)
			assert.Contains(t, w.Body.String(), tt.code)
		})
	}
}

type stubLive struct {
	background string
	Live
	held    []string
	changed *thunderdome.SketchboardChange
}

func (l *stubLive) Held(string, string, []string) []string { return l.held }

func (l *stubLive) Changed(_ string, _ int, change thunderdome.SketchboardChange) {
	l.changed = &change
}

type savingData struct{ stubData }

func (s *savingData) SaveSketchboardElements(context.Context, thunderdome.SketchboardScope, string, string, thunderdome.SketchboardChange) (int, error) {
	return 8, nil
}

func TestSaveLeavesWhatOthersAreChanging(t *testing.T) {
	element := func(id string) string {
		return `{"id":"` + id + `","type":"rect","x":0,"y":0,"w":1,"h":1,"angle":0,"z":1,"style":"clean"}`
	}
	save := func(held []string, body string) (*stubLive, string) {
		live := &stubLive{held: held}
		data := &savingData{stubData{board: thunderdome.Sketchboard{Revision: 7}}}
		s := &Service{Logger: otelzap.New(zap.NewNop()), SketchboardDataSvc: data, Live: live}
		w := httptest.NewRecorder()
		s.handleSaveElements("orgId")(w, request(http.MethodPatch, body, nil))
		assert.Equal(t, http.StatusOK, w.Code)

		return live, w.Body.String()
	}

	live, response := save([]string{"a1"}, `{"upsert":[`+element("a1")+`,`+element("b2")+`],"clientId":"tab"}`)
	assert.Contains(t, response, `"refused":["a1"]`)
	assert.Contains(t, response, `"revision":8`)
	assert.Len(t, live.changed.Upsert, 1)
	assert.Equal(t, "tab", live.changed.ClientID)

	// with nothing left to save the board stays as it was, and no one is told anything
	live, response = save([]string{"a1"}, `{"remove":["a1"]}`)
	assert.Contains(t, response, `"revision":7`)
	assert.Nil(t, live.changed)
}

func (s *savingData) SetSketchboardBackground(context.Context, thunderdome.SketchboardScope, string, string, string) (int, error) {
	return 7, nil
}

func (l *stubLive) Recolored(_ string, _ int, background string, _ string) { l.background = background }

func TestBackground(t *testing.T) {
	for _, tt := range []struct {
		name, body string
		status     int
	}{
		{"a color", `{"background":"blue","clientId":"a"}`, http.StatusOK},
		{"the usual one", `{"background":""}`, http.StatusOK},
		{"not a color", `{"background":"url(x)"}`, http.StatusBadRequest},
	} {
		t.Run(tt.name, func(t *testing.T) {
			live := &stubLive{background: "untold"}
			s := &Service{SketchboardDataSvc: &savingData{}, Live: live, Logger: otelzap.New(zap.NewNop())}
			w := httptest.NewRecorder()

			s.handleBackground("teamId")(w, request(http.MethodPut, tt.body, map[any]any{
				"teamId": "8e2d8a0e-5d0f-4d2f-9c58-1a1d2b7a0001", "sketchboardId": "8e2d8a0e-5d0f-4d2f-9c58-1a1d2b7a0002",
			}))

			assert.Equal(t, tt.status, w.Code)
			assert.Equal(t, tt.status == http.StatusOK, live.background != "untold")
		})
	}
}

func TestIsElementsSave(t *testing.T) {
	assert.True(t, IsElementsSave(httptest.NewRequest(http.MethodPatch, "/app/api/teams/1/sketchboards/2/elements", nil), "/app"))
	assert.False(t, IsElementsSave(httptest.NewRequest(http.MethodPost, "/api/teams/1/sketchboards", nil), ""))
}

type stubImages struct {
	added []string
	err   error
}

func (s *stubImages) Add(_ context.Context, scope thunderdome.SketchboardScope, orgID string, userID string,
	image thunderdome.ProjectImage,
) (string, error) {
	s.added = append(s.added, scope.TeamID, orgID, userID, image.ContentType)
	return "image-id", s.err
}

func (s *stubImages) Get(context.Context, thunderdome.SketchboardScope, string) (*thunderdome.ProjectImage, error) {
	return &thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("png")}, s.err
}

func TestImages(t *testing.T) {
	var pixels bytes.Buffer
	require.NoError(t, png.Encode(&pixels, image.NewRGBA(image.Rect(0, 0, 2, 2))))

	tests := []struct {
		name   string
		kind   string
		body   string
		err    error
		status int
	}{
		{"a picture", "image/png", pixels.String(), nil, http.StatusOK},
		{"not a picture", "image/png", "<svg/>", nil, http.StatusBadRequest},
		{"claiming to be something else", "text/plain", pixels.String(), nil, http.StatusBadRequest},
		{"no room left", "image/png", pixels.String(), thunderdome.ErrImageQuotaReached, http.StatusConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			images := &stubImages{err: tt.err}
			s := &Service{Logger: otelzap.New(zap.NewNop()), SketchboardDataSvc: &stubData{}, Images: images}
			w := httptest.NewRecorder()
			r := request(http.MethodPost, tt.body, map[any]any{web.ContextKeyUserID: "me"})
			r.Header.Set("Content-Type", tt.kind)

			s.handleImageUpload("teamId")(w, r)

			assert.Equal(t, tt.status, w.Code)
			if tt.status == http.StatusOK {
				assert.Equal(t, []string{ownerID, ownerID, "me", "image/png"}, images.added)
				assert.Contains(t, w.Body.String(), "image-id")
			}
		})
	}
}

func TestImageRequestPaths(t *testing.T) {
	for path, want := range map[string]bool{
		"/api/teams/1/sketchboards/2/images": true,
		"/api/projects/1/images":             false,
		"/api/teams/1/sketchboards/2":        false,
	} {
		assert.Equal(t, want, IsImageUpload(httptest.NewRequest(http.MethodPost, path, nil), ""), path)
	}
}
