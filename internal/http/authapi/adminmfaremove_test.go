package authapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type adminMFARemoveAuthStub struct {
	AuthDataSvc
	removeErr  error
	sessionErr error
	calls      []string
}

func (s *adminMFARemoveAuthStub) MFARemove(_ context.Context, userID string) error {
	if s.removeErr == nil {
		s.calls = append(s.calls, "remove "+userID)
	}
	return s.removeErr
}

func (s *adminMFARemoveAuthStub) DeleteUserSessionsExcept(_ context.Context, userID string, keep string) error {
	if s.sessionErr == nil {
		s.calls = append(s.calls, "end sessions "+userID+" except "+keep)
	}
	return s.sessionErr
}

type adminMFARemoveUserStub struct {
	UserDataSvc
	mfa bool
	err error
}

func (s adminMFARemoveUserStub) GetUserByID(_ context.Context, userID string) (*thunderdome.User, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &thunderdome.User{ID: userID, Email: "thor@example.com", Name: "Thor", MFAEnabled: &s.mfa}, nil
}

type adminMFARemoveEmailStub struct {
	EmailService
	err  error
	sent []string
}

func (s *adminMFARemoveEmailStub) SendAdminMFARemoved(_ string, email string, _ time.Time) error {
	s.sent = append(s.sent, email)
	return s.err
}

func TestHandleAdminMFARemove(t *testing.T) {
	validate = validator.New()

	const adminID = "0f2b4b8e-1c2d-4e5f-8a9b-0c1d2e3f4a5b"
	const userID = "3b8e2a52-3a53-4d7e-bf5c-0f6c5f0e9a11"
	done := []string{"end sessions " + userID + " except ", "remove " + userID}

	tests := []struct {
		name       string
		userID     string
		mfaOff     bool
		userErr    error
		removeErr  error
		sessionErr error
		emailErr   error
		wantStatus int
		wantCalls  []string
		wantSent   []string
		wantKicked []string
	}{
		{name: "removes it, ends sessions and tells the user", userID: userID, wantStatus: http.StatusOK,
			wantCalls: done, wantSent: []string{"thor@example.com"}, wantKicked: []string{userID}},
		{name: "a failed email doesn't fail the request", userID: userID, emailErr: errors.New("smtp down"),
			wantStatus: http.StatusOK, wantCalls: done, wantSent: []string{"thor@example.com"}, wantKicked: []string{userID}},
		{name: "an invalid user ID is refused", userID: "nope", wantStatus: http.StatusBadRequest},
		{name: "admins can't remove their own", userID: adminID, wantStatus: http.StatusForbidden},
		{name: "unknown user", userID: userID, userErr: fmt.Errorf("get: %w", thunderdome.ErrUserNotFound),
			wantStatus: http.StatusNotFound},
		{name: "MFA not on", userID: userID, mfaOff: true, wantStatus: http.StatusBadRequest},
		{name: "user lookup error", userID: userID, userErr: errors.New("db down"),
			wantStatus: http.StatusInternalServerError},
		// sessions end first, so a failure never leaves MFA off with them alive, and can be retried
		{name: "remove error", userID: userID, removeErr: errors.New("db down"),
			wantStatus: http.StatusInternalServerError, wantCalls: done[:1], wantKicked: []string{userID}},
		{name: "session error leaves MFA on", userID: userID, sessionErr: errors.New("db down"),
			wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &adminMFARemoveAuthStub{removeErr: tt.removeErr, sessionErr: tt.sessionErr}
			email := &adminMFARemoveEmailStub{err: tt.emailErr}
			var kicked []string
			s := &Service{
				Config:         &Config{},
				AuthDataSvc:    auth,
				UserDataSvc:    adminMFARemoveUserStub{mfa: !tt.mfaOff, err: tt.userErr},
				Email:          email,
				Logger:         otelzap.New(zap.NewNop()),
				DisconnectUser: func(userID string) { kicked = append(kicked, userID) },
			}
			r := httptest.NewRequest(http.MethodDelete, "/", nil)
			r.SetPathValue("userId", tt.userID)
			r = r.WithContext(context.WithValue(r.Context(), web.ContextKeyUserID, adminID))
			w := httptest.NewRecorder()

			s.handleAdminMFARemove()(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantCalls, auth.calls)
			assert.Equal(t, tt.wantSent, email.sent)
			assert.Equal(t, tt.wantKicked, kicked)
		})
	}
}
