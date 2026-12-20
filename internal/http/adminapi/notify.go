package adminapi

import (
	"context"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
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

// notifySupportTicketSubmitter tells the submitter that their ticket was replied to or resolved, in the app and, in
// the background, by email. A failure is only logged, as the ticket has been saved either way.
func (s *Service) notifySupportTicketSubmitter(ctx context.Context, ticketID string, notificationType string) {
	sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string)
	email, err := s.NotificationDataSvc.NotifySupportTicketSubmitter(ctx, ticketID, notificationType, sessionUserID)
	if err != nil {
		s.Logger.Ctx(ctx).Error("notifySupportTicketSubmitter error", zap.Error(err), zap.String("ticket_id", ticketID))
		return
	}
	if email == "" {
		return
	}

	go func(ctx context.Context) {
		resolved := notificationType == thunderdome.NotificationTypeSupportTicketResolved
		if err := s.Email.SendSupportTicketUpdate(email, ticketID, resolved); err != nil {
			s.Logger.Ctx(ctx).Error("notifySupportTicketSubmitter error", zap.Error(err),
				zap.String("ticket_id", ticketID))
		}
	}(context.WithoutCancel(ctx))
}
