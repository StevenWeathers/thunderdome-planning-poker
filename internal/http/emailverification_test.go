package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func (s *verifyEmailStub) nothingSent(t *testing.T) {
	t.Helper()
	assert.Never(t, func() bool { return len(s.sent) > 0 || len(s.welcome) > 0 }, 50*time.Millisecond, 10*time.Millisecond)
}

func (s *verifyEmailStub) nextSent(t *testing.T) string {
	t.Helper()
	select {
	case msg := <-s.sent:
		return msg
	case <-time.After(2 * time.Second):
		require.FailNow(t, "no verification email was sent")
		return ""
	}
}

type verifyCookieStub struct {
	CookieManager
	sessionID string
	activeID  string
	cleared   bool
}

func (s *verifyCookieStub) CreateSessionCookie(_ http.ResponseWriter, sessionID string) error {
	s.sessionID = sessionID
	return nil
}

func (s *verifyCookieStub) ValidateUserCookie(http.ResponseWriter, *http.Request) (string, error) {
	return s.activeID, nil
}

func (s *verifyCookieStub) ClearUserCookies(http.ResponseWriter) { s.cleared = true }

func TestHandleLoginEmailNotVerified(t *testing.T) {
	validate = validator.New()
	const body = `{"email":"thor@example.com","password":"secret123"}`

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
		wantCookie string
	}{
		{name: "signs in", wantStatus: http.StatusOK, wantCookie: "session-id"},
		{name: "unverified is told so, and gets no session", err: thunderdome.ErrEmailNotVerified,
			wantStatus: http.StatusForbidden, wantCode: "EMAIL_NOT_VERIFIED"},
		{name: "wrapped unverified is told so", err: errors.Join(errors.New("context"), thunderdome.ErrEmailNotVerified),
			wantStatus: http.StatusForbidden, wantCode: "EMAIL_NOT_VERIFIED"},
		{name: "an organization requiring its SSO is told so", err: thunderdome.ErrSSORequired,
			wantStatus: http.StatusForbidden, wantCode: "SSO_REQUIRED"},
		{name: "wrong password is unchanged", err: errors.New("INVALID_PASSWORD"), wantStatus: http.StatusUnauthorized,
			wantCode: "INVALID_LOGIN"},
		{name: "unknown user is unchanged", err: errors.New("USER_NOT_FOUND"), wantStatus: http.StatusUnauthorized,
			wantCode: "INVALID_LOGIN"},
		{name: "disabled user is unchanged", err: errors.New("USER_DISABLED"), wantStatus: http.StatusUnauthorized,
			wantCode: "INVALID_LOGIN"},
		{name: "data error", err: errors.New("db down"), wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cookie := &verifyCookieStub{}
			s := &Service{
				Config:              &Config{},
				AuthDataSvc:         &verifyAuthStub{loginUser: &thunderdome.User{ID: "user-id"}, loginErr: tt.err},
				SubscriptionDataSvc: &magicLinkSubscriptionStub{},
				Cookie:              cookie,
				Logger:              otelzap.New(zap.NewNop()),
			}
			w := httptest.NewRecorder()

			s.handleLogin()(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantCookie, cookie.sessionID)
			if tt.wantCode != "" {
				assert.Contains(t, w.Body.String(), tt.wantCode)
			}
			if tt.err != nil && errors.Is(tt.err, thunderdome.ErrEmailNotVerified) {
				assert.NotContains(t, w.Body.String(), "sessionId", "a refused sign in must not hand out a session")
			}
		})
	}
}

func TestPasskeyLoginEmailNotVerified(t *testing.T) {
	t.Run("an unverified user is told so, and gets no session", func(t *testing.T) {
		h := newPasskeyHarness(t)
		auth := newSoftAuthenticator(t)
		require.Equal(t, http.StatusCreated, h.register(auth, "laptop"))
		h.store.loginErr = thunderdome.ErrEmailNotVerified

		code := h.login(auth)

		assert.Equal(t, http.StatusForbidden, code)
		assert.Empty(t, h.cookie.sessionID)
	})

	t.Run("a verified user signs in", func(t *testing.T) {
		h := newPasskeyHarness(t)
		auth := newSoftAuthenticator(t)
		require.Equal(t, http.StatusCreated, h.register(auth, "laptop"))

		code := h.login(auth)

		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, "session-id", h.cookie.sessionID)
	})
}

func TestHandleUserRegistrationRequiringVerifiedEmail(t *testing.T) {
	validate = validator.New()
	const body = `{"name":"Thor","email":"thor@example.com","password1":"secret123","password2":"secret123"}`

	tests := []struct {
		name         string
		required     bool
		activeUserID string
		deleteErr    error
		emailErr     error
		wantStatus   int
		wantSession  bool
		wantDeleted  []string
		wantWelcome  bool
		wantCleared  bool
		wantSockets  []string
	}{
		{name: "new account is not signed in", required: true, wantStatus: http.StatusOK, wantWelcome: true},
		{name: "guest becoming the account loses its sessions", required: true, activeUserID: "guest-id",
			wantStatus: http.StatusOK, wantWelcome: true, wantCleared: true,
			wantDeleted: []string{"user-id except ''"}, wantSockets: []string{"user-id"}},
		{name: "sessions that can't be ended fail the registration", required: true, activeUserID: "guest-id",
			deleteErr: errors.New("db down"), wantStatus: http.StatusInternalServerError,
			wantDeleted: []string{"user-id except ''"}},
		{name: "welcome email failure doesn't fail it", required: true, emailErr: errors.New("smtp down"),
			wantStatus: http.StatusOK, wantWelcome: true},
		{name: "signed in when not required", wantStatus: http.StatusOK, wantSession: true, wantWelcome: true},
		{name: "guest keeps its sessions when not required", activeUserID: "guest-id", wantStatus: http.StatusOK,
			wantSession: true, wantWelcome: true, wantCleared: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &verifyAuthStub{deleteErr: tt.deleteErr}
			email := newVerifyEmailStub()
			email.err = tt.emailErr
			cookie := &verifyCookieStub{activeID: tt.activeUserID}
			sockets := &socketStub{}
			s := &Service{
				Config:      &Config{AllowRegistration: true, RequireVerifiedEmail: tt.required},
				UserDataSvc: &createAccountStub{},
				AuthDataSvc: auth,
				Email:       email,
				Cookie:      cookie,
				Logger:      otelzap.New(zap.NewNop()),
				userSockets: []socketRevoker{sockets},
			}
			w := httptest.NewRecorder()

			s.handleUserRegistration()(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantSession, cookie.sessionID != "", "session cookie")
			assert.Equal(t, tt.wantSession, auth.createdSessions > 0, "session created")
			assert.Equal(t, tt.wantDeleted, auth.deletedSessions)
			assert.Equal(t, tt.wantCleared, cookie.cleared)
			assert.Equal(t, tt.wantSockets, sockets.disconnected)
			if tt.wantWelcome {
				assert.Len(t, email.welcome, 1)
			} else {
				assert.Empty(t, email.welcome, "no email when the registration failed")
			}
			if tt.wantStatus == http.StatusOK {
				assert.Contains(t, w.Body.String(), `"verified":false`, "the new account is unverified")
			}
		})
	}
}

func TestHandleVerificationResend(t *testing.T) {
	validate = validator.New()
	account := &thunderdome.User{ID: "user-id", Name: "Thor", Email: "thor@example.com"}

	tests := []struct {
		name       string
		body       string
		user       *thunderdome.User
		dataErr    error
		emailErr   error
		wantStatus int
		wantCalls  []string
		wantSent   string
	}{
		{name: "account gets a link", body: `{"email":"thor@example.com"}`, user: account, wantStatus: http.StatusOK,
			wantCalls: []string{"thor@example.com"}, wantSent: "Thor thor@example.com verify-id"},
		{name: "email is trimmed", body: `{"email":"  thor@example.com "}`, user: account, wantStatus: http.StatusOK,
			wantCalls: []string{"thor@example.com"}, wantSent: "Thor thor@example.com verify-id"},
		{name: "no account, verified, disabled or throttled sends nothing", body: `{"email":"loki@example.com"}`,
			wantStatus: http.StatusOK, wantCalls: []string{"loki@example.com"}},
		{name: "email failure is not revealed", body: `{"email":"thor@example.com"}`, user: account,
			emailErr: errors.New("smtp down"), wantStatus: http.StatusOK, wantCalls: []string{"thor@example.com"},
			wantSent: "Thor thor@example.com verify-id"},
		{name: "invalid email", body: `{"email":"thor"}`, wantStatus: http.StatusBadRequest},
		{name: "missing email", body: `{}`, wantStatus: http.StatusBadRequest},
		{name: "too long email", body: `{"email":"` + strings.Repeat("a", 320) + `@example.com"}`,
			wantStatus: http.StatusBadRequest},
		{name: "not json", body: `nope`, wantStatus: http.StatusBadRequest},
		{name: "data error", body: `{"email":"thor@example.com"}`, dataErr: errors.New("db down"),
			wantStatus: http.StatusInternalServerError, wantCalls: []string{"thor@example.com"}},
	}

	var successBody string
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &verifyAuthStub{resendUser: tt.user, resendID: "verify-id", resendErr: tt.dataErr}
			email := newVerifyEmailStub()
			email.err = tt.emailErr
			s := &Service{
				Config:              &Config{},
				AuthDataSvc:         auth,
				Email:               email,
				Logger:              otelzap.New(zap.NewNop()),
				verifyResendLimiter: newIPLimiter(100, time.Minute),
			}
			w := httptest.NewRecorder()

			s.handleVerificationResend()(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body)))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantCalls, auth.resendCalls)
			if tt.wantSent != "" {
				assert.Equal(t, tt.wantSent, email.nextSent(t))
			} else {
				email.nothingSent(t)
			}
			if w.Code == http.StatusOK {
				// every outcome must look the same to the client, so it can't be used to find accounts
				if successBody == "" {
					successBody = w.Body.String()
				}
				assert.Equal(t, successBody, w.Body.String())
			}
		})
	}
}

// how long sending takes would tell whether an account exists, if the response waited for it
func TestHandleVerificationResendDoesNotWaitForTheEmail(t *testing.T) {
	validate = validator.New()
	email := newVerifyEmailStub()
	email.hold = make(chan struct{})
	s := &Service{
		Config: &Config{},
		AuthDataSvc: &verifyAuthStub{
			resendUser: &thunderdome.User{ID: "user-id", Name: "Thor", Email: "thor@example.com"}, resendID: "verify-id",
		},
		Email:  email,
		Logger: otelzap.New(zap.NewNop()),
	}
	w := httptest.NewRecorder()
	responded := make(chan struct{})

	go func() {
		s.handleVerificationResend()(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"email":"thor@example.com"}`)))
		close(responded)
	}()

	select {
	case <-responded:
	case <-time.After(2 * time.Second):
		close(email.hold)
		require.FailNow(t, "the response waited for the email to be sent")
	}
	assert.Equal(t, http.StatusOK, w.Code)

	close(email.hold)
	assert.Equal(t, "Thor thor@example.com verify-id", email.nextSent(t))
}

func TestHandleVerificationResendIsRateLimited(t *testing.T) {
	validate = validator.New()
	newService := func() *Service {
		return &Service{
			Config:              &Config{},
			AuthDataSvc:         &verifyAuthStub{},
			Email:               newVerifyEmailStub(),
			Logger:              otelzap.New(zap.NewNop()),
			verifyResendLimiter: newIPLimiter(2, time.Minute),
		}
	}
	send := func(s *Service, remote string, forwarded string) int {
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"email":"thor@example.com"}`))
		r.RemoteAddr = remote
		if forwarded != "" {
			r.Header.Set("X-Forwarded-For", forwarded)
		}
		w := httptest.NewRecorder()
		s.handleVerificationResend()(w, r)
		return w.Code
	}

	t.Run("one address is limited, others are not", func(t *testing.T) {
		s := newService()

		assert.Equal(t, http.StatusOK, send(s, "203.0.113.5:1000", ""))
		assert.Equal(t, http.StatusOK, send(s, "203.0.113.5:1001", ""))
		assert.Equal(t, http.StatusTooManyRequests, send(s, "203.0.113.5:1002", ""))
		assert.Equal(t, http.StatusOK, send(s, "203.0.113.6:1000", ""))
	})

	t.Run("a spoofed forwarding header from an untrusted client doesn't dodge it", func(t *testing.T) {
		s := newService()

		send(s, "203.0.113.5:1000", "198.51.100.1")
		send(s, "203.0.113.5:1000", "198.51.100.2")

		assert.Equal(t, http.StatusTooManyRequests, send(s, "203.0.113.5:1000", "198.51.100.3"))
	})

	t.Run("a limited request does not reach the data service", func(t *testing.T) {
		s := newService()
		auth := s.AuthDataSvc.(*verifyAuthStub)
		send(s, "203.0.113.5:1000", "")
		send(s, "203.0.113.5:1000", "")
		require.Len(t, auth.resendCalls, 2)

		send(s, "203.0.113.5:1000", "")

		assert.Len(t, auth.resendCalls, 2)
	})
}

func TestHandleAdminVerifyUser(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name       string
		userID     string
		err        error
		wantStatus int
		wantCalls  []string
	}{
		{name: "verifies", userID: otherUserID, wantStatus: http.StatusOK, wantCalls: []string{otherUserID}},
		{name: "not a uuid", userID: "nope", wantStatus: http.StatusBadRequest},
		{name: "unknown user", userID: otherUserID, err: thunderdome.ErrUserNotFound, wantStatus: http.StatusNotFound,
			wantCalls: []string{otherUserID}},
		{name: "data error", userID: otherUserID, err: errors.New("db down"), wantStatus: http.StatusInternalServerError,
			wantCalls: []string{otherUserID}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &verifyAuthStub{verifyErr: tt.err}
			s := &Service{Config: &Config{}, AuthDataSvc: auth, Logger: otelzap.New(zap.NewNop())}
			r := httptest.NewRequest(http.MethodPatch, "/", nil)
			r = r.WithContext(context.WithValue(r.Context(), contextKeyUserID, ownerUserID))
			r.SetPathValue("userId", tt.userID)
			w := httptest.NewRecorder()

			s.handleAdminVerifyUser()(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantCalls, auth.verified)
		})
	}
}

func verifyRoutesHandler(auth *verifyAuthStub, required bool) http.Handler {
	return New(Service{
		Config:            &Config{RequireVerifiedEmail: required},
		Logger:            otelzap.New(zap.NewNop()),
		Cookie:            routeCookieStub{},
		AuthDataSvc:       auth,
		AlertDataSvc:      routeAlertStub{},
		PokerDataSvc:      routePokerStub{},
		RetroDataSvc:      routeRetroStub{},
		StoryboardDataSvc: routeStoryboardStub{},
		Email:             newVerifyEmailStub(),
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
