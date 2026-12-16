package retro

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	retroA = "11111111-1111-1111-1111-111111111111"
	retroB = "22222222-2222-2222-2222-222222222222"
	itemA  = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	itemB  = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	groupA = "cccccccc-cccc-cccc-cccc-cccccccccccc"
)

type moveStub struct {
	RetroDataSvc
	moved []string
}

func (s *moveStub) GroupRetroItem(_ string, itemID string, groupID string) (thunderdome.RetroGroupMove, error) {
	s.moved = append(s.moved, itemID)
	return thunderdome.RetroGroupMove{Item: thunderdome.RetroItem{ID: itemID, GroupID: groupID}}, nil
}

func (s *moveStub) GroupNameChange(_ string, groupID string, name string) (thunderdome.RetroGroup, error) {
	return thunderdome.RetroGroup{ID: groupID, Name: name}, nil
}

func TestClaimEvents(t *testing.T) {
	ctx := context.Background()
	itemValue := `{"itemId":"` + itemA + `"}`
	groupValue := `{"groupId":"` + groupA + `"}`

	t.Run("starting a drag tells everyone who is dragging", func(t *testing.T) {
		s := &Service{claims: wshub.NewClaimer(wshub.NewClaims(), retroLocked, retroLockedKinds)}

		_, msg, err, _ := s.ItemDragStart(ctx, retroA, "alice", itemValue)

		require.NoError(t, err)
		assert.JSONEq(t, `{"type":"item_drag_started","value":"{\"itemId\":\"`+itemA+`\"}","userId":"alice"}`, string(msg))
	})

	t.Run("a second user can't start dragging the same card", func(t *testing.T) {
		s := &Service{claims: wshub.NewClaimer(wshub.NewClaims(), retroLocked, retroLockedKinds)}
		_, _, err, _ := s.ItemDragStart(ctx, retroA, "alice", itemValue)
		require.NoError(t, err)

		_, msg, err, _ := s.ItemDragStart(ctx, retroA, "bob", itemValue)

		assert.ErrorIs(t, err, thunderdome.ErrRetroItemLocked)
		assert.Nil(t, msg)
	})

	t.Run("ending a drag tells everyone only when the user held it", func(t *testing.T) {
		s := &Service{claims: wshub.NewClaimer(wshub.NewClaims(), retroLocked, retroLockedKinds)}
		_, _, _, _ = s.ItemDragStart(ctx, retroA, "alice", itemValue)

		_, msg, err, _ := s.ItemDragEnd(ctx, retroA, "bob", itemValue)
		require.NoError(t, err)
		assert.Nil(t, msg, "bob held nothing")

		_, msg, err, _ = s.ItemDragEnd(ctx, retroA, "alice", itemValue)
		require.NoError(t, err)
		assert.Contains(t, string(msg), "item_drag_ended")

		_, msg, err, _ = s.ItemDragEnd(ctx, retroA, "alice", itemValue)
		require.NoError(t, err)
		assert.Nil(t, msg, "already released")
	})

	t.Run("moving a card someone else is dragging is refused", func(t *testing.T) {
		stub := &moveStub{}
		s := &Service{claims: wshub.NewClaimer(wshub.NewClaims(), retroLocked, retroLockedKinds), RetroService: stub}
		_, _, _, _ = s.ItemDragStart(ctx, retroA, "alice", itemValue)

		_, msg, err, _ := s.GroupItem(ctx, retroA, "bob", `{"itemId":"`+itemA+`","groupId":"`+groupA+`"}`)

		assert.ErrorIs(t, err, thunderdome.ErrRetroItemLocked)
		assert.Nil(t, msg)
		assert.Empty(t, stub.moved)
	})

	t.Run("dropping a card releases the claim", func(t *testing.T) {
		stub := &moveStub{}
		s := &Service{claims: wshub.NewClaimer(wshub.NewClaims(), retroLocked, retroLockedKinds), RetroService: stub}
		_, _, _, _ = s.ItemDragStart(ctx, retroA, "alice", itemValue)

		_, _, err, _ := s.GroupItem(ctx, retroA, "alice", `{"itemId":"`+itemA+`","groupId":"`+groupA+`"}`)
		require.NoError(t, err)

		_, _, err, _ = s.ItemDragStart(ctx, retroA, "bob", itemValue)
		assert.NoError(t, err)
	})

	t.Run("a card nobody is dragging moves as before", func(t *testing.T) {
		stub := &moveStub{}
		s := &Service{claims: wshub.NewClaimer(wshub.NewClaims(), retroLocked, retroLockedKinds), RetroService: stub}

		_, msg, err, _ := s.GroupItem(ctx, retroA, "bob", `{"itemId":"`+itemA+`","groupId":"`+groupA+`"}`)

		require.NoError(t, err)
		assert.Contains(t, string(msg), "item_moved")
	})

	t.Run("renaming a group someone else is renaming is refused", func(t *testing.T) {
		s := &Service{claims: wshub.NewClaimer(wshub.NewClaims(), retroLocked, retroLockedKinds), RetroService: &moveStub{}}
		_, msg, err, _ := s.GroupEditStart(ctx, retroA, "alice", groupValue)
		require.NoError(t, err)
		assert.Contains(t, string(msg), "group_edit_started")

		_, msg, err, _ = s.GroupNameChange(ctx, retroA, "bob", `{"groupId":"`+groupA+`","name":"Mine"}`)
		assert.ErrorIs(t, err, thunderdome.ErrRetroGroupLocked)
		assert.Nil(t, msg)

		_, _, err, _ = s.GroupNameChange(ctx, retroA, "alice", `{"groupId":"`+groupA+`","name":"Hers"}`)
		assert.NoError(t, err)
		_, _, err, _ = s.GroupEditStart(ctx, retroA, "bob", groupValue)
		assert.NoError(t, err, "alice's save released it")
	})

	t.Run("ids must be ids", func(t *testing.T) {
		s := &Service{claims: wshub.NewClaimer(wshub.NewClaims(), retroLocked, retroLockedKinds)}

		for _, value := range []string{`{}`, `{"itemId":"not-a-uuid"}`, `{"itemId":""}`, `nope`} {
			_, msg, err, _ := s.ItemDragStart(ctx, retroA, "alice", value)
			assert.Error(t, err, value)
			assert.Nil(t, msg)
		}
	})
}

func (s *moveStub) GetRetroPhaseGuard(context.Context, string, string) (thunderdome.RetroPhaseGuard, error) {
	return thunderdome.RetroPhaseGuard{Phase: "group"}, nil
}
