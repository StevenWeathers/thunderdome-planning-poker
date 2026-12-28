package cmd

import (
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/config"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// setting is one that always has effect
func setting(name string, value any) *thunderdome.ConfigSetting {
	return &thunderdome.ConfigSetting{Name: name, Value: value}
}

// dependent is a switch that has no effect when on without what it depends on
func dependent(name string, on bool, hasEffect bool) *thunderdome.ConfigSetting {
	return &thunderdome.ConfigSetting{Name: name, Value: on, Inactive: on && !hasEffect}
}

// instanceConfig is what admins are shown of the configuration. It is an explicit list, so that a setting added later,
// such as a secret, isn't shown until it is named here. Never name a secret, an address or a cookie setting.
func instanceConfig(c config.Config, signIn signInSettings, files fileSettings) []*thunderdome.ConfigSection {
	f := c.Feature
	api := c.Config.AllowExternalApi
	// Google's routes are only added where people sign in with their own accounts
	google := signIn.googleAuthEnabled && !signIn.ldapEnabled && !signIn.headerAuthEnabled && !signIn.oidcAuthEnabled
	// wikis and images also belong to work items
	writing := f.Project || f.Wiki
	embedServices := f.WikiEmbedServices
	if embedServices == nil {
		embedServices = []string{}
	}

	return []*thunderdome.ConfigSection{
		{Key: thunderdome.ConfigSectionFeatures, Settings: []*thunderdome.ConfigSetting{
			setting("feature.poker", f.Poker),
			setting("feature.retro", f.Retro),
			setting("feature.sprint_review", f.SprintReview),
			setting("feature.storyboard", f.Storyboard),
			dependent("feature.storyboard_public_links", f.StoryboardPublicLinks, f.Storyboard),
			dependent("feature.storyboard_attachments", f.StoryboardAttachments,
				f.Storyboard && files.storyboardAttachmentsEnabled),
			dependent("feature.risk_attachments", f.RiskAttachments, files.riskAttachmentsEnabled),
			setting("feature.project", f.Project),
			dependent("feature.diagram_public_links", f.DiagramPublicLinks, f.Diagram),
			dependent("feature.sketchboard_public_links", f.SketchboardPublicLinks, f.Sketchboard),
			dependent("feature.project_attachments", f.ProjectAttachments, writing && files.attachmentsEnabled),
			dependent("feature.project_image_uploads", f.ProjectImageUploads, writing),
			dependent("feature.project_outbound_webhooks", f.ProjectOutboundWebhooks,
				writing || c.Config.OrganizationsEnabled),
			dependent("feature.project_feedback_portal", f.ProjectFeedbackPortal, f.Project),
			setting("feature.wiki", f.Wiki),
			setting("feature.diagram", f.Diagram),
			setting("feature.sketchboard", f.Sketchboard),
			setting("feature.risks", f.Risks),
			dependent("feature.wiki_public_links", f.WikiPublicLinks, f.Wiki),
			dependent("feature.wiki_embeds", f.WikiEmbeds, f.Wiki),
			setting("feature.wiki_embed_services", embedServices),
			setting("feature.health_check", f.HealthCheck),
			dependent("feature.mcp", f.MCP, api),
			dependent("feature.mcp_oauth", f.MCPOAuth, f.MCP && api),
			dependent("feature.story_image_import", f.StoryImageImport, f.Poker),
			setting("feature.user_avatar_uploads", f.UserAvatarUploads),
			setting("feature.logo_uploads", f.LogoUploads),
		}},
		{Key: thunderdome.ConfigSectionSignIn, Settings: []*thunderdome.ConfigSetting{
			setting("auth.method", c.Auth.Method),
			setting("config.allow_guests", c.Config.AllowGuests),
			dependent("config.allow_registration", c.Config.AllowRegistration, c.Auth.Method == "normal"),
			dependent("auth.magic_link.enabled", c.Auth.MagicLink.Enabled, signIn.magicLinkEnabled),
			dependent("auth.magic_link.required", c.Auth.MagicLink.Required, signIn.magicLinkRequired),
			dependent("auth.passkey.enabled", c.Auth.Passkey.Enabled, signIn.passkeyEnabled),
			dependent("auth.email_verification.required", c.Auth.EmailVerification.Required,
				signIn.emailVerificationRequired),
			dependent("auth.org_sso.enabled", c.Auth.OrgSSO.Enabled, c.OrgSSOEnabled()),
			dependent("auth.google.enabled", c.Auth.Google.Enabled, google),
			// Google sign in follows it too
			dependent("auth.oidc.require_verified_email", c.Auth.OIDC.RequireVerifiedEmail,
				signIn.oidcAuthEnabled || google),
		}},
		{Key: thunderdome.ConfigSectionOrganizations, Settings: []*thunderdome.ConfigSetting{
			setting("config.organizations_enabled", c.Config.OrganizationsEnabled),
			setting("config.require_teams", c.Config.RequireTeams),
			setting("config.subscriptions_enabled", c.Config.SubscriptionsEnabled),
			setting("config.allow_external_api", api),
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
