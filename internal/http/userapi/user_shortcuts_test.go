package userapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type shortcutSettingStub struct {
	UserDataSvc
	set []bool
}

func (s *shortcutSettingStub) UpdateUserProfile(context.Context, string, string, string, bool, string, string, string, string, string) error {
	return nil
}

func (s *shortcutSettingStub) SetSingleKeyShortcutsDisabled(_ context.Context, _ string, disabled bool) error {
	s.set = append(s.set, disabled)
	return nil
}

func (s *shortcutSettingStub) GetUserByID(_ context.Context, userID string) (*thunderdome.User, error) {
	return &thunderdome.User{ID: userID}, nil
}

func TestHandleUserProfileUpdateShortcutSetting(t *testing.T) {
	const userID = "5a1b9b0c-6e6f-4c3e-9b8e-1a2b3c4d5e6f"

	tests := []struct {
		name string
		body string
		want []bool
	}{
		{name: "turned off", body: `{"name":"Sam","singleKeyShortcutsDisabled":true}`, want: []bool{true}},
		{name: "turned back on", body: `{"name":"Sam","singleKeyShortcutsDisabled":false}`, want: []bool{false}},
		{name: "left as it is when not given", body: `{"name":"Sam"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := &shortcutSettingStub{}
			s := &Service{UserDataSvc: users, Config: &Config{}, Logger: otelzap.New(zap.NewNop())}

			req := httptest.NewRequest(http.MethodPut, "/api/users/"+userID, strings.NewReader(tt.body))
			req.SetPathValue("userId", userID)
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, userID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			res := httptest.NewRecorder()

			s.handleUserProfileUpdate()(res, req.WithContext(ctx))

			assert.Equal(t, http.StatusOK, res.Code, res.Body.String())
			assert.Equal(t, tt.want, users.set)
		})
	}
}
