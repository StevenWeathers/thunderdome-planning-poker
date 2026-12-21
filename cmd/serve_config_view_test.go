package cmd

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/config"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const sentinel = "SENTINEL-"

// fillStrings gives every text setting a value naming where it came from
func fillStrings(v reflect.Value, path string) {
	switch v.Kind() {
	case reflect.Struct:
		for i := range v.NumField() {
			if field := v.Type().Field(i); field.IsExported() {
				fillStrings(v.Field(i), path+"."+field.Name)
			}
		}
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fillStrings(v.Elem(), path)
	case reflect.String:
		v.SetString(sentinel + path)
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		fillStrings(v.Index(0), path)
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
		entry := reflect.New(v.Type().Elem()).Elem()
		fillStrings(entry, path)
		v.SetMapIndex(reflect.ValueOf(sentinel+path).Convert(v.Type().Key()), entry)
	}
}

func shownSettings(sections []*thunderdome.ConfigSection) map[string]*thunderdome.ConfigSetting {
	settings := make(map[string]*thunderdome.ConfigSetting)
	for _, section := range sections {
		for _, setting := range section.Settings {
			settings[setting.Name] = setting
		}
	}

	return settings
}

func TestInstanceConfigShowsNoSecrets(t *testing.T) {
	var c config.Config
	fillStrings(reflect.ValueOf(&c).Elem(), "Config")
	c.Db.Port, c.Smtp.Port = 987001, 987002

	body, err := json.Marshal(instanceConfig(c, signInSettings{}, fileSettings{}))
	require.NoError(t, err)

	// the only text settings that are shown
	shown := string(body)
	for _, allowed := range []string{
		"Config.Auth.Method", "Config.Config.DefaultLocale", "Config.Feature.WikiEmbedServices",
	} {
		assert.Contains(t, shown, sentinel+allowed)
		shown = strings.ReplaceAll(shown, sentinel+allowed, "")
	}
	assert.NotContains(t, shown, sentinel)
	assert.NotContains(t, shown, "98700")
}

func TestInstanceConfigNamesAreDocumented(t *testing.T) {
	docs, err := os.ReadFile("../docs/CONFIGURATION.md")
	require.NoError(t, err)

	for name := range shownSettings(instanceConfig(config.Config{}, signInSettings{}, fileSettings{})) {
		assert.Contains(t, string(docs), "`"+name+"`")
	}
}

func TestInstanceConfigShowsValuesAsConfigured(t *testing.T) {
	var c config.Config
	c.Feature.Poker = true
	c.Auth.Method = "ldap"
	c.Config.CleanupGuestsDaysOld = 90
	c.Config.RequireTeams = true

	settings := shownSettings(instanceConfig(c, signInSettings{}, fileSettings{}))

	assert.Equal(t, true, settings["feature.poker"].Value)
	assert.Equal(t, false, settings["feature.retro"].Value)
	assert.Equal(t, "ldap", settings["auth.method"].Value)
	assert.Equal(t, 90, settings["config.cleanup_guests_days_old"].Value)
	assert.Equal(t, true, settings["config.require_teams"].Value)
	assert.Equal(t, []string{}, settings["feature.wiki_embed_services"].Value)
}

// everythingOn turns on every setting that depends on something, without what it depends on
func everythingOn(method string) config.Config {
	var c config.Config
	c.Auth.Method = method
	c.Auth.MagicLink.Enabled = true
	c.Auth.Passkey.Enabled = true
	c.Auth.EmailVerification.Required = true
	c.Auth.OrgSSO.Enabled = true
	c.Auth.Google.Enabled = true
	c.Auth.OIDC.RequireVerifiedEmail = true
	c.Config.AllowRegistration = true
	c.Config.ExternalApiVerifyRequired = true
	c.Feature = config.Feature{
		StoryboardPublicLinks: true, MCP: true, MCPOAuth: true, ProjectImageUploads: true, ProjectAttachments: true,
		StoryboardAttachments: true, ProjectOutboundWebhooks: true, WikiPublicLinks: true, WikiEmbeds: true,
		ProjectFeedbackPortal: true, StoryImageImport: true,
	}

	return c
}

// reasons are the settings without effect, with why
func reasons(c config.Config, signIn signInSettings, files fileSettings) map[string]string {
	without := make(map[string]string)
	for name, s := range shownSettings(instanceConfig(c, signIn, files)) {
		if s.InactiveReason != "" {
			without[name] = s.InactiveReason
		}
	}

	return without
}

func signInOf(c config.Config) signInSettings {
	return signInMethods(c, otelzap.New(zap.NewNop()))
}

func TestInstanceConfigSaysWhySettingsHaveNoEffect(t *testing.T) {
	c := everythingOn("ldap")
	assert.Equal(t, map[string]string{
		"feature.storyboard_public_links":     thunderdome.ConfigNeedsStoryboard,
		"feature.storyboard_attachments":      thunderdome.ConfigNeedsStoryboard,
		"feature.project_attachments":         thunderdome.ConfigNeedsProjectOrWiki,
		"feature.project_image_uploads":       thunderdome.ConfigNeedsProjectOrWiki,
		"feature.project_outbound_webhooks":   thunderdome.ConfigNeedsProjectWikiOrOrganizations,
		"feature.project_feedback_portal":     thunderdome.ConfigNeedsProject,
		"feature.wiki_public_links":           thunderdome.ConfigNeedsWiki,
		"feature.wiki_embeds":                 thunderdome.ConfigNeedsWiki,
		"feature.mcp":                         thunderdome.ConfigNeedsExternalAPI,
		"feature.mcp_oauth":                   thunderdome.ConfigNeedsExternalAPI,
		"feature.story_image_import":          thunderdome.ConfigNeedsPoker,
		"config.allow_registration":           thunderdome.ConfigNeedsNormalAuth,
		"auth.magic_link.enabled":             thunderdome.ConfigNeedsNormalAuth,
		"auth.passkey.enabled":                thunderdome.ConfigNeedsNormalAuth,
		"auth.email_verification.required":    thunderdome.ConfigNeedsNormalAuth,
		"auth.org_sso.enabled":                thunderdome.ConfigNeedsNormalAuth,
		"auth.google.enabled":                 thunderdome.ConfigNeedsNormalAuth,
		"auth.oidc.require_verified_email":    thunderdome.ConfigNeedsIdentityProvider,
		"config.external_api_verify_required": thunderdome.ConfigNeedsExternalAPI,
	}, reasons(c, signInOf(c), fileSettings{}))

	// what is off is never marked, whatever it depends on
	assert.Empty(t, reasons(config.Config{}, signInSettings{}, fileSettings{}))
}

func TestInstanceConfigSaysWhatIsStillMissing(t *testing.T) {
	// normal sign in, every feature and the API on, but no SMTP, external storage or own encryption key
	c := everythingOn("normal")
	c.Config.AllowExternalApi = true
	c.Feature.Poker, c.Feature.Storyboard, c.Feature.Project, c.Feature.Wiki = true, true, true, true
	c.Feature.MCP = false

	without := reasons(c, signInOf(c), fileSettings{})
	assert.Equal(t, thunderdome.ConfigNeedsExternalStorage, without["feature.project_attachments"])
	assert.Equal(t, thunderdome.ConfigNeedsExternalStorage, without["feature.storyboard_attachments"])
	assert.Equal(t, thunderdome.ConfigNeedsMCP, without["feature.mcp_oauth"])
	assert.Equal(t, thunderdome.ConfigNeedsSMTP, without["auth.magic_link.enabled"])
	assert.Equal(t, thunderdome.ConfigNeedsOrganizations, without["auth.org_sso.enabled"])

	c.Config.OrganizationsEnabled = true
	assert.Equal(t, thunderdome.ConfigNeedsEncryptionKey,
		reasons(c, signInOf(c), fileSettings{})["auth.org_sso.enabled"])

	// a domain that can't hold passkeys
	assert.Equal(t, thunderdome.ConfigNeedsPasskeyDomain,
		reasons(c, signInSettings{}, fileSettings{})["auth.passkey.enabled"])

	// requiring links replaces the other ways of signing in
	c.Smtp.Enabled, c.Auth.MagicLink.Required = true, true
	without = reasons(c, signInOf(c), fileSettings{})
	for _, name := range []string{"auth.passkey.enabled", "auth.email_verification.required", "auth.google.enabled"} {
		assert.Equal(t, thunderdome.ConfigBlockedByRequiredMagicLink, without[name], name)
	}

	c.Auth.MagicLink.Enabled = false
	assert.Equal(t, thunderdome.ConfigNeedsMagicLink,
		reasons(c, signInOf(c), fileSettings{})["auth.magic_link.required"])
}

func TestInstanceConfigMarksNothingWithAllItNeeds(t *testing.T) {
	c := everythingOn("normal")
	c.Smtp.Enabled = true
	c.Config.AllowExternalApi, c.Config.OrganizationsEnabled = true, true
	c.Config.AesHashkey = "their own key"
	c.Feature.Poker, c.Feature.Storyboard, c.Feature.Project, c.Feature.Wiki = true, true, true, true
	signIn := signInOf(c)
	// passkeys need a domain, which the zero config lacks
	signIn.passkeyEnabled = true

	assert.Empty(t, reasons(c, signIn,
		fileSettings{attachmentsEnabled: true, storyboardAttachmentsEnabled: true}))
}
