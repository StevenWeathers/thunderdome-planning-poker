package orgapi

import (
	"context"
	"errors"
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

type orgInviteDataStub struct {
	OrganizationDataSvc
}

func (orgInviteDataStub) OrganizationInviteUser(context.Context, string, string, string) (string, error) {
	return "org-invite", nil
}

func (orgInviteDataStub) OrganizationGetByID(context.Context, string) (*thunderdome.Organization, error) {
	return &thunderdome.Organization{Name: "Stark"}, nil
}

func (orgInviteDataStub) DepartmentInviteUser(context.Context, string, string, string) (string, error) {
	return "dept-invite", nil
}

func (orgInviteDataStub) DepartmentGetByID(context.Context, string) (*thunderdome.Department, error) {
	return &thunderdome.Department{Name: "R&D"}, nil
}

func (orgInviteDataStub) OrganizationRenewUserInvite(
	_ context.Context, _ string, id string,
) (thunderdome.OrganizationUserInvite, error) {
	return thunderdome.OrganizationUserInvite{InviteID: id}, nil
}

func (orgInviteDataStub) DepartmentRenewUserInvite(
	_ context.Context, _ string, id string,
) (thunderdome.DepartmentUserInvite, error) {
	return thunderdome.DepartmentUserInvite{InviteID: id}, nil
}

type failingInviteEmailStub struct{ EmailSvc }

func (failingInviteEmailStub) SendTeamInvite(string, string, string) error {
	return errors.New("refused")
}

func (failingInviteEmailStub) SendOrganizationInvite(string, string, string) error {
	return errors.New("refused")
}

func (failingInviteEmailStub) SendDepartmentInvite(string, string, string, string) error {
	return errors.New("refused")
}

func TestInviteEmailFailureIsQueued(t *testing.T) {
	const id = "7f4a0d4e-0a4b-4d52-8f0e-2c7f1f1c9a11"
	const teamID = "5b0e8a1c-0a4b-4d52-8f0e-2c7f1f1c9a22"
	body := `{"email":"thor@example.com","role":"MEMBER"}`

	tests := []struct {
		name       string
		handler    func(*Service) http.HandlerFunc
		body       string
		path       map[string]string
		wantQueued string
	}{
		{name: "organization invite", handler: (*Service).handleOrganizationInviteUser, body: body,
			path: map[string]string{"orgId": id}, wantQueued: "ORGANIZATION:org-invite:refused"},
		{name: "department invite", handler: (*Service).handleDepartmentInviteUser, body: body,
			path: map[string]string{"orgId": id, "departmentId": id}, wantQueued: "DEPARTMENT:dept-invite:refused"},
		{name: "resending a team invite", handler: (*Service).handleResendTeamUserInvite,
			path:       map[string]string{"teamId": teamID, "inviteId": inviteCodeTestID},
			wantQueued: "TEAM:" + inviteCodeTestID + ":refused"},
		{name: "resending an organization invite", handler: (*Service).handleResendOrganizationUserInvite,
			path:       map[string]string{"orgId": id, "inviteId": id},
			wantQueued: "ORGANIZATION:" + id + ":refused"},
		{name: "resending a department invite", handler: (*Service).handleResendDepartmentUserInvite,
			path:       map[string]string{"orgId": id, "departmentId": id, "inviteId": id},
			wantQueued: "DEPARTMENT:" + id + ":refused"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			codes := &inviteCodeStub{}
			s := &Service{
				Config: &Config{OrganizationsEnabled: true}, OrganizationDataSvc: orgInviteDataStub{},
				TeamDataSvc: resendTeamStub{inviteTeamID: teamID}, InviteCodeDataSvc: codes,
				Email: failingInviteEmailStub{}, Logger: otelzap.New(zap.NewNop()),
			}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			for name, value := range tt.path {
				req.SetPathValue(name, value)
			}
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, "admin"))
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Contains(t, rec.Body.String(), `"email_queued":true`)
			assert.Equal(t, []string{tt.wantQueued}, codes.queued)
		})
	}
}
