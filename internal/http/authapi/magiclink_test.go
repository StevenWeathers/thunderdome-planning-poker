package authapi

import (
	"context"
	"errors"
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

type magicLinkAuthStub struct {
	AuthDataSvc
	request *thunderdome.MagicLinkRequest
	mfa     bool
	err     error
}

func (s *magicLinkAuthStub) CreateMagicLink(context.Context, string, bool) (*thunderdome.MagicLinkRequest, error) {
	return s.request, s.err
}

func (s *magicLinkAuthStub) AuthUserMagicLink(context.Context, string) (*thunderdome.User, *thunderdome.Credential, string, error) {
	if s.err != nil {
		return nil, nil, "", s.err
	}
	return &thunderdome.User{ID: "user-id"}, &thunderdome.Credential{MFAEnabled: s.mfa}, "session-id", nil
}

type magicLinkEmailStub struct {
	EmailService
	sent []string
	err  error
}

func (s *magicLinkEmailStub) SendMagicLink(_ string, email string, token string) error {
	s.sent = append(s.sent, "link "+email+" "+token)
	return s.err
}

func (s *magicLinkEmailStub) SendMagicLinkNoAccount(email string, _ bool) error {
	s.sent = append(s.sent, "no account "+email)
	return s.err
}

type magicLinkCookieStub struct {
	CookieManager
	sessionID string
}

func (s *magicLinkCookieStub) CreateSessionCookie(_ http.ResponseWriter, sessionID string) error {
	s.sessionID = sessionID
	return nil
}

type magicLinkSubscriptionStub struct {
	SubscriptionDataSvc
}

func (s *magicLinkSubscriptionStub) CheckActiveSubscriber(context.Context, string) error {
	return errors.New("not subscribed")
}

func TestHandleMagicLinkRequest(t *testing.T) {
	validate = validator.New()

	account := &thunderdome.MagicLinkRequest{Email: "thor@example.com", Token: "token"}
	noAccount := &thunderdome.MagicLinkRequest{Email: "loki@example.com"}

	tests := []struct {
		name       string
		body       string
		request    *thunderdome.MagicLinkRequest
		dataErr    error
		emailErr   error
		wantStatus int
		wantSent   []string
	}{
		{name: "account gets a link", body: `{"email":"thor@example.com"}`, request: account,
			wantStatus: http.StatusOK, wantSent: []string{"link thor@example.com token"}},
		{name: "no account gets a notice", body: `{"email":"loki@example.com"}`, request: noAccount,
			wantStatus: http.StatusOK, wantSent: []string{"no account loki@example.com"}},
		{name: "throttled sends nothing", body: `{"email":"thor@example.com"}`, wantStatus: http.StatusOK},
		{name: "email failure is not revealed", body: `{"email":"thor@example.com"}`, request: account,
			emailErr: errors.New("smtp down"), wantStatus: http.StatusOK, wantSent: []string{"link thor@example.com token"}},
		{name: "invalid email", body: `{"email":"thor"}`, wantStatus: http.StatusBadRequest},
		{name: "data error", body: `{"email":"thor@example.com"}`, dataErr: errors.New("db down"),
			wantStatus: http.StatusInternalServerError},
	}

	var successBody string
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			email := &magicLinkEmailStub{err: tt.emailErr}
			s := &Service{
				Config:      &Config{},
				AuthDataSvc: &magicLinkAuthStub{request: tt.request, err: tt.dataErr},
				Email:       email,
				Logger:      otelzap.New(zap.NewNop()),
			}
			w := httptest.NewRecorder()

			s.handleMagicLinkRequest()(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body)))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantSent, email.sent)
			if w.Code == http.StatusOK {
				// every outcome must look the same to the client
				if successBody == "" {
					successBody = w.Body.String()
				}
				assert.Equal(t, successBody, w.Body.String())
			}
		})
	}
}

func TestHandleMagicLinkLogin(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name       string
		body       string
		mfa        bool
		err        error
		wantStatus int
		wantCookie string
	}{
		{name: "valid token sets session cookie", body: `{"token":"abc"}`, wantStatus: http.StatusOK,
			wantCookie: "session-id"},
		{name: "MFA user gets no cookie yet", body: `{"token":"abc"}`, mfa: true, wantStatus: http.StatusOK},
		{name: "invalid token", body: `{"token":"abc"}`, err: thunderdome.ErrMagicLinkInvalid,
			wantStatus: http.StatusUnauthorized},
		{name: "an organization requiring its SSO is told so", body: `{"token":"abc"}`, err: thunderdome.ErrSSORequired,
			wantStatus: http.StatusForbidden},
		{name: "missing token", body: `{}`, wantStatus: http.StatusBadRequest},
		{name: "data error", body: `{"token":"abc"}`, err: errors.New("db down"),
			wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cookie := &magicLinkCookieStub{}
			s := &Service{
				AuthDataSvc:         &magicLinkAuthStub{mfa: tt.mfa, err: tt.err},
				SubscriptionDataSvc: &magicLinkSubscriptionStub{},
				Cookie:              cookie,
				Logger:              otelzap.New(zap.NewNop()),
			}
			w := httptest.NewRecorder()

			s.handleMagicLinkLogin()(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body)))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantCookie, cookie.sessionID)
		})
	}
}
