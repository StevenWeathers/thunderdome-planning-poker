package config

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

func TestPasskeyDefaults(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	c := InitConfig(otelzap.New(zap.NewNop()))

	assert.True(t, c.Auth.Passkey.Enabled)
	assert.Empty(t, c.Auth.Passkey.RPID)
	assert.Equal(t, "Thunderdome", c.Auth.Passkey.RPName)
	assert.Empty(t, c.Auth.Passkey.Origins)
}

func TestConfigPasskeyEnabled(t *testing.T) {
	tests := []struct {
		name string
		auth Auth
		want bool
	}{
		{name: "normal auth", auth: Auth{Method: "normal", Passkey: AuthPasskey{Enabled: true}}, want: true},
		{name: "turned off", auth: Auth{Method: "normal"}},
		{name: "sso", auth: Auth{Method: "oidc", Passkey: AuthPasskey{Enabled: true}}},
		{name: "ldap", auth: Auth{Method: "ldap", Passkey: AuthPasskey{Enabled: true}}},
		{name: "magic links required", auth: Auth{Method: "normal", MagicLink: AuthMagicLink{Enabled: true, Required: true}, Passkey: AuthPasskey{Enabled: true}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Config{Auth: tt.auth}.PasskeyEnabled())
		})
	}
}

func TestConfigPasskeyRelyingParty(t *testing.T) {
	secure := Config{Http: Http{Domain: "poker.example.com", SecureProtocol: true}}
	plain := Config{Http: Http{Domain: "localhost", Port: "8080"}}
	custom := Config{
		Http: Http{Domain: "poker.example.com", SecureProtocol: true},
		Auth: Auth{Passkey: AuthPasskey{RPID: "example.com", Origins: []string{"https://poker.example.com", "https://example.com"}}},
	}

	assert.Equal(t, "poker.example.com", secure.PasskeyRPID())
	assert.Equal(t, []string{"https://poker.example.com"}, secure.PasskeyOrigins())
	assert.Equal(t, []string{"http://localhost", "http://localhost:8080"}, plain.PasskeyOrigins())
	assert.Equal(t, "example.com", custom.PasskeyRPID())
	assert.Equal(t, []string{"https://poker.example.com", "https://example.com"}, custom.PasskeyOrigins())
}
