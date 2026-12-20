package reviews

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type competencyStub struct {
	CompetencyDataSvc
	err        error
	department *string
}

func (s competencyStub) Save(context.Context, string, string, string, thunderdome.CompetencyInput) error {
	return s.err
}

func (s competencyStub) SetExpected(_ context.Context, _ string, _ string, departmentID string, _ string,
	_ []thunderdome.CompetencyExpectation,
) error {
	*s.department = departmentID
	return s.err
}

func (s competencyStub) Library(context.Context, string, string) (*thunderdome.CompetencyLibrary, error) {
	return &thunderdome.CompetencyLibrary{}, nil
}

func TestCompetencyHandlers(t *testing.T) {
	expected := `{"expected":[{"competencyId":"` + otherUserID + `","level":1}]}`
	twice := `{"expected":[{"competencyId":"` + otherUserID + `","level":1},{"competencyId":"` + otherUserID + `","level":2}]}`
	tests := []struct {
		name       string
		body       string
		save       bool
		department string
		err        error
		status     int
	}{
		{name: "saved", save: true, body: `{"name":"Delivery","levels":["a"]}`, status: http.StatusOK},
		{name: "needs a level", save: true, body: `{"name":"Delivery","levels":[]}`, status: http.StatusBadRequest},
		{name: "a blank level", save: true, body: `{"name":"Delivery","levels":["  "]}`, status: http.StatusBadRequest},
		{name: "a level in use", save: true, body: `{"name":"Delivery","levels":["a"]}`,
			err: thunderdome.ErrCompetencyLevelInUse, status: http.StatusConflict},
		{name: "expected of a role", body: expected, status: http.StatusOK},
		{name: "expected of a department's role", body: expected, department: scopeOrgID, status: http.StatusOK},
		{name: "one level for each", body: twice, status: http.StatusBadRequest},
		{name: "not this department's role", body: expected, department: scopeOrgID,
			err: thunderdome.ErrCompetencyNotFound, status: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			department := ""
			s := &Service{
				Logger:            otelzap.New(zap.NewNop()),
				CompetencyDataSvc: competencyStub{err: tt.err, department: &department},
			}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, ownerUserID))
			req.SetPathValue("orgId", scopeOrgID)
			handler := s.handleSaveCompetency()
			if !tt.save {
				handler = s.handleSetRoleCompetencies()
				req.SetPathValue("roleId", scopeOrgID)
				req.SetPathValue("departmentId", tt.department)
			}
			res := httptest.NewRecorder()
			handler(res, req)

			assert.Equal(t, tt.status, res.Code, res.Body.String())
			if tt.status == http.StatusOK {
				assert.Equal(t, tt.department, department)
			}
		})
	}
}

type competencySkillStub struct {
	competencyStub
	saved *thunderdome.CompetencyInput
}

func (s competencySkillStub) Save(_ context.Context, _ string, _ string, _ string,
	input thunderdome.CompetencyInput,
) error {
	*s.saved = input
	return nil
}

func TestCompetencySkillRequest(t *testing.T) {
	save := func(body string) (*thunderdome.CompetencyInput, int) {
		saved := &thunderdome.CompetencyInput{}
		s := &Service{Logger: otelzap.New(zap.NewNop()),
			CompetencyDataSvc: competencySkillStub{saved: saved}}
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, ownerUserID))
		req.SetPathValue("orgId", scopeOrgID)
		res := httptest.NewRecorder()
		s.handleSaveCompetency()(res, req)
		return saved, res.Code
	}

	saved, code := save(`{"name":"Delivery","levels":["a"]}`)
	assert.Equal(t, http.StatusOK, code)
	assert.Nil(t, saved.Skills, "left out, the skills are kept")

	saved, code = save(`{"name":"Delivery","levels":["a"],"skills":[{"skillId":"` + otherUserID + `","level":"expert"}]}`)
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, &[]thunderdome.CompetencySkillInput{{SkillID: otherUserID, Level: "expert"}}, saved.Skills)

	_, code = save(`{"name":"Delivery","levels":["a"],"skills":[{"skillId":"` + otherUserID + `","level":"wizard"}]}`)
	assert.Equal(t, http.StatusBadRequest, code)
}
