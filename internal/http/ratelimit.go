package http

import (
	"net"
	"net/http"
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

// clientAddr is the address of the caller. Behind a proxy it is the last X-Forwarded-For entry, which the nearest
// proxy added, as the entries before it can be written by the caller.
func clientAddr(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[len(parts)-1])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}
