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
		name        string
		emailErr    error
		queueErr    error
		wantStatus  int
		wantBody    string
		wantQueued  []string
		wantCleared []string
	}{
		{name: "email sent clears anything queued", wantStatus: http.StatusOK, wantBody: `"email_queued":false`,
			wantCleared: []string{"TEAM:invite-id"}},
		{name: "email failure is queued for a retry", emailErr: errors.New("smtp timeout"), wantStatus: http.StatusOK,
			wantBody: `"email_queued":true`, wantQueued: []string{"TEAM:invite-id:smtp timeout"}},
		{name: "email that can't be queued responds with an error", emailErr: errors.New("smtp timeout"),
			queueErr: errors.New("db down"), wantStatus: http.StatusInternalServerError,
			wantQueued: []string{"TEAM:invite-id:smtp timeout"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			codes := &inviteCodeStub{queueErr: tt.queueErr}
			s := &Service{
				Config:            &Config{SMTPEnabled: true},
				TeamDataSvc:       teamInviteDataStub{},
				InviteCodeDataSvc: codes,
				Email:             teamInviteEmailStub{err: tt.emailErr},
				Logger:            otelzap.New(zap.NewNop()),
			}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"email":"thor@example.com","role":"MEMBER"}`))
			req.SetPathValue("teamId", "7f4a0d4e-0a4b-4d52-8f0e-2c7f1f1c9a11")
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, "user-id"))
			rec := httptest.NewRecorder()

			s.handleTeamInviteUser()(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.wantBody)
			assert.Equal(t, tt.wantQueued, codes.queued)
			assert.Equal(t, tt.wantCleared, codes.cleared)
		})
	}
}

func TestSendInviteEmailKeepsTheQueueWhileEmailIsOff(t *testing.T) {
	codes := &inviteCodeStub{}
	s := &Service{Config: &Config{}, InviteCodeDataSvc: codes, Logger: otelzap.New(zap.NewNop())}

	queued, err := s.SendInviteEmail(context.Background(), thunderdome.InviteKindTeam, "invite-id",
		func(string) error { return nil })

	assert.NoError(t, err)
	assert.False(t, queued)
	assert.Empty(t, codes.cleared)
}
