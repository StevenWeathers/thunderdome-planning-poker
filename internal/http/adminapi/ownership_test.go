package adminapi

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

func TestHandleEntityUserUpdateSubscriptionOwnership(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name       string
		owner      string
		level      string
		wantStatus int
	}{
		{name: "own subscription and team", owner: ownerUserID, level: "TEAM", wantStatus: http.StatusOK},
		{name: "another user's subscription", owner: otherUserID, level: "TEAM", wantStatus: http.StatusNotFound},
		{name: "team the user is not part of", owner: ownerUserID, level: "NONE", wantStatus: http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subs := &subscriptionStub{owner: tt.owner}
			s := &Service{
				SubscriptionDataSvc: subs,
				TeamDataSvc:         &teamRolesStub{level: tt.level},
				Logger:              otelzap.New(zap.NewNop()),
			}
			req := httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(`{"team_id":"`+targetID+`"}`))
			req.SetPathValue("userId", ownerUserID)
			req.SetPathValue("subscriptionId", childID)
			rec := httptest.NewRecorder()

			s.handleEntityUserUpdateSubscription()(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantStatus == http.StatusOK, subs.updated)
		})
	}
}

type subscriptionStub struct {
	SubscriptionDataSvc
	owner   string
	updated bool
}

func (s *subscriptionStub) GetSubscriptionByID(context.Context, string) (thunderdome.Subscription, error) {
	return thunderdome.Subscription{ID: childID, UserID: s.owner, Type: "team"}, nil
}

func (s *subscriptionStub) UpdateSubscription(_ context.Context, _ string, sub thunderdome.Subscription) (thunderdome.Subscription, error) {
	s.updated = true
	return sub, nil
}

type teamRolesStub struct {
	TeamDataSvc
	level string
}

func (s *teamRolesStub) TeamUserRolesByUserID(context.Context, string, string) (*thunderdome.UserTeamRoleInfo, error) {
	return &thunderdome.UserTeamRoleInfo{AssociationLevel: s.level}, nil
}
