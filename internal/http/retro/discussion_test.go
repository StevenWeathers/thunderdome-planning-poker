package retro

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type discussionStub struct {
	RetroDataSvc
	focused    string
	discussed  map[string]bool
	err        error
	focusStart time.Time
}

func (s *discussionStub) RetroFocusGroup(_ context.Context, _ string, groupID string) (time.Time, error) {
	if s.err != nil {
		return time.Time{}, s.err
	}
	s.focused = groupID

	return s.focusStart, nil
}

func (s *discussionStub) RetroGroupDiscussed(_ context.Context, _ string, groupID string, discussed bool) error {
	if s.err != nil {
		return s.err
	}
	s.discussed = map[string]bool{groupID: discussed}

	return nil
}

func TestFocusGroup(t *testing.T) {
	start := time.Date(2027, 2, 5, 12, 0, 0, 0, time.UTC)

	t.Run("tells everyone which group and when its time started", func(t *testing.T) {
		stub := &discussionStub{focusStart: start}
		s := &Service{RetroService: stub}

		_, msg, err, _ := s.FocusGroup(context.Background(), "retro", "user", `{"groupId":"group-1"}`)

		require.NoError(t, err)
		assert.Equal(t, "group-1", stub.focused)
		var event wshub.SocketEvent
		require.NoError(t, json.Unmarshal(msg, &event))
		assert.Equal(t, "focus_updated", event.Type)
		var value struct {
			GroupID        string    `json:"groupId"`
			PhaseTimeStart time.Time `json:"phaseTimeStart"`
		}
		require.NoError(t, json.Unmarshal([]byte(event.Value), &value))
		assert.Equal(t, "group-1", value.GroupID)
		assert.True(t, start.Equal(value.PhaseTimeStart))
	})

	t.Run("refuses a group the retro can't discuss", func(t *testing.T) {
		s := &Service{RetroService: &discussionStub{err: thunderdome.ErrRetroGroupNotDiscussable}}

		_, msg, err, _ := s.FocusGroup(context.Background(), "retro", "user", `{"groupId":"group-1"}`)

		assert.ErrorIs(t, err, thunderdome.ErrRetroGroupNotDiscussable)
		assert.Nil(t, msg)
	})

	t.Run("refuses a body it can't read", func(t *testing.T) {
		s := &Service{RetroService: &discussionStub{}}

		_, _, err, _ := s.FocusGroup(context.Background(), "retro", "user", `nope`)

		assert.Error(t, err)
	})
}

func TestGroupDiscussed(t *testing.T) {
	t.Run("tells everyone the group is talked through", func(t *testing.T) {
		stub := &discussionStub{}
		s := &Service{RetroService: stub}

		_, msg, err, _ := s.GroupDiscussed(context.Background(), "retro", "user", `{"groupId":"group-1","discussed":true}`)

		require.NoError(t, err)
		assert.Equal(t, map[string]bool{"group-1": true}, stub.discussed)
		var event wshub.SocketEvent
		require.NoError(t, json.Unmarshal(msg, &event))
		assert.Equal(t, "group_discussed", event.Type)
		assert.JSONEq(t, `{"groupId":"group-1","discussed":true}`, event.Value)
	})

	t.Run("refuses a group the retro can't discuss", func(t *testing.T) {
		s := &Service{RetroService: &discussionStub{err: thunderdome.ErrRetroGroupNotDiscussable}}

		_, msg, err, _ := s.GroupDiscussed(context.Background(), "retro", "user", `{"groupId":"group-1","discussed":true}`)

		assert.ErrorIs(t, err, thunderdome.ErrRetroGroupNotDiscussable)
		assert.Nil(t, msg)
	})
}
