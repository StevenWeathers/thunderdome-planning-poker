package pokerapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type scaleStub struct {
	PokerDataSvc
	organizationID string
	teamID         string
}

func (s scaleStub) GetEstimationScale(context.Context, string) (*thunderdome.EstimationScale, error) {
	return &thunderdome.EstimationScale{OrganizationID: s.organizationID, TeamID: s.teamID}, nil
}

func TestConfirmSettingsReferences(t *testing.T) {
	tests := []struct {
		name   string
		orgID  string
		teamID string
		want   bool
	}{
		{name: "same organization", orgID: scopeOrgID, want: true},
		{name: "another organization", orgID: otherUserID},
		{name: "a team's own", orgID: scopeOrgID, teamID: scopeTeamID},
	}
	organizationRequest := func() *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		r.SetPathValue("orgId", scopeOrgID)

		return r
	}

	for _, tt := range tests {
		t.Run("scale: "+tt.name, func(t *testing.T) {
			s := &Service{Logger: otelzap.New(zap.NewNop()),
				PokerDataSvc: scaleStub{organizationID: tt.orgID, teamID: tt.teamID}}

			scaleID := scopeProjectID
			got := s.confirmSettingsScale(httptest.NewRecorder(), organizationRequest(), &scaleID)

			assert.Equal(t, tt.want, got)
		})
	}

	t.Run("nothing chosen", func(t *testing.T) {
		s := &Service{}

		assert.True(t, s.confirmSettingsScale(httptest.NewRecorder(), organizationRequest(), nil))
	})
}
