package wshub

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClaimer(t *testing.T) {
	errLocked, errGroup := errors.New("LOCKED"), errors.New("GROUP_LOCKED")
	newClaimer := func() *Claimer {
		return NewClaimer(NewClaims(), errLocked, map[string]error{"group": errGroup})
	}

	t.Run("a refused claim is the game's own error, by kind", func(t *testing.T) {
		c := newClaimer()
		assert.NoError(t, c.Claim("room", "item", "a", "ann"))
		assert.NoError(t, c.Claim("room", "item", "a", "ann"), "the holder renews")
		assert.ErrorIs(t, c.Claim("room", "item", "a", "bob"), errLocked)
		assert.ErrorIs(t, c.Check("room", "item", "a", "bob"), errLocked)
		assert.NoError(t, c.Check("room", "item", "a", "ann"))

		assert.NoError(t, c.Claim("room", "group", "a", "ann"))
		assert.ErrorIs(t, c.Claim("room", "group", "a", "bob"), errGroup)
	})

	t.Run("kinds, rooms and unnamed things are kept apart", func(t *testing.T) {
		c := newClaimer()
		assert.NoError(t, c.Claim("room", "item", "a", "ann"))
		assert.NoError(t, c.Claim("room", "group", "a", "bob"))
		assert.NoError(t, c.Claim("room", "", "a", "bob"))
		assert.NoError(t, c.Claim("other", "item", "a", "bob"))
	})

	t.Run("only the holder releases", func(t *testing.T) {
		c := newClaimer()
		assert.NoError(t, c.Claim("room", "item", "a", "ann"))
		assert.False(t, c.Release("room", "item", "a", "bob"))
		assert.True(t, c.Release("room", "item", "a", "ann"))
		assert.NoError(t, c.Claim("room", "item", "a", "bob"))
	})

	t.Run("other errors pass through", func(t *testing.T) {
		boom := errors.New("boom")
		c := NewClaimer(failing{boom}, errLocked, nil)
		assert.ErrorIs(t, c.Claim("room", "", "a", "ann"), boom)
	})
}

type failing struct{ err error }

func (f failing) Claim(string, string, string) error  { return f.err }
func (f failing) Check(string, string, string) error  { return f.err }
func (f failing) Release(string, string, string) bool { return false }
func (f failing) ReleaseUser(string, string)          {}
