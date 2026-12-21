package http

import (
	"context"
	"errors"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/orgapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

func (s *Service) orgConfig() *orgapi.Config {
	return &orgapi.Config{
		LdapEnabled:          s.Config.LdapEnabled,
		HeaderAuthEnabled:    s.Config.HeaderAuthEnabled,
		FeatureLogoUploads:   s.Config.FeatureLogoUploads,
		OrganizationsEnabled: s.Config.OrganizationsEnabled,
		SubscriptionsEnabled: s.Config.SubscriptionsEnabled,
		OIDCAuthEnabled:      s.Config.OIDCAuth.Enabled,
		SMTPEnabled:          s.Config.SMTPEnabled,
	}
}

func (s *Service) orgAPI() *orgapi.Service {
	orgs := &orgapi.Service{
		Guard:                       s.guard(),
		Config:                      s.orgConfig(),
		Logger:                      s.Logger,
		CredentialDataSvc:           s.CredentialDataSvc,
		SkillDataSvc:                s.SkillDataSvc,
		OrganizationDataSvc:         s.OrganizationDataSvc,
		TeamDataSvc:                 s.TeamDataSvc,
		Email:                       s.Email,
		AuthDataSvc:                 s.AuthDataSvc,
		NotificationDataSvc:         s.NotificationDataSvc,
		DisconnectUser:              s.disconnectUser,
		DisconnectFormerTeamMembers: s.disconnectFormerTeamMembers,
		DirectoryDataSvc:            s.DirectoryDataSvc,
		EntityLogoDataSvc:           s.EntityLogoDataSvc,
		InviteCodeDataSvc:           s.InviteCodeDataSvc,
		OrganizationRoleDataSvc:     s.OrganizationRoleDataSvc,
		OnboardingDataSvc:           s.OnboardingDataSvc,
		ProjectDataSvc:              s.ProjectDataSvc,
		WorkItemDataSvc:             s.WorkItemDataSvc,
		UserDataSvc:                 s.UserDataSvc,
		OrgSSODataSvc:               s.OrgSSODataSvc,
		OrganizationWebhookDataSvc:  s.OrganizationWebhookDataSvc,
		RetroDataSvc:                s.RetroDataSvc,
		UserTitleDataSvc:            s.UserTitleDataSvc,
	}
	if s.SCIMDataSvc != nil {
		orgs.SCIMGuard = s.SCIMDataSvc
		orgs.SCIMReconcile = func(ctx context.Context, orgID string) {
			// there is nothing to put back where provisioning is off
			if err := s.SCIM.Reconcile(ctx, orgID); err != nil && !errors.Is(err, thunderdome.ErrSCIMNotOn) {
				s.Logger.Ctx(ctx).Error("scim reconcile error", zap.Error(err), zap.String("organization_id", orgID))
			}
		}
	}

	return orgs
}
