package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type itemTemplateStub struct {
	WorkItemDataSvc
	err     error
	created []thunderdome.ItemTemplateInput
	deleted string
}

func (s *itemTemplateStub) ListItemTemplates(context.Context, string) ([]*thunderdome.ItemTemplate, error) {
	return []*thunderdome.ItemTemplate{{ID: "t1"}}, s.err
}

func (s *itemTemplateStub) CreateItemTemplate(_ context.Context, _ string, input thunderdome.ItemTemplateInput,
) (*thunderdome.ItemTemplate, error) {
	s.created = append(s.created, input)
	return &thunderdome.ItemTemplate{ID: "t1", ItemTemplateInput: input}, s.err
}

func (s *itemTemplateStub) UpdateItemTemplate(_ context.Context, _ string, _ string, input thunderdome.ItemTemplateInput,
) (*thunderdome.ItemTemplate, error) {
	return &thunderdome.ItemTemplate{ID: "t1", ItemTemplateInput: input}, s.err
}

func (s *itemTemplateStub) DeleteItemTemplate(_ context.Context, _ string, id string) error {
	s.deleted = id
	return s.err
}

func itemTemplateHandler(role string, subscriptions bool, subscribed bool, stub *itemTemplateStub) http.Handler {
	return New(Service{
		Config:              &Config{FeatureProject: true, SubscriptionsEnabled: subscriptions},
		SubscriptionDataSvc: imageSubscriptionStub{subscribed: subscribed},
		Logger:              otelzap.New(zap.NewNop()),
		Cookie:              routeCookieStub{},
		AuthDataSvc:         routeAuthStub{},
		AlertDataSvc:        routeAlertStub{},
		PokerDataSvc:        routePokerStub{},
		RetroDataSvc:        routeRetroStub{},
		StoryboardDataSvc:   routeStoryboardStub{},
		ProjectDataSvc:      codeLinkProjectStub{role: role},
		WorkItemDataSvc:     stub,
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func TestItemTemplateRoutes(t *testing.T) {
	base := "/api/projects/" + scopeProjectID + "/item-templates"
	one := base + "/" + scopeLookupID
	body := `{"name":" Bug ","titlePrefix":"Bug: ","subItems":["Reproduce"," "]}`

	tests := []struct {
		name          string
		method        string
		path          string
		body          string
		role          string
		subscriptions bool
		subscribed    bool
		status        int
	}{
		{"a member lists", http.MethodGet, base, "", "MEMBER", false, false, http.StatusOK},
		{"an outsider doesn't", http.MethodGet, base, "", "", false, false, http.StatusForbidden},
		{"an admin creates", http.MethodPost, base, body, "ADMIN", false, false, http.StatusOK},
		{"a member can't create", http.MethodPost, base, body, "MEMBER", false, false, http.StatusForbidden},
		{"an admin updates", http.MethodPut, one, body, "ADMIN", false, false, http.StatusOK},
		{"a member can't update", http.MethodPut, one, body, "MEMBER", false, false, http.StatusForbidden},
		{"an admin deletes", http.MethodDelete, one, "", "ADMIN", false, false, http.StatusOK},
		{"a member can't delete", http.MethodDelete, one, "", "MEMBER", false, false, http.StatusForbidden},
		{"no subscription can't create", http.MethodPost, base, body, "ADMIN", true, false, http.StatusForbidden},
		{"no subscription can't update", http.MethodPut, one, body, "ADMIN", true, false, http.StatusForbidden},
		{"a subscribed project creates", http.MethodPost, base, body, "ADMIN", true, true, http.StatusOK},
		{"no subscription still lists", http.MethodGet, base, "", "MEMBER", true, false, http.StatusOK},
		{"no subscription still deletes", http.MethodDelete, one, "", "ADMIN", true, false, http.StatusOK},
		{"no name", http.MethodPost, base, `{"name":" "}`, "ADMIN", false, false, http.StatusBadRequest},
		{"a type that isn't an ID", http.MethodPost, base, `{"name":"a","typeId":"x"}`, "ADMIN", false, false,
			http.StatusBadRequest},
		{"bad JSON", http.MethodPost, base, "{", "ADMIN", false, false, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &itemTemplateStub{}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			itemTemplateHandler(tt.role, tt.subscriptions, tt.subscribed, stub).ServeHTTP(rec, req)
			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
		})
	}
}

func TestItemTemplateCreate(t *testing.T) {
	base := "/api/projects/" + scopeProjectID + "/item-templates"

	t.Run("the values are tidied before they are saved", func(t *testing.T) {
		stub := &itemTemplateStub{}
		req := httptest.NewRequest(http.MethodPost, base,
			strings.NewReader(`{"name":" Bug ","titlePrefix":"Bug: ","subItems":["Reproduce"," "]}`))
		itemTemplateHandler("ADMIN", false, false, stub).ServeHTTP(httptest.NewRecorder(), req)

		assert.Equal(t, "Bug", stub.created[0].Name)
		assert.Equal(t, "Bug: ", stub.created[0].TitlePrefix)
		assert.Equal(t, []string{"Reproduce"}, stub.created[0].SubItems)
	})

	t.Run("what the data layer refuses is answered", func(t *testing.T) {
		tests := []struct {
			err    error
			status int
		}{
			{thunderdome.ErrItemTemplateInvalid, http.StatusBadRequest},
			{thunderdome.ErrItemTemplateExists, http.StatusConflict},
			{thunderdome.ErrItemTemplateLimitReached, http.StatusConflict},
			{thunderdome.ErrItemTemplateNotFound, http.StatusNotFound},
		}
		for _, tt := range tests {
			req := httptest.NewRequest(http.MethodPost, base, strings.NewReader(`{"name":"a"}`))
			rec := httptest.NewRecorder()
			itemTemplateHandler("ADMIN", false, false, &itemTemplateStub{err: tt.err}).ServeHTTP(rec, req)
			assert.Equal(t, tt.status, rec.Code, tt.err.Error())
			assert.Contains(t, rec.Body.String(), tt.err.Error())
		}
	})
}
