package feedbackapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type portalStub struct{ FeedbackDataSvc }

func (portalStub) FeedbackPortalProject(context.Context, string) (string, error) {
	return scopeProjectID, nil
}

func (portalStub) GetPublicFeedbackPortal(context.Context, string) (*thunderdome.FeedbackPublicPortal, error) {
	return &thunderdome.FeedbackPublicPortal{}, nil
}

type subscriptionStub struct {
	access.Subscriptions
	subscribed bool
}

func (s subscriptionStub) ProjectIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

func TestPublicFeedbackPortalNeedsSubscription(t *testing.T) {
	for name, tc := range map[string]struct {
		subscriptions, subscribed bool
		status                    int
	}{
		"a subscribed project":     {subscriptions: true, subscribed: true, status: http.StatusOK},
		"a lapsed subscription":    {subscriptions: true, subscribed: false, status: http.StatusNotFound},
		"an instance without them": {subscriptions: false, subscribed: false, status: http.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
			svc := &Service{
				Config: &Config{}, Logger: otelzap.New(zap.NewNop()), FeedbackDataSvc: portalStub{},
				Guard: &access.Guard{
					Options:       access.Options{SubscriptionsEnabled: tc.subscriptions},
					Subscriptions: subscriptionStub{subscribed: tc.subscribed},
				},
			}
			req := httptest.NewRequest(http.MethodGet, "/api/shared/feedback/ideas", nil)
			req.SetPathValue("slug", "ideas")
			rec := httptest.NewRecorder()

			svc.handleGetPublicFeedbackPortal()(rec, req)

			assert.Equal(t, tc.status, rec.Code)
		})
	}
}
