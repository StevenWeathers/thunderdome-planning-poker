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
	createErr error
	owner     string
	updated   bool
}

func (s *subscriptionOwnerStub) CreateSubscription(_ context.Context, sub thunderdome.Subscription) (thunderdome.Subscription, error) {
	return sub, s.createErr
}

func (s *subscriptionOwnerStub) GetSubscriptionByID(context.Context, string) (thunderdome.Subscription, error) {
	return thunderdome.Subscription{ID: childID, UserID: s.owner}, nil
}

func (s *subscriptionOwnerStub) UpdateSubscription(_ context.Context, _ string, sub thunderdome.Subscription) (thunderdome.Subscription, error) {
	s.updated = true
	return sub, nil
}

type userTypeStub struct {
	UserDataSvc
	userType string
	err      error
}

func (s *userTypeStub) GetUserByID(context.Context, string) (*thunderdome.User, error) {
	return &thunderdome.User{Type: s.userType}, s.err
}

func subscriptionRequest(method string, userID string) (*http.Request, *httptest.ResponseRecorder) {
	req := httptest.NewRequest(method, "/", strings.NewReader(`{"user_id":"`+userID+`","type":"user"}`))
	req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, targetID))
	req.SetPathValue("subscriptionId", childID)

	return req, httptest.NewRecorder()
}

func TestHandleSubscriptionCreateOwner(t *testing.T) {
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
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{
				SubscriptionDataSvc: &subscriptionOwnerStub{createErr: tt.err},
				Logger:              otelzap.New(zap.NewNop()),
			}
			req, rec := subscriptionRequest(http.MethodPost, ownerUserID)

			s.handleSubscriptionCreate()(rec, req)

			assert.Equal(t, tt.code, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.body)
		})
	}
}

func TestHandleSubscriptionUpdateOwner(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name     string
		userID   string
		userType string
		userErr  error
		code     int
	}{
		{name: "no user_id", code: http.StatusOK},
		{name: "same owner, a guest from before", userID: ownerUserID, userType: thunderdome.GuestUserType,
			code: http.StatusOK},
		{name: "registered user", userID: otherUserID, userType: thunderdome.RegisteredUserType, code: http.StatusOK},
		{name: "guest", userID: otherUserID, userType: thunderdome.GuestUserType, code: http.StatusBadRequest},
		{name: "lookup failure", userID: otherUserID, userErr: errors.New("boom"), code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subs := &subscriptionOwnerStub{owner: ownerUserID}
			s := &Service{
				SubscriptionDataSvc: subs,
				UserDataSvc:         &userTypeStub{userType: tt.userType, err: tt.userErr},
				Logger:              otelzap.New(zap.NewNop()),
			}
			req, rec := subscriptionRequest(http.MethodPut, tt.userID)

			s.handleSubscriptionUpdate()(rec, req)

			assert.Equal(t, tt.code, rec.Code)
			assert.Equal(t, tt.code == http.StatusOK, subs.updated)
			if tt.code == http.StatusBadRequest {
				assert.Contains(t, rec.Body.String(), "SUBSCRIPTION_USER_NOT_REGISTERED")
			}
		})
	}
}
