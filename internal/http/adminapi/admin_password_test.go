package adminapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type recoverPasswordStub struct {
	AuthDataSvc
	recovered []string
}

func (s *recoverPasswordStub) UserRecoverPassword(_ context.Context, userID string, _ string) (string, string, error) {
	s.recovered = append(s.recovered, userID)
	return "Thor", "thor@example.com", nil
}

type passwordUpdateEmailStub struct {
	EmailSvc
	sent []string
}

func (s *passwordUpdateEmailStub) SendPasswordUpdate(_ string, email string) error {
	s.sent = append(s.sent, "password "+email)
	return nil
}

type disconnectStub struct {
	disconnected []string
}

func (s *disconnectStub) DisconnectUser(userID string) {
	s.disconnected = append(s.disconnected, userID)
}

func TestAdminPasswordUpdateRecoversTheAccount(t *testing.T) {
	validate = validator.New()
	const userID = "9b1f6a77-9e5b-4c5e-8d2d-6a0e4f7b2c11"
	store, email, sockets := &recoverPasswordStub{}, &passwordUpdateEmailStub{}, &disconnectStub{}
	s := &Service{AuthDataSvc: store, Email: email, DisconnectUser: sockets.DisconnectUser, Logger: otelzap.New(zap.NewNop())}
	update := func(body string) int {
		r := httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(body))
		r = r.WithContext(context.WithValue(r.Context(), web.ContextKeyUserID, "admin-id"))
		r.SetPathValue("userId", userID)
		w := httptest.NewRecorder()
		s.handleAdminUpdateUserPassword()(w, r)
		return w.Code
	}

	assert.Equal(t, http.StatusBadRequest, update(`{"password1":"new-password","password2":"other"}`))
	assert.Empty(t, store.recovered)

	assert.Equal(t, http.StatusOK, update(`{"password1":"new-password","password2":"new-password"}`))
	assert.Equal(t, []string{userID}, store.recovered, "sessions, passkeys and login links go")
	assert.Equal(t, []string{userID}, sockets.disconnected)
	assert.Equal(t, []string{"password thor@example.com"}, email.sent)
}
