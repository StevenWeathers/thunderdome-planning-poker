package orgapi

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

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type memberSkillStub struct {
	SkillDataSvc
	set *thunderdome.MemberSkillUpdate
	err error
}

func (s *memberSkillStub) MemberSkillSet(_ context.Context, _, _ string, update thunderdome.MemberSkillUpdate) error {
	s.set = &update
	return s.err
}

func TestHandleSetMemberSkill(t *testing.T) {
	tests := []struct {
		name       string
		userID     string
		body       string
		err        error
		wantStatus int
		want       *thunderdome.MemberSkillUpdate
	}{
		{
			name: "names are made a single trimmed line", body: `{"name":" Machine\n  learning ","level":"expert"}`,
			wantStatus: http.StatusOK,
			want:       &thunderdome.MemberSkillUpdate{Name: "Machine learning", Level: "expert"},
		},
		{name: "a name is required", body: `{"name":" "}`, wantStatus: http.StatusBadRequest},
		{name: "a level must be known", body: `{"name":"Go","level":"wizard"}`, wantStatus: http.StatusBadRequest},
		{
			name: "a skill to learn has no level", body: `{"name":"Go","learning":true,"level":"expert"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "only your own", userID: profileTestOrgID, body: `{"name":"Go"}`,
			wantStatus: http.StatusForbidden,
		},
		{
			name: "a full profile conflicts", body: `{"name":"Go"}`, err: thunderdome.ErrMemberSkillLimit,
			wantStatus: http.StatusConflict,
			want:       &thunderdome.MemberSkillUpdate{Name: "Go"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validate = validator.New()
			stub := &memberSkillStub{err: tt.err}
			s := &Service{SkillDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			userID := tt.userID
			if userID == "" {
				userID = directoryTestUserID
			}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("orgId", profileTestOrgID)
			req.SetPathValue("userId", userID)
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, directoryTestUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			w := httptest.NewRecorder()
			s.handleSetMemberSkill()(w, req.WithContext(ctx))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.want, stub.set)
		})
	}
}
