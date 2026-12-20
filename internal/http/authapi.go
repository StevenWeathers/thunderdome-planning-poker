package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/authapi"

// updatePasswordRequestBody is declared beside the sign in handlers, app admins set passwords with it too
type updatePasswordRequestBody = authapi.UpdatePasswordRequestBody

// signIn serves signing in and proving who one is. It keeps the limits on guessing, so New makes just one.
func (s *Service) signIn() *authapi.Service {
	return authapi.NewService(authapi.Service{
		Guard: s.guard(),
		Config: &authapi.Config{
			BaseURL:                   s.baseURL(),
			PathPrefix:                s.Config.PathPrefix,
			AllowGuests:               s.Config.AllowGuests,
			AllowRegistration:         s.Config.AllowRegistration,
			AuthHeaderEmailHeader:     s.Config.AuthHeaderEmailHeader,
			AuthHeaderUsernameHeader:  s.Config.AuthHeaderUsernameHeader,
			AuthLdapBasedn:            s.Config.AuthLdapBasedn,
			AuthLdapBindname:          s.Config.AuthLdapBindname,
			AuthLdapBindpass:          s.Config.AuthLdapBindpass,
			AuthLdapCnAttr:            s.Config.AuthLdapCnAttr,
			AuthLdapFilter:            s.Config.AuthLdapFilter,
			AuthLdapMailAttr:          s.Config.AuthLdapMailAttr,
			AuthLdapUrl:               s.Config.AuthLdapUrl,
			AuthLdapUseTls:            s.Config.AuthLdapUseTls,
			ExternalAPIEnabled:        s.Config.ExternalAPIEnabled,
			ExternalAPIVerifyRequired: s.Config.ExternalAPIVerifyRequired,
			FeatureMCP:                s.Config.FeatureMCP,
			FeatureMCPOAuth:           s.Config.FeatureMCPOAuth,
			MCPOAuthSecret:            s.Config.MCPOAuthSecret,
			MagicLinkEnabled:          s.Config.MagicLinkEnabled,
			MagicLinkRequired:         s.Config.MagicLinkRequired,
			OrgSSOAllowedPrefixes:     s.Config.OrgSSOAllowedPrefixes,
			OrgSSOEnabled:             s.Config.OrgSSOEnabled,
			OrgSSOUnavailable:         s.Config.OrgSSOUnavailable,
			PasskeyEnabled:            s.Config.PasskeyEnabled,
			RequireVerifiedEmail:      s.Config.RequireVerifiedEmail,
			SMTPEnabled:               s.Config.SMTPEnabled,
			SubscriptionsEnabled:      s.Config.SubscriptionsEnabled,
			TrustedProxies:            s.Config.TrustedProxies,
		},
		Logger:              s.Logger,
		Cookie:              s.Cookie,
		Email:               s.Email,
		AuthDataSvc:         s.AuthDataSvc,
		UserDataSvc:         s.UserDataSvc,
		OrgSSODataSvc:       s.OrgSSODataSvc,
		OrganizationDataSvc: s.OrganizationDataSvc,
		TeamDataSvc:         s.TeamDataSvc,
		SubscriptionDataSvc: s.SubscriptionDataSvc,
		MCPOAuthDataSvc:     s.MCPOAuthDataSvc,
		OrgSSOProviders:     s.OrgSSOProviders,
		OrgSSOResolver:      s.OrgSSOResolver,
		WebAuthn:            s.WebAuthn,
		PasskeyLoginSealer:  s.PasskeyLoginSealer,
		MCPOAuthHTTPClient:  s.mcpOAuthHTTPClient,
		DisconnectUser:      s.disconnectUser,
		InviteByCode:        s.orgAPI().InviteByCode,
	})
}
