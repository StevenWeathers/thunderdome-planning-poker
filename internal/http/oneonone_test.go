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

type oneOnOneStub struct {
	OneOnOneDataSvc
	err error
}

func (s oneOnOneStub) Create(context.Context, string, string, string, string, string) (string, error) {
	return "id", s.err
}

func (s oneOnOneStub) AddItem(context.Context, string, string, string, thunderdome.OneOnOneItemInput) error {
	return s.err
}

func (s oneOnOneStub) Get(context.Context, string, string) (*thunderdome.OneOnOneDetail, error) {
	return &thunderdome.OneOnOneDetail{}, nil
}

func TestOneOnOneRoutes(t *testing.T) {
	member := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	guest := &thunderdome.User{ID: ownerUserID, Type: thunderdome.GuestUserType}
	start := `{"organizationId":"` + scopeOrgID + `","userId":"` + otherUserID + `","date":"2027-01-04"}`
	items := "/api/one-on-ones/" + scopeOrgID + "/meetings/" + scopeOrgID + "/items"

	tests := []struct {
		name   string
		user   *thunderdome.User
		path   string
		body   string
		err    error
		status int
	}{
		{"a member starts one, subscriptions or not", member, "/api/one-on-ones", start, nil, http.StatusOK},
		{"guests can't", guest, "/api/one-on-ones", start, nil, http.StatusForbidden},
		{"a date is needed", member, "/api/one-on-ones", strings.Replace(start, "2027-01-04", "soon", 1), nil,
			http.StatusBadRequest},
		{"with someone unavailable", member, "/api/one-on-ones", start, thunderdome.ErrOneOnOneUnavailable,
			http.StatusForbidden},
		{"a topic is added", member, items, `{"kind":"topic","content":"Holiday"}`, nil, http.StatusOK},
		{"an empty topic isn't", member, items, `{"kind":"topic","content":"  "}`, nil, http.StatusBadRequest},
		{"an ended one takes no more", member, items, `{"kind":"topic","content":"x"}`, thunderdome.ErrOneOnOneReadOnly,
			http.StatusForbidden},
		{"someone else's isn't there", member, items, `{"kind":"topic","content":"x"}`, thunderdome.ErrOneOnOneNotFound,
			http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := New(Service{
				Config: &Config{SubscriptionsEnabled: true},
				Logger: otelzap.New(zap.NewNop()),
				Cookie: routeCookieStub{},
				AccountServices: AccountServices{
					AuthDataSvc:  avatarAuthStub{user: tt.user},
					AlertDataSvc: routeAlertStub{},
				},
				SessionServices: SessionServices{
					PokerDataSvc:      routePokerStub{},
					RetroDataSvc:      routeRetroStub{},
					StoryboardDataSvc: routeStoryboardStub{},
				},
				ReviewServices: ReviewServices{OneOnOneDataSvc: oneOnOneStub{err: tt.err}},
			}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
			req := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body))
			req.AddCookie(&http.Cookie{Name: "session", Value: "x"})
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)

			assert.Equal(t, tt.status, res.Code, res.Body.String())
		})
	}
}
