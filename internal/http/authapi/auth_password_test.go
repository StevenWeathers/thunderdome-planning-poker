package authapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// passwordChangeStub accepts only "current-password" for a user with one, and records changes
type passwordChangeStub struct {
	AuthDataSvc
	noPassword bool
	changed    []string
}

func (s *passwordChangeStub) UserUpdatePassword(_ context.Context, userID string, current string, password string) (string, string, error) {
	if s.noPassword {
		return "", "", thunderdome.ErrPasswordNotSet
	}
	if current != "current-password" {
		return "", "", thunderdome.ErrPasswordIncorrect
	}
	s.changed = append(s.changed, userID+":"+password)
	return "Thor", "thor@example.com", nil
}

type passwordEmailStub struct {
	EmailService
	sent []string
}

func (s *passwordEmailStub) SendPasswordUpdate(_ string, email string) error {
	s.sent = append(s.sent, email)
	return nil
}

func TestHandleUpdatePassword(t *testing.T) {
	validate = validator.New()
	const userID = "9f5a1c3e-6f0a-4d4e-8a55-3b1c2d7e8f90"
	valid := map[string]string{"currentPassword": "current-password", "password1": "new-password", "password2": "new-password"}

	tests := []struct {
		name        string
		body        map[string]string
		noPassword  bool
		wantStatus  int
		wantError   string
		wantChanged []string
	}{
		{name: "changes the password with the current one", body: valid, wantStatus: http.StatusOK,
			wantChanged: []string{userID + ":new-password"}},
		{name: "a wrong current password is refused", wantStatus: http.StatusForbidden,
			wantError: "INVALID_CURRENT_PASSWORD", body: map[string]string{
				"currentPassword": "guess", "password1": "new-password", "password2": "new-password"}},
		{name: "a missing current password is refused", wantStatus: http.StatusForbidden,
			wantError: "INVALID_CURRENT_PASSWORD", body: map[string]string{
				"password1": "new-password", "password2": "new-password"}},
		{name: "an account without a password is sent to Forgot Password", body: valid, noPassword: true,
			wantStatus: http.StatusForbidden, wantError: "PASSWORD_NOT_SET"},
		{name: "the new passwords must match", wantStatus: http.StatusBadRequest, body: map[string]string{
			"currentPassword": "current-password", "password1": "new-password", "password2": "other-password"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &passwordChangeStub{noPassword: tt.noPassword}
			email := &passwordEmailStub{}
			s := &Service{
				Config: &Config{}, AuthDataSvc: store, Email: email, Logger: otelzap.New(zap.NewNop()),
				passwordChangeLimiter: ratelimit.New(5, 15*time.Minute),
			}

			code, errCode := callUpdatePassword(t, s, userID, tt.body)

			assert.Equal(t, tt.wantStatus, code)
			if tt.wantError != "" {
				assert.Equal(t, tt.wantError, errCode)
			}
			assert.Equal(t, tt.wantChanged, store.changed)
			if tt.wantChanged != nil {
				assert.Equal(t, []string{"thor@example.com"}, email.sent, "the owner is told")
			} else {
				assert.Empty(t, email.sent)
			}
		})
	}

	t.Run("guesses are limited per user, even the right one waits", func(t *testing.T) {
		store := &passwordChangeStub{}
		s := &Service{
			Config: &Config{}, AuthDataSvc: store, Email: &passwordEmailStub{}, Logger: otelzap.New(zap.NewNop()),
			passwordChangeLimiter: ratelimit.New(2, time.Minute),
		}
		wrong := map[string]string{"currentPassword": "guess", "password1": "new-password", "password2": "new-password"}

		for range 2 {
			code, _ := callUpdatePassword(t, s, userID, wrong)
			assert.Equal(t, http.StatusForbidden, code)
		}
		code, errCode := callUpdatePassword(t, s, userID, valid)
		assert.Equal(t, http.StatusTooManyRequests, code)
		assert.Equal(t, "RATE_LIMITED", errCode)
		assert.Empty(t, store.changed)

		code, _ = callUpdatePassword(t, s, "another-user", valid)
		assert.Equal(t, http.StatusOK, code, "another user has their own limit")
	})
}

// callUpdatePassword changes the password as the user and returns the status and error code
func callUpdatePassword(t *testing.T, s *Service, userID string, body map[string]string) (int, string) {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	r := httptest.NewRequest(http.MethodPatch, "/", bytes.NewReader(raw))
	r = r.WithContext(context.WithValue(r.Context(), web.ContextKeyUserID, userID))
	w := httptest.NewRecorder()

	s.handleUpdatePassword()(w, r)

	var res struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &res)

	return w.Code, res.Error
}
