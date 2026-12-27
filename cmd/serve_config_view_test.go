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

func TestInstanceConfigGoogleSignInNeedsNormalAuth(t *testing.T) {
	// the routes of Google are only added where people sign in with their own accounts
	for _, method := range []string{"normal", "ldap", "header", "oidc"} {
		t.Run(method, func(t *testing.T) {
			var c config.Config
			c.Auth.Method = method
			c.Auth.Google.Enabled, c.Auth.OIDC.RequireVerifiedEmail = true, true

			signIn := signInMethods(c, otelzap.New(zap.NewNop()))
			settings := shownSettings(instanceConfig(c, signIn, fileSettings{}))

			assert.Equal(t, method != "normal", settings["auth.google.enabled"].Inactive)
			assert.Equal(t, method == "ldap" || method == "header",
				settings["auth.oidc.require_verified_email"].Inactive)
		})
	}
}

func TestInstanceConfigMarksSettingsWithoutEffect(t *testing.T) {
	// everything is turned on, and nothing it depends on
	var c config.Config
	c.Auth.Method = "ldap"
	c.Auth.MagicLink.Enabled, c.Auth.MagicLink.Required = true, true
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
		DiagramPublicLinks:    true,
		ProjectFeedbackPortal: true, StoryImageImport: true,
	}
	dependentNames := []string{
		"feature.storyboard_public_links", "feature.mcp", "feature.mcp_oauth", "feature.project_image_uploads",
		"feature.project_attachments", "feature.storyboard_attachments", "feature.project_outbound_webhooks",
		"feature.wiki_public_links", "feature.diagram_public_links", "feature.wiki_embeds", "feature.project_feedback_portal",
		"feature.story_image_import", "auth.magic_link.enabled", "auth.magic_link.required", "auth.passkey.enabled",
		"auth.email_verification.required", "auth.org_sso.enabled", "auth.google.enabled",
		"auth.oidc.require_verified_email", "config.allow_registration", "config.external_api_verify_required",
	}

	signIn := signInMethods(c, otelzap.New(zap.NewNop()))
	settings := shownSettings(instanceConfig(c, signIn, fileSettings{}))
	for _, name := range dependentNames {
		assert.True(t, settings[name].Inactive, name)
	}

	// with what they depend on in place, none are marked
	c.Auth.Method = "normal"
	c.Config.AllowExternalApi, c.Config.OrganizationsEnabled = true, true
	c.Config.AesHashkey = "their own key"
	c.Feature.Poker, c.Feature.Storyboard, c.Feature.Project, c.Feature.Wiki, c.Feature.Diagram = true, true, true, true, true
	settings = shownSettings(instanceConfig(c, signInSettings{
		magicLinkEnabled: true, magicLinkRequired: true, passkeyEnabled: true, emailVerificationRequired: true,
		googleAuthEnabled: true,
	}, fileSettings{attachmentsEnabled: true, storyboardAttachmentsEnabled: true}))
	for name, setting := range settings {
		assert.False(t, setting.Inactive, name)
	}

	// what is off is never marked, whatever it depends on
	for name, setting := range shownSettings(instanceConfig(config.Config{}, signInSettings{}, fileSettings{})) {
		assert.False(t, setting.Inactive, name)
	}
}
