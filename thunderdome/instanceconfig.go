package thunderdome

// the groups the settings of an instance are shown in
const (
	ConfigSectionFeatures      = "features"
	ConfigSectionSignIn        = "sign_in"
	ConfigSectionOrganizations = "organizations_and_api"
	ConfigSectionData          = "data_and_defaults"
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
	// Inactive marks a setting that is on but has no effect, as something it depends on is off
	Inactive bool `json:"inactive,omitempty"`
}
