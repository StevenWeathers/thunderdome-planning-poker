package cmd

import (
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/config"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// setting is one that always has effect
func setting(name string, value any) *thunderdome.ConfigSetting {
	return &thunderdome.ConfigSetting{Name: name, Value: value}
}

// need is something a switch depends on, and the reason given when it is missing
type need struct {
	met    bool
	reason string
}

// dependent is a switch that has no effect when on without what it depends on, giving the first thing missing
func dependent(name string, on bool, needs ...need) *thunderdome.ConfigSetting {
	s := setting(name, on)
	for _, n := range needs {
		if on && !n.met {
			s.InactiveReason = n.reason
			break
		}
	}

	return s
}

// instanceConfig is what admins are shown of the configuration. It is an explicit list, so that a setting added later,
// such as a secret, isn't shown until it is named here. Never name a secret, an address or a cookie setting.
func instanceConfig(c config.Config, signIn signInSettings, files fileSettings) []*thunderdome.ConfigSection {
	f := c.Feature
	embedServices := f.WikiEmbedServices
	if embedServices == nil {
		embedServices = []string{}
	}

	poker := need{f.Poker, thunderdome.ConfigNeedsPoker}
	storyboard := need{f.Storyboard, thunderdome.ConfigNeedsStoryboard}
	project := need{f.Project, thunderdome.ConfigNeedsProject}
	wiki := need{f.Wiki, thunderdome.ConfigNeedsWiki}
	// wikis and images also belong to work items
	writing := need{f.Project || f.Wiki, thunderdome.ConfigNeedsProjectOrWiki}
	api := need{c.Config.AllowExternalApi, thunderdome.ConfigNeedsExternalAPI}
	normalAuth := need{c.Auth.Method == "normal", thunderdome.ConfigNeedsNormalAuth}
	noRequiredLink := need{!signIn.magicLinkRequired, thunderdome.ConfigBlockedByRequiredMagicLink}
	// Google's routes are only added where people sign in with their own accounts
	google := signIn.googleAuthEnabled && !signIn.ldapEnabled && !signIn.headerAuthEnabled && !signIn.oidcAuthEnabled

	return []*thunderdome.ConfigSection{
		{Key: thunderdome.ConfigSectionFeatures, Settings: []*thunderdome.ConfigSetting{
			setting("feature.poker", f.Poker),
			setting("feature.retro", f.Retro),
			setting("feature.storyboard", f.Storyboard),
			dependent("feature.storyboard_public_links", f.StoryboardPublicLinks, storyboard),
			dependent("feature.storyboard_attachments", f.StoryboardAttachments, storyboard,
				need{files.storyboardAttachmentsEnabled, thunderdome.ConfigNeedsExternalStorage}),
			setting("feature.project", f.Project),
			dependent("feature.project_attachments", f.ProjectAttachments, writing,
				need{files.attachmentsEnabled, thunderdome.ConfigNeedsExternalStorage}),
			dependent("feature.project_image_uploads", f.ProjectImageUploads, writing),
			dependent("feature.project_outbound_webhooks", f.ProjectOutboundWebhooks,
				need{writing.met || c.Config.OrganizationsEnabled, thunderdome.ConfigNeedsProjectWikiOrOrganizations}),
			dependent("feature.project_feedback_portal", f.ProjectFeedbackPortal, project),
			setting("feature.wiki", f.Wiki),
			dependent("feature.wiki_public_links", f.WikiPublicLinks, wiki),
			dependent("feature.wiki_embeds", f.WikiEmbeds, wiki),
			setting("feature.wiki_embed_services", embedServices),
			setting("feature.health_check", f.HealthCheck),
			dependent("feature.mcp", f.MCP, api),
			dependent("feature.mcp_oauth", f.MCPOAuth, api, need{f.MCP, thunderdome.ConfigNeedsMCP}),
			dependent("feature.story_image_import", f.StoryImageImport, poker),
			setting("feature.user_avatar_uploads", f.UserAvatarUploads),
			setting("feature.logo_uploads", f.LogoUploads),
		}},
		{Key: thunderdome.ConfigSectionSignIn, Settings: []*thunderdome.ConfigSetting{
			setting("auth.method", c.Auth.Method),
			setting("config.allow_guests", c.Config.AllowGuests),
			dependent("config.allow_registration", c.Config.AllowRegistration, normalAuth),
			dependent("auth.magic_link.enabled", c.Auth.MagicLink.Enabled, normalAuth,
				need{signIn.magicLinkEnabled, thunderdome.ConfigNeedsSMTP}),
			dependent("auth.magic_link.required", c.Auth.MagicLink.Required, normalAuth,
				need{signIn.magicLinkRequired, thunderdome.ConfigNeedsMagicLink}),
			dependent("auth.passkey.enabled", c.Auth.Passkey.Enabled, normalAuth, noRequiredLink,
				need{signIn.passkeyEnabled, thunderdome.ConfigNeedsPasskeyDomain}),
			dependent("auth.email_verification.required", c.Auth.EmailVerification.Required, normalAuth,
				noRequiredLink),
			dependent("auth.org_sso.enabled", c.Auth.OrgSSO.Enabled, normalAuth,
				need{c.Config.OrganizationsEnabled, thunderdome.ConfigNeedsOrganizations},
				// the last thing organization SSO can be unavailable for
				need{c.OrgSSOEnabled(), thunderdome.ConfigNeedsEncryptionKey}),
			dependent("auth.google.enabled", c.Auth.Google.Enabled, normalAuth, noRequiredLink),
			// Google sign in follows it too
			dependent("auth.oidc.require_verified_email", c.Auth.OIDC.RequireVerifiedEmail,
				need{signIn.oidcAuthEnabled || google, thunderdome.ConfigNeedsIdentityProvider}),
		}},
		{Key: thunderdome.ConfigSectionOrganizations, Settings: []*thunderdome.ConfigSetting{
			setting("config.organizations_enabled", c.Config.OrganizationsEnabled),
			setting("config.require_teams", c.Config.RequireTeams),
			setting("config.subscriptions_enabled", c.Config.SubscriptionsEnabled),
			setting("config.allow_external_api", c.Config.AllowExternalApi),
			dependent("config.external_api_verify_required", c.Config.ExternalApiVerifyRequired, api),
			setting("config.user_apikey_limit", c.Config.UserApikeyLimit),
		}},
		{Key: thunderdome.ConfigSectionData, Settings: []*thunderdome.ConfigSetting{
			setting("config.cleanup_battles_days_old", c.Config.CleanupBattlesDaysOld),
			setting("config.cleanup_retros_days_old", c.Config.CleanupRetrosDaysOld),
			setting("config.cleanup_storyboards_days_old", c.Config.CleanupStoryboardsDaysOld),
			setting("config.cleanup_guests_days_old", c.Config.CleanupGuestsDaysOld),
			setting("config.storyboard_history_days", c.Config.StoryboardHistoryDays),
			setting("config.default_locale", c.Config.DefaultLocale),
		}},
	}
}
