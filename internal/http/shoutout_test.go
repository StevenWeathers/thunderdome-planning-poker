package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type shoutoutStub struct {
	ShoutoutDataSvc
	err error
	// calls records what was asked of the data service
	calls []any
}

func (s *shoutoutStub) record(call ...any) error {
	s.calls = call
	return s.err
}

func (s *shoutoutStub) ShoutoutAudiences(_ context.Context, userID string) ([]*thunderdome.ShoutoutAudience, error) {
	return []*thunderdome.ShoutoutAudience{}, s.record("audiences", userID)
}

func (s *shoutoutStub) ShoutoutPeople(_ context.Context, userID string, audienceType string, audienceID string) ([]*thunderdome.ShoutoutUser, error) {
	return []*thunderdome.ShoutoutUser{}, s.record("people", userID, audienceType, audienceID)
}

func (s *shoutoutStub) ShoutoutFeed(_ context.Context, userID string, audienceType string, audienceID string, valueID string, aboutMe bool, limit int, offset int) ([]*thunderdome.Shoutout, int, error) {
	return []*thunderdome.Shoutout{{ID: childID, CreatedDate: time.Time{}}}, 7, s.record("feed", userID, audienceType, audienceID, valueID, aboutMe, limit, offset)
}

func (s *shoutoutStub) ShoutoutCreate(_ context.Context, userID string, audienceType string, audienceID string, recipientIDs []string, message string, valueIDs []string) (string, error) {
	return childID, s.record("create", userID, audienceType, audienceID, recipientIDs, message, valueIDs)
}

func (s *shoutoutStub) ShoutoutDelete(_ context.Context, userID string, shoutoutID string) error {
	return s.record("delete", userID, shoutoutID)
}

func (s *shoutoutStub) ShoutoutSetHidden(_ context.Context, userID string, shoutoutID string, hidden bool) error {
	return s.record("hide", userID, shoutoutID, hidden)
}

func (s *shoutoutStub) ShoutoutReact(_ context.Context, userID string, shoutoutID string, reaction string) error {
	return s.record("react", userID, shoutoutID, reaction)
}

func (s *shoutoutStub) ShoutoutUnreact(_ context.Context, userID string, shoutoutID string, reactionID string) error {
	return s.record("unreact", userID, shoutoutID, reactionID)
}

func shoutoutRouter(user *thunderdome.User, shoutouts *shoutoutStub) http.Handler {
	return New(Service{
		Config: &Config{},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  avatarAuthStub{user: user},
			AlertDataSvc: routeAlertStub{},
		},
		TeamServices: TeamServices{ShoutoutDataSvc: shoutouts},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func TestShoutoutRoutes(t *testing.T) {
	registered := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	valid := `{"audienceType":"team","audienceId":"` + logoTeamID + `","recipientIds":["` + otherUserID + `"],"message":" Nice "}`
	one := "/api/shoutouts/" + childID

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		user   *thunderdome.User
		err    error
		status int
		calls  []any
	}{
		{name: "lists audiences", method: "GET", path: "/api/shoutouts/audiences", status: 200,
			calls: []any{"audiences", ownerUserID}},
		{name: "lists people", method: "GET", path: "/api/shoutouts/audiences/team/" + logoTeamID + "/people", status: 200,
			calls: []any{"people", ownerUserID, "team", logoTeamID}},
		{name: "people of nowhere", method: "GET", path: "/api/shoutouts/audiences/team/" + logoTeamID + "/people",
			err: thunderdome.ErrShoutoutAudienceNotFound, status: 404, calls: []any{"people", ownerUserID, "team", logoTeamID}},
		{name: "the whole feed", method: "GET", path: "/api/shoutouts", status: 200,
			calls: []any{"feed", ownerUserID, "", "", "", false, 20, 0}},
		{name: "a page of one audience's", method: "GET",
			path: "/api/shoutouts?audienceType=team&audienceId=" + logoTeamID + "&limit=5&offset=10", status: 200,
			calls: []any{"feed", ownerUserID, "team", logoTeamID, "", false, 5, 10}},
		{name: "no more than a hundred at once", method: "GET", path: "/api/shoutouts?limit=5000", status: 200,
			calls: []any{"feed", ownerUserID, "", "", "", false, 100, 0}},
		{name: "what is about the user", method: "GET", path: "/api/shoutouts?aboutMe=true", status: 200,
			calls: []any{"feed", ownerUserID, "", "", "", true, 20, 0}},
		{name: "gives praise", method: "POST", path: "/api/shoutouts", body: valid, status: 200,
			calls: []any{"create", ownerUserID, "team", logoTeamID, []string{otherUserID}, "Nice", []string(nil)}},
		{name: "only spaces", method: "POST", path: "/api/shoutouts", status: 400,
			body: `{"audienceType":"team","audienceId":"` + logoTeamID + `","recipientIds":["` + otherUserID + `"],"message":"  "}`},
		{name: "a bad audience to list", method: "GET", path: "/api/shoutouts?audienceType=team&audienceId=nope", status: 400},
		{name: "half an audience", method: "GET", path: "/api/shoutouts?audienceType=team", status: 400},
		{name: "people of a bad kind", method: "GET", path: "/api/shoutouts/audiences/project/" + logoTeamID + "/people", status: 400},
		{name: "nobody to praise", method: "POST", path: "/api/shoutouts", status: 400,
			body: `{"audienceType":"team","audienceId":"` + logoTeamID + `","recipientIds":[],"message":"Nice"}`},
		{name: "unknown audience kind", method: "POST", path: "/api/shoutouts", status: 400,
			body: `{"audienceType":"project","audienceId":"` + logoTeamID + `","recipientIds":["` + otherUserID + `"],"message":"Nice"}`},
		{name: "not JSON", method: "POST", path: "/api/shoutouts", body: `nope`, status: 400},
		{name: "praise for an outsider", method: "POST", path: "/api/shoutouts", body: valid,
			err: thunderdome.ErrShoutoutRecipientInvalid, status: 400,
			calls: []any{"create", ownerUserID, "team", logoTeamID, []string{otherUserID}, "Nice", []string(nil)}},
		{name: "deletes", method: "DELETE", path: one, status: 200, calls: []any{"delete", ownerUserID, childID}},
		{name: "may not delete", method: "DELETE", path: one, err: thunderdome.ErrShoutoutNotAllowed, status: 403,
			calls: []any{"delete", ownerUserID, childID}},
		{name: "delete of what isn't there", method: "DELETE", path: one, err: thunderdome.ErrShoutoutNotFound, status: 404,
			calls: []any{"delete", ownerUserID, childID}},
		{name: "a bad ID", method: "DELETE", path: "/api/shoutouts/nope", status: 400},
		{name: "hides", method: "PUT", path: one + "/hidden", body: `{"hidden":true}`, status: 200,
			calls: []any{"hide", ownerUserID, childID, true}},
		{name: "hidden not said", method: "PUT", path: one + "/hidden", body: `{}`, status: 400},
		{name: "reacts", method: "POST", path: one + "/reactions", body: `{"reaction":"🎉"}`, status: 200,
			calls: []any{"react", ownerUserID, childID, "🎉"}},
		{name: "no reaction", method: "POST", path: one + "/reactions", body: `{}`, status: 400},
		{name: "removes a reaction", method: "DELETE", path: one + "/reactions/" + targetID, status: 200,
			calls: []any{"unreact", ownerUserID, childID, targetID}},
		{name: "guests have none", method: "GET", path: "/api/shoutouts", status: 403,
			user: &thunderdome.User{ID: ownerUserID, Type: thunderdome.GuestUserType}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &shoutoutStub{err: tt.err}
			user := registered
			if tt.user != nil {
				user = tt.user
			}
			w := httptest.NewRecorder()
			shoutoutRouter(user, stub).ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))

			assert.Equal(t, tt.status, w.Code, w.Body.String())
			assert.Equal(t, tt.calls, stub.calls)
			if tt.name == "the whole feed" {
				assert.Contains(t, w.Body.String(), `"meta":{"count":7,"limit":20,"offset":0}`)
			}
		})
	}
}

func TestCompanyValueRoutes(t *testing.T) {
	registered := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	path := "/api/organizations/" + logoTeamID + "/company-values"
	one := path + "/" + childID

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		role   string
		status int
		calls  []any
	}{
		{name: "lists", method: "GET", path: path, status: 200, calls: []any{"values", logoTeamID}},
		{name: "adds, trimmed", method: "POST", path: path, body: `{"name":" Care "}`, status: 200,
			calls: []any{"valueCreate", logoTeamID, "Care"}},
		{name: "a blank name", method: "POST", path: path, body: `{"name":" "}`, status: 400},
		{name: "renames", method: "PUT", path: one, body: `{"name":"Care"}`, status: 200,
			calls: []any{"valueUpdate", logoTeamID, childID, "Care"}},
		{name: "removes", method: "DELETE", path: one, status: 200, calls: []any{"valueDelete", logoTeamID, childID}},
		{name: "members can't list", method: "GET", path: path, role: "MEMBER", status: 403},
		{name: "members can't add", method: "POST", path: path, body: `{"name":"Care"}`, role: "MEMBER", status: 403},
		{name: "members can't remove", method: "DELETE", path: one, role: "MEMBER", status: 403},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &shoutoutStub{}
			role := tt.role
			if role == "" {
				role = "ADMIN"
			}
			router := New(Service{
				Config: &Config{},
				Logger: otelzap.New(zap.NewNop()),
				Cookie: routeCookieStub{},
				AccountServices: AccountServices{
					AuthDataSvc:  avatarAuthStub{user: registered},
					AlertDataSvc: routeAlertStub{},
				},
				TeamServices: TeamServices{
					ShoutoutDataSvc:     stub,
					OrganizationDataSvc: scopeOrgStub{logoOrgStub{role: role}},
				},
				SessionServices: SessionServices{
					PokerDataSvc:      routePokerStub{},
					RetroDataSvc:      routeRetroStub{},
					StoryboardDataSvc: routeStoryboardStub{},
				},
			}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.calls, stub.calls)
		})
	}
}

func (s *shoutoutStub) CompanyValues(_ context.Context, orgID string) ([]*thunderdome.CompanyValue, error) {
	return []*thunderdome.CompanyValue{}, s.record("values", orgID)
}

func (s *shoutoutStub) CompanyValueCreate(_ context.Context, orgID string, name string) (*thunderdome.CompanyValue, error) {
	return &thunderdome.CompanyValue{ID: childID, Name: name}, s.record("valueCreate", orgID, name)
}

func (s *shoutoutStub) CompanyValueUpdate(_ context.Context, orgID string, valueID string, name string) error {
	return s.record("valueUpdate", orgID, valueID, name)
}

func (s *shoutoutStub) CompanyValueDelete(_ context.Context, orgID string, valueID string) error {
	return s.record("valueDelete", orgID, valueID)
}
