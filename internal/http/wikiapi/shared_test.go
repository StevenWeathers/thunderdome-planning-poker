package wikiapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	testProjectID = "6c4c4bf7-5c6f-4d3b-b1c9-9f9b4c8f5b11"
	testEntityID  = "2c5a083a-2ec3-4b0f-9c5b-0e2c4a5d7f90"
	testUserID    = "9b1f6a77-9e5b-4c5e-8d2d-6a0e4f7b2c11"
	ownerUserID   = "e0a1f5c2-3b7d-4a4e-9d0e-6f1a2b3c4d5e"
	childID       = "0f8fad5b-d9cb-469f-a165-70867728950e"
)

func serveProject(h http.HandlerFunc, method string, body string, userType string, role string, path map[string]string) *httptest.ResponseRecorder {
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

type routeOrgStub struct{ OrganizationDataSvc }

func (routeOrgStub) OrganizationPathExists(context.Context, string, string, string) (bool, error) {
	return true, nil
}

func (routeOrgStub) OrganizationGetByID(context.Context, string) (*thunderdome.Organization, error) {
	return &thunderdome.Organization{}, nil
}

func (routeOrgStub) OrganizationUserRole(context.Context, string, string) (string, error) {
	return "MEMBER", nil
}

func (routeOrgStub) DepartmentUserRole(context.Context, string, string, string) (string, string, error) {
	return "MEMBER", "MEMBER", nil
}
