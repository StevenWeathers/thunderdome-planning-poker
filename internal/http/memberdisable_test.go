package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type disableUserStub struct {
	TeamDataSvc
	err      error
	disabled []bool
}

func (s *disableUserStub) TeamSetUserDisabled(_ context.Context, _ string, _ string, _ string, disabled bool) error {
	s.disabled = append(s.disabled, disabled)
	return s.err
}

type disconnectRecorder struct{ users []string }

func (d *disconnectRecorder) DisconnectUser(userID string) { d.users = append(d.users, userID) }

func TestHandleTeamUserDisabled(t *testing.T) {
	validate = validator.New()
	const teamID, userID = "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"

	tests := []struct {
		name         string
		disabled     bool
		userID       string
		err          error
		wantStatus   int
		disconnected bool
	}{
		{name: "disabling closes what they have open", disabled: true, userID: userID, wantStatus: http.StatusOK,
			disconnected: true},
		{name: "enabling leaves it", userID: userID, wantStatus: http.StatusOK},
		{name: "bad id", disabled: true, userID: "nope", wantStatus: http.StatusBadRequest},
		{name: "oneself", disabled: true, userID: userID, err: thunderdome.ErrMemberDisableSelf,
			wantStatus: http.StatusBadRequest},
		{name: "last admin", disabled: true, userID: userID, err: thunderdome.ErrMemberDisableLastAdmin,
			wantStatus: http.StatusBadRequest},
		{name: "not a member", disabled: true, userID: userID, err: thunderdome.ErrMemberNotFound,
			wantStatus: http.StatusNotFound},
		{name: "anything else", disabled: true, userID: userID, err: errors.New("boom"),
			wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &disableUserStub{err: tt.err}
			sockets := &disconnectRecorder{}
			s := &Service{Config: &Config{}, TeamDataSvc: stub, Logger: otelzap.New(zap.NewNop()),
				userSockets: []socketRevoker{sockets}}

			req := httptest.NewRequest(http.MethodPut, "/", nil)
			req.SetPathValue("teamId", teamID)
			req.SetPathValue("userId", tt.userID)
			req = req.WithContext(context.WithValue(req.Context(), contextKeyUserID, "admin"))
			w := httptest.NewRecorder()

			s.handleTeamUserDisabled(tt.disabled)(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			if tt.disconnected {
				assert.Equal(t, []string{userID}, sockets.users)
			} else {
				assert.Empty(t, sockets.users)
			}
		})
	}
}

type disabledInviteStub struct{ TeamDataSvc }

func (disabledInviteStub) TeamUserGetInviteByID(context.Context, string) (thunderdome.TeamUserInvite, error) {
	return thunderdome.TeamUserInvite{Email: "away@example.com", Role: "MEMBER"}, nil
}

func (disabledInviteStub) TeamGetByID(context.Context, string) (*thunderdome.Team, error) {
	return &thunderdome.Team{}, nil
}

func (disabledInviteStub) TeamAddUser(context.Context, string, string, string) (string, error) {
	return "", thunderdome.ErrMemberDisabled
}

type disabledInviteUserStub struct{ UserDataSvc }

func (disabledInviteUserStub) GetUserByID(context.Context, string) (*thunderdome.User, error) {
	return &thunderdome.User{Email: "away@example.com"}, nil
}

func TestHandleUserTeamInviteRefusesDisabled(t *testing.T) {
	validate = validator.New()
	const id = "11111111-1111-4111-8111-111111111111"
	s := &Service{Config: &Config{}, TeamDataSvc: disabledInviteStub{}, UserDataSvc: disabledInviteUserStub{},
		Logger: otelzap.New(zap.NewNop())}

	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.SetPathValue("userId", id)
	req.SetPathValue("inviteId", id)
	sessionUserID := id
	req = req.WithContext(context.WithValue(req.Context(), contextKeyUserID, &sessionUserID))
	w := httptest.NewRecorder()

	s.handleUserTeamInvite()(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), "MEMBER_DISABLED")
}
