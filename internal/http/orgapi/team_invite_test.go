package orgapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

type teamInviteDataStub struct {
	TeamDataSvc
}

func (teamInviteDataStub) TeamInviteUser(_ context.Context, _ string, _ string, _ string) (string, error) {
	return "invite-id", nil
}

func (teamInviteDataStub) TeamGetByID(_ context.Context, _ string) (*thunderdome.Team, error) {
	return &thunderdome.Team{Name: "Avengers"}, nil
}

type teamInviteEmailStub struct {
	EmailSvc
	err error
}

func (e teamInviteEmailStub) SendTeamInvite(_ string, _ string, _ string) error {
	return e.err
}

func TestHandleTeamInviteUserEmailFailure(t *testing.T) {
	tests := []struct {
		name       string
		emailErr   error
		wantStatus int
	}{
		{name: "email sent", wantStatus: http.StatusOK},
		{name: "email failure responds with an error", emailErr: errors.New("smtp timeout"),
			wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{
				Config:            &Config{},
				TeamDataSvc:       teamInviteDataStub{},
				InviteCodeDataSvc: &inviteCodeStub{},
				Email:             teamInviteEmailStub{err: tt.emailErr},
				Logger:            otelzap.New(zap.NewNop()),
			}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"email":"thor@example.com","role":"MEMBER"}`))
			req.SetPathValue("teamId", "7f4a0d4e-0a4b-4d52-8f0e-2c7f1f1c9a11")
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, "user-id"))
			rec := httptest.NewRecorder()

			s.handleTeamInviteUser()(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}
