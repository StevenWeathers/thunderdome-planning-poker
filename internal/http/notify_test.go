package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
)

const notificationUserID = "e0a1f5c2-3b7d-4a4e-9d0e-6f1a2b3c4d5e"

// notificationStub records the last notification sent
type notificationStub struct {
	NotificationDataSvc
	action string
	userID string
	ids    []string
}

func (s *notificationStub) NotifyRoadmapUpdate(_ context.Context, roadmapID string, actorID string, health string,
	admins bool,
) error {
	s.action, s.userID, s.ids = "roadmap", actorID, []string{roadmapID, health, strconv.FormatBool(admins)}
	return nil
}

func (s *notificationStub) NotifyAddedToTeam(_ context.Context, teamID string, userID string) error {
	s.action, s.userID, s.ids = "added", userID, []string{teamID}
	return nil
}

func notificationRequest(method string, body string) *http.Request {
	ctx := context.WithValue(context.Background(), contextKeyUserID, notificationUserID)
	req := httptest.NewRequestWithContext(ctx, method, "/", strings.NewReader(body))
	req.SetPathValue("userId", notificationUserID)

	return req
}
