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

type mfaRemoveAuthStub struct {
	AuthDataSvc
	reauthErr error
	removeErr error
	removed   bool
}

func (s *mfaRemoveAuthStub) ReauthUser(context.Context, string, string, string) error {
	return s.reauthErr
}

func (s *mfaRemoveAuthStub) MFARemove(context.Context, string) error {
	s.removed = s.removeErr == nil
	return s.removeErr
}

type mfaRemoveEmailStub struct {
	EmailService
	sent []string
}

func (s *mfaRemoveEmailStub) SendMFARemoved(_ string, email string, _ time.Time) error {
	s.sent = append(s.sent, "removed "+email)
	return nil
}

func (s *mfaRemoveEmailStub) SendMFALockout(_ string, email string, _ int, _ bool, _ bool) error {
	s.sent = append(s.sent, "lockout "+email)
	return nil
}

func TestHandleMFARemove(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name        string
		body        string
		reauthErr   error
		removeErr   error
		wantStatus  int
		wantRemoved bool
		wantSent    []string
	}{
		{name: "confirmed removes it and tells the user", body: `{"password":"p","passcode":"123456"}`,
			wantStatus: http.StatusOK, wantRemoved: true, wantSent: []string{"removed thor@example.com"}},
		{name: "wrong password or code leaves it on", body: `{"password":"x","passcode":"1"}`,
			reauthErr: thunderdome.ErrReauthFailed, wantStatus: http.StatusForbidden},
		{name: "a lockout is a 429 and emails the user", body: `{"password":"p","passcode":"1"}`,
			reauthErr:  &thunderdome.MFALockoutError{Email: "thor@example.com", Minutes: 15},
			wantStatus: http.StatusTooManyRequests, wantSent: []string{"lockout thor@example.com"}},
		{name: "no body is refused", body: ``, wantStatus: http.StatusBadRequest},
		{name: "data error", body: `{"password":"p","passcode":"123456"}`, removeErr: errors.New("db down"),
			wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &mfaRemoveAuthStub{reauthErr: tt.reauthErr, removeErr: tt.removeErr}
			email := &mfaRemoveEmailStub{}
			s := &Service{
				Config:      &Config{},
				AuthDataSvc: auth,
				UserDataSvc: passkeyUserStub{},
				Email:       email,
				Logger:      otelzap.New(zap.NewNop()),
			}
			r := httptest.NewRequest(http.MethodDelete, "/", strings.NewReader(tt.body))
			r = r.WithContext(context.WithValue(r.Context(), web.ContextKeyUserID, "user-id"))
			w := httptest.NewRecorder()

			s.handleMFARemove()(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantRemoved, auth.removed)
			assert.Equal(t, tt.wantSent, email.sent)
		})
	}

	t.Run("guesses are limited", func(t *testing.T) {
		auth := &mfaRemoveAuthStub{reauthErr: thunderdome.ErrReauthFailed}
		s := &Service{Config: &Config{}, AuthDataSvc: auth, reauthLimiter: ratelimit.New(1, time.Minute),
			Logger: otelzap.New(zap.NewNop())}
		call := func() int {
			r := httptest.NewRequest(http.MethodDelete, "/", strings.NewReader(`{"password":"x"}`))
			r = r.WithContext(context.WithValue(r.Context(), web.ContextKeyUserID, "user-id"))
			w := httptest.NewRecorder()
			s.handleMFARemove()(w, r)
			return w.Code
		}

		assert.Equal(t, http.StatusForbidden, call())
		assert.Equal(t, http.StatusTooManyRequests, call())
	})
}
