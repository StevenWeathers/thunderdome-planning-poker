package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type createAccountStub struct {
	UserDataSvc
	created  bool
	password string
}

func (s *createAccountStub) CreateUserRegistered(_ context.Context, name string, email string, password string, _ string) (*thunderdome.User, string, error) {
	s.created, s.password = true, password
	return &thunderdome.User{ID: "user-id", Name: name, Email: email}, "verify-id", nil
}

func (s *createAccountStub) CreateUser(_ context.Context, name string, email string, password string) (*thunderdome.User, string, error) {
	s.created, s.password = true, password
	return &thunderdome.User{ID: "user-id", Name: name, Email: email}, "verify-id", nil
}

type createAccountEmailStub struct {
	EmailService
	sent *[]string
}

func (s createAccountEmailStub) SendWelcome(string, string, string) error {
	*s.sent = append(*s.sent, "welcome")
	return nil
}

func (s createAccountEmailStub) SendRegistrationLink(_ string, email string, token string) error {
	*s.sent = append(*s.sent, "link "+email+" "+token)
	return nil
}

type createAccountAuthStub struct {
	AuthDataSvc
	google string
}

func (s createAccountAuthStub) HasGoogleAccount(_ context.Context, email string) (bool, error) {
	return email == s.google, nil
}

func (s createAccountAuthStub) CreateSession(context.Context, string, bool) (string, error) {
	return "session-id", nil
}

func (s createAccountAuthStub) CreateRegistrationMagicLink(context.Context, string, string) (string, error) {
	return "token", nil
}

type createAccountCookieStub struct {
	CookieManager
	loggedIn *bool
}

func (s createAccountCookieStub) ValidateUserCookie(http.ResponseWriter, *http.Request) (string, error) {
	return "", nil
}

func (s createAccountCookieStub) CreateSessionCookie(http.ResponseWriter, string) error {
	*s.loggedIn = true
	return nil
}

func TestCreateAccountPasswords(t *testing.T) {
	validate = validator.New()

	const (
		noPassword = `{"name":"Thor","email":"thor@example.com"}`
		blank      = `{"name":"Thor","email":"thor@example.com","password1":"","password2":""}`
		password   = `{"name":"Thor","email":"thor@example.com","password1":"secret123","password2":"secret123"}`
		badEmail   = `{"name":"Thor","email":"thor"}`
		googleUser = `{"name":"Thor","email":"Google@example.com","password1":"secret123","password2":"secret123"}`
	)

	tests := []struct {
		name         string
		required     bool
		body         string
		wantStatus   int
		wantPassword string
	}{
		{name: "no password needed when link is required", required: true, body: noPassword, wantStatus: http.StatusOK},
		{name: "blank passwords when link is required", required: true, body: blank, wantStatus: http.StatusOK},
		{name: "a sent password is ignored when link is required", required: true, body: password,
			wantStatus: http.StatusOK},
		{name: "email still validated when link is required", required: true, body: badEmail,
			wantStatus: http.StatusBadRequest},
		{name: "Google user's email is taken when link is required", required: true, body: googleUser,
			wantStatus: http.StatusConflict},
		{name: "Google accounts stay separate otherwise", body: googleUser, wantStatus: http.StatusOK,
			wantPassword: "secret123"},
		{name: "password needed otherwise", body: noPassword, wantStatus: http.StatusBadRequest},
		{name: "password stored otherwise", body: password, wantStatus: http.StatusOK, wantPassword: "secret123"},
	}

	handlers := map[string]func(*Service) http.Handler{
		"registration": func(s *Service) http.Handler {
			mux := http.NewServeMux()
			s.signIn().RegisterAccountRoutes(mux, "")
			return mux
		},
		"admin create": func(s *Service) http.Handler { return s.adminAPI().HandleUserCreate() },
	}

	for handlerName, handler := range handlers {
		for _, tt := range tests {
			t.Run(handlerName+": "+tt.name, func(t *testing.T) {
				users := &createAccountStub{}
				var sent []string
				var loggedIn bool
				s := &Service{
					Config: &Config{AllowRegistration: true, MagicLinkRequired: tt.required},
					Email:  createAccountEmailStub{sent: &sent},
					Cookie: createAccountCookieStub{loggedIn: &loggedIn},
					Logger: otelzap.New(zap.NewNop()),
					AccountServices: AccountServices{
						UserDataSvc: users,
						AuthDataSvc: createAccountAuthStub{google: "google@example.com"},
					},
				}
				req := httptest.NewRequest(http.MethodPost, "/api/auth/register", strings.NewReader(tt.body))
				req = req.WithContext(context.WithValue(req.Context(), contextKeyUserID, "admin-id"))
				w := httptest.NewRecorder()

				handler(s).ServeHTTP(w, req)

				assert.Equal(t, tt.wantStatus, w.Code)
				assert.Equal(t, tt.wantStatus == http.StatusOK, users.created)
				assert.Equal(t, tt.wantPassword, users.password)

				// a required link is the only way into a self registered account
				registered := handlerName == "registration" && tt.wantStatus == http.StatusOK
				assert.Equal(t, registered && !tt.required, loggedIn)
				if registered && tt.required {
					assert.Equal(t, []string{"link thor@example.com token"}, sent)
				}
			})
		}
	}
}
