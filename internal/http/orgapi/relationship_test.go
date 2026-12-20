package orgapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

func TestOrganizationTeamAddUserRequiresDepartmentMembership(t *testing.T) {
	validate = validator.New()

	for _, departmentRole := range []string{"", "MEMBER"} {
		t.Run("department role "+departmentRole, func(t *testing.T) {
			added := false
			notified := &notificationStub{}
			s := &Service{
				Config:              &Config{OrganizationsEnabled: true},
				Logger:              otelzap.New(zap.NewNop()),
				OrganizationDataSvc: orgMembershipStub{departmentRole: departmentRole},
				TeamDataSvc:         departmentTeamStub{added: &added},
				NotificationDataSvc: notified,
			}
			roles := &thunderdome.UserTeamRoleInfo{OrganizationID: ptr(scopeOrgID), DepartmentID: ptr(scopeDeptID)}
			base := accessRequest(thunderdome.RegisteredUserType, scopeTeamID, roles)
			r := httptest.NewRequestWithContext(base.Context(), http.MethodPost, "/",
				strings.NewReader(`{"userId":"`+otherUserID+`","role":"MEMBER"}`))
			r.SetPathValue("orgId", scopeOrgID)
			r.SetPathValue("teamId", scopeTeamID)

			s.handleOrganizationTeamAddUser()(httptest.NewRecorder(), r)

			assert.Equal(t, departmentRole != "", added)
			assert.Equal(t, added, notified.action == "added", "notified only once added")
		})
	}
}

type departmentTeamStub struct {
	TeamDataSvc
	added *bool
}

func (s departmentTeamStub) TeamAddUser(context.Context, string, string, string) (string, error) {
	*s.added = true
	return scopeTeamID, nil
}
