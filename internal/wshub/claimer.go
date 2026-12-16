package wshub

import "errors"

// Claimer is how a game claims things in its rooms: it names what is claimed by kind and id, and gives a refused claim
// the game's own error, which is what clients are told. A user's claims are released once their last connection to the
// room closes, by the hub that made it.
type Claimer struct {
	store  ClaimStore
	locked error
	kinds  map[string]error
}

// NewClaimer makes a claimer over a store. A refused claim is given the locked error, or the one of its kind when the
// kind has its own. Things of a kind are kept apart from those of other kinds, and from those claimed without one.
func NewClaimer(store ClaimStore, locked error, kinds map[string]error) *Claimer {
	return &Claimer{store: store, locked: locked, kinds: kinds}
}

// Claimer makes a claimer over the claims of the hub's rooms
func (h *Hub) Claimer(locked error, kinds map[string]error) *Claimer {
	return NewClaimer(h.claims, locked, kinds)
}

func claimKey(kind string, id string) string {
	if kind == "" {
		return id
	}

	return kind + ":" + id
}

func (c *Claimer) refused(kind string, err error) error {
	if !errors.Is(err, ErrClaimed) {
		return err
	}
	if locked, ok := c.kinds[kind]; ok {
		return locked
	}

	return c.locked
}

// Claim claims the thing for the user, or renews the claim they already hold
func (c *Claimer) Claim(roomID string, kind string, id string, userID string) error {
	return c.refused(kind, c.store.Claim(roomID, claimKey(kind, id), userID))
}

// Check returns the locked error when someone other than the user holds the thing
func (c *Claimer) Check(roomID string, kind string, id string, userID string) error {
	return c.refused(kind, c.store.Check(roomID, claimKey(kind, id), userID))
}

// Release frees the thing if the user holds it, and reports whether it did
func (c *Claimer) Release(roomID string, kind string, id string, userID string) bool {
	return c.store.Release(roomID, claimKey(kind, id), userID)
}
