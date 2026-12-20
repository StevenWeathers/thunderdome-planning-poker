package http

import (
	"context"
	"io/fs"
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

const (
	orgObjectiveID  = "3f0e3b8a-52d4-4b6e-9d55-3a1f6a3c1a01"
	teamObjectiveID = "3f0e3b8a-52d4-4b6e-9d55-3a1f6a3c1a02"
)

type goalDataStub struct {
	GoalDataSvc
	mayLink *bool
	input   *thunderdome.GoalInput
	err     error
}

func (s goalDataStub) CreateGoal(_ context.Context, _ string, _ string, input thunderdome.GoalInput, mayLink bool,
) (string, error) {
	*s.mayLink, *s.input = mayLink, input
	return "id", s.err
}

func (s goalDataStub) Goal(context.Context, string, string, string) (*thunderdome.GoalDetail, error) {
	return &thunderdome.GoalDetail{}, nil
}

func (s goalDataStub) GoalObjectives(context.Context, string, string) ([]*thunderdome.GoalObjective, error) {
	return []*thunderdome.GoalObjective{{ID: orgObjectiveID, Title: "Company"},
		{ID: teamObjectiveID, Title: "Squad", TeamID: logoTeamID}}, nil
}

func goalRouter(user *thunderdome.User, goals goalDataStub, subscriptions bool, subscribed bool) http.Handler {
	var static fs.FS = fstest.MapFS{}

	return New(Service{
		Config: &Config{SubscriptionsEnabled: subscriptions},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  avatarAuthStub{user: user},
			AlertDataSvc: routeAlertStub{},
		},
		TeamServices: TeamServices{
			TeamDataSvc:         logoTeamStub{subscribed: true},
			OrganizationDataSvc: scopeOrgStub{logoOrgStub{role: "MEMBER", subscribed: subscribed}},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{GoalDataSvc: goals},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(static)).Handler
}

func TestGoalRoutes(t *testing.T) {
	member := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	guest := &thunderdome.User{ID: ownerUserID, Type: thunderdome.GuestUserType}
	path := "/api/organizations/" + scopeOrgID + "/goals"
	body := `{"title":"Speak","periodStart":"2027-01-01","periodEnd":"2027-03-31"}`

	tests := []struct {
		name          string
		user          *thunderdome.User
		body          string
		subscriptions bool
		subscribed    bool
		err           error
		status        int
		mayLink       bool
	}{
		{name: "a member adds one", user: member, body: body, status: http.StatusOK, mayLink: true},
		{name: "free without a subscription, without roll up", user: member, body: body, subscriptions: true,
			status: http.StatusOK},
		{name: "a subscription allows roll up", user: member, body: body, subscriptions: true, subscribed: true,
			status: http.StatusOK, mayLink: true},
		{name: "guests can't", user: guest, body: body, status: http.StatusForbidden},
		{name: "a bad period", user: member, body: `{"title":"Speak","periodStart":"2027-03-01","periodEnd":"2027-01-01"}`,
			status: http.StatusBadRequest},
		{name: "an unknown audience", user: member,
			body:   `{"title":"a","periodStart":"2027-01-01","periodEnd":"2027-03-31","visibility":"all"}`,
			status: http.StatusBadRequest},
		{name: "turned off", user: member, body: body, err: thunderdome.ErrGoalUnavailable, status: http.StatusForbidden,
			mayLink: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mayLink bool
			var input thunderdome.GoalInput
			router := goalRouter(tt.user, goalDataStub{mayLink: &mayLink, input: &input, err: tt.err},
				tt.subscriptions, tt.subscribed)
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			req.AddCookie(&http.Cookie{Name: "session", Value: "x"})
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)

			assert.Equal(t, tt.status, res.Code, res.Body.String())
			assert.Equal(t, tt.mayLink, mayLink)
		})
	}

	t.Run("a team's own subscription allows rolling up to its objective", func(t *testing.T) {
		var mayLink bool
		var input thunderdome.GoalInput
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(
			`{"title":"a","periodStart":"2027-01-01","periodEnd":"2027-03-31","objectiveId":"`+teamObjectiveID+`"}`))
		req.AddCookie(&http.Cookie{Name: "session", Value: "x"})
		res := httptest.NewRecorder()
		goalRouter(member, goalDataStub{mayLink: &mayLink, input: &input}, true, false).ServeHTTP(res, req)

		assert.Equal(t, http.StatusOK, res.Code)
		assert.True(t, mayLink)
	})

	t.Run("nothing of the organization's to roll up to without OKRs", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/organizations/"+scopeOrgID+"/goal-objectives", nil)
		req.AddCookie(&http.Cookie{Name: "session", Value: "x"})
		res := httptest.NewRecorder()
		goalRouter(member, goalDataStub{}, true, false).ServeHTTP(res, req)

		assert.Equal(t, http.StatusOK, res.Code)
		assert.NotContains(t, res.Body.String(), "Company")
		assert.Contains(t, res.Body.String(), "Squad")
	})
}
