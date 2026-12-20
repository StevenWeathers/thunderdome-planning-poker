package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/userapi"

// userAPI serves a user's own account
func (s *Service) userAPI() *userapi.Service {
	return &userapi.Service{
		Guard: s.guard(),
		Config: &userapi.Config{
			AvatarService:     s.Config.AvatarService,
			FeatureProject:    s.Config.FeatureProject,
			HeaderAuthEnabled: s.Config.HeaderAuthEnabled,
			LdapEnabled:       s.Config.LdapEnabled,
			OIDCAuthEnabled:   s.Config.OIDCAuth.Enabled,
			SMTPEnabled:       s.Config.SMTPEnabled,
			UserAPIKeyLimit:   s.Config.UserAPIKeyLimit,
		},
		Logger:                 s.Logger,
		Cookie:                 s.Cookie,
		Email:                  s.Email,
		UserDataSvc:            s.UserDataSvc,
		AuthDataSvc:            s.AuthDataSvc,
		AdminDataSvc:           s.AdminDataSvc,
		ApiKeyDataSvc:          s.ApiKeyDataSvc,
		DigestDataSvc:          s.DigestDataSvc,
		NotificationDataSvc:    s.NotificationDataSvc,
		CheckinReminderDataSvc: s.CheckinDataSvc,
		OrganizationDataSvc:    s.OrganizationDataSvc,
		TeamDataSvc:            s.TeamDataSvc,
		ProjectDataSvc:         s.ProjectDataSvc,
		DisconnectUser:         s.disconnectUser,
		InviteByCode:           s.orgAPI().InviteByCode,
		OwnInvites:             s.orgAPI().OwnInvitesAccess(),
		VerifyInvitedUser:      s.orgAPI().VerifyInvitedUser,
	}
}
