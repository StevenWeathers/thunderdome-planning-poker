package orgapi

import (
	"context"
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

type skillMatrixStub struct {
	DirectoryDataSvc
	filter *thunderdome.SkillMatrixFilter
}

func (s *skillMatrixStub) DirectorySkillMatrix(_ context.Context, _ thunderdome.DirectoryScope, filter thunderdome.SkillMatrixFilter) (*thunderdome.SkillMatrix, error) {
	s.filter = &filter
	return &thunderdome.SkillMatrix{}, nil
}

func TestSkillMatrixHandlers(t *testing.T) {
	validate = validator.New()
	uncategorized := ""
	tests := []struct {
		name       string
		query      string
		export     bool
		wantStatus int
		want       *thunderdome.SkillMatrixFilter
	}{
		{
			name: "a page has a most", query: "limit=999&skillLimit=999&skillOffset=20", wantStatus: http.StatusOK,
			want: &thunderdome.SkillMatrixFilter{PeopleLimit: 50, SkillLimit: 20, SkillOffset: 20},
		},
		{
			name: "an export holds everything the filter leaves", query: "category=&focus=single&limit=1", export: true,
			wantStatus: http.StatusOK,
			want:       &thunderdome.SkillMatrixFilter{Category: &uncategorized, Focus: "single"},
		},
		{name: "an unknown focus is refused", query: "focus=all", wantStatus: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &skillMatrixStub{}
			s := &Service{DirectoryDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodGet, "/?"+tt.query, nil)
			req.SetPathValue("orgId", profileTestOrgID)
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, directoryTestUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.AdminUserType)
			w := httptest.NewRecorder()

			handler := s.handleGetSkillMatrix()
			if tt.export {
				handler = s.handleExportSkillMatrix()
			}
			handler(w, req.WithContext(ctx))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.want, stub.filter)
		})
	}
}
