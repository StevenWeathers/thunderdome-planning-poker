package email

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestAgreementEmailSummary(t *testing.T) {
	assert.Equal(t, "The team Asgard asks you to read and acknowledge its working agreement.",
		agreementEmailSummary(thunderdome.QueuedItemEmail{
			Type: thunderdome.NotificationTypeAgreementAcknowledge, CheckinTeamName: "Asgard",
		}))
	assert.Equal(t, "The working agreement of the team Asgard is due for review.",
		agreementEmailSummary(thunderdome.QueuedItemEmail{
			Type: thunderdome.NotificationTypeAgreementReviewDue, CheckinTeamName: "Asgard",
		}))
}

func TestNoticeTeamPath(t *testing.T) {
	tests := []struct {
		name string
		in   thunderdome.QueuedItemEmail
		want string
	}{
		{"team", thunderdome.QueuedItemEmail{CheckinTeamID: "t"}, "team/t"},
		{"organization", thunderdome.QueuedItemEmail{CheckinTeamID: "t", OwnerOrgID: "o"}, "organization/o/team/t"},
		{"department", thunderdome.QueuedItemEmail{CheckinTeamID: "t", OwnerOrgID: "o", OwnerDepartmentID: "d"},
			"organization/o/department/d/team/t"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, noticeTeamPath(tt.in))
		})
	}
}
