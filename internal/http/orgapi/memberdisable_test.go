package orgapi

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

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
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
				DisconnectUser: sockets.DisconnectUser}

			req := httptest.NewRequest(http.MethodPut, "/", nil)
			req.SetPathValue("teamId", teamID)
			req.SetPathValue("userId", tt.userID)
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, "admin"))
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
