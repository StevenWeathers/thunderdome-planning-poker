package http

import (
	"context"
	"strconv"
)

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
