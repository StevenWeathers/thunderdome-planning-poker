package subscription

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/webhook"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type checkoutDataSvc struct {
	stubSubscriptionDataSvc
	createErr error
}

func (s checkoutDataSvc) CreateSubscription(_ context.Context, sub thunderdome.Subscription) (thunderdome.Subscription, error) {
	return sub, s.createErr
}

// fakeStripeAPI answers the lookups a completed checkout makes, for the rest of the test
func fakeStripeAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/v1/products/") {
			_, _ = w.Write([]byte(`{"id":"prod_1","metadata":{"plan_type":"user"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"cs_1","client_reference_id":"guest-id","customer":"cus_1",
			"subscription":{"id":"sub_1","items":{"data":[{"plan":{"product":"prod_1"}}]}}}`))
	}))
	previous := stripe.GetBackend(stripe.APIBackend)
	stripe.SetBackend(stripe.APIBackend,
		stripe.GetBackendWithConfig(stripe.APIBackend, &stripe.BackendConfig{URL: stripe.String(server.URL)}))
	t.Cleanup(func() {
		stripe.SetBackend(stripe.APIBackend, previous)
		server.Close()
	})
}

// not parallel, the Stripe backend is global
func TestHandleWebhookCheckoutForUserWhoCannotSubscribe(t *testing.T) {
	fakeStripeAPI(t)
	logs, observed := observer.New(zap.ErrorLevel)
	service := New(
		Config{AccountSecret: "sk_test", WebhookSecret: "whsec_test"},
		otelzap.New(zap.New(logs)),
		checkoutDataSvc{
			stubSubscriptionDataSvc: stubSubscriptionDataSvc{
				getSubscriptionBySubscriptionID: func(context.Context, string) (thunderdome.Subscription, error) {
					return thunderdome.Subscription{}, errors.New("no subscription sub_1")
				},
			},
			createErr: thunderdome.ErrSubscriptionUserNotRegistered,
		},
		stubEmailSvc{},
		stubUserDataSvc{},
	)

	payload, err := json.Marshal(map[string]any{
		"id": "evt_1", "object": "event", "api_version": stripe.APIVersion,
		"type": "checkout.session.completed", "data": map[string]any{"object": map[string]any{"id": "cs_1"}},
	})
	require.NoError(t, err)
	signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{
		Payload: payload, Secret: "whsec_test", Timestamp: time.Now(),
	})
	req := httptest.NewRequest(http.MethodPost, "/webhooks/subscriptions", bytes.NewReader(signed.Payload))
	req.Header.Set("Stripe-Signature", signed.Header)
	rec := httptest.NewRecorder()

	service.HandleWebhook().ServeHTTP(rec, req)

	// Stripe retries anything but a success, so the payment isn't dropped
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	entries := observed.FilterMessageSnippet("guest or unknown user").All()
	require.Len(t, entries, 1)
	fields := entries[0].ContextMap()
	assert.Equal(t, "guest-id", fields["subUserId"])
	assert.Equal(t, "cus_1", fields["subCustomerId"])
	assert.Equal(t, "sub_1", fields["subId"])
	assert.Equal(t, "user", fields["subType"])
}
