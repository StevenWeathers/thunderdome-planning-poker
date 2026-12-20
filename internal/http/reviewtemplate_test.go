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

type reviewTemplateStub struct {
	ReviewTemplateDataSvc
	err   error
	calls []any
}

func (s *reviewTemplateStub) record(call ...any) error {
	s.calls = call
	return s.err
}

func (s *reviewTemplateStub) ReviewTemplates(_ context.Context, kind thunderdome.ScopeFeatureKind, id string) ([]*thunderdome.ReviewTemplate, error) {
	return []*thunderdome.ReviewTemplate{}, s.record("list", kind, id)
}

func (s *reviewTemplateStub) ReviewTemplateCreate(_ context.Context, kind thunderdome.ScopeFeatureKind, id string, userID string, content thunderdome.ReviewTemplateContent) (string, error) {
	return childID, s.record("create", kind, id, userID, content.Name)
}

func (s *reviewTemplateStub) ReviewTemplateUpdate(_ context.Context, kind thunderdome.ScopeFeatureKind, id string, templateID string, userID string, content thunderdome.ReviewTemplateContent) error {
	return s.record("update", kind, id, templateID, userID, content.Name)
}

func (s *reviewTemplateStub) ReviewTemplateDelete(_ context.Context, kind thunderdome.ScopeFeatureKind, id string, templateID string) error {
	return s.record("delete", kind, id, templateID)
}

func TestReviewTemplateRoutes(t *testing.T) {
	registered := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	body := `{"name":" Quarterly ","reviewTypes":["self"],"ratingScale":["a","b","c"],
		"questions":[{"heading":"Impact","answerType":"text","reviewTypes":["self"]}]}`
	orgPath := "/api/organizations/" + logoTeamID + "/review-templates"
	teamPath := "/api/teams/" + logoTeamID + "/review-templates"
	admin := logoOrgStub{role: "ADMIN", subscribed: true}
	lapsed := logoOrgStub{role: "ADMIN"}
	teamAdmin := logoTeamStub{member: true, teamRole: "ADMIN", subscribed: true}
	const org, team = thunderdome.ScopeFeatureOrganization, thunderdome.ScopeFeatureTeam

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		org    logoOrgStub
		team   logoTeamStub
		err    error
		status int
		calls  []any
	}{
		{name: "lists", method: "GET", path: orgPath, org: admin, status: 200, calls: []any{"list", org, logoTeamID}},
		{name: "members can't list", method: "GET", path: orgPath, org: logoOrgStub{role: "MEMBER"}, status: 403},
		{name: "creates", method: "POST", path: orgPath, body: body, org: admin, status: 200,
			calls: []any{"create", org, logoTeamID, ownerUserID, "Quarterly"}},
		{name: "invalid", method: "POST", path: orgPath, body: `{"name":"x"}`, org: admin, status: 400},
		{name: "updates", method: "PUT", path: orgPath + "/" + childID, body: body, org: admin, status: 200,
			calls: []any{"update", org, logoTeamID, childID, ownerUserID, "Quarterly"}},
		{name: "not its own", method: "PUT", path: orgPath + "/" + childID, body: body, org: admin, status: 404,
			err: thunderdome.ErrReviewTemplateNotFound, calls: []any{"update", org, logoTeamID, childID, ownerUserID, "Quarterly"}},
		{name: "no subscription to create", method: "POST", path: orgPath, body: body, org: lapsed, status: 403},
		{name: "no subscription to change", method: "PUT", path: orgPath + "/" + childID, body: body, org: lapsed, status: 403},
		{name: "readable once lapsed", method: "GET", path: orgPath, org: lapsed, status: 200,
			calls: []any{"list", org, logoTeamID}},
		{name: "deletable once lapsed", method: "DELETE", path: orgPath + "/" + childID, org: lapsed, status: 200,
			calls: []any{"delete", org, logoTeamID, childID}},
		{name: "a bad ID", method: "DELETE", path: orgPath + "/nope", org: admin, status: 400},
		{name: "team admin creates", method: "POST", path: teamPath, body: body, team: teamAdmin, status: 200,
			calls: []any{"create", team, logoTeamID, ownerUserID, "Quarterly"}},
		{name: "team member can't list", method: "GET", path: teamPath,
			team: logoTeamStub{member: true, teamRole: "MEMBER"}, status: 403},
		{name: "team without a subscription", method: "POST", path: teamPath, body: body,
			team: logoTeamStub{member: true, teamRole: "ADMIN"}, status: 403},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &reviewTemplateStub{err: tt.err}
			router := New(Service{
				Config: &Config{SubscriptionsEnabled: true},
				Logger: otelzap.New(zap.NewNop()),
				Cookie: routeCookieStub{},
				AccountServices: AccountServices{
					AuthDataSvc:  avatarAuthStub{user: registered},
					AlertDataSvc: routeAlertStub{},
				},
				TeamServices: TeamServices{
					TeamDataSvc:         tt.team,
					OrganizationDataSvc: scopeOrgStub{tt.org},
				},
				SessionServices: SessionServices{
					PokerDataSvc:      routePokerStub{},
					RetroDataSvc:      routeRetroStub{},
					StoryboardDataSvc: routeStoryboardStub{},
				},
				ReviewServices: ReviewServices{ReviewTemplateDataSvc: stub},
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
