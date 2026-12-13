package httpx

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsPublic(t *testing.T) {
	tests := map[string]bool{
		"8.8.8.8":                true,
		"2606:4700:4700::1111":   true,
		"127.0.0.1":              false,
		"10.1.2.3":               false,
		"172.16.0.1":             false,
		"192.168.1.1":            false,
		"169.254.169.254":        false,
		"100.100.100.200":        false,
		"0.0.0.0":                false,
		"224.0.0.1":              false,
		"255.255.255.255":        false,
		"::1":                    false,
		"::":                     false,
		"fd00::1":                false,
		"fe80::1%eth0":           false,
		"::ffff:127.0.0.1":       false,
		"::ffff:169.254.169.254": false,
		"64:ff9b::a9fe:a9fe":     false,
		"2002:7f00:1::":          false,
	}

	for address, want := range tests {
		t.Run(address, func(t *testing.T) {
			assert.Equal(t, want, isPublic(netip.MustParseAddr(address)))
		})
	}
}

func TestPrivateAddresses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer server.Close()
	// a name that resolves to loopback is checked by the address, not the name
	byName := strings.Replace(server.URL, "127.0.0.1", "localhost", 1)

	for _, address := range []string{server.URL, byName} {
		res, err := New(Options{}).Get(address)
		require.NoError(t, err, "allowed unless blocking is on")
		require.NoError(t, res.Body.Close())

		_, err = New(Options{BlockPrivateAddresses: true}).Get(address)
		assert.ErrorIs(t, err, ErrAddressNotAllowed)
	}
}

func TestSameOriginOnly(t *testing.T) {
	tests := []struct {
		name    string
		from    string
		to      string
		allowed bool
	}{
		{name: "same origin", from: "https://jira.example.com/a", to: "https://jira.example.com/b", allowed: true},
		{name: "upgrade to https", from: "http://jira.example.com", to: "https://jira.example.com", allowed: true},
		{name: "upgrade with default ports", from: "http://jira.example.com:80", to: "https://jira.example.com:443", allowed: true},
		{name: "downgrade", from: "https://jira.example.com", to: "http://jira.example.com"},
		{name: "another host", from: "https://jira.example.com", to: "https://example.org"},
		{name: "a subdomain", from: "https://example.com", to: "https://evil.example.com"},
		{name: "another port", from: "https://jira.example.com", to: "https://jira.example.com:8443"},
		{name: "upgrade to another port", from: "http://jira.example.com", to: "https://jira.example.com:8443"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, err := url.Parse(tt.from)
			require.NoError(t, err)
			to, err := url.Parse(tt.to)
			require.NoError(t, err)

			err = sameOriginOnly(&http.Request{URL: to}, []*http.Request{{URL: from}})

			if tt.allowed {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, ErrRedirectNotAllowed)
			}
		})
	}
}

func TestResponseSizeLimit(t *testing.T) {
	for name, tt := range map[string]struct {
		size    int
		wantErr error
	}{
		"under":    {size: 9},
		"at":       {size: 10},
		"over":     {size: 11, wantErr: ErrResponseTooLarge},
		"far over": {size: 100_000, wantErr: ErrResponseTooLarge},
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(strings.Repeat("a", tt.size)))
			}))
			defer server.Close()

			res, err := New(Options{MaxResponseBytes: 10}).Get(server.URL)
			require.NoError(t, err)
			defer func() { _ = res.Body.Close() }()
			body, err := io.ReadAll(res.Body)

			assert.ErrorIs(t, err, tt.wantErr)
			assert.Len(t, body, min(tt.size, 10))
		})
	}
}

func TestTimeout(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-release }))
	defer server.Close()
	defer close(release)

	_, err := New(Options{Timeout: 50 * time.Millisecond}).Get(server.URL)

	assert.Error(t, err)
}

func TestAllowedPrefixes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer server.Close()

	allowed := []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}
	res, err := New(Options{BlockPrivateAddresses: true, AllowedPrefixes: allowed}).Get(server.URL)
	require.NoError(t, err, "a range the server admin allowed is reached")
	require.NoError(t, res.Body.Close())

	other := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	_, err = New(Options{BlockPrivateAddresses: true, AllowedPrefixes: other}).Get(server.URL)
	assert.ErrorIs(t, err, ErrAddressNotAllowed, "only the allowed ranges are")
}

func TestIsAllowed(t *testing.T) {
	everything := []netip.Prefix{netip.MustParsePrefix("0.0.0.0/0"), netip.MustParsePrefix("::/0")}
	tests := []struct {
		address string
		want    bool
	}{
		{"10.1.2.3", true},
		{"127.0.0.1", true},
		{"::ffff:10.1.2.3", true},
		// cloud metadata services answer on link local addresses, which can't be allowed
		{"169.254.169.254", false},
		{"fe80::1", false},
		{"0.0.0.0", false},
		{"::", false},
		{"224.0.0.1", false},
		{"ff02::1", false},
	}
	for _, tt := range tests {
		t.Run(tt.address, func(t *testing.T) {
			assert.Equal(t, tt.want, isAllowed(netip.MustParseAddr(tt.address), everything))
		})
	}
	assert.False(t, isAllowed(netip.MustParseAddr("10.1.2.3"), nil), "nothing is allowed by default")
}

func TestHTTPSOnly(t *testing.T) {
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer plain.Close()
	_, err := New(Options{HTTPSOnly: true}).Get(plain.URL)
	assert.ErrorIs(t, err, ErrSchemeNotAllowed)

	// a redirect from HTTPS down to HTTP is refused too
	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL, http.StatusFound)
	}))
	defer secure.Close()
	client := New(Options{HTTPSOnly: true, TLSConfig: secure.Client().Transport.(*http.Transport).TLSClientConfig})
	_, err = client.Get(secure.URL)
	assert.Error(t, err)
}

func TestMaxRedirects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hops := len(r.URL.Query().Get("h"))
		if hops < 4 {
			http.Redirect(w, r, "/?h="+strings.Repeat("x", hops+1), http.StatusFound)
		}
	}))
	defer server.Close()

	// four redirects before the answer
	tests := []struct {
		name string
		max  int
		ok   bool
	}{
		{"enough", 4, true},
		{"too few", 3, false},
		{"none", -1, false},
		{"default", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := New(Options{MaxRedirects: tt.max}).Get(server.URL + "/")
			if tt.ok {
				require.NoError(t, err)
				require.NoError(t, res.Body.Close())
				return
			}
			assert.ErrorIs(t, err, ErrRedirectNotAllowed)
		})
	}
}
