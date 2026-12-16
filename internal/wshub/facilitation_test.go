package wshub

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newFacilitation(keep map[string][]string) Facilitation {
	return Facilitation{
		Event: "facilitators_updated", WrongCode: errors.New("WRONG_CODE"),
		Add: func(roomID string, userID string) (any, error) {
			if userID == "nobody" {
				return nil, errors.New("NO_USER")
			}
			keep[roomID] = append(keep[roomID], userID)

			return keep[roomID], nil
		},
		Remove: func(roomID string, userID string) (any, error) {
			var rest []string
			for _, id := range keep[roomID] {
				if id != userID {
					rest = append(rest, id)
				}
			}
			keep[roomID] = rest

			return rest, nil
		},
		Code: func(string) (string, error) { return "secret", nil },
	}
}

func TestFacilitation(t *testing.T) {
	ctx := context.Background()

	t.Run("promoting and demoting tell the room who the facilitators are", func(t *testing.T) {
		keep := map[string][]string{}
		f := newFacilitation(keep)

		_, msg, err, _ := f.Promote(ctx, "room", "ann", `{"userId":"bob"}`)
		require.NoError(t, err)
		assert.Contains(t, string(msg), `"type":"facilitators_updated"`)
		assert.Contains(t, string(msg), `bob`)

		_, msg, err, _ = f.Demote(ctx, "room", "ann", `{"userId":"bob"}`)
		require.NoError(t, err)
		assert.Contains(t, string(msg), `"type":"facilitators_updated"`)
		assert.Empty(t, keep["room"])
	})

	t.Run("a game can name the user its own way", func(t *testing.T) {
		keep := map[string][]string{}
		f := newFacilitation(keep)
		f.Target = func(value string) (string, error) { return value, nil }

		_, _, err, _ := f.Promote(ctx, "room", "ann", "bob")
		require.NoError(t, err)
		assert.Equal(t, []string{"bob"}, keep["room"])
	})

	t.Run("bad values and refused changes are errors, nothing is told", func(t *testing.T) {
		f := newFacilitation(map[string][]string{})

		_, msg, err, _ := f.Promote(ctx, "room", "ann", `not json`)
		assert.Error(t, err)
		assert.Nil(t, msg)
		_, msg, err, _ = f.Promote(ctx, "room", "ann", `{"userId":"nobody"}`)
		assert.EqualError(t, err, "NO_USER")
		assert.Nil(t, msg)
	})

	t.Run("the facilitator code makes the sender a facilitator, and no other does", func(t *testing.T) {
		keep := map[string][]string{}
		f := newFacilitation(keep)

		_, msg, err, _ := f.PromoteSelf(ctx, "room", "cat", "secret")
		require.NoError(t, err)
		assert.NotNil(t, msg)
		assert.Equal(t, []string{"cat"}, keep["room"])

		_, msg, err, _ = f.PromoteSelf(ctx, "room", "dan", "guess")
		assert.EqualError(t, err, "WRONG_CODE")
		assert.Nil(t, msg)
		assert.Equal(t, []string{"cat"}, keep["room"])
	})
}

func TestFacilitatorOnlyEvents(t *testing.T) {
	handled := 0
	hub := NewHub(nil, RoomType{
		Events: map[string]Handler{
			"end": func(context.Context, string, string, string) (any, []byte, error, bool) {
				handled++
				return nil, nil, nil, false
			},
			"vote": func(context.Context, string, string, string) (any, []byte, error, bool) {
				handled++
				return nil, nil, nil, false
			},
		},
		FacilitatorOnly: map[string]struct{}{"end": {}},
		ConfirmFacilitator: func(_ string, userID string) error {
			if userID != "ann" {
				return errors.New("REQUIRES_FACILITATOR")
			}

			return nil
		},
	})
	go hub.Run()
	ctx := context.Background()

	_, err := hub.ProcessAPIEventHandler(ctx, "bob", "room", "end", "")
	assert.EqualError(t, err, "REQUIRES_FACILITATOR")
	assert.Zero(t, handled)

	_, err = hub.ProcessAPIEventHandler(ctx, "ann", "room", "end", "")
	assert.NoError(t, err)
	_, err = hub.ProcessAPIEventHandler(ctx, "bob", "room", "vote", "")
	assert.NoError(t, err, "anyone may send the events that are not facilitator only")
	assert.Equal(t, 2, handled)
}
