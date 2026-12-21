package storyboardapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const shareTeamID = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"

var shareToken = strings.Repeat("t", thunderdome.StoryboardShareTokenLength)

type shareStoryboardStub struct {
	StoryboardDataSvc
	facilitator bool
	teamID      string
	token       string
	missing     bool
	lock        *thunderdome.ShareLock
	created     int
	deleted     int
}

func (s *shareStoryboardStub) ConfirmStoryboardFacilitator(string, string) error {
	if s.facilitator {
		return nil
	}

	return errors.New("not a facilitator")
}

func (s *shareStoryboardStub) GetStoryboardOwnership(context.Context, string) (string, string, error) {
	return "owner-id", s.teamID, nil
}

func (s *shareStoryboardStub) GetStoryboardShare(context.Context, string) (string, *thunderdome.ShareLock, error) {
	return s.token, s.lock, nil
}

func (s *shareStoryboardStub) CreateStoryboardShare(context.Context, string) (string, bool, error) {
	if s.lock != nil {
		return "", false, thunderdome.ErrPublicLinkLocked
	}
	s.created++
	replaced := s.token != ""
	s.token = shareToken

	return s.token, replaced, nil
}

func (s *shareStoryboardStub) DeleteStoryboardShare(context.Context, string) (bool, error) {
	s.deleted++
	had := s.token != ""
	s.token = ""

	return had, nil
}

func (s *shareStoryboardStub) GetSharedStoryboard(_ context.Context, token string) (*thunderdome.SharedStoryboard, error) {
	if s.missing || token != shareToken {
		return nil, thunderdome.ErrStoryboardNotFound
	}

	return &thunderdome.SharedStoryboard{Name: "Shared map"}, nil
}

type shareTeamStub struct {
	TeamDataSvc
	team, department, organization string
	subscribed                     bool
}

func (s *shareTeamStub) TeamUserRolesByUserID(context.Context, string, string) (*thunderdome.UserTeamRoleInfo, error) {
	role := func(r string) *string {
		if r == "" {
			return nil
		}

		return &r
	}

	return &thunderdome.UserTeamRoleInfo{
		TeamRole: role(s.team), DepartmentRole: role(s.department), OrganizationRole: role(s.organization),
	}, nil
}

func (s *shareTeamStub) ViewerSessionScope(context.Context, thunderdome.SessionType, string, string) (*thunderdome.SessionScope, error) {
	return nil, nil
}

func (s *shareTeamStub) TeamIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

type shareSubscriptionStub struct {
	SubscriptionDataSvc
	subscriber string
}

func (s *shareSubscriptionStub) CheckActiveSubscriber(_ context.Context, userID string) error {
	if userID == s.subscriber {
		return nil
	}

	return errors.New("not subscribed")
}

type shareNotifierStub struct {
	history []string
	changes []bool
}

func (s *shareNotifierStub) RecordHistory(_ context.Context, _ string, _ string, eventType string, _ string) {
	s.history = append(s.history, eventType)
}

func (s *shareNotifierStub) ShareLinkChanged(_ string, enabled bool) {
	s.changes = append(s.changes, enabled)
}

func shareService(boards *shareStoryboardStub, teams *shareTeamStub) *Service {
	return &Service{
		Guard:               &access.Guard{Logger: otelzap.New(zap.NewNop()), Teams: teams},
		Config:              &Config{FeatureStoryboardPublicLinks: true},
		Logger:              otelzap.New(zap.NewNop()),
		StoryboardDataSvc:   boards,
		TeamDataSvc:         teams,
		SubscriptionDataSvc: &shareSubscriptionStub{},
	}
}

func shareRequest(t *testing.T, handler http.HandlerFunc, method string, userType string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "/api/storyboards/"+pokerStoryID+"/share", nil)
	req.SetPathValue("storyboardId", pokerStoryID)
	ctx := context.WithValue(req.Context(), web.ContextKeyUserID, "user-id")
	ctx = context.WithValue(ctx, web.ContextKeyUserType, userType)
	rec := httptest.NewRecorder()
	handler(rec, req.WithContext(ctx))

	return rec
}

func TestStoryboardShareManagement(t *testing.T) {
	const registered, guest, admin = thunderdome.RegisteredUserType, thunderdome.GuestUserType, thunderdome.AdminUserType
	cases := []struct {
		name        string
		userType    string
		facilitator bool
		teamID      string
		teamRole    string
		deptRole    string
		orgRole     string
		create      int
		remove      int
	}{
		{name: "registered facilitator", userType: registered, facilitator: true, create: 200, remove: 200},
		{name: "guest facilitator", userType: guest, facilitator: true, create: 403, remove: 403},
		{name: "not a facilitator", userType: registered, create: 403, remove: 403},
		{name: "global admin", userType: admin, create: 200, remove: 200},
		{name: "team member facilitator", userType: registered, facilitator: true, teamID: shareTeamID, teamRole: "MEMBER", create: 200, remove: 200},
		{name: "outsider with the facilitator code", userType: registered, facilitator: true, teamID: shareTeamID, create: 403, remove: 403},
		{name: "team viewer facilitator", userType: registered, facilitator: true, teamID: shareTeamID, teamRole: thunderdome.EntityViewerUserType, create: 403, remove: 403},
		{name: "team member who isn't a facilitator", userType: registered, teamID: shareTeamID, teamRole: "MEMBER", create: 403, remove: 403},
		{name: "team admin who isn't a facilitator", userType: registered, teamID: shareTeamID, teamRole: admin, create: 403, remove: 200},
		{name: "department admin who isn't a facilitator", userType: registered, teamID: shareTeamID, deptRole: admin, create: 403, remove: 200},
		{name: "organization admin who isn't a facilitator", userType: registered, teamID: shareTeamID, orgRole: admin, create: 403, remove: 200},
		{name: "organization admin facilitator", userType: registered, facilitator: true, teamID: shareTeamID, orgRole: admin, create: 200, remove: 200},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			boards := &shareStoryboardStub{facilitator: tc.facilitator, teamID: tc.teamID}
			s := shareService(boards, &shareTeamStub{team: tc.teamRole, department: tc.deptRole, organization: tc.orgRole})
			notifier := &shareNotifierStub{}

			rec := shareRequest(t, s.handleStoryboardShareCreate(notifier), http.MethodPost, tc.userType)
			assert.Equal(t, tc.create, rec.Code, "create: "+rec.Body.String())
			assert.Equal(t, tc.create == 200, boards.created == 1)

			boards.token = shareToken
			rec = shareRequest(t, s.handleGetStoryboardShare(), http.MethodGet, tc.userType)
			assert.Equal(t, tc.remove, rec.Code, "get")
			assert.Equal(t, tc.remove == 200, strings.Contains(rec.Body.String(), shareToken), "only managers see the link")

			rec = shareRequest(t, s.handleStoryboardShareDelete(notifier), http.MethodDelete, tc.userType)
			assert.Equal(t, tc.remove, rec.Code, "delete: "+rec.Body.String())
			assert.Equal(t, tc.remove == 200, boards.deleted == 1)
		})
	}
}

func TestStoryboardShareChanges(t *testing.T) {
	boards := &shareStoryboardStub{facilitator: true}
	s := shareService(boards, &shareTeamStub{})
	notifier := &shareNotifierStub{}
	registered := thunderdome.RegisteredUserType

	rec := shareRequest(t, s.handleStoryboardShareCreate(notifier), http.MethodPost, registered)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), shareToken)
	shareRequest(t, s.handleStoryboardShareCreate(notifier), http.MethodPost, registered)
	shareRequest(t, s.handleStoryboardShareDelete(notifier), http.MethodDelete, registered)
	// removing what isn't there is not an event
	shareRequest(t, s.handleStoryboardShareDelete(notifier), http.MethodDelete, registered)

	assert.Equal(t, []string{"create_share_link", "replace_share_link", "delete_share_link"}, notifier.history)
	assert.Equal(t, []bool{true, true, false}, notifier.changes)
}

func TestStoryboardShareLocked(t *testing.T) {
	registered := thunderdome.RegisteredUserType
	boards := &shareStoryboardStub{facilitator: true, token: shareToken,
		lock: &thunderdome.ShareLock{Reason: "spam links"}}
	s := shareService(boards, &shareTeamStub{})
	notifier := &shareNotifierStub{}

	rec := shareRequest(t, s.handleStoryboardShareCreate(notifier), http.MethodPost, registered)
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Contains(t, rec.Body.String(), "PUBLIC_LINK_LOCKED")
	assert.Empty(t, notifier.history)

	rec = shareRequest(t, s.handleGetStoryboardShare(), http.MethodGet, registered)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"locked":true`)
	assert.Contains(t, rec.Body.String(), `"lockReason":"spam links"`)
	assert.Contains(t, rec.Body.String(), `"canCreate":false`)
}

func TestStoryboardShareSettingAndSubscription(t *testing.T) {
	registered := thunderdome.RegisteredUserType

	t.Run("nothing is created while the setting is off", func(t *testing.T) {
		boards := &shareStoryboardStub{facilitator: true}
		s := shareService(boards, &shareTeamStub{})
		s.Config.FeatureStoryboardPublicLinks = false
		rec := shareRequest(t, s.handleStoryboardShareCreate(&shareNotifierStub{}), http.MethodPost, registered)
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Zero(t, boards.created)
	})

	cases := []struct {
		name       string
		userType   string
		subscriber string
		team       bool
		want       int
	}{
		{name: "no one subscribed", userType: registered, want: 403},
		{name: "the person", userType: registered, subscriber: "user-id", want: 200},
		{name: "the owner", userType: registered, subscriber: "owner-id", want: 200},
		{name: "the team", userType: registered, team: true, want: 200},
		{name: "a global admin", userType: thunderdome.AdminUserType, want: 200},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			boards := &shareStoryboardStub{facilitator: true, teamID: shareTeamID, token: shareToken}
			s := shareService(boards, &shareTeamStub{team: "MEMBER", subscribed: tc.team})
			s.Config.SubscriptionsEnabled = true
			s.SubscriptionDataSvc = &shareSubscriptionStub{subscriber: tc.subscriber}

			rec := shareRequest(t, s.handleStoryboardShareCreate(&shareNotifierStub{}), http.MethodPost, tc.userType)
			assert.Equal(t, tc.want, rec.Code, rec.Body.String())
			// a link can always be removed
			rec = shareRequest(t, s.handleStoryboardShareDelete(&shareNotifierStub{}), http.MethodDelete, tc.userType)
			assert.Equal(t, http.StatusOK, rec.Code)
		})
	}
}

func TestGetSharedStoryboard(t *testing.T) {
	get := func(s *Service, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/api/shared/storyboards/"+token, nil)
		req.SetPathValue("token", token)
		rec := httptest.NewRecorder()
		s.handleGetSharedStoryboard()(rec, req)

		return rec
	}

	t.Run("anyone with the link reads it", func(t *testing.T) {
		rec := get(shareService(&shareStoryboardStub{}, &shareTeamStub{}), shareToken)
		require.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), "Shared map")
		assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
		assert.Equal(t, "noindex", rec.Header().Get("X-Robots-Tag"))
	})

	t.Run("an unknown link is not found", func(t *testing.T) {
		rec := get(shareService(&shareStoryboardStub{}, &shareTeamStub{}), "nope")
		assert.Equal(t, http.StatusNotFound, rec.Code)
		assert.Equal(t, "noindex", rec.Header().Get("X-Robots-Tag"))
	})

	t.Run("the setting turned off stops every link", func(t *testing.T) {
		s := shareService(&shareStoryboardStub{}, &shareTeamStub{})
		s.Config.FeatureStoryboardPublicLinks = false
		assert.Equal(t, http.StatusNotFound, get(s, shareToken).Code)
	})

	t.Run("repeated requests from an address are limited", func(t *testing.T) {
		s := shareService(&shareStoryboardStub{}, &shareTeamStub{})
		s.ShareLimiter = ratelimit.New(2, sharedStoryboardWindow)
		assert.Equal(t, http.StatusOK, get(s, shareToken).Code)
		assert.Equal(t, http.StatusNotFound, get(s, "guess").Code)
		assert.Equal(t, http.StatusTooManyRequests, get(s, shareToken).Code)
	})
}

func TestShareTokenKeptOutOfTraces(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	tracer := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)).Tracer("test")
	handler := RedactShareTokens(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}), "/app")

	for _, path := range []string{"/app/api/shared/storyboards/" + shareToken, "/app/shared/storyboards/" + shareToken} {
		ctx, span := tracer.Start(context.Background(), "request")
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil).WithContext(ctx))
		span.End()
	}

	for _, span := range recorder.Ended() {
		require.NotEmpty(t, span.Attributes())
		for _, attr := range span.Attributes() {
			assert.NotContains(t, attr.Value.String(), shareToken)
		}
	}
}
