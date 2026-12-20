package workitems

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

const (
	testEntityID   = "2c5a083a-2ec3-4b0f-9c5b-0e2c4a5d7f90"
	testUserID     = "9b1f6a77-9e5b-4c5e-8d2d-6a0e4f7b2c11"
	testProjectID  = "6c4c4bf7-5c6f-4d3b-b1c9-9f9b4c8f5b11"
	ownerUserID    = "e0a1f5c2-3b7d-4a4e-9d0e-6f1a2b3c4d5e"
	otherUserID    = "1a2b3c4d-5e6f-4a1b-9c2d-3e4f5a6b7c8d"
	childID        = "0f8fad5b-d9cb-469f-a165-70867728950e"
	scopeProjectID = "44444444-4444-4444-8444-444444444444"
	scopeOrgID     = "22222222-2222-4222-8222-222222222222"
	scopeDeptID    = "33333333-3333-4333-8333-333333333333"
	scopeTeamID    = "11111111-1111-4111-8111-111111111111"
)

// serveProject calls a handler as someone of a project would, past the checks of its route
func serveProject(h http.HandlerFunc, method string, body string, userType string, role string,
	path map[string]string,
) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/", strings.NewReader(body))
	for name, value := range path {
		req.SetPathValue(name, value)
	}
	ctx := context.WithValue(req.Context(), web.ContextKeyUserID, testUserID)
	ctx = context.WithValue(ctx, web.ContextKeyUserType, userType)
	ctx = context.WithValue(ctx, web.ContextKeyUserProjectRole, role)
	rec := httptest.NewRecorder()
	h(rec, req.WithContext(ctx))

	return rec
}
