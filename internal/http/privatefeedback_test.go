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

type privateFeedbackStub struct {
	PrivateFeedbackDataSvc
	err error
	// calls records what was asked of the data service
	calls []any
}

func (s *privateFeedbackStub) record(call ...any) error {
	s.calls = call
	return s.err
}

func (s *privateFeedbackStub) PrivateFeedbackPeople(_ context.Context, userID string) ([]*thunderdome.PrivateFeedbackUser, error) {
	return []*thunderdome.PrivateFeedbackUser{}, s.record("people", userID)
}

func (s *privateFeedbackStub) PrivateFeedbackSend(_ context.Context, userID string, recipientID string, message string, requestID string) (string, error) {
	return childID, s.record("send", userID, recipientID, message, requestID)
}

func (s *privateFeedbackStub) PrivateFeedbackList(_ context.Context, userID string, box string, limit int, offset int) ([]*thunderdome.PrivateFeedback, int, error) {
	return []*thunderdome.PrivateFeedback{}, 0, s.record("list", userID, box, limit, offset)
}

func (s *privateFeedbackStub) PrivateFeedbackRead(_ context.Context, userID string, feedbackID string) (*thunderdome.PrivateFeedback, error) {
	return &thunderdome.PrivateFeedback{}, s.record("read", userID, feedbackID)
}

func (s *privateFeedbackStub) PrivateFeedbackWithdraw(_ context.Context, userID string, feedbackID string) error {
	return s.record("withdraw", userID, feedbackID)
}

func (s *privateFeedbackStub) PrivateFeedbackRequestCreate(_ context.Context, userID string, responderIDs []string, message string) error {
	return s.record("ask", userID, responderIDs, message)
}

func (s *privateFeedbackStub) PrivateFeedbackRequests(_ context.Context, userID string) (*thunderdome.PrivateFeedbackRequests, error) {
	return &thunderdome.PrivateFeedbackRequests{}, s.record("requests", userID)
}

func (s *privateFeedbackStub) PrivateFeedbackRequestRemove(_ context.Context, userID string, requestID string) error {
	return s.record("remove", userID, requestID)
}

func TestPrivateFeedbackRoutes(t *testing.T) {
	registered := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	base := "/api/private-feedback"
	send := `{"recipientId":"` + otherUserID + `","message":" Nice "}`
	sent := []any{"send", ownerUserID, otherUserID, "Nice", ""}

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
		{name: "lists people", method: "GET", path: base + "/people", status: 200, calls: []any{"people", ownerUserID}},
		{name: "lists received", method: "GET", path: base + "?box=received", status: 200,
			calls: []any{"list", ownerUserID, "received", 20, 0}},
		{name: "no more than a hundred", method: "GET", path: base + "?box=sent&limit=5000", status: 200,
			calls: []any{"list", ownerUserID, "sent", 100, 0}},
		{name: "which box is needed", method: "GET", path: base, status: 400},
		{name: "sends", method: "POST", path: base, body: send, status: 200, calls: sent},
		{name: "only spaces", method: "POST", path: base, status: 400,
			body: `{"recipientId":"` + otherUserID + `","message":"  "}`},
		{name: "to someone unknown", method: "POST", path: base, body: send,
			err: thunderdome.ErrPrivateFeedbackRecipientInvalid, status: 400, calls: sent},
		{name: "opens", method: "POST", path: base + "/" + childID + "/read", status: 200,
			calls: []any{"read", ownerUserID, childID}},
		{name: "withdraws", method: "DELETE", path: base + "/" + childID, status: 200,
			calls: []any{"withdraw", ownerUserID, childID}},
		{name: "too late to withdraw", method: "DELETE", path: base + "/" + childID,
			err: thunderdome.ErrPrivateFeedbackAlreadyRead, status: 409, calls: []any{"withdraw", ownerUserID, childID}},
		{name: "not theirs", method: "DELETE", path: base + "/" + childID, err: thunderdome.ErrPrivateFeedbackNotFound,
			status: 404, calls: []any{"withdraw", ownerUserID, childID}},
		{name: "a bad ID", method: "DELETE", path: base + "/nope", status: 400},
		{name: "lists requests", method: "GET", path: base + "/requests", status: 200,
			calls: []any{"requests", ownerUserID}},
		{name: "asks", method: "POST", path: base + "/requests", status: 200,
			body:  `{"userIds":["` + otherUserID + `"],"message":" My demo? "}`,
			calls: []any{"ask", ownerUserID, []string{otherUserID}, "My demo?"}},
		{name: "asks nobody", method: "POST", path: base + "/requests", body: `{"userIds":[]}`, status: 400},
		{name: "declines", method: "DELETE", path: base + "/requests/" + childID, status: 200,
			calls: []any{"remove", ownerUserID, childID}},
		{name: "guests have none", method: "GET", path: base + "/people", status: 403,
			user: &thunderdome.User{ID: ownerUserID, Type: thunderdome.GuestUserType}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &privateFeedbackStub{err: tt.err}
			user := registered
			if tt.user != nil {
				user = tt.user
			}
			router := New(Service{
				Config:                 &Config{},
				PrivateFeedbackDataSvc: stub,
				Logger:                 otelzap.New(zap.NewNop()),
				Cookie:                 routeCookieStub{},
				AuthDataSvc:            avatarAuthStub{user: user},
				AlertDataSvc:           routeAlertStub{},
				PokerDataSvc:           routePokerStub{},
				RetroDataSvc:           routeRetroStub{},
				StoryboardDataSvc:      routeStoryboardStub{},
			}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))

			assert.Equal(t, tt.status, w.Code, w.Body.String())
			assert.Equal(t, tt.calls, stub.calls)
		})
	}
}
