package projectlive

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

// claims tracks who is in the middle of dragging a work item, so two people don't move the same one at once.
// It lives in memory like the websocket rooms it belongs to, nothing about it is stored.
type claims struct {
	mu        sync.Mutex
	now       func() time.Time
	byProject map[string]map[string]claim
}

func newClaims() *claims {
	return &claims{now: time.Now, byProject: make(map[string]map[string]claim)}
}

// prune drops expired claims of the project. The caller holds the lock.
func (c *claims) prune(projectID string) map[string]claim {
	held := c.byProject[projectID]
	now := c.now()
	for id, h := range held {
		if !h.expires.After(now) {
			delete(held, id)
		}
	}
	if len(held) == 0 {
		delete(c.byProject, projectID)
		return nil
	}

	return held
}

// acquire claims the item for the user, or renews the claim they already hold
func (c *claims) acquire(projectID string, itemID string, userID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	held := c.prune(projectID)
	if current, ok := held[itemID]; ok && current.userID != userID {
		return thunderdome.ErrItemLocked
	}
	if held == nil {
		held = make(map[string]claim)
		c.byProject[projectID] = held
	}
	held[itemID] = claim{userID: userID, expires: c.now().Add(claimTTL)}

	return nil
}

// check returns an error when someone other than the user holds the item
func (c *claims) check(projectID string, itemID string, userID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if current, ok := c.prune(projectID)[itemID]; ok && current.userID != userID {
		return thunderdome.ErrItemLocked
	}

	return nil
}

// release frees the claim if the user holds it, and reports whether it did
func (c *claims) release(projectID string, itemID string, userID string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	held := c.prune(projectID)
	if current, ok := held[itemID]; ok && current.userID == userID {
		delete(held, itemID)
		if len(held) == 0 {
			delete(c.byProject, projectID)
		}
		return true
	}

	return false
}

// releaseUser frees everything the user holds in the project
func (c *claims) releaseUser(projectID string, userID string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	held := c.prune(projectID)
	for id, h := range held {
		if h.userID == userID {
			delete(held, id)
		}
	}
	if len(held) == 0 {
		delete(c.byProject, projectID)
	}
}
