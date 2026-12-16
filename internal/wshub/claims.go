package wshub

import (
	"errors"
	"sync"
	"time"
)

// ClaimTTL is how long a claim lasts without being renewed. Clients renew a claim every few seconds while they hold
// it, so one left behind by a closed tab or dropped connection frees itself.
const ClaimTTL = 10 * time.Second

// ClaimStore keeps the claims of a hub's rooms. Claims is the in-process one; nodes sharing a bus need one they share.
// Calls may block on I/O, so the hub never makes one from its own goroutine for a store that isn't in process.
type ClaimStore interface {
	// Claim claims the key for the user, or renews their claim, and returns ErrClaimed when someone else holds it
	Claim(roomID string, key string, userID string) error
	// Check returns ErrClaimed when someone other than the user holds the key
	Check(roomID string, key string, userID string) error
	// Release frees the claim if the user holds it, and reports whether it did
	Release(roomID string, key string, userID string) bool
	// ReleaseUser frees everything the user holds in the room
	ReleaseUser(roomID string, userID string)
}

// ErrClaimed is returned when someone else holds the claim. Games map it to their own client facing code.
var ErrClaimed = errors.New("CLAIMED")

type claim struct {
	userID  string
	expires time.Time
}

// Claims tracks who is in the middle of changing something in a room, such as dragging a card or renaming a group, so
// two people don't change it at once. A key names the thing claimed and is only compared within its room. Claims live
// in memory like the rooms they belong to, nothing about them is stored. It is only right for a single node. It is only right for a single node.
type Claims struct {
	mu     sync.Mutex
	now    func() time.Time
	byRoom map[string]map[string]claim
}

// NewClaims creates an empty set of claims
func NewClaims() *Claims {
	return &Claims{now: time.Now, byRoom: make(map[string]map[string]claim)}
}

// prune drops expired claims of the room. The caller holds the lock.
func (c *Claims) prune(roomID string) map[string]claim {
	held := c.byRoom[roomID]
	now := c.now()
	for key, h := range held {
		if !h.expires.After(now) {
			delete(held, key)
		}
	}
	if len(held) == 0 {
		delete(c.byRoom, roomID)
		return nil
	}

	return held
}

// Claim claims the key for the user, or renews the claim they already hold. It returns ErrClaimed when someone else
// holds it.
func (c *Claims) Claim(roomID string, key string, userID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	held := c.prune(roomID)
	if current, ok := held[key]; ok && current.userID != userID {
		return ErrClaimed
	}
	if held == nil {
		held = make(map[string]claim)
		c.byRoom[roomID] = held
	}
	held[key] = claim{userID: userID, expires: c.now().Add(ClaimTTL)}

	return nil
}

// Check returns ErrClaimed when someone other than the user holds the key
func (c *Claims) Check(roomID string, key string, userID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if current, ok := c.prune(roomID)[key]; ok && current.userID != userID {
		return ErrClaimed
	}

	return nil
}

// Release frees the claim if the user holds it, and reports whether it did
func (c *Claims) Release(roomID string, key string, userID string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	held := c.prune(roomID)
	if current, ok := held[key]; ok && current.userID == userID {
		delete(held, key)
		if len(held) == 0 {
			delete(c.byRoom, roomID)
		}
		return true
	}

	return false
}

// ReleaseUser frees everything the user holds in the room
func (c *Claims) ReleaseUser(roomID string, userID string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	held := c.prune(roomID)
	for key, h := range held {
		if h.userID == userID {
			delete(held, key)
		}
	}
	if len(held) == 0 {
		delete(c.byRoom, roomID)
	}
}

func newClaimStore(config Config) ClaimStore {
	if config.Claims != nil {
		return config.Claims
	}
	if config.Cluster != nil && config.Cluster.Claims != nil {
		return config.Cluster.Claims(config.Namespace)
	}

	return NewClaims()
}

// releaseClaims frees what the user holds once their last connection anywhere has closed. A store that isn't in
// process may be slow, so it is called off the hub's goroutine.
func (h *Hub) releaseClaims(roomID string, userID string) {
	if _, local := h.claims.(*Claims); local {
		h.claims.ReleaseUser(roomID, userID)
		return
	}
	go h.claims.ReleaseUser(roomID, userID)
}
