package thunderdome

// the groups the settings of an instance are shown in
const (
	ConfigSectionFeatures      = "features"
	ConfigSectionSignIn        = "sign_in"
	ConfigSectionOrganizations = "organizations_and_api"
	ConfigSectionData          = "data_and_defaults"
)

// why a setting that is on has no effect on an instance
const (
	ConfigNeedsPoker                      = "poker_disabled"
	ConfigNeedsStoryboard                 = "storyboard_disabled"
	ConfigNeedsProject                    = "project_disabled"
	ConfigNeedsWiki                       = "wiki_disabled"
	ConfigNeedsProjectOrWiki              = "project_and_wiki_disabled"
	ConfigNeedsProjectWikiOrOrganizations = "project_wiki_and_organizations_disabled"
	ConfigNeedsOrganizations              = "organizations_disabled"
	ConfigNeedsExternalAPI                = "external_api_disabled"
	ConfigNeedsMCP                        = "mcp_disabled"
	ConfigNeedsExternalStorage            = "external_storage_not_configured"
	ConfigNeedsSMTP                       = "smtp_disabled"
	ConfigNeedsNormalAuth                 = "auth_method_not_normal"
	ConfigNeedsIdentityProvider           = "no_identity_provider"
	ConfigNeedsMagicLink                  = "magic_link_disabled"
	ConfigBlockedByRequiredMagicLink      = "magic_link_required"
	ConfigNeedsPasskeyDomain              = "passkey_domain_invalid"
	ConfigNeedsEncryptionKey              = "default_encryption_key"
)

// ConfigSection is a group of an instance's settings, as admins are shown them
type ConfigSection struct {
	Key      string           `json:"key"`
	Settings []*ConfigSetting `json:"settings"`
}

// ConfigSetting is one setting of an instance. Never give one a secret.
type ConfigSetting struct {
	// Name is the setting's name in docs/CONFIGURATION.md
	Name string `json:"name"`
	// Value is a bool, number, string or list of strings, as the setting is configured
	Value any `json:"value" swaggertype:"object"`
	// InactiveReason says why a setting that is on has no effect, empty when it has
	InactiveReason string `json:"inactiveReason,omitempty"`
}
