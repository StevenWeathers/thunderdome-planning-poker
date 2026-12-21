package adminapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type userSupportViewStub struct {
	AdminDataSvc
	err           error
	limit, offset int
}

func (s *userSupportViewStub) ListUserMemberships(
	_ context.Context, _ string,
) (*thunderdome.AdminUserMemberships, error) {
	return &thunderdome.AdminUserMemberships{
		Teams: []*thunderdome.AdminUserMembership{{Name: "Rockets", Role: "ADMIN", Disabled: true}},
	}, s.err
}

func (s *userSupportViewStub) ListUserSupportTickets(
	_ context.Context, _ string, limit, offset int,
) ([]*thunderdome.AdminUserSupportTicket, int, error) {
	s.limit, s.offset = limit, offset
	return []*thunderdome.AdminUserSupportTicket{{ID: "ticket-1"}}, 7, s.err
}

func TestHandleAdminUserSupportView(t *testing.T) {
	validate = validator.New()
	const userID = "7d444840-9dc0-11d1-b245-5ffdce74fad2"
	handlers := map[string]struct {
		handler func(*Service) http.HandlerFunc
		body    []string
	}{
		"memberships": {
			handler: (*Service).handleAdminUserMemberships,
			body:    []string{`"name":"Rockets"`, `"role":"ADMIN"`, `"disabled":true`},
		},
		"support tickets": {
			handler: (*Service).handleAdminUserSupportTickets,
			body:    []string{`"id":"ticket-1"`, `"count":7`, `"limit":5`, `"offset":10`},
		},
	}
	tests := []struct {
		name string
		id   string
		err  error
		code int
	}{
		{name: "listed", id: userID, code: http.StatusOK},
		{name: "invalid id", id: "nope", code: http.StatusBadRequest},
		{name: "unknown user", id: userID, err: thunderdome.ErrUserNotFound, code: http.StatusNotFound},
		{name: "failure", id: userID, err: errors.New("boom"), code: http.StatusInternalServerError},
	}

	for endpoint, h := range handlers {
		for _, tt := range tests {
			t.Run(endpoint+" "+tt.name, func(t *testing.T) {
				data := &userSupportViewStub{err: tt.err}
				s := &Service{Logger: otelzap.New(zap.NewNop()), AdminDataSvc: data}
				req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/?limit=5&offset=10", nil)
				req.SetPathValue("userId", tt.id)
				rec := httptest.NewRecorder()

				h.handler(s)(rec, req)

				assert.Equal(t, tt.code, rec.Code)
				if tt.code == http.StatusOK {
					for _, want := range h.body {
						assert.Contains(t, rec.Body.String(), want)
					}
				}
				assert.NotContains(t, rec.Body.String(), "boom")
			})
		}
	}
}
