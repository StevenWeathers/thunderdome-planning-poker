package userapi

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

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type emailChangeUserStub struct {
	UserDataSvc
	confirmed bool
	err       error
}

func (s *emailChangeUserStub) GetUserByID(context.Context, string) (*thunderdome.User, error) {
	return &thunderdome.User{Name: "Thor", Email: "current@example.com"}, nil
}

func (s *emailChangeUserStub) StartNewEmailVerification(context.Context, string, string, string) (string, error) {
	return "token", s.err
}

func (s *emailChangeUserStub) ConfirmEmailChange(context.Context, string, string) (string, error) {
	s.confirmed = true
	return "new@example.com", s.err
}

type emailChangeEmailStub struct {
	EmailService
	sent []string
}

func (s *emailChangeEmailStub) SendNewEmailVerification(_ string, email string, token string) error {
	s.sent = append(s.sent, "verify "+email+" "+token)
	return nil
}

func (s *emailChangeEmailStub) SendEmailChangeConfirmation(_ string, email string, newEmail string) error {
	s.sent = append(s.sent, "notify "+email+" "+newEmail)
	return nil
}

func TestHandleEmailChange(t *testing.T) {
	validate = validator.New()
	const id = "6f1b0c2e-2d6a-4f0b-9a55-6c2f1a7d9b10"

	tests := []struct {
		name          string
		handler       func(*Service) http.HandlerFunc
		body          string
		err           error
		wantStatus    int
		wantConfirmed bool
		wantSent      []string
	}{
		{name: "new email is sent a link and nothing changes", handler: (*Service).handleChangeEmailAction,
			body: `{"email":"New@example.com"}`, wantStatus: http.StatusOK,
			wantSent: []string{"verify new@example.com token"}},
		{name: "rejected change sends nothing", handler: (*Service).handleChangeEmailAction,
			body: `{"email":"new@example.com"}`, err: errors.New("in use"), wantStatus: http.StatusInternalServerError},
		{name: "confirming changes the email and notifies the old one", handler: (*Service).handleChangeEmailConfirm,
			wantStatus: http.StatusOK, wantConfirmed: true,
			wantSent: []string{"notify current@example.com new@example.com"}},
		{name: "bad token", handler: (*Service).handleChangeEmailConfirm, err: errors.New("expired"),
			wantStatus: http.StatusInternalServerError, wantConfirmed: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := &emailChangeUserStub{err: tt.err}
			email := &emailChangeEmailStub{}
			s := &Service{Config: &Config{}, UserDataSvc: users, Email: email, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("userId", id)
			req.SetPathValue("changeId", id)
			req.SetPathValue("token", id)
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, id))
			w := httptest.NewRecorder()

			tt.handler(s)(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantConfirmed, users.confirmed)
			assert.Equal(t, tt.wantSent, email.sent)
		})
	}
}
