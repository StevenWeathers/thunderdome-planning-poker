package http

import (
	"context"
	"strings"

	"go.uber.org/zap"
)

// notifyAddedToTeam tells a user that someone else added them to a team.
// A failure is only logged, as they have been added either way.
func (s *Service) notifyAddedToTeam(ctx context.Context, teamID string, userID string) {
	if sessionUserID, _ := ctx.Value(contextKeyUserID).(string); sessionUserID == userID {
		return
	}

	if err := s.NotificationDataSvc.NotifyAddedToTeam(ctx, teamID, userID); err != nil {
		s.Logger.Ctx(ctx).Error("notifyAddedToTeam error", zap.Error(err),
			zap.String("team_id", teamID), zap.String("entity_user_id", userID))
	}
}

// notifySupportTicketAssigned tells an admin that someone else assigned them a support ticket.
// A failure is only logged, as it has been assigned either way.
func (s *Service) notifySupportTicketAssigned(ctx context.Context, ticketID string, userID string) {
	if sessionUserID, _ := ctx.Value(contextKeyUserID).(string); strings.EqualFold(sessionUserID, userID) {
		return
	}

	if err := s.NotificationDataSvc.NotifySupportTicketAssigned(ctx, ticketID, userID); err != nil {
		s.Logger.Ctx(ctx).Error("notifySupportTicketAssigned error", zap.Error(err),
			zap.String("ticket_id", ticketID), zap.String("entity_user_id", userID))
	}
}
