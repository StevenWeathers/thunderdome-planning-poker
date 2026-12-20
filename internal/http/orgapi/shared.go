package orgapi

import (
	"context"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// InviteEmail returns the address to store and send an invite to, matching how the invitee's account
// stores it so that they can accept. OIDC and Google accounts keep the provider's address as is.
func (s *Service) InviteEmail(ctx context.Context, email string) (string, error) {
	typed := strings.ToLower(email)
	sanitized := thunderdome.SanitizeEmail(email)
	if s.Config.OIDCAuthEnabled {
		return typed, nil
	}
	if typed == sanitized {
		return sanitized, nil
	}

	google, err := s.AuthDataSvc.HasGoogleAccount(ctx, typed)
	if err != nil {
		return "", err
	}
	if google {
		return typed, nil
	}

	return sanitized, nil
}

// notifyAddedToTeam tells a user that someone else added them to a team.
// A failure is only logged, as they have been added either way.
func (s *Service) notifyAddedToTeam(ctx context.Context, teamID string, userID string) {
	if sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string); sessionUserID == userID {
		return
	}

	if err := s.NotificationDataSvc.NotifyAddedToTeam(ctx, teamID, userID); err != nil {
		s.Logger.Ctx(ctx).Error("notifyAddedToTeam error", zap.Error(err),
			zap.String("team_id", teamID), zap.String("entity_user_id", userID))
	}
}
