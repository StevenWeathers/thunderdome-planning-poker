package wshub

import (
	"errors"
	"sync"
	"time"
)

// claimTTL is how long a claim lasts without being renewed. Clients renew a claim every few seconds while they hold
// it, so one left behind by a closed tab or dropped connection frees itself.
const claimTTL = 10 * time.Second

// ErrClaimed is returned when someone else holds the claim. Games map it to their own client facing code.
var ErrClaimed = errors.New("CLAIMED")

type claim struct {
	userID  string
	expires time.Time
}

// Claims tracks who is in the middle of changing something in a room, such as dragging a card or renaming a group, so
// two people don't change it at once. A key names the thing claimed and is only compared within its room. Claims live
// in memory like the rooms they belong to, nothing about them is stored.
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
	held[key] = claim{userID: userID, expires: c.now().Add(claimTTL)}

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
