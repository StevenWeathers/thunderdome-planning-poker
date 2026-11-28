package config

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

func magicLinkConfig(auth Auth, smtpEnabled bool) Config {
	return Config{
		Http:   Http{Domain: "planning.example.com", CookieHashkey: "cookie-secret"},
		Db:     Db{User: "planner", Pass: "db-secret"},
		Config: AppConfig{AesHashkey: "aes-secret"},
		Smtp:   Smtp{Enabled: smtpEnabled},
		Auth:   auth,
	}
}

func TestMagicLinkDefaults(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	c := InitConfig(otelzap.New(zap.NewNop()))

	assert.True(t, c.Auth.MagicLink.Enabled)
	assert.False(t, c.Auth.MagicLink.Required)
}

func TestConfigMagicLinkEnabled(t *testing.T) {
	enabled := AuthMagicLink{Enabled: true}
	required := AuthMagicLink{Enabled: true, Required: true}

	tests := []struct {
		name string
		auth Auth
		smtp bool
		want bool
	}{
		{name: "normal auth with smtp", auth: Auth{Method: "normal", MagicLink: enabled}, smtp: true, want: true},
		{name: "turned off", auth: Auth{Method: "normal"}, smtp: true},
		{name: "not offered without smtp", auth: Auth{Method: "normal", MagicLink: enabled}},
		{name: "required stays on without smtp", auth: Auth{Method: "normal", MagicLink: required}, want: true},
		{name: "sso", auth: Auth{Method: "oidc", MagicLink: enabled}, smtp: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, magicLinkConfig(tt.auth, tt.smtp).MagicLinkEnabled())
		})
	}
}

func TestConfigCheckStartup(t *testing.T) {
	required := AuthMagicLink{Enabled: true, Required: true}

	tests := []struct {
		name    string
		auth    Auth
		smtp    bool
		wantErr string
	}{
		{name: "required without smtp", auth: Auth{Method: "normal", MagicLink: required}, wantErr: "smtp.enabled"},
		{name: "required with smtp", auth: Auth{Method: "normal", MagicLink: required}, smtp: true},
		{name: "optional without smtp", auth: Auth{Method: "normal", MagicLink: AuthMagicLink{Enabled: true}}},
		{name: "required without enabled", auth: Auth{Method: "normal", MagicLink: AuthMagicLink{Required: true}}, smtp: true,
			wantErr: "auth.magic_link.enabled"},
		// links aren't used with other auth methods
		{name: "required ignored with sso", auth: Auth{Method: "ldap", MagicLink: required}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := magicLinkConfig(tt.auth, tt.smtp).CheckStartup()

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestConfigValidateMagicLink(t *testing.T) {
	t.Run("required with normal auth and smtp", func(t *testing.T) {
		auth := Auth{Method: "normal", MagicLink: AuthMagicLink{Enabled: true, Required: true}}

		assert.Empty(t, magicLinkConfig(auth, true).Validate())
	})

	t.Run("default enabled is no issue without smtp", func(t *testing.T) {
		auth := Auth{Method: "normal", MagicLink: AuthMagicLink{Enabled: true}}

		assert.Empty(t, magicLinkConfig(auth, false).Validate())
	})

	t.Run("required with unsupported auth method and smtp disabled", func(t *testing.T) {
		auth := Auth{Method: "ldap", MagicLink: AuthMagicLink{Enabled: true, Required: true}}

		issues := magicLinkConfig(auth, false).Validate()

		assertHasIssue(t, issues, "auth.magic_link.required", "auth.method=normal")
		assertHasIssue(t, issues, "smtp.enabled", "auth.magic_link.required=true")
	})

	t.Run("required without enabled", func(t *testing.T) {
		issues := magicLinkConfig(Auth{Method: "normal", MagicLink: AuthMagicLink{Required: true}}, true).Validate()

		assertHasIssue(t, issues, "auth.magic_link.required", "no effect")
	})
}
