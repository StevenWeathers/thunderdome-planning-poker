package workitems

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type projectLookupSubscriptionStub struct {
	access.Subscriptions
	subscribed bool
}

func (s projectLookupSubscriptionStub) ProjectIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

// A project's own lookups and workflow rules are for the project and its subscription
func TestProjectItemLookupHandlers(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name          string
		handler       func(*Service) http.HandlerFunc
		body          string
		subscriptions bool
		subscribed    bool
		status        int
		check         func(*testing.T, *itemLookupStub)
	}{
		{
			name: "creates an entry for the project", status: http.StatusOK,
			handler: (*Service).handleProjectItemLookupCreate, body: `{"name":" In QA ","category":"done"}`,
			check: func(t *testing.T, s *itemLookupStub) {
				assert.Equal(t, thunderdome.ItemScope{ProjectID: testProjectID}, s.scope)
				assert.Equal(t, thunderdome.ItemLookupStatus, s.kind)
				assert.Equal(t, "in-qa", s.saved.Key)
			},
		},
		{
			name: "hides an entry for the project", status: http.StatusOK,
			handler: (*Service).handleProjectItemLookupHidden, body: `{"hidden":true}`,
			check: func(t *testing.T, s *itemLookupStub) {
				assert.Equal(t, thunderdome.ItemScope{ProjectID: testProjectID}, s.scope)
				assert.True(t, *s.hidden)
			},
		},
		{
			name: "lists what the project offers", status: http.StatusOK, handler: (*Service).handleGetProjectItemLookups,
			check: func(t *testing.T, s *itemLookupStub) {
				assert.Equal(t, thunderdome.ItemScope{ProjectID: testProjectID}, s.scope)
			},
		},
		{name: "needs a subscription where they are used", status: http.StatusForbidden,
			handler: (*Service).handleProjectItemLookupCreate, body: `{"name":"a"}`, subscriptions: true},
		{name: "a subscribed project may", status: http.StatusOK, handler: (*Service).handleProjectItemLookupCreate,
			body: `{"name":"a"}`, subscriptions: true, subscribed: true},
		{name: "blank name", status: http.StatusBadRequest,
			handler: (*Service).handleProjectItemLookupCreate, body: `{"name":" "}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &itemLookupStub{}
			s := &Service{
				SubscriptionsEnabled: tt.subscriptions, Logger: otelzap.New(zap.NewNop()),
				WorkItemDataSvc: stub,
				Guard: &access.Guard{
					Options:       access.Options{SubscriptionsEnabled: tt.subscriptions},
					Subscriptions: projectLookupSubscriptionStub{subscribed: tt.subscribed},
				},
			}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, testUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, "REGISTERED")
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", testProjectID)
			req.SetPathValue("kind", "statuses")
			req.SetPathValue("lookupId", scopeLookupID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}

func TestProjectItemWorkflowSaveScope(t *testing.T) {
	stub := &workflowStub{}
	s := &Service{Guard: &access.Guard{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPut, "/", strings.NewReader(`{}`))
	req.SetPathValue("projectId", testProjectID)
	req.SetPathValue("typeId", workflowTypeID)
	rec := httptest.NewRecorder()

	s.handleProjectItemWorkflowSave()(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Equal(t, thunderdome.ItemScope{ProjectID: testProjectID}, stub.scope)
	assert.Equal(t, workflowTypeID, stub.saved.TypeID)
}
