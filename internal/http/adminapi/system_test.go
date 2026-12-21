package adminapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type databaseStub struct{ pingErr, versionErr error }

func (s databaseStub) Ping(context.Context) error { return s.pingErr }

func (s databaseStub) MigrateVersion(context.Context) (int64, error) {
	return 20261221161511, s.versionErr
}

type jobStatusStub struct{ err error }

func (s jobStatusStub) Status(context.Context) ([]*thunderdome.JobStatus, error) {
	return []*thunderdome.JobStatus{{Name: "team_digests", DisabledReason: thunderdome.JobOffSMTP}}, s.err
}

type adminUserStub struct {
	UserDataSvc
	email string
	err   error
}

func (s adminUserStub) GetUserByID(_ context.Context, userID string) (*thunderdome.User, error) {
	return &thunderdome.User{ID: userID, Name: "Ada", Email: s.email}, s.err
}

type testEmailStub struct {
	EmailSvc
	sentTo []string
	err    error
}

func (s *testEmailStub) SendTest(_ string, userEmail string) error {
	s.sentTo = append(s.sentTo, userEmail)
	return s.err
}

func systemService() *Service {
	return &Service{
		Logger: otelzap.New(zap.NewNop()),
		Config: &Config{SMTPEnabled: true, Version: "5.0.0", WebsocketBus: "redis", StorageBackend: "s3"},

		Database:    databaseStub{},
		Jobs:        jobStatusStub{},
		UserDataSvc: adminUserStub{email: "ada@example.com"},
		Email:       &testEmailStub{},
	}
}

func serveSystem(handler http.HandlerFunc, method string) *httptest.ResponseRecorder {
	ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequestWithContext(ctx, method, "/", nil))

	return rec
}

func systemStatus(t *testing.T, s *Service) thunderdome.SystemStatus {
	t.Helper()
	rec := serveSystem(s.handleGetSystemStatus(), http.MethodGet)
	require.Equal(t, http.StatusOK, rec.Code)
	var body struct {
		Data thunderdome.SystemStatus `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	return body.Data
}

func TestHandleGetSystemStatus(t *testing.T) {
	status := systemStatus(t, systemService())
	assert.Equal(t, "5.0.0", status.Version)
	assert.Equal(t, "redis", status.WebsocketBus)
	assert.Equal(t, "s3", status.StorageBackend)
	assert.True(t, status.SMTPEnabled)
	assert.True(t, status.DatabaseReachable)
	assert.Equal(t, int64(20261221161511), status.MigrationVersion)
	require.Len(t, status.Jobs, 1)
	assert.True(t, status.JobRunsRead)
	assert.Equal(t, "team_digests", status.Jobs[0].Name)

	// what can't be read doesn't keep the rest from being shown
	down := errors.New("connection refused")
	s := systemService()
	s.Database = databaseStub{pingErr: down, versionErr: down}
	s.Jobs = jobStatusStub{err: down}
	rec := serveSystem(s.handleGetSystemStatus(), http.MethodGet)
	assert.NotContains(t, rec.Body.String(), "refused")

	status = systemStatus(t, s)
	assert.False(t, status.DatabaseReachable)
	assert.Zero(t, status.MigrationVersion)
	assert.Len(t, status.Jobs, 1)
	assert.False(t, status.JobRunsRead)
}

func TestHandleSendTestEmail(t *testing.T) {
	tests := []struct {
		name     string
		change   func(*Service)
		sendErr  error
		code     int
		sent     bool
		contains string
	}{
		{name: "to the admin's own address", code: http.StatusOK, sent: true, contains: "ada@example.com"},
		{name: "says what the mail server said", sendErr: errors.New("535 authentication failed"),
			code: http.StatusBadGateway, sent: true, contains: "535 authentication failed"},
		{name: "SMTP off", change: func(s *Service) { s.Config.SMTPEnabled = false },
			code: http.StatusBadRequest, contains: "SMTP_DISABLED"},
		{name: "no email address", change: func(s *Service) { s.UserDataSvc = adminUserStub{} },
			code: http.StatusBadRequest, contains: "NO_EMAIL_ADDRESS"},
		{name: "user can't be read", change: func(s *Service) { s.UserDataSvc = adminUserStub{err: errors.New("boom")} },
			code: http.StatusInternalServerError, contains: "Internal error."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			email := &testEmailStub{err: tt.sendErr}
			s := systemService()
			s.Email = email
			if tt.change != nil {
				tt.change(s)
			}

			rec := serveSystem(s.handleSendTestEmail(), http.MethodPost)

			assert.Equal(t, tt.code, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.contains)
			if tt.sent {
				assert.Equal(t, []string{"ada@example.com"}, email.sentTo)
			} else {
				assert.Empty(t, email.sentTo)
			}
		})
	}
}

func TestHandleSendTestEmailIsRateLimited(t *testing.T) {
	email := &testEmailStub{}
	s := systemService()
	s.Email = email
	handler := s.handleSendTestEmail()

	for range testEmailLimit {
		assert.Equal(t, http.StatusOK, serveSystem(handler, http.MethodPost).Code)
	}
	rec := serveSystem(handler, http.MethodPost)

	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Contains(t, rec.Body.String(), "RATE_LIMITED")
	assert.Len(t, email.sentTo, testEmailLimit)
}
