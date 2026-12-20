package ratelimit

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestIPLimiter(t *testing.T) {
	l := New(2, time.Minute)
	now := time.Now()

	assert.True(t, l.Allow("1.1.1.1", now))
	assert.True(t, l.Allow("1.1.1.1", now))
	assert.False(t, l.Allow("1.1.1.1", now), "over the limit")
	assert.True(t, l.Allow("2.2.2.2", now), "another address")
	assert.True(t, l.Allow("1.1.1.1", now.Add(2*time.Minute)), "a new window")
}

func TestClientAddr(t *testing.T) {
	private := []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("fc00::/7"),
	}
	cdn := append([]netip.Prefix{netip.MustParsePrefix("198.51.100.0/24")}, private...)

	tests := []struct {
		name    string
		remote  string
		xff     []string
		trusted []netip.Prefix
		want    string
	}{
		{name: "no proxy", remote: "203.0.113.9:5555", trusted: private, want: "203.0.113.9"},
		{name: "a client can't name itself without a proxy", remote: "203.0.113.9:5555", xff: []string{"6.6.6.6"},
			trusted: private, want: "203.0.113.9"},
		{name: "nothing trusted", remote: "10.0.0.1:5555", xff: []string{"203.0.113.9"}, want: "10.0.0.1"},
		{name: "one trusted proxy", remote: "10.0.0.1:5555", xff: []string{"203.0.113.9"}, trusted: private,
			want: "203.0.113.9"},
		{name: "entries the client wrote are ignored", remote: "10.0.0.1:5555", xff: []string{"6.6.6.6, 203.0.113.9"},
			trusted: private, want: "203.0.113.9"},
		{name: "an untrusted CDN is the client", remote: "10.0.0.1:5555", xff: []string{"203.0.113.9, 198.51.100.7"},
			trusted: private, want: "198.51.100.7"},
		{name: "a trusted CDN names the client", remote: "10.0.0.1:5555",
			xff: []string{"6.6.6.6, 203.0.113.9", "198.51.100.7"}, trusted: cdn, want: "203.0.113.9"},
		{name: "a client on the private network", remote: "10.0.0.1:5555", xff: []string{"10.0.0.8"}, trusted: private,
			want: "10.0.0.8"},
		{name: "a malformed entry stops at the last trusted hop", remote: "10.0.0.1:5555",
			xff: []string{"203.0.113.9, nonsense"}, trusted: private, want: "10.0.0.1"},
		{name: "IPv6 is counted by its /64", remote: "[2001:db8:1:2:aaaa::1]:5555", trusted: private,
			want: "2001:db8:1:2::/64"},
		{name: "IPv6 behind a proxy", remote: "[fd00::1]:5555", xff: []string{"2001:db8:1:2:bbbb::9"}, trusted: private,
			want: "2001:db8:1:2::/64"},
		{name: "IPv4 mapped into IPv6", remote: "[::ffff:203.0.113.9]:5555", want: "203.0.113.9"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = tt.remote
			for _, value := range tt.xff {
				r.Header.Add("X-Forwarded-For", value)
			}

			assert.Equal(t, tt.want, ClientAddr(r, tt.trusted))
		})
	}
}

func TestIPLimiterSweepAndCap(t *testing.T) {
	now := time.Now()

	t.Run("stale clients are dropped, not on every request", func(t *testing.T) {
		l := New(1, time.Minute)
		l.Allow("old", now)
		l.Allow("trigger", now)
		assert.Len(t, l.hits, 2)

		// within the window of the last sweep nothing is scanned, even if an entry is stale by then
		l.nextSweep = now.Add(10 * time.Minute)
		l.Allow("later", now.Add(2*time.Minute))
		assert.Contains(t, l.hits, "old")

		l.nextSweep = now
		l.Allow("later", now.Add(2*time.Minute))
		assert.NotContains(t, l.hits, "old")
		assert.NotContains(t, l.hits, "trigger")
	})

	t.Run("memory is bounded, so a flood of new addresses is let through untracked", func(t *testing.T) {
		l := New(1, time.Hour)
		for i := range MaxTrackedClients {
			l.hits[fmt.Sprint(i)] = &ipWindow{start: now, count: 1}
		}
		l.nextSweep = now.Add(time.Hour)

		assert.True(t, l.Allow("new-1", now))
		assert.True(t, l.Allow("new-1", now))
		assert.Len(t, l.hits, MaxTrackedClients)
		assert.False(t, l.Allow("5", now), "tracked clients are still limited")
	})

	t.Run("reset forgets a client", func(t *testing.T) {
		l := New(1, time.Hour)
		l.Allow("a", now)
		assert.False(t, l.Allow("a", now))

		l.Reset("a")
		assert.True(t, l.Allow("a", now))
	})
}
