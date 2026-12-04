package config

import (
	"net/netip"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

func TestTrustedProxiesDefault(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	c := InitConfig(otelzap.New(zap.NewNop()))
	prefixes, err := c.TrustedProxyPrefixes()
	require.NoError(t, err)

	trusted := func(addr string) bool {
		for _, p := range prefixes {
			if p.Contains(netip.MustParseAddr(addr)) {
				return true
			}
		}
		return false
	}
	for _, addr := range []string{"127.0.0.1", "10.1.2.3", "172.18.0.2", "192.168.1.1", "::1", "fd12::1"} {
		assert.True(t, trusted(addr), addr)
	}
	for _, addr := range []string{"203.0.113.9", "8.8.8.8", "2001:db8::1"} {
		assert.False(t, trusted(addr), addr)
	}
}

func TestTrustedProxyPrefixes(t *testing.T) {
	tests := []struct {
		name    string
		entries []string
		want    []string
		wantErr bool
	}{
		{name: "none", entries: []string{}, want: []string{}},
		{name: "ranges and addresses", entries: []string{"10.0.0.0/8", " 198.51.100.7 ", "2001:db8::/32", ""},
			want: []string{"10.0.0.0/8", "198.51.100.7/32", "2001:db8::/32"}},
		{name: "a range is masked", entries: []string{"10.1.2.3/8"}, want: []string{"10.0.0.0/8"}},
		{name: "invalid entries are named and skipped", entries: []string{"10.0.0.0/8", "proxy.example.com"},
			want: []string{"10.0.0.0/8"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Config{Http: Http{TrustedProxies: tt.entries}}
			prefixes, err := c.TrustedProxyPrefixes()

			got := make([]string, 0, len(prefixes))
			for _, p := range prefixes {
				got = append(got, p.String())
			}
			assert.Equal(t, tt.want, got)
			if tt.wantErr {
				assert.ErrorContains(t, err, "proxy.example.com")
				assert.Contains(t, c.Validate(), ValidationIssue{Key: "http.trusted_proxies", Message: err.Error()})
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
