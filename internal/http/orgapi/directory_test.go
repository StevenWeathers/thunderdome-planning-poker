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

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const directoryTestUserID = "0b8e4c7a-91f3-4a6e-8d2b-5e7c3f1a2b44"

type directoryStub struct {
	DirectoryDataSvc
	saved  *thunderdome.DirectoryProfile
	scope  thunderdome.DirectoryScope
	filter thunderdome.DirectoryFilter
	listed bool
}

func (s *directoryStub) DirectoryProfileSave(_ context.Context, _ string, p *thunderdome.DirectoryProfile) error {
	s.saved = p
	return nil
}

func (s *directoryStub) DirectoryPage(_ context.Context, scope thunderdome.DirectoryScope, f thunderdome.DirectoryFilter) ([]*thunderdome.DirectoryEntry, int, error) {
	s.listed, s.scope, s.filter = true, scope, f
	return []*thunderdome.DirectoryEntry{}, 0, nil
}

func TestHandleDirectoryProfileSave(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name       string
		body       string
		wantStatus int
		want       *thunderdome.DirectoryProfile
	}{
		{
			name:       "defaults share nothing",
			body:       `{}`,
			wantStatus: http.StatusOK,
			want:       &thunderdome.DirectoryProfile{Skills: []string{}},
		},
		{
			name:       "skills are trimmed and de-duplicated ignoring case",
			body:       `{"skills":[" Go ","go","","Go  Lang","PostgreSQL"],"showSkills":true}`,
			wantStatus: http.StatusOK,
			want:       &thunderdome.DirectoryProfile{Skills: []string{"Go", "Go Lang", "PostgreSQL"}, ShowSkills: true},
		},
		{
			name:       "timezone and ask me about are kept",
			body:       `{"timezone":"Europe/Berlin","askMeAbout":" Migrations ","showTimezone":true,"showAskMeAbout":true,"showTitle":true}`,
			wantStatus: http.StatusOK,
			want: &thunderdome.DirectoryProfile{Skills: []string{}, Timezone: "Europe/Berlin", AskMeAbout: "Migrations",
				ShowTimezone: true, ShowAskMeAbout: true, ShowTitle: true},
		},
		{name: "unknown timezone", body: `{"timezone":"Mars/Olympus"}`, wantStatus: http.StatusBadRequest},
		{name: "local timezone", body: `{"timezone":"Local"}`, wantStatus: http.StatusBadRequest},
		{name: "skill too long", body: `{"skills":["` + strings.Repeat("a", 41) + `"]}`, wantStatus: http.StatusBadRequest},
		{
			name:       "skill length counts characters not bytes",
			body:       `{"skills":["` + strings.Repeat("é", 40) + `"]}`,
			wantStatus: http.StatusOK,
			want:       &thunderdome.DirectoryProfile{Skills: []string{strings.Repeat("é", 40)}},
		},
		{
			name:       "too many skills",
			body:       `{"skills":["s1","s2","s3","s4","s5","s6","s7","s8","s9","s10","s11","s12","s13","s14","s15","s16","s17","s18","s19","s20","s21"]}`,
			wantStatus: http.StatusBadRequest,
		},
		{name: "ask me about too long", body: `{"askMeAbout":"` + strings.Repeat("a", 201) + `"}`, wantStatus: http.StatusBadRequest},
		{name: "malformed body", body: `{`, wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &directoryStub{}
			s := &Service{DirectoryDataSvc: stub, Logger: otelzap.New(zap.NewNop())}

			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("userId", directoryTestUserID)
			w := httptest.NewRecorder()

			s.handleDirectoryProfileSave()(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.want, stub.saved)
		})
	}
}

func TestHandleGetDirectory(t *testing.T) {
	validate = validator.New()
	orgID := "6f1b0c2e-2d6a-4f0b-9a55-6c2f1a7d9b10"

	tests := []struct {
		name       string
		target     string
		wantStatus int
		wantFilter thunderdome.DirectoryFilter
	}{
		{
			name: "no filter", target: "/", wantStatus: http.StatusOK,
			wantFilter: thunderdome.DirectoryFilter{Limit: 1000},
		},
		{
			name: "filters are trimmed", target: "/?search=%20ann%20&skill=Go&team=" + orgID, wantStatus: http.StatusOK,
			wantFilter: thunderdome.DirectoryFilter{Query: "ann", Skill: "Go", TeamID: orgID, Limit: 1000},
		},
		{
			name:       "filters by level, mentoring, role and department, a page at a time",
			target:     "/?level=advanced&mentor=true&role=" + orgID + "&department=" + orgID + "&limit=30&offset=60",
			wantStatus: http.StatusOK,
			wantFilter: thunderdome.DirectoryFilter{
				Level: 3, Mentor: true, RoleID: orgID, DepartmentID: orgID, Limit: 30, Offset: 60,
			},
		},
		{
			name: "one person", target: "/?user=" + orgID, wantStatus: http.StatusOK,
			wantFilter: thunderdome.DirectoryFilter{IDs: []string{orgID}, Limit: 1000},
		},
		{name: "user must be an id", target: "/?user=nope", wantStatus: http.StatusBadRequest},
		{name: "a level must be known", target: "/?level=wizard", wantStatus: http.StatusBadRequest},
		{name: "role must be an id", target: "/?role=nope", wantStatus: http.StatusBadRequest},
		{name: "team must be an id", target: "/?team=nope", wantStatus: http.StatusBadRequest},
		{name: "search too long", target: "/?search=" + strings.Repeat("a", 101), wantStatus: http.StatusBadRequest},
		{name: "skill too long", target: "/?skill=" + strings.Repeat("a", 65), wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &directoryStub{}
			s := &Service{DirectoryDataSvc: stub, Logger: otelzap.New(zap.NewNop())}

			req := httptest.NewRequest(http.MethodGet, tt.target, nil)
			req.SetPathValue("orgId", orgID)
			w := httptest.NewRecorder()

			s.handleGetDirectory()(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantStatus == http.StatusOK, stub.listed)
			if stub.listed {
				assert.Equal(t, thunderdome.DirectoryScope{OrganizationID: orgID}, stub.scope)
				assert.Equal(t, tt.wantFilter, stub.filter)
			}
		})
	}

	t.Run("scope ids must be uuids", func(t *testing.T) {
		stub := &directoryStub{}
		s := &Service{DirectoryDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.SetPathValue("teamId", "not-a-uuid")
		w := httptest.NewRecorder()

		s.handleGetDirectory()(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.False(t, stub.listed)
	})
}
