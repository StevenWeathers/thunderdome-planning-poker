package adminapi

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type subscriptionListStub struct {
	SubscriptionDataSvc
	err    error
	filter thunderdome.SubscriptionFilter
	limit  int
	offset int
}

func (s *subscriptionListStub) GetSubscriptions(
	_ context.Context, filter thunderdome.SubscriptionFilter, limit int, offset int,
) ([]thunderdome.Subscription, int, error) {
	s.filter, s.limit, s.offset = filter, limit, offset

	return []thunderdome.Subscription{}, 7, s.err
}

func TestHandleGetSubscriptions(t *testing.T) {
	id := "3f2b8c1e-9a44-4a55-9d0e-6b7f6a1c2d3e"
	tests := []struct {
		name   string
		target string
		err    error
		code   int
		filter thunderdome.SubscriptionFilter
	}{
		{name: "unfiltered", target: "/", code: http.StatusOK},
		{name: "by status and type", target: "/?status=expiring&type=team", code: http.StatusOK,
			filter: thunderdome.SubscriptionFilter{Status: "expiring", Type: "team"}},
		{name: "of a user", target: "/?userId=" + id, code: http.StatusOK,
			filter: thunderdome.SubscriptionFilter{UserID: id}},
		{name: "of a team", target: "/?teamId=" + id, code: http.StatusOK,
			filter: thunderdome.SubscriptionFilter{TeamID: id}},
		{name: "of an organization", target: "/?organizationId=" + id, code: http.StatusOK,
			filter: thunderdome.SubscriptionFilter{OrganizationID: id}},
		{name: "unknown status", target: "/?status=paid", code: http.StatusBadRequest},
		{name: "unknown type", target: "/?type=department", code: http.StatusBadRequest},
		{name: "bad user id", target: "/?userId=1", code: http.StatusBadRequest},
		{name: "bad team id", target: "/?teamId=1", code: http.StatusBadRequest},
		{name: "bad organization id", target: "/?organizationId=1", code: http.StatusBadRequest},
		{name: "failure", target: "/", err: errors.New("boom"), code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &subscriptionListStub{err: tt.err}
			service := &Service{Logger: otelzap.New(zap.NewNop()), SubscriptionDataSvc: data}
			rec := serveStorage(service.handleGetSubscriptions(), tt.target)

			assert.Equal(t, tt.code, rec.Code)
			assert.NotContains(t, rec.Body.String(), "boom")
			if tt.code == http.StatusOK {
				assert.Equal(t, tt.filter, data.filter)
				assert.Contains(t, rec.Body.String(), `"count":7`)
			}
		})
	}
}
