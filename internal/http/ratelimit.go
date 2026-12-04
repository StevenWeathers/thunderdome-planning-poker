package http

import (
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// ipLimiter allows each client address so many requests in a window, kept in memory per instance. It bounds what a
// public endpoint that writes can be made to do, not to be a precise quota.
type ipLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string]*ipWindow
}

type ipWindow struct {
	start time.Time
	count int
}

func newIPLimiter(limit int, window time.Duration) *ipLimiter {
	return &ipLimiter{limit: limit, window: window, hits: make(map[string]*ipWindow)}
}

// allow counts a request from the address and reports whether it is within the limit
func (l *ipLimiter) allow(addr string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	// stale windows are dropped once there are many, so the map can't grow without bound
	if len(l.hits) > 10000 {
		for k, w := range l.hits {
			if now.Sub(w.start) > l.window {
				delete(l.hits, k)
			}
		}
	}

	w, ok := l.hits[addr]
	if !ok || now.Sub(w.start) > l.window {
		l.hits[addr] = &ipWindow{start: now, count: 1}
		return true
	}
	w.count++

	return w.count <= l.limit
}

// clientAddr is the address a per-address limit counts the caller under. X-Forwarded-For is only believed as far as
// trusted proxies wrote it: from the connection's peer, each trusted hop names the one before it, and the first
// address that isn't a trusted proxy is the client. Anything the client wrote further left is ignored. IPv6 clients
// are counted by their /64, as one is usually given a whole one.
func clientAddr(r *http.Request, trusted []netip.Prefix) string {
	addr, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	client := addr.Addr().Unmap()

	hops := make([]string, 0)
	for _, header := range r.Header.Values("X-Forwarded-For") {
		hops = append(hops, strings.Split(header, ",")...)
	}
	for i := len(hops) - 1; i >= 0 && isTrustedProxy(client, trusted); i-- {
		hop, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
		if err != nil {
			// a trusted proxy wouldn't write this, so the last address it did name is as far as is known
			break
		}
		client = hop.Unmap()
	}

	if client.Is6() {
		if prefix, err := client.Prefix(64); err == nil {
			return prefix.String()
		}
	}

	return client.String()
}

// isTrustedProxy reports whether the address is one of the proxies whose X-Forwarded-For entries are believed
func isTrustedProxy(addr netip.Addr, trusted []netip.Prefix) bool {
	for _, prefix := range trusted {
		if prefix.Contains(addr) {
			return true
		}
	}

	return false
}
