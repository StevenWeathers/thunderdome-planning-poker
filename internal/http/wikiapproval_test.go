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

type wikiApprovalStub struct {
	wikiStub
	settings thunderdome.WikiApprovalSettings
	decision thunderdome.WikiApprovalDecisionInput
	userID   string
	requests int
}

func (s *wikiApprovalStub) GetApproval(context.Context, string, string) (*thunderdome.WikiApproval, error) {
	return &thunderdome.WikiApproval{Status: thunderdome.WikiApprovalDraft, Rule: "all", Min: 1}, s.err
}

func (s *wikiApprovalStub) SetApproval(_ context.Context, _ string, _ string, _ string,
	settings thunderdome.WikiApprovalSettings,
) error {
	s.settings = settings
	return s.err
}

func (s *wikiApprovalStub) RequestApproval(context.Context, string, string, string) error {
	s.requests++
	return s.err
}

func (s *wikiApprovalStub) DecideApproval(_ context.Context, _ string, _ string, userID string,
	input thunderdome.WikiApprovalDecisionInput,
) error {
	s.userID, s.decision = userID, input
	return s.err
}

func wikiApprovalRouter(roles wikiOwnerRoles, stub *wikiApprovalStub, subscribed bool) http.Handler {
	stub.wikiID = "w1"
	config := Config{FeatureWiki: true, SubscriptionsEnabled: true}

	return New(Service{
		Config: &config,
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		TeamServices: TeamServices{
			OrganizationDataSvc: wikiOwnerOrgStub{roles: roles, subscribed: subscribed},
			TeamDataSvc:         wikiOwnerTeamStub{roles: roles, subscribed: subscribed},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{WikiDataSvc: stub},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func TestWikiApproval(t *testing.T) {
	reviewer := "22222222-2222-4222-8222-222222222222"
	settings := `{"reviewerIds":["` + reviewer + `"],"rule":"min","min":1,"tolerance":50}`
	decision := `{"version":3,"decision":"changes_requested","comment":"add a diagram"}`

	tests := []struct {
		name       string
		roles      wikiOwnerRoles
		subscribed bool
		method     string
		path       string
		body       string
		want       int
	}{
		{"a member reads it", wikiOwnerRoles{team: "MEMBER"}, true, "GET", "", "", http.StatusOK},
		{"a viewer reads it", wikiOwnerRoles{team: "VIEWER"}, true, "GET", "", "", http.StatusOK},
		{"an outsider doesn't", wikiOwnerRoles{}, true, "GET", "", "", http.StatusForbidden},
		{"a member chooses reviewers", wikiOwnerRoles{team: "MEMBER"}, true, "PUT", "", settings, http.StatusOK},
		{"a viewer doesn't", wikiOwnerRoles{team: "VIEWER"}, true, "PUT", "", settings, http.StatusForbidden},
		{"an unsubscribed owner can", wikiOwnerRoles{team: "MEMBER"}, false, "PUT", "", settings,
			http.StatusOK},
		{"a reviewer that isn't one", wikiOwnerRoles{team: "MEMBER"}, true, "PUT", "", `{"reviewerIds":["x"]}`,
			http.StatusBadRequest},
		{"a rule that doesn't exist", wikiOwnerRoles{team: "MEMBER"}, true, "PUT", "", `{"rule":"some"}`,
			http.StatusBadRequest},
		{"a member asks", wikiOwnerRoles{team: "MEMBER"}, true, "POST", "/request", "", http.StatusOK},
		{"unsubscribed can ask", wikiOwnerRoles{team: "MEMBER"}, false, "POST", "/request", "", http.StatusOK},
		{"unsubscribed can decide", wikiOwnerRoles{team: "MEMBER"}, false, "POST", "/decision", decision,
			http.StatusOK},
		{"a member decides", wikiOwnerRoles{team: "MEMBER"}, true, "POST", "/decision", decision, http.StatusOK},
		{"a decision names a decision", wikiOwnerRoles{team: "MEMBER"}, true, "POST", "/decision",
			`{"version":3,"decision":"maybe"}`, http.StatusBadRequest},
		{"a decision names a version", wikiOwnerRoles{team: "MEMBER"}, true, "POST", "/decision",
			`{"decision":"approved"}`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiApprovalStub{}
			handler := wikiApprovalRouter(tt.roles, stub, tt.subscribed)
			path := "/api/teams/" + scopeTeamID + "/wiki/pages/" + testPageID + "/approval" + tt.path

			rec := wikiOwnerDo(handler, tt.method, path, tt.body)

			assert.Equal(t, tt.want, rec.Code, rec.Body.String())
		})
	}

	t.Run("what is chosen reaches the service", func(t *testing.T) {
		stub := &wikiApprovalStub{}
		handler := wikiApprovalRouter(wikiOwnerRoles{team: "MEMBER"}, stub, true)
		base := "/api/organizations/" + scopeOrgID + "/teams/" + scopeTeamID + "/wiki/pages/" + testPageID + "/approval"

		assert.Equal(t, http.StatusOK, wikiOwnerDo(handler, "PUT", base, settings).Code)
		assert.Equal(t, thunderdome.WikiApprovalSettings{
			ReviewerIDs: []string{reviewer}, Rule: "min", Min: 1, Tolerance: 50}, stub.settings)

		assert.Equal(t, http.StatusOK, wikiOwnerDo(handler, "POST", base+"/decision", decision).Code)
		assert.Equal(t, thunderdome.WikiApprovalDecisionInput{
			Version: 3, Decision: "changes_requested", Comment: "add a diagram"}, stub.decision)
	})

	t.Run("a refusal of the service is answered as one", func(t *testing.T) {
		for err, want := range map[error]int{
			thunderdome.ErrWikiApprovalNotReviewer:    http.StatusForbidden,
			thunderdome.ErrWikiApprovalNotRequested:   http.StatusConflict,
			thunderdome.ErrWikiApprovalVersionChanged: http.StatusConflict,
			thunderdome.ErrWikiApprovalInvalid:        http.StatusBadRequest,
		} {
			stub := &wikiApprovalStub{wikiStub: wikiStub{err: err}}
			handler := wikiApprovalRouter(wikiOwnerRoles{team: "MEMBER"}, stub, true)
			path := "/api/teams/" + scopeTeamID + "/wiki/pages/" + testPageID + "/approval/decision"

			rec := httptest.NewRecorder()
			req := httptest.NewRequest("POST", path, strings.NewReader(decision))
			req.AddCookie(&http.Cookie{Name: "session", Value: "x"})
			handler.ServeHTTP(rec, req)

			assert.Equal(t, want, rec.Code, err.Error())
		}
	})
}
