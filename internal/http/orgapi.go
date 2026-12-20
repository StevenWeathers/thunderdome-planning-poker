package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/orgapi"

func (s *Service) orgConfig() *orgapi.Config {
	return &orgapi.Config{
		LdapEnabled:          s.Config.LdapEnabled,
		HeaderAuthEnabled:    s.Config.HeaderAuthEnabled,
		FeatureLogoUploads:   s.Config.FeatureLogoUploads,
		OrganizationsEnabled: s.Config.OrganizationsEnabled,
		SubscriptionsEnabled: s.Config.SubscriptionsEnabled,
		OIDCAuthEnabled:      s.Config.OIDCAuth.Enabled,
	}
}

func (s *Service) orgAPI() *orgapi.Service {
	return &orgapi.Service{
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
}

// shared with the project handlers
type teamInviteUserRequestBody = orgapi.TeamInviteUserRequestBody
type userAddMeta = orgapi.UserAddMeta
