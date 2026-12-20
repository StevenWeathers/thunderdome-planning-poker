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

type skillStub struct {
	SkillDataSvc
	created *thunderdome.OrganizationSkill
	err     error
}

func (s *skillStub) OrganizationSkillCreate(_ context.Context, _, _ string, _ bool, skill *thunderdome.OrganizationSkill) error {
	s.created = skill
	return s.err
}

func TestHandleCreateOrganizationSkill(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		want       *thunderdome.OrganizationSkill
	}{
		{
			name: "names are made a single trimmed line", body: `{"name":" Machine\n  learning\u202e ","category":" Data "}`,
			wantStatus: http.StatusOK,
			want:       &thunderdome.OrganizationSkill{Name: "Machine learning", Category: "Data"},
		},
		{name: "a name is required", body: `{"name":"  "}`, wantStatus: http.StatusBadRequest},
		{
			name: "a name has a length limit", body: `{"name":"` + strings.Repeat("a", 65) + `"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "a taken name conflicts", body: `{"name":"Go"}`, err: thunderdome.ErrDuplicateOrganizationSkill,
			wantStatus: http.StatusConflict,
			want:       &thunderdome.OrganizationSkill{Name: "Go"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validate = validator.New()
			stub := &skillStub{err: tt.err}
			s := &Service{SkillDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("orgId", profileTestOrgID)
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, directoryTestUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			w := httptest.NewRecorder()
			s.handleCreateOrganizationSkill()(w, req.WithContext(ctx))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.want, stub.created)
		})
	}
}
