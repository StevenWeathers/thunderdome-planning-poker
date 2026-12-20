package authapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type mfaSetupAuthStub struct {
	AuthDataSvc
	reauthErr   error
	validateErr error
	reauthPass  string
	enabled     bool
}

func (s *mfaSetupAuthStub) ReauthUser(_ context.Context, _ string, password string, _ string) error {
	s.reauthPass = password
	return s.reauthErr
}

func (s *mfaSetupAuthStub) MFASetupValidate(context.Context, string, string, string) error {
	s.enabled = s.validateErr == nil
	return s.validateErr
}

func TestHandleMFASetupValidate(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name        string
		body        string
		reauthErr   error
		validateErr error
		wantStatus  int
		wantEnabled bool
		wantResult  string
	}{
		{name: "the right password turns it on", body: `{"secret":"s","passcode":"123456","password":"p"}`,
			wantStatus: http.StatusOK, wantEnabled: true, wantResult: "SUCCESS"},
		{name: "a wrong password leaves it off", body: `{"secret":"s","passcode":"123456","password":"x"}`,
			reauthErr: thunderdome.ErrReauthFailed, wantStatus: http.StatusForbidden},
		{name: "a passwordless account is told to set one", body: `{"secret":"s","passcode":"123456"}`,
			reauthErr: thunderdome.ErrReauthNeedsPassword, wantStatus: http.StatusForbidden},
		{name: "a wrong code is reported as before", body: `{"secret":"s","passcode":"1","password":"p"}`,
			validateErr: errors.New("INVALID_AUTHENTICATOR_TOKEN"), wantStatus: http.StatusOK,
			wantResult: "INVALID_AUTHENTICATOR_TOKEN"},
		{name: "no secret is refused", body: `{"passcode":"1","password":"p"}`, wantStatus: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &mfaSetupAuthStub{reauthErr: tt.reauthErr, validateErr: tt.validateErr}
			s := &Service{Config: &Config{}, AuthDataSvc: auth, Logger: otelzap.New(zap.NewNop())}
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			r = r.WithContext(context.WithValue(r.Context(), web.ContextKeyUserID, "user-id"))
			w := httptest.NewRecorder()

			s.handleMFASetupValidate()(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantEnabled, auth.enabled)
			if tt.wantResult != "" {
				assert.Contains(t, w.Body.String(), tt.wantResult)
			}
		})
	}

	t.Run("guesses are limited", func(t *testing.T) {
		auth := &mfaSetupAuthStub{reauthErr: thunderdome.ErrReauthFailed}
		s := &Service{Config: &Config{}, AuthDataSvc: auth, reauthLimiter: ratelimit.New(1, time.Minute),
			Logger: otelzap.New(zap.NewNop())}
		call := func() int {
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"secret":"s","passcode":"1","password":"x"}`))
			r = r.WithContext(context.WithValue(r.Context(), web.ContextKeyUserID, "user-id"))
			w := httptest.NewRecorder()
			s.handleMFASetupValidate()(w, r)
			return w.Code
		}

		assert.Equal(t, http.StatusForbidden, call())
		assert.Equal(t, http.StatusTooManyRequests, call())
		assert.False(t, auth.enabled)
	})
}
