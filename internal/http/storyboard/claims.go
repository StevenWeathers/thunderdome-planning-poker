package storyboard

import (
	"sync"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// claimTTL is how long a claim lasts without being renewed. Clients renew a claim every few seconds while they hold
// it, so one left behind by a closed tab or dropped connection frees itself.
const claimTTL = 10 * time.Second

type claim struct {
	userID  string
	expires time.Time
}

// claims tracks who is in the middle of dragging a story, so two people don't move the same one at once.
// It lives in memory like the websocket rooms it belongs to, nothing about it is stored. Methods are safe to call on
// a nil *claims, which never refuses anything.
type claims struct {
	mu           sync.Mutex
	now          func() time.Time
	byStoryboard map[string]map[string]claim
}

func newClaims() *claims {
	return &claims{now: time.Now, byStoryboard: make(map[string]map[string]claim)}
}

// prune drops expired claims of the storyboard. The caller holds the lock.
func (c *claims) prune(storyboardID string) map[string]claim {
	held := c.byStoryboard[storyboardID]
	now := c.now()
	for id, h := range held {
		if !h.expires.After(now) {
			delete(held, id)
		}
	}
	if len(held) == 0 {
		delete(c.byStoryboard, storyboardID)
		return nil
	}

	return held
}

// acquire claims the story for the user, or renews the claim they already hold
func (c *claims) acquire(storyboardID string, storyID string, userID string) error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	held := c.prune(storyboardID)
	if current, ok := held[storyID]; ok && current.userID != userID {
		return thunderdome.ErrStoryboardStoryLocked
	}
	if held == nil {
		held = make(map[string]claim)
		c.byStoryboard[storyboardID] = held
	}
	held[storyID] = claim{userID: userID, expires: c.now().Add(claimTTL)}

	return nil
}

// check returns an error when someone other than the user holds the claim
func (c *claims) check(storyboardID string, storyID string, userID string) error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	if current, ok := c.prune(storyboardID)[storyID]; ok && current.userID != userID {
		return thunderdome.ErrStoryboardStoryLocked
	}

	return nil
}

// release frees the claim if the user holds it, and reports whether it did
func (c *claims) release(storyboardID string, storyID string, userID string) bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	held := c.prune(storyboardID)
	if current, ok := held[storyID]; ok && current.userID == userID {
		delete(held, storyID)
		if len(held) == 0 {
			delete(c.byStoryboard, storyboardID)
		}
		return true
	}

	return false
}

// releaseUser frees everything the user holds in the storyboard
func (c *claims) releaseUser(storyboardID string, userID string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	held := c.prune(storyboardID)
	for id, h := range held {
		if h.userID == userID {
			delete(held, id)
		}
	}
	if len(held) == 0 {
		delete(c.byStoryboard, storyboardID)
	}
}
