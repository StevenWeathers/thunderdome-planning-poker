package retro

import (
	"sync"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// claimTTL is how long a claim lasts without being renewed. Clients renew a claim every few seconds while they hold
// it, so one left behind by a closed tab or dropped connection frees itself.
const claimTTL = 10 * time.Second

const (
	claimItem  = "item"
	claimGroup = "group"
)

type claimKey struct {
	kind string
	id   string
}

type claim struct {
	userID  string
	expires time.Time
}

// claims tracks who is in the middle of moving a card or renaming a group, so two people don't do it at once.
// It lives in memory like the websocket rooms it belongs to, nothing about it is stored. Methods are safe to call on
// a nil *claims, which never refuses anything.
type claims struct {
	mu      sync.Mutex
	now     func() time.Time
	byRetro map[string]map[claimKey]claim
}

func newClaims() *claims {
	return &claims{now: time.Now, byRetro: make(map[string]map[claimKey]claim)}
}

// prune drops expired claims of the retro. The caller holds the lock.
func (c *claims) prune(retroID string) map[claimKey]claim {
	held := c.byRetro[retroID]
	now := c.now()
	for key, h := range held {
		if !h.expires.After(now) {
			delete(held, key)
		}
	}
	if len(held) == 0 {
		delete(c.byRetro, retroID)
		return nil
	}

	return held
}

// acquire claims the target for the user, or renews the claim they already hold
func (c *claims) acquire(retroID string, kind string, id string, userID string) error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	held := c.prune(retroID)
	key := claimKey{kind, id}
	if current, ok := held[key]; ok && current.userID != userID {
		return lockedError(kind)
	}
	if held == nil {
		held = make(map[claimKey]claim)
		c.byRetro[retroID] = held
	}
	held[key] = claim{userID: userID, expires: c.now().Add(claimTTL)}

	return nil
}

// check returns an error when someone other than the user holds the claim
func (c *claims) check(retroID string, kind string, id string, userID string) error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	if current, ok := c.prune(retroID)[claimKey{kind, id}]; ok && current.userID != userID {
		return lockedError(kind)
	}

	return nil
}

// release frees the claim if the user holds it, and reports whether it did
func (c *claims) release(retroID string, kind string, id string, userID string) bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	held := c.prune(retroID)
	key := claimKey{kind, id}
	if current, ok := held[key]; ok && current.userID == userID {
		delete(held, key)
		if len(held) == 0 {
			delete(c.byRetro, retroID)
		}
		return true
	}

	return false
}

// releaseUser frees everything the user holds in the retro
func (c *claims) releaseUser(retroID string, userID string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	held := c.prune(retroID)
	for key, h := range held {
		if h.userID == userID {
			delete(held, key)
		}
	}
	if len(held) == 0 {
		delete(c.byRetro, retroID)
	}
}

func lockedError(kind string) error {
	if kind == claimGroup {
		return thunderdome.ErrRetroGroupLocked
	}

	return thunderdome.ErrRetroItemLocked
}
