package config

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

func TestEmailVerificationDefaults(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	c := InitConfig(otelzap.New(zap.NewNop()))

	assert.False(t, c.Auth.EmailVerification.Required, "an upgrade must not change who can sign in")
	assert.False(t, c.EmailVerificationRequired())
}

func TestEmailVerificationFromEnvironment(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	t.Setenv("AUTH_EMAIL_VERIFICATION_REQUIRED", "true")

	c := InitConfig(otelzap.New(zap.NewNop()))

	assert.True(t, c.Auth.EmailVerification.Required)
}

func TestConfigEmailVerificationRequired(t *testing.T) {
	required := AuthEmailVerification{Required: true}
	links := AuthMagicLink{Enabled: true, Required: true}

	tests := []struct {
		name string
		auth Auth
		smtp bool
		want bool
	}{
		{name: "normal auth", auth: Auth{Method: "normal", EmailVerification: required}, smtp: true, want: true},
		{name: "not asked for", auth: Auth{Method: "normal"}, smtp: true},
		{name: "ldap vouches for emails", auth: Auth{Method: "ldap", EmailVerification: required}, smtp: true},
		{name: "header vouches for emails", auth: Auth{Method: "header", EmailVerification: required}, smtp: true},
		{name: "oidc vouches for emails", auth: Auth{Method: "oidc", EmailVerification: required}, smtp: true},
		{name: "links are required, which verify", auth: Auth{Method: "normal", EmailVerification: required, MagicLink: links},
			smtp: true},
		{name: "links are only offered", auth: Auth{Method: "normal", EmailVerification: required,
			MagicLink: AuthMagicLink{Enabled: true}}, smtp: true, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, magicLinkConfig(tt.auth, tt.smtp).EmailVerificationRequired())
		})
	}
}

func TestConfigCheckStartupEmailVerification(t *testing.T) {
	required := AuthEmailVerification{Required: true}

	tests := []struct {
		name    string
		auth    Auth
		smtp    bool
		wantErr string
	}{
		{name: "normal auth with smtp", auth: Auth{Method: "normal", EmailVerification: required}, smtp: true},
		{name: "default method with smtp", auth: Auth{EmailVerification: required}, smtp: true},
		{name: "not asked for needs no smtp", auth: Auth{Method: "normal"}},
		{name: "nobody could verify without smtp", auth: Auth{Method: "normal", EmailVerification: required},
			wantErr: "smtp.enabled"},
		{name: "ldap", auth: Auth{Method: "ldap", EmailVerification: required}, smtp: true,
			wantErr: "auth.email_verification.required"},
		{name: "header", auth: Auth{Method: "header", EmailVerification: required}, smtp: true,
			wantErr: "auth.email_verification.required"},
		{name: "oidc", auth: Auth{Method: "oidc", EmailVerification: required}, smtp: true,
			wantErr: "auth.email_verification.required"},
		{name: "method is not case sensitive", auth: Auth{Method: " LDAP ", EmailVerification: required}, smtp: true,
			wantErr: "auth.email_verification.required"},
		{name: "unused when not asked for, whatever the method", auth: Auth{Method: "ldap"}, smtp: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := magicLinkConfig(tt.auth, tt.smtp).CheckStartup()

			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestConfigValidateEmailVerification(t *testing.T) {
	required := AuthEmailVerification{Required: true}

	t.Run("normal auth with smtp", func(t *testing.T) {
		auth := Auth{Method: "normal", EmailVerification: required}

		assert.Empty(t, magicLinkConfig(auth, true).Validate())
	})

	t.Run("unsupported method without smtp", func(t *testing.T) {
		issues := magicLinkConfig(Auth{Method: "ldap", EmailVerification: required}, false).Validate()

		assertHasIssue(t, issues, "auth.email_verification.required", "auth.method=normal")
		assertHasIssue(t, issues, "smtp.enabled", "auth.email_verification.required=true")
	})

	t.Run("required links make it unnecessary", func(t *testing.T) {
		auth := Auth{Method: "normal", EmailVerification: required,
			MagicLink: AuthMagicLink{Enabled: true, Required: true}}

		issues := magicLinkConfig(auth, true).Validate()

		assertHasIssue(t, issues, "auth.email_verification.required", "no effect")
	})
}
