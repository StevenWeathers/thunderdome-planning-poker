package adminapi

import (
	"context"
	"errors"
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

type subscriptionOwnerStub struct {
	SubscriptionDataSvc
	err error
}

func (s *subscriptionOwnerStub) CreateSubscription(_ context.Context, sub thunderdome.Subscription) (thunderdome.Subscription, error) {
	return sub, s.err
}

func (s *subscriptionOwnerStub) UpdateSubscription(_ context.Context, _ string, sub thunderdome.Subscription) (thunderdome.Subscription, error) {
	return sub, s.err
}

func subscriptionRequest(method string, userID string) (*http.Request, *httptest.ResponseRecorder) {
	req := httptest.NewRequest(method, "/", strings.NewReader(`{"user_id":"`+userID+`","type":"user"}`))
	req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, targetID))
	req.SetPathValue("subscriptionId", childID)

	return req, httptest.NewRecorder()
}

func TestHandleSubscriptionOwner(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name string
		err  error
		code int
		body string
	}{
		{name: "registered user", code: http.StatusOK, body: ownerUserID},
		{name: "guest", err: thunderdome.ErrSubscriptionUserNotRegistered, code: http.StatusBadRequest,
			body: "SUBSCRIPTION_USER_NOT_REGISTERED"},
		{name: "failure", err: errors.New("boom"), code: http.StatusInternalServerError, body: "Internal error."},
	}

	for _, tt := range tests {
		s := &Service{
			SubscriptionDataSvc: &subscriptionOwnerStub{err: tt.err},
			Logger:              otelzap.New(zap.NewNop()),
		}
		for method, handler := range map[string]http.HandlerFunc{
			http.MethodPost: s.handleSubscriptionCreate(),
			http.MethodPut:  s.handleSubscriptionUpdate(),
		} {
			t.Run(method+" "+tt.name, func(t *testing.T) {
				req, rec := subscriptionRequest(method, ownerUserID)

				handler(rec, req)

				assert.Equal(t, tt.code, rec.Code)
				assert.Contains(t, rec.Body.String(), tt.body)
			})
		}
	}
}
