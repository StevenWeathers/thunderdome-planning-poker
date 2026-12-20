// Package ratelimit bounds how often a client may do something
package ratelimit

import (
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// MaxTrackedClients bounds the memory a limiter uses. Past it new clients are let through untracked, as limits
// here protect against bursts, and a flood from this many addresses is beyond what an in-memory limit can stop.
const MaxTrackedClients = 100000

// Limiter allows each client address so many requests in a window, kept in memory per instance. It bounds what a
// public endpoint that writes can be made to do, not to be a precise quota.
type Limiter struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	hits      map[string]*ipWindow
	nextSweep time.Time
}

type ipWindow struct {
	start time.Time
	count int
}

// New makes a limiter of so many requests a window
func New(limit int, window time.Duration) *Limiter {
	return &Limiter{limit: limit, window: window, hits: make(map[string]*ipWindow)}
}

// Allow counts a request from the address and reports whether it is within the limit
func (l *Limiter) Allow(addr string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	// stale windows are dropped at most once a window, so a busy limiter doesn't scan its map on every request
	if now.After(l.nextSweep) {
		for k, w := range l.hits {
			if now.Sub(w.start) > l.window {
				delete(l.hits, k)
			}
		}
		l.nextSweep = now.Add(l.window)
	}

	w, ok := l.hits[addr]
	if !ok || now.Sub(w.start) > l.window {
		if !ok && len(l.hits) >= MaxTrackedClients {
			return true
		}
		l.hits[addr] = &ipWindow{start: now, count: 1}
		return true
	}
	w.count++

	return w.count <= l.limit
}

// Reset forgets the address's requests, for when what the limit guards against has been ruled out, such as a
// password guess that was right
func (l *Limiter) Reset(addr string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	delete(l.hits, addr)
}

// ClientAddr is the address a per-address limit counts the caller under. X-Forwarded-For is only believed as far as
// trusted proxies wrote it: from the connection's peer, each trusted hop names the one before it, and the first
// address that isn't a trusted proxy is the client. Anything the client wrote further left is ignored. IPv6 clients
// are counted by their /64, as one is usually given a whole one.
func ClientAddr(r *http.Request, trusted []netip.Prefix) string {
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
