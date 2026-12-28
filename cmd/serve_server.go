package cmd

import (
	_ "embed"
	"net/netip"
	"strings"

	"github.com/gorilla/securecookie"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/embed"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/jobs"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/wsbus"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/cookie"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikilive"
	"github.com/StevenWeathers/thunderdome-planning-poker/ui"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/config"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/email"
	"go.uber.org/zap"
)

// websocketBus is the driver websocket rooms are shared with
func websocketBus(c config.Config) string {
	if driver := strings.ToLower(strings.TrimSpace(c.Ws.Bus.Driver)); driver != "" {
		return driver
	}

	return wsbus.DriverMemory
}

// httpConfig is the configuration of the server
func httpConfig(c config.Config, embedUseOS bool, signIn signInSettings, files fileSettings, wikiEmbeds *embed.Policy,
	orgSSOAllowedPrefixes []netip.Prefix, trustedProxies []netip.Prefix,
) *http.Config {
	orgSSOEnabled := c.OrgSSOEnabled()

	return &http.Config{
		IntegrationsBlockPrivateAddresses: c.Config.IntegrationsBlockPrivateAddresses,

		Port:                          c.Http.Port,
		HttpWriteTimeout:              c.Http.WriteTimeout,
		HttpReadTimeout:               c.Http.ReadTimeout,
		HttpIdleTimeout:               c.Http.IdleTimeout,
		HttpReadHeaderTimeout:         c.Http.ReadHeaderTimeout,
		AppDomain:                     c.Http.Domain,
		SecureProtocol:                c.Http.SecureProtocol,
		PathPrefix:                    c.Http.PathPrefix,
		SearchIndexing:                c.Http.SearchIndexing,
		GzipAssets:                    c.Http.GzipAssets,
		ExternalAPIEnabled:            c.Config.AllowExternalApi,
		ExternalAPIVerifyRequired:     c.Config.ExternalApiVerifyRequired,
		OIDCRequireVerifiedEmail:      c.Auth.OIDC.RequireVerifiedEmail,
		UserAPIKeyLimit:               c.Config.UserApikeyLimit,
		LdapEnabled:                   signIn.ldapEnabled,
		HeaderAuthEnabled:             signIn.headerAuthEnabled,
		MagicLinkEnabled:              signIn.magicLinkEnabled,
		MagicLinkRequired:             signIn.magicLinkRequired,
		PasskeyEnabled:                signIn.passkeyEnabled,
		RequireVerifiedEmail:          signIn.emailVerificationRequired,
		OrgSSOEnabled:                 orgSSOEnabled,
		OrgSSOAllowedPrefixes:         orgSSOAllowedPrefixes,
		OrgSSOUnavailable:             c.OrgSSOUnavailableReasons(),
		SMTPEnabled:                   c.Smtp.Enabled,
		WebsocketBus:                  websocketBus(c),
		InstanceConfig:                instanceConfig(c, signIn, files),
		StorageBackend:                files.blobs.Active(),
		ItemEmailNotifications:        c.Config.ItemEmailNotifications,
		TrustedProxies:                trustedProxies,
		FeaturePoker:                  c.Feature.Poker,
		FeatureRetro:                  c.Feature.Retro,
		FeatureSprintReview:           c.Feature.SprintReview,
		FeatureStoryboard:             c.Feature.Storyboard,
		FeatureProject:                c.Feature.Project,
		FeatureHealthCheck:            c.Feature.HealthCheck,
		FeatureMCP:                    c.Feature.MCP,
		FeatureMCPOAuth:               c.Feature.MCPOAuth,
		MCPOAuthSecret:                c.Config.AesHashkey,
		FeatureProjectImageUploads:    c.Feature.ProjectImageUploads,
		FeatureUserAvatarUploads:      c.Feature.UserAvatarUploads,
		FeatureLogoUploads:            c.Feature.LogoUploads,
		FeatureStoryImageImport:       c.Feature.StoryImageImport,
		FeatureProjectAttachments:     files.attachmentsEnabled,
		FeatureStoryboardAttachments:  files.storyboardAttachmentsEnabled,
		FeatureRiskAttachments:        files.riskAttachmentsEnabled,
		FeatureProjectWebhooks:        c.Feature.ProjectOutboundWebhooks,
		FeatureWiki:                   c.Feature.Wiki,
		FeatureDiagram:                c.Feature.Diagram,
		FeatureSketchboard:            c.Feature.Sketchboard,
		FeatureRisks:                  c.Feature.Risks,
		FeatureSketchboardPublicLinks: c.Feature.Sketchboard && c.Feature.SketchboardPublicLinks,
		FeatureStoryboardPublicLinks:  c.Feature.Storyboard && c.Feature.StoryboardPublicLinks,
		FeatureWikiPublicLinks:        c.Feature.Wiki && c.Feature.WikiPublicLinks,
		FeatureDiagramPublicLinks:     c.Feature.Diagram && c.Feature.DiagramPublicLinks,
		WikiEmbeds:                    wikiEmbeds,
		FeatureProjectFeedbackPortal:  c.Feature.Project && c.Feature.ProjectFeedbackPortal,
		FeedbackPostLimit:             c.Config.FeedbackPostLimit,
		FeedbackVoteLimit:             c.Config.FeedbackVoteLimit,
		FeedbackGuard: http.FeedbackGuardConfig{
			Key:                    c.Config.AesHashkey,
			Honeypot:               c.Config.FeedbackHoneypot,
			Token:                  c.Config.FeedbackFormToken,
			MinSeconds:             c.Config.FeedbackMinSeconds,
			TokenMaxHours:          max(c.Config.FeedbackTokenMaxHours, 1),
			MaxLinks:               c.Config.FeedbackMaxLinks,
			BlockedTerms:           c.Config.FeedbackBlockedTerms,
			ContentAction:          c.Config.FeedbackContentAction,
			DuplicateWindowMinutes: c.Config.FeedbackDuplicateWindowMinutes,
		},
		FeedbackRequireLogin:       c.Config.FeedbackRequireLogin,
		AllowCsvImport:             c.Config.AllowCsvImport,
		AllowJiraImport:            c.Config.AllowJiraImport,
		AttachmentMaxBytes:         files.attachmentMaxBytes,
		ProjectAttachmentsMaxBytes: files.projectAttachmentsMaxBytes,
		OrganizationsEnabled:       c.Config.OrganizationsEnabled,
		AvatarService:              c.Config.AvatarService,
		EmbedUseOS:                 embedUseOS,
		CleanupBattlesDaysOld:      c.Config.CleanupBattlesDaysOld,
		CleanupRetrosDaysOld:       c.Config.CleanupRetrosDaysOld,
		CleanupStoryboardsDaysOld:  c.Config.CleanupStoryboardsDaysOld,
		StoryboardHistoryDays:      c.Config.StoryboardHistoryDays,
		CleanupGuestsDaysOld:       c.Config.CleanupGuestsDaysOld,
		RequireTeams:               c.Config.RequireTeams,
		RetroDefaultTemplateID:     c.Config.RetroDefaultTemplateID,
		AuthLdapUrl:                c.Auth.Ldap.Url,
		AuthLdapUseTls:             c.Auth.Ldap.UseTls,
		AuthLdapBindname:           c.Auth.Ldap.Bindname,
		AuthLdapBindpass:           c.Auth.Ldap.Bindpass,
		AuthLdapBasedn:             c.Auth.Ldap.Basedn,
		AuthLdapFilter:             c.Auth.Ldap.Filter,
		AuthLdapMailAttr:           c.Auth.Ldap.MailAttr,
		AuthLdapCnAttr:             c.Auth.Ldap.CnAttr,
		AuthHeaderUsernameHeader:   c.Auth.Header.UsernameHeader,
		AuthHeaderEmailHeader:      c.Auth.Header.EmailHeader,
		AllowGuests:                c.Config.AllowGuests,
		AllowRegistration:          c.Config.AllowRegistration,
		ShowActiveCountries:        c.Config.ShowActiveCountries,
		SubscriptionsEnabled:       c.Config.SubscriptionsEnabled,
		GoogleAuth: http.AuthProvider{
			Enabled: signIn.googleAuthEnabled,
			AuthProviderConfig: thunderdome.AuthProviderConfig{
				ProviderName:           "google",
				ProviderURL:            "https://accounts.google.com",
				ClientID:               c.Auth.Google.ClientID,
				ClientSecret:           c.Auth.Google.ClientSecret,
				RequestedScopes:        c.Auth.OIDC.RequestedScopes,
				RequestedIDTokenClaims: c.Auth.OIDC.RequestedIDTokenClaims,
			},
		},
		OIDCAuth: http.AuthProvider{
			Enabled: signIn.oidcAuthEnabled,
			AuthProviderConfig: thunderdome.AuthProviderConfig{
				ProviderName:           c.Auth.OIDC.ProviderName,
				ProviderURL:            c.Auth.OIDC.ProviderURL,
				ClientID:               c.Auth.OIDC.ClientID,
				ClientSecret:           c.Auth.OIDC.ClientSecret,
				RequestedScopes:        c.Auth.OIDC.RequestedScopes,
				RequestedIDTokenClaims: c.Auth.OIDC.RequestedIDTokenClaims,
			},
		},
		WebsocketConfig: http.WebsocketConfig{
			WriteWaitSec:       c.Http.WebsocketWriteWaitSec,
			PingPeriodSec:      c.Http.WebsocketPingPeriodSec,
			PongWaitSec:        c.Http.WebsocketPongWaitSec,
			WebsocketSubdomain: c.Http.WebsocketSubdomain,
		},
	}
}

// uiConfig is what the web app is told of the configuration
func uiConfig(c config.Config, version string, signIn signInSettings, files fileSettings, wikiEmbeds *embed.Policy) thunderdome.UIConfig {
	orgSSOEnabled := c.OrgSSOEnabled()

	return thunderdome.UIConfig{
		AppConfig: thunderdome.AppConfig{
			AllowedPointValues:            c.Config.AllowedPointValues,
			DefaultPointValues:            c.Config.DefaultPointValues,
			ShowWarriorRank:               c.Config.ShowWarriorRank,
			AvatarService:                 c.Config.AvatarService,
			ToastTimeout:                  c.Config.ToastTimeout,
			AllowGuests:                   c.Config.AllowGuests,
			AllowRegistration:             c.Config.AllowRegistration && c.Auth.Method == "normal",
			AllowJiraImport:               c.Config.AllowJiraImport,
			AllowCsvImport:                c.Config.AllowCsvImport,
			DefaultLocale:                 c.Config.DefaultLocale,
			OrganizationsEnabled:          c.Config.OrganizationsEnabled,
			ExternalAPIEnabled:            c.Config.AllowExternalApi,
			UserAPIKeyLimit:               c.Config.UserApikeyLimit,
			AppVersion:                    version,
			CookieName:                    c.Http.FrontendCookieName,
			PathPrefix:                    c.Http.PathPrefix,
			CleanupGuestsDaysOld:          c.Config.CleanupGuestsDaysOld,
			CleanupBattlesDaysOld:         c.Config.CleanupBattlesDaysOld,
			CleanupRetrosDaysOld:          c.Config.CleanupRetrosDaysOld,
			CleanupStoryboardsDaysOld:     c.Config.CleanupStoryboardsDaysOld,
			ShowActiveCountries:           c.Config.ShowActiveCountries,
			LdapEnabled:                   signIn.ldapEnabled,
			HeaderAuthEnabled:             signIn.headerAuthEnabled,
			MagicLinkEnabled:              signIn.magicLinkEnabled,
			MagicLinkRequired:             signIn.magicLinkRequired,
			PasskeyEnabled:                signIn.passkeyEnabled,
			RequireVerifiedEmail:          signIn.emailVerificationRequired,
			OrgSSOEnabled:                 orgSSOEnabled,
			GoogleAuthEnabled:             signIn.googleAuthEnabled,
			OIDCAuthEnabled:               signIn.oidcAuthEnabled,
			OIDCProviderName:              c.Auth.OIDC.ProviderName,
			FeaturePoker:                  c.Feature.Poker,
			FeatureRetro:                  c.Feature.Retro,
			FeatureSprintReview:           c.Feature.SprintReview,
			FeatureStoryboard:             c.Feature.Storyboard,
			FeatureProject:                c.Feature.Project,
			FeatureHealthCheck:            c.Feature.HealthCheck,
			FeatureMCP:                    c.Feature.MCP && c.Config.AllowExternalApi,
			FeatureMCPOAuth:               c.Feature.MCPOAuth && c.Feature.MCP && c.Config.AllowExternalApi,
			FeatureProjectImageUploads:    c.Feature.ProjectImageUploads,
			FeatureUserAvatarUploads:      c.Feature.UserAvatarUploads,
			FeatureLogoUploads:            c.Feature.LogoUploads,
			FeatureStoryImageImport:       c.Feature.StoryImageImport,
			FeatureProjectAttachments:     files.attachmentsEnabled,
			FeatureStoryboardAttachments:  files.storyboardAttachmentsEnabled,
			FeatureRiskAttachments:        files.riskAttachmentsEnabled,
			FeatureProjectWebhooks:        c.Feature.ProjectOutboundWebhooks,
			FeatureWiki:                   c.Feature.Wiki,
			FeatureDiagram:                c.Feature.Diagram,
			FeatureSketchboard:            c.Feature.Sketchboard,
			FeatureRisks:                  c.Feature.Risks,
			FeatureSketchboardPublicLinks: c.Feature.Sketchboard && c.Feature.SketchboardPublicLinks,
			FeatureStoryboardPublicLinks:  c.Feature.Storyboard && c.Feature.StoryboardPublicLinks,
			FeatureWikiPublicLinks:        c.Feature.Wiki && c.Feature.WikiPublicLinks,
			FeatureDiagramPublicLinks:     c.Feature.Diagram && c.Feature.DiagramPublicLinks,
			FeatureWikiEmbeds:             wikiEmbeds.Enabled(),
			WikiEmbedServices:             wikiEmbeds.Catalog(),
			FeatureFeedbackPortal:         c.Feature.Project && c.Feature.ProjectFeedbackPortal,
			AttachmentMaxBytes:            files.attachmentMaxBytes,
			RequireTeams:                  c.Config.RequireTeams,
			SubscriptionsEnabled:          c.Config.SubscriptionsEnabled,
			Subscription:                  c.Subscription,
			RepoURL:                       repoURL,
			RetroDefaultTemplateID:        c.Config.RetroDefaultTemplateID,
			WebsocketSubdomain:            c.Http.WebsocketSubdomain,
			DefaultPointAverageRounding:   c.Config.DefaultPointAverageRounding,
			ItemEmailNotifications:        c.Config.ItemEmailNotifications && c.Smtp.Enabled,
			TeamDigests:                   c.Smtp.Enabled,
		},
	}
}

// parseAllowances reads which services pages may embed and which private networks organization SSO may reach
func parseAllowances(c config.Config, logger *otelzap.Logger) (*embed.Policy, []netip.Prefix) {
	wikiEmbeds, embedErr := c.WikiEmbedPolicy()
	if embedErr != nil {
		logger.Fatal("invalid feature.wiki_embed_services", zap.Error(embedErr))
	}
	orgSSOAllowedPrefixes, prefixErr := c.OrgSSOAllowedPrefixes()
	if prefixErr != nil {
		logger.Fatal("invalid auth.org_sso.allowed_private_networks", zap.Error(prefixErr))
	}

	return wikiEmbeds, orgSSOAllowedPrefixes
}

// newServer builds the app's HTTP server
func newServer(c config.Config, version string, embedUseOS bool, signIn signInSettings, files fileSettings,
	wikiEmbeds *embed.Policy, orgSSOAllowedPrefixes []netip.Prefix, wsCluster *wshub.Cluster, wikiLiveStore wikilive.Store,
	data *dataServices, emailSvc http.EmailService, d *db.Service, scheduler *jobs.Scheduler, logger *otelzap.Logger,
) *http.Service {
	trustedProxies, proxiesErr := c.TrustedProxyPrefixes()
	if proxiesErr != nil {
		logger.Warn("http.trusted_proxies entries are ignored", zap.Error(proxiesErr))
	}
	// a passkey login's state is signed into the token the browser holds, and lasts as long as a challenge does
	var passkeyLoginSealer http.PasskeyLoginSealer
	if signIn.passkeyAuth != nil {
		passkeyLoginSealer = securecookie.New([]byte(c.Http.CookieHashkey), nil).
			MaxAge(int(thunderdome.PasskeyChallengeTTL.Seconds()))
	}

	uiHTTPFilesystem, uiFilesystem := ui.New(embedUseOS)

	return http.New(http.Service{
		WsCluster:          wsCluster,
		WikiLiveStore:      wikiLiveStore,
		WebAuthn:           signIn.passkeyAuth,
		PasskeyLoginSealer: passkeyLoginSealer,
		Config:             httpConfig(c, embedUseOS, signIn, files, wikiEmbeds, orgSSOAllowedPrefixes, trustedProxies),
		Email:              emailSvc,
		Database:           d,
		Jobs:               scheduler,
		Cookie:             newCookie(c),
		Logger:             logger,
		AccountServices:    data.AccountServices,
		TeamServices:       data.TeamServices,
		SessionServices:    data.SessionServices,
		ProjectServices:    data.ProjectServices,
		ReviewServices:     data.ReviewServices,
		UIConfig:           uiConfig(c, version, signIn, files, wikiEmbeds),
	}, uiFilesystem, uiHTTPFilesystem)
}

// newCookie reads and writes the app's cookies
func newCookie(c config.Config) *cookie.CookieService {
	return cookie.New(cookie.Config{
		AppDomain:           c.Http.Domain,
		PathPrefix:          c.Http.PathPrefix,
		CookieHashKey:       c.Http.CookieHashkey,
		FrontendCookieName:  c.Http.FrontendCookieName,
		SecureCookieName:    c.Http.BackendCookieName,
		SecureCookieFlag:    c.Http.SecureCookie,
		SessionCookieName:   c.Http.SessionCookieName,
		AuthStateCookieName: c.Http.AuthStateCookieName,
	})
}

// newEmail sends the app's mail
func newEmail(c config.Config, logger *otelzap.Logger) *email.Service {
	return email.New(&email.Config{
		AppURL:            "https://" + c.Http.Domain + c.Http.PathPrefix + "/",
		RepoURL:           repoURL,
		SenderName:        "Thunderdome",
		SmtpEnabled:       c.Smtp.Enabled,
		SmtpHost:          c.Smtp.Host,
		SmtpPort:          c.Smtp.Port,
		SmtpSecure:        c.Smtp.Secure,
		SmtpUser:          c.Smtp.User,
		SmtpPass:          c.Smtp.Pass,
		SmtpSender:        c.Smtp.Sender,
		SmtpSkipTLSVerify: c.Smtp.SkipTLSVerify,
		SmtpAuth:          c.Smtp.Auth,
	}, logger)
}
