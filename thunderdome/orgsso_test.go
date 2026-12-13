package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeOrgSSODomain(t *testing.T) {
	tests := []struct {
		domain string
		want   string
		err    error
	}{
		{"example.com", "example.com", nil},
		{" Example.COM. ", "example.com", nil},
		{"mail.corp-1.example.co.uk", "mail.corp-1.example.co.uk", nil},
		{"xn--bcher-kva.example", "xn--bcher-kva.example", nil},
		{"", "", ErrOrgSSODomainInvalid},
		{"localhost", "", ErrOrgSSODomainInvalid},
		{"192.168.1.1", "", ErrOrgSSODomainInvalid},
		{"1.2.3.4.5", "", ErrOrgSSODomainInvalid},
		{"::1", "", ErrOrgSSODomainInvalid},
		{"exa mple.com", "", ErrOrgSSODomainInvalid},
		{"bücher.example", "", ErrOrgSSODomainInvalid},
		{"-bad.example", "", ErrOrgSSODomainInvalid},
		{"bad-.example", "", ErrOrgSSODomainInvalid},
		{"double..example", "", ErrOrgSSODomainInvalid},
		{"under_score.example", "", ErrOrgSSODomainInvalid},
		{"*.example.com", "", ErrOrgSSODomainInvalid},
		{"user@example.com", "", ErrOrgSSODomainInvalid},
		{strings.Repeat("a", 64) + ".example", "", ErrOrgSSODomainInvalid},
		{strings.Repeat("a.", 127) + "com", "", ErrOrgSSODomainInvalid},
		{"gmail.com", "", ErrOrgSSODomainPublic},
		{"OUTLOOK.com", "", ErrOrgSSODomainPublic},
	}
	for _, tt := range tests {
		t.Run(tt.domain, func(t *testing.T) {
			got, err := NormalizeOrgSSODomain(tt.domain)
			if tt.err != nil {
				assert.ErrorIs(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestEmailDomain(t *testing.T) {
	tests := map[string]string{
		"person@Example.COM":     "example.com",
		"person@example.com.":    "example.com",
		"\"a@b\"@example.com":    "example.com",
		"person":                 "",
		"person@":                "",
		"person@sub.example.com": "sub.example.com",
	}
	for email, want := range tests {
		t.Run(email, func(t *testing.T) {
			assert.Equal(t, want, EmailDomain(email))
		})
	}
}

func TestOrgSSOIdentityProvider(t *testing.T) {
	assert.Equal(t, "org:abc", OrgSSOIdentityProvider("abc"))
}
