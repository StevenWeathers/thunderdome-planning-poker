package adminapi

import (
	"context"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// notifySupportTicketAssigned tells an admin that someone else assigned them a support ticket.
// A failure is only logged, as it has been assigned either way.
func (s *Service) notifySupportTicketAssigned(ctx context.Context, ticketID string, userID string) {
	if sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string); strings.EqualFold(sessionUserID, userID) {
		return
	}

	if err := s.NotificationDataSvc.NotifySupportTicketAssigned(ctx, ticketID, userID); err != nil {
		s.Logger.Ctx(ctx).Error("notifySupportTicketAssigned error", zap.Error(err),
			zap.String("ticket_id", ticketID), zap.String("entity_user_id", userID))
	}
}
