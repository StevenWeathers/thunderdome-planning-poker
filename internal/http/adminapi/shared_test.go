package adminapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

const (
	ownerUserID = "e0a1f5c2-3b7d-4a4e-9d0e-6f1a2b3c4d5e"
	otherUserID = "1a2b3c4d-5e6f-4a1b-9c2d-3e4f5a6b7c8d"
	childID     = "0f8fad5b-d9cb-469f-a165-70867728950e"
	targetID    = "7c9e6679-7425-40de-944b-e07fc1f90ae7"
)

func notificationRequest(method string, body string) *http.Request {
	ctx := context.WithValue(context.Background(), web.ContextKeyUserID, notificationUserID)
	req := httptest.NewRequestWithContext(ctx, method, "/", strings.NewReader(body))
	req.SetPathValue("userId", notificationUserID)

	return req
}

const notificationUserID = "e0a1f5c2-3b7d-4a4e-9d0e-6f1a2b3c4d5e"
