package wikilive

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
)

const page = "page"

func service() *Service {
	return &Service{rooms: make(map[string]*room)}
}

func numbered(t *testing.T, msg []byte) change {
	t.Helper()
	var event struct{ Value string }
	require.NoError(t, json.Unmarshal(msg, &event))
	var c change
	require.NoError(t, json.Unmarshal([]byte(event.Value), &c))

	return c
}

func TestRoom(t *testing.T) {
	s := service()
	ctx := context.Background()

	first := s.enter(page, 3, "")
	assert.True(t, first.Seed)
	assert.Equal(t, 3, first.Version)
	second := s.enter(page, 3, "")
	assert.Equal(t, first.Epoch, second.Epoch)

	// only one start is taken
	_, msg, err, _ := s.seed(ctx, page, "u1", "start")
	require.NoError(t, err)
	assert.Equal(t, change{N: 0, U: "start"}, numbered(t, msg))
	_, msg, _, _ = s.seed(ctx, page, "u2", "another start")
	assert.Nil(t, msg)

	_, msg, _, _ = s.update(ctx, page, "u2", "typed")
	assert.Equal(t, 1, numbered(t, msg).N)
	s.update(ctx, page, "u1", "more")

	// what one has had is made into one change, those after it stay
	s.compact(ctx, page, "u1", `{"upTo":2,"state":"whole"}`)
	later := s.enter(page, 3, "")
	assert.Equal(t, []string{"whole", "more"}, later.Updates)
	assert.Equal(t, 3, later.Next)
	assert.False(t, later.Seed)
	s.compact(ctx, page, "u1", `{"upTo":9,"state":"nonsense"}`)
	assert.Equal(t, []string{"whole", "more"}, s.rooms[page].log)

	s.saved(ctx, page, "u1", `{"version":4,"title":"t"}`)
	assert.Equal(t, 4, s.enter(page, 4, "").Version)

	for range 4 {
		s.leave(page)
	}
	assert.Empty(t, s.rooms, "nothing is kept once nobody is writing")
}

func TestRoomResumed(t *testing.T) {
	s := service()
	old := s.enter(page, 3, "")
	s.leave(page)

	// someone who connects again carries on their document, which nobody may start over
	again := s.enter(page, 3, old.Epoch)
	assert.Equal(t, old.Epoch, again.Epoch)
	assert.False(t, again.Seed)
	assert.False(t, s.enter(page, 3, "").Seed)
	_, msg, _, _ := s.seed(context.Background(), page, "u2", "start")
	assert.Nil(t, msg)

	// while others hold a new document, an old one isn't taken up
	s.leave(page)
	s.leave(page)
	fresh := s.enter(page, 3, "")
	assert.NotEqual(t, old.Epoch, s.enter(page, 3, old.Epoch).Epoch)
	assert.NotEmpty(t, fresh.Epoch)
}

func TestRoomLimit(t *testing.T) {
	s := service()
	s.enter(page, 1, "")
	s.rooms[page].bytes = maxRoomBytes
	_, msg, err, _ := s.update(context.Background(), page, "u1", "x")
	assert.Nil(t, msg)
	assert.ErrorIs(t, err, errRoomFull)
}

func TestRoomSentAway(t *testing.T) {
	s := New(wshub.Config{}, otelzap.New(zap.NewNop()), nil)
	first := s.enter(page, 1, "")
	s.seed(context.Background(), page, "u1", "start")

	// what was written is there for those who come back after being sent away
	s.DisconnectNonMembers(context.Background())
	s.leave(page)
	assert.Equal(t, first.Epoch, s.enter(page, 1, first.Epoch).Epoch)
	assert.Equal(t, []string{"start"}, s.rooms[page].log)

	s.rooms[page].keepUntil = time.Now().Add(-time.Second)
	s.leave(page)
	assert.Empty(t, s.rooms)
}
