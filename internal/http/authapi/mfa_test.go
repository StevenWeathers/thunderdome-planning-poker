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

type mfaValidateStub struct {
	AuthDataSvc
	err error
}

func (s mfaValidateStub) MFATokenValidate(context.Context, string, string) error { return s.err }

type mfaLockoutEmailStub struct {
	EmailService
	sent []string
	err  error
}

func (s *mfaLockoutEmailStub) SendMFALockout(_ string, email string, _ int, _ bool, _ bool) error {
	s.sent = append(s.sent, email)
	return s.err
}

func TestHandleMFALoginFailures(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantError  string
		emailErr   error
		wantSent   []string
	}{
		{name: "wrong passcode", err: errors.New("INVALID_AUTHENTICATOR_TOKEN"),
			wantStatus: http.StatusUnauthorized, wantError: "INVALID_AUTHENTICATOR_TOKEN"},
		{name: "too many attempts", err: thunderdome.ErrMFAAttemptsExceeded,
			wantStatus: http.StatusTooManyRequests, wantError: "MFA_ATTEMPTS_EXCEEDED"},
		{name: "new lockout emails the user", err: &thunderdome.MFALockoutError{Email: "thor@example.com"},
			wantStatus: http.StatusTooManyRequests, wantError: "MFA_ATTEMPTS_EXCEEDED",
			wantSent: []string{"thor@example.com"}},
		{name: "email failure still locks out", err: &thunderdome.MFALockoutError{Email: "thor@example.com"},
			emailErr: errors.New("smtp down"), wantStatus: http.StatusTooManyRequests,
			wantError: "MFA_ATTEMPTS_EXCEEDED", wantSent: []string{"thor@example.com"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			email := &mfaLockoutEmailStub{err: tt.emailErr}
			s := &Service{
				Config: &Config{}, Email: email,
				AuthDataSvc: mfaValidateStub{err: tt.err}, Logger: otelzap.New(zap.NewNop()),
			}
			w := httptest.NewRecorder()

			s.handleMFALogin()(w, httptest.NewRequest(http.MethodPost, "/",
				strings.NewReader(`{"passcode":"123456","sessionId":"session"}`)))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.wantError)
			assert.Equal(t, tt.wantSent, email.sent)
		})
	}
}
