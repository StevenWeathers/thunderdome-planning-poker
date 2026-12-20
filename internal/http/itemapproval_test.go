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

type approvalStub struct {
	WorkItemDataSvc
	err      error
	settings []thunderdome.ItemApprovalSettings
	decided  []thunderdome.ItemApprovalDecisionInput
	asked    int
	enabled  []bool
}

func (s *approvalStub) GetItemApproval(context.Context, string, string) (*thunderdome.ItemApproval, error) {
	return &thunderdome.ItemApproval{Enabled: true, Status: thunderdome.ItemApprovalDraft}, s.err
}

func (s *approvalStub) SetItemApproval(_ context.Context, _ string, _ string, _ string,
	settings thunderdome.ItemApprovalSettings,
) error {
	s.settings = append(s.settings, settings)
	return s.err
}

func (s *approvalStub) RequestItemApproval(context.Context, string, string, string) error {
	s.asked++
	return s.err
}

func (s *approvalStub) DecideItemApproval(_ context.Context, _ string, _ string, _ string,
	input thunderdome.ItemApprovalDecisionInput,
) error {
	s.decided = append(s.decided, input)
	return s.err
}

func (s *approvalStub) SetRequirementApproval(_ context.Context, _ string, enabled bool) error {
	s.enabled = append(s.enabled, enabled)
	return s.err
}

func approvalHandler(role string, stub *approvalStub, paid bool) http.Handler {
	return New(Service{
		Config: &Config{FeatureProject: true, SubscriptionsEnabled: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:         routeAuthStub{},
			AlertDataSvc:        routeAlertStub{},
			SubscriptionDataSvc: imageSubscriptionStub{subscribed: paid},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{
			ProjectDataSvc:  codeLinkProjectStub{role: role},
			WorkItemDataSvc: stub,
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func TestItemApprovalRoutes(t *testing.T) {
	base := "/api/projects/" + scopeProjectID + "/items/" + scopeItemID + "/approval"
	reviewer := `"` + scopeLookupID + `"`

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		role   string
		paid   bool
		err    error
		status int
		check  func(t *testing.T, s *approvalStub)
	}{
		{name: "a member reads", method: http.MethodGet, path: base, role: "MEMBER", paid: false, status: http.StatusOK},
		{name: "an outsider can't read", method: http.MethodGet, path: base, status: http.StatusForbidden},
		{name: "sets reviewers", method: http.MethodPut, path: base, role: "MEMBER", paid: true,
			body: `{"reviewerIds":[` + reviewer + `],"rule":"min","min":1,"tolerance":50}`, status: http.StatusOK,
			check: func(t *testing.T, s *approvalStub) {
				assert.Equal(t, thunderdome.ItemApprovalSettings{
					ReviewerIDs: []string{scopeLookupID}, Rule: "min", Min: 1, Tolerance: 50}, s.settings[0])
			}},
		{name: "setting needs a subscription", method: http.MethodPut, path: base, role: "MEMBER", paid: false,
			body: `{"reviewerIds":[]}`, status: http.StatusForbidden,
			check: func(t *testing.T, s *approvalStub) { assert.Empty(t, s.settings) }},
		{name: "a reviewer that isn't an ID", method: http.MethodPut, path: base, role: "MEMBER", paid: true,
			body: `{"reviewerIds":["x"]}`, status: http.StatusBadRequest},
		{name: "an unknown rule", method: http.MethodPut, path: base, role: "MEMBER", paid: true,
			body: `{"reviewerIds":[],"rule":"some"}`, status: http.StatusBadRequest},
		{name: "reviewers that can't be used", method: http.MethodPut, path: base, role: "MEMBER", paid: true,
			body: `{"reviewerIds":[]}`, err: thunderdome.ErrItemApprovalInvalid, status: http.StatusBadRequest},
		{name: "not a requirement", method: http.MethodPut, path: base, role: "MEMBER", paid: true,
			body: `{"reviewerIds":[]}`, err: thunderdome.ErrItemApprovalUnavailable, status: http.StatusConflict},
		{name: "asks for sign off", method: http.MethodPost, path: base + "/request", role: "MEMBER", paid: true,
			status: http.StatusOK, check: func(t *testing.T, s *approvalStub) { assert.Equal(t, 1, s.asked) }},
		{name: "asking needs a subscription", method: http.MethodPost, path: base + "/request", role: "MEMBER",
			status: http.StatusForbidden, check: func(t *testing.T, s *approvalStub) { assert.Zero(t, s.asked) }},
		{name: "decides", method: http.MethodPost, path: base + "/decision", role: "MEMBER", paid: true,
			body: `{"version":2,"decision":"changes_requested","comment":"why"}`, status: http.StatusOK,
			check: func(t *testing.T, s *approvalStub) {
				assert.Equal(t, thunderdome.ItemApprovalDecisionInput{
					Version: 2, Decision: "changes_requested", Comment: "why"}, s.decided[0])
			}},
		{name: "an unknown decision", method: http.MethodPost, path: base + "/decision", role: "MEMBER", paid: true,
			body: `{"version":1,"decision":"maybe"}`, status: http.StatusBadRequest},
		{name: "no version", method: http.MethodPost, path: base + "/decision", role: "MEMBER", paid: true,
			body: `{"decision":"approved"}`, status: http.StatusBadRequest},
		{name: "not a reviewer", method: http.MethodPost, path: base + "/decision", role: "MEMBER", paid: true,
			body: `{"version":1,"decision":"approved"}`, err: thunderdome.ErrItemApprovalNotReviewer,
			status: http.StatusForbidden},
		{name: "not asked yet", method: http.MethodPost, path: base + "/decision", role: "MEMBER", paid: true,
			body: `{"version":1,"decision":"approved"}`, err: thunderdome.ErrItemApprovalNotRequested,
			status: http.StatusConflict},
		{name: "the requirement changed", method: http.MethodPost, path: base + "/decision", role: "MEMBER", paid: true,
			body: `{"version":1,"decision":"approved"}`, err: thunderdome.ErrItemApprovalVersionChanged,
			status: http.StatusConflict},
		{name: "an admin turns it on", method: http.MethodPut,
			path: "/api/projects/" + scopeProjectID + "/requirement-approval", role: "ADMIN", paid: true,
			body: `{"enabled":true}`, status: http.StatusOK,
			check: func(t *testing.T, s *approvalStub) { assert.Equal(t, []bool{true}, s.enabled) }},
		{name: "turning it on needs a subscription", method: http.MethodPut,
			path: "/api/projects/" + scopeProjectID + "/requirement-approval", role: "ADMIN",
			body: `{"enabled":true}`, status: http.StatusForbidden,
			check: func(t *testing.T, s *approvalStub) { assert.Empty(t, s.enabled) }},
		{name: "turning it off doesn't", method: http.MethodPut,
			path: "/api/projects/" + scopeProjectID + "/requirement-approval", role: "ADMIN",
			body: `{"enabled":false}`, status: http.StatusOK,
			check: func(t *testing.T, s *approvalStub) { assert.Equal(t, []bool{false}, s.enabled) }},
		{name: "a member can't change the setting", method: http.MethodPut,
			path: "/api/projects/" + scopeProjectID + "/requirement-approval", role: "MEMBER", paid: true,
			body: `{"enabled":true}`, status: http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &approvalStub{err: tt.err}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			approvalHandler(tt.role, stub, tt.paid).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}
