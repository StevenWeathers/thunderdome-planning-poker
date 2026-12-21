package http

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/scimapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// scimAPI serves organizations' SCIM provisioning, and gives what applies it its way to email invitations and to
// close connections
func (s *Service) scimAPI() *scimapi.Service {
	orgs := s.orgAPI()
	s.SCIM.Disconnect = s.DisconnectUsers
	if s.Config.SMTPEnabled {
		s.SCIM.SendInvite = func(ctx context.Context, orgID string, inviteID string, email string) {
			org, err := s.OrganizationDataSvc.OrganizationGetByID(ctx, orgID)
			if err == nil {
				_, err = orgs.SendInviteEmail(ctx, thunderdome.InviteKindOrganization, inviteID, func(code string) error {
					return s.Email.SendOrganizationInvite(org.Name, email, code)
				})
			}
			// an email that fails to send is queued, so this is one that couldn't be. The invitation is kept, an admin
			// can send it again
			if err != nil {
				s.Logger.Ctx(ctx).Error("scim invite email error", zap.Error(err), zap.String("organization_id", orgID))
			}
		}
	}

	return &scimapi.Service{
		Guard:        s.guard(),
		Config:       scimapi.Config{BaseURL: s.baseURL(), SubscriptionsEnabled: s.Config.SubscriptionsEnabled},
		Logger:       s.Logger,
		DataSvc:      s.SCIMDataSvc,
		Reconciler:   s.SCIM,
		IsSubscribed: s.OrganizationDataSvc.OrganizationIsSubscribed,
	}
}
