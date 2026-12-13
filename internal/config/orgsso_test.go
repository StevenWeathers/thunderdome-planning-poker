package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOrgSSOUnavailableReasons(t *testing.T) {
	available := func() Config {
		c := Config{}
		c.Auth.OrgSSO.Enabled = true
		c.Auth.Method = defaultAuthMethod
		c.Config.OrganizationsEnabled = true
		c.Config.AesHashkey = "a-real-instance-key"
		return c
	}

	tests := []struct {
		name    string
		mutate  func(c *Config)
		reasons []string
	}{
		{"available", func(c *Config) {}, []string{}},
		{"switched off", func(c *Config) { c.Auth.OrgSSO.Enabled = false }, []string{"disabled"}},
		{"other auth method", func(c *Config) { c.Auth.Method = "ldap" }, []string{"auth_method"}},
		{"organizations off", func(c *Config) { c.Config.OrganizationsEnabled = false }, []string{"organizations"}},
		{"default key", func(c *Config) { c.Config.AesHashkey = defaultConfigAESHashkey }, []string{"aes_key"}},
		{"empty key", func(c *Config) { c.Config.AesHashkey = "" }, []string{"aes_key"}},
		{"several", func(c *Config) {
			c.Auth.OrgSSO.Enabled = false
			c.Config.OrganizationsEnabled = false
		}, []string{"disabled", "organizations"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := available()
			tt.mutate(&c)
			assert.Equal(t, tt.reasons, c.OrgSSOUnavailableReasons())
			assert.Equal(t, len(tt.reasons) == 0, c.OrgSSOEnabled())
		})
	}
}
