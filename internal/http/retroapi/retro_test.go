package retroapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type retroGetStub struct {
	RetroDataSvc
	joinCode  string
	statusErr error
}

func (s retroGetStub) RetroGetByID(string, string) (*thunderdome.Retro, error) {
	return &thunderdome.Retro{JoinCode: s.joinCode}, nil
}

func (s retroGetStub) GetRetroUserActiveStatus(string, string) error { return s.statusErr }

// openSessionStub belongs nowhere that restricts who reads it
type openSessionStub struct{ access.Teams }

func (openSessionStub) ViewerSessionScope(context.Context, thunderdome.SessionType, string,
	string) (*thunderdome.SessionScope, error) {
	return nil, nil
}

func TestHandleRetroGetJoinCode(t *testing.T) {
	notJoined := errors.New("sql: no rows in result set")

	tests := []struct {
		name     string
		userType string
		joinCode string
		err      error
		want     int
	}{
		{name: "open retro", err: notJoined, want: http.StatusOK},
		{name: "joined", joinCode: "code", want: http.StatusOK},
		{name: "currently connected", joinCode: "code", err: errors.New("DUPLICATE_RETRO_USER"), want: http.StatusOK},
		{name: "not joined", joinCode: "code", err: notJoined, want: http.StatusForbidden},
		{name: "site admin", userType: thunderdome.AdminUserType, joinCode: "code", err: notJoined, want: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := otelzap.New(zap.NewNop())
			s := &Service{
				Guard:        &access.Guard{Logger: logger, Teams: openSessionStub{}},
				Logger:       logger,
				RetroDataSvc: retroGetStub{joinCode: tt.joinCode, statusErr: tt.err},
			}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, "session-user")
			ctx = context.WithValue(ctx, web.ContextKeyUserType, tt.userType)
			r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
			r.SetPathValue("retroId", "44444444-4444-4444-8444-444444444444")
			rec := httptest.NewRecorder()

			s.handleRetroGet()(rec, r)

			assert.Equal(t, tt.want, rec.Code)
		})
	}
}
