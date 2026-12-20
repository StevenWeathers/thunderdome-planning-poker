package authapi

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
)

type resetRequestStub struct {
	AuthDataSvc
	lookup string
}

func (s *resetRequestStub) UserResetRequest(_ context.Context, email string) (string, string, error) {
	s.lookup = email
	return "reset-id", "Victim", nil
}

type forgotPasswordEmailStub struct {
	EmailService
	recipient string
}

func (s *forgotPasswordEmailStub) SendForgotPassword(_ string, email string, _ string) error {
	s.recipient = email
	return nil
}

func TestHandleForgotPasswordRecipient(t *testing.T) {
	validate = validator.New()
	data := &resetRequestStub{}
	email := &forgotPasswordEmailStub{}
	s := &Service{AuthDataSvc: data, Email: email, Logger: otelzap.New(zap.NewNop())}
	w := httptest.NewRecorder()

	s.handleForgotPassword()(w,
		httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"email":"Vic!tim@example.com"}`)))

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "victim@example.com", data.lookup)
	// the reset link must never go to the address as typed
	assert.Equal(t, "victim@example.com", email.recipient)
}
