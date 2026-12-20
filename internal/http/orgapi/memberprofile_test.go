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

const profileTestOrgID = "5f0e1d2c-3b4a-4958-9677-86f5e4d3c2b1"

type profileStub struct {
	DirectoryDataSvc
	disabled bool
	saved    *thunderdome.MemberProfileUpdate
	removed  string
	date     *string
}

func (s *profileStub) OrganizationProfileSettings(context.Context, string, string) (*thunderdome.OrganizationProfileSettings, error) {
	return &thunderdome.OrganizationProfileSettings{Enabled: !s.disabled}, nil
}

func (s *profileStub) MemberProfileSave(_ context.Context, _ string, _ string, u thunderdome.MemberProfileUpdate) error {
	s.saved = &u
	return nil
}

func (s *profileStub) MemberProfileSectionRemove(_ context.Context, _, _, _, section string) error {
	s.removed = section
	return nil
}

func (s *profileStub) MemberProfileStartDateSet(_ context.Context, _, _ string, date string) error {
	s.date = &date
	return nil
}

func profileRequest(stub *profileStub, handler func(*Service) http.HandlerFunc, userID, section, body string) int {
	validate = validator.New()
	s := &Service{DirectoryDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
	req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(body))
	req.SetPathValue("orgId", profileTestOrgID)
	req.SetPathValue("userId", userID)
	req.SetPathValue("section", section)
	ctx := context.WithValue(req.Context(), web.ContextKeyUserID, directoryTestUserID)
	ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
	w := httptest.NewRecorder()
	handler(s)(w, req.WithContext(ctx))

	return w.Code
}

func TestHandleSaveMemberProfile(t *testing.T) {
	save := func(s *Service) http.HandlerFunc { return s.handleSaveMemberProfile() }

	tests := []struct {
		name       string
		userID     string
		body       string
		wantStatus int
		want       *thunderdome.MemberProfileUpdate
	}{
		{
			name:       "text is trimmed and keeps its line breaks but no control characters",
			userID:     directoryTestUserID,
			body:       `{"bio":"  one\r\ntwo\u0007\u202e ","askMeAbout":" Go ","showBio":true}`,
			wantStatus: http.StatusOK,
			want:       &thunderdome.MemberProfileUpdate{Bio: "one\ntwo", AskMeAbout: "Go", ShowBio: true},
		},
		{
			name: "another person's profile can't be written", userID: profileTestOrgID, body: `{}`,
			wantStatus: http.StatusForbidden,
		},
		{
			name: "bio too long", userID: directoryTestUserID,
			body: `{"bio":"` + strings.Repeat("é", 1001) + `"}`, wantStatus: http.StatusBadRequest,
		},
		{
			name: "ask me about too long", userID: directoryTestUserID,
			body: `{"askMeAbout":"` + strings.Repeat("a", 201) + `"}`, wantStatus: http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &profileStub{}
			assert.Equal(t, tt.wantStatus, profileRequest(stub, save, tt.userID, "", tt.body))
			assert.Equal(t, tt.want, stub.saved)
		})
	}
}

func TestOrgProfilesEnabled(t *testing.T) {
	stub := &profileStub{disabled: true}
	guarded := func(s *Service) http.HandlerFunc { return s.orgProfilesEnabled(s.handleSaveMemberProfile()) }

	assert.Equal(t, http.StatusForbidden, profileRequest(stub, guarded, directoryTestUserID, "", `{}`))
	assert.Nil(t, stub.saved)
}

func TestHandleRemoveProfileSection(t *testing.T) {
	remove := func(s *Service) http.HandlerFunc { return s.handleRemoveProfileSection() }

	stub := &profileStub{}
	assert.Equal(t, http.StatusOK, profileRequest(stub, remove, profileTestOrgID, "ask-me-about", ""))
	assert.Equal(t, "ask-me-about", stub.removed)

	stub = &profileStub{}
	assert.Equal(t, http.StatusBadRequest, profileRequest(stub, remove, profileTestOrgID, "skills", ""))
	assert.Empty(t, stub.removed)
}

func TestHandleSetProfileStartDate(t *testing.T) {
	set := func(s *Service) http.HandlerFunc { return s.handleSetProfileStartDate() }

	for body, want := range map[string]int{
		`{"startDate":"2024-02-29"}`: http.StatusOK,
		`{"startDate":""}`:           http.StatusOK,
		`{"startDate":"2023-02-29"}`: http.StatusBadRequest,
		`{"startDate":"0001-01-01"}`: http.StatusBadRequest,
		`{"startDate":"tomorrow"}`:   http.StatusBadRequest,
	} {
		t.Run(body, func(t *testing.T) {
			stub := &profileStub{}
			assert.Equal(t, want, profileRequest(stub, set, profileTestOrgID, "", body))
			assert.Equal(t, want == http.StatusOK, stub.date != nil)
		})
	}
}
