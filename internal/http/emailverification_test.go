package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// verifyAuthStub records what the email verification endpoints ask of the data service
type verifyAuthStub struct {
	AuthDataSvc

	mu       sync.Mutex
	userType string

	loginUser *thunderdome.User
	loginErr  error

	resendUser  *thunderdome.User
	resendID    string
	resendErr   error
	resendCalls []string

	verifyErr error
	verified  []string

	deleteErr       error
	deletedSessions []string
	createdSessions int
}

func (s *verifyAuthStub) AuthUser(context.Context, string, string) (*thunderdome.User, *thunderdome.Credential, string, error) {
	if s.loginErr != nil {
		return nil, nil, "", s.loginErr
	}
	return s.loginUser, &thunderdome.Credential{}, "session-id", nil
}

func (s *verifyAuthStub) ResendVerification(_ context.Context, email string) (*thunderdome.User, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resendCalls = append(s.resendCalls, email)
	return s.resendUser, s.resendID, s.resendErr
}

func (s *verifyAuthStub) AdminVerifyUser(_ context.Context, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.verified = append(s.verified, userID)
	return s.verifyErr
}

func (s *verifyAuthStub) DeleteUserSessionsExcept(_ context.Context, userID string, keep string) error {
	s.deletedSessions = append(s.deletedSessions, userID+" except '"+keep+"'")
	return s.deleteErr
}

func (s *verifyAuthStub) CreateSession(context.Context, string, bool) (string, error) {
	s.createdSessions++
	return "session-id", nil
}

func (s *verifyAuthStub) GetSessionUserByID(context.Context, string) (*thunderdome.User, error) {
	return &thunderdome.User{ID: ownerUserID, Type: s.userType}, nil
}

// verifyEmailStub reports each verification email sent, which the resend handler sends after responding
type verifyEmailStub struct {
	EmailService
	sent    chan string
	welcome chan string
	err     error
	// hold, when set, keeps sending until it is closed, as a slow mail server would
	hold chan struct{}
}

func newVerifyEmailStub() *verifyEmailStub {
	return &verifyEmailStub{sent: make(chan string, 10), welcome: make(chan string, 10)}
}

func (s *verifyEmailStub) SendEmailVerification(name string, email string, verifyID string) error {
	if s.hold != nil {
		<-s.hold
	}
	s.sent <- name + " " + email + " " + verifyID
	return s.err
}

func (s *verifyEmailStub) SendWelcome(name string, email string, verifyID string) error {
	s.welcome <- name + " " + email + " " + verifyID
	return s.err
}

func verifyRoutesHandler(auth *verifyAuthStub, required bool) http.Handler {
	return New(Service{
		Config: &Config{RequireVerifiedEmail: required},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		Email:  newVerifyEmailStub(),
		AccountServices: AccountServices{
			AuthDataSvc:  auth,
			AlertDataSvc: routeAlertStub{},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func TestEmailVerificationRoutes(t *testing.T) {
	do := func(handler http.Handler, method string, path string, body string) int {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec.Code
	}
	const resendBody = `{"email":"thor@example.com"}`

	t.Run("resend is offered only when verified emails are required", func(t *testing.T) {
		on := &verifyAuthStub{}
		off := &verifyAuthStub{}

		assert.Equal(t, http.StatusOK, do(verifyRoutesHandler(on, true), http.MethodPost, "/api/auth/verify/resend", resendBody))
		assert.NotEqual(t, http.StatusOK, do(verifyRoutesHandler(off, false), http.MethodPost, "/api/auth/verify/resend", resendBody))

		assert.Equal(t, []string{"thor@example.com"}, on.resendCalls)
		assert.Empty(t, off.resendCalls)
	})

	t.Run("resend needs no sign in", func(t *testing.T) {
		auth := &verifyAuthStub{}
		handler := verifyRoutesHandler(auth, true)

		// the cookie stub would panic if the route asked for a session
		assert.Equal(t, http.StatusOK, do(handler, http.MethodPost, "/api/auth/verify/resend", resendBody))
	})

	t.Run("verifying by link stays public", func(t *testing.T) {
		handler := verifyRoutesHandler(&verifyAuthStub{}, true)

		// reaches the handler, which refuses a body without a verify ID
		assert.Equal(t, http.StatusBadRequest, do(handler, http.MethodPatch, "/api/auth/verify", `{}`))
	})

	t.Run("only admins verify users", func(t *testing.T) {
		path := "/api/admin/users/" + otherUserID + "/verify"
		for _, tt := range []struct {
			userType   string
			wantStatus int
			wantCalls  []string
		}{
			{userType: thunderdome.AdminUserType, wantStatus: http.StatusOK, wantCalls: []string{otherUserID}},
			{userType: thunderdome.RegisteredUserType, wantStatus: http.StatusForbidden},
			{userType: thunderdome.GuestUserType, wantStatus: http.StatusForbidden},
		} {
			t.Run(tt.userType, func(t *testing.T) {
				auth := &verifyAuthStub{userType: tt.userType}

				assert.Equal(t, tt.wantStatus, do(verifyRoutesHandler(auth, false), http.MethodPatch, path, ""))
				assert.Equal(t, tt.wantCalls, auth.verified)
			})
		}
	})

	t.Run("admins verify users whether or not verified emails are required", func(t *testing.T) {
		path := "/api/admin/users/" + otherUserID + "/verify"
		for _, required := range []bool{true, false} {
			auth := &verifyAuthStub{userType: thunderdome.AdminUserType}

			assert.Equal(t, http.StatusOK, do(verifyRoutesHandler(auth, required), http.MethodPatch, path, ""))
		}
	})
}
