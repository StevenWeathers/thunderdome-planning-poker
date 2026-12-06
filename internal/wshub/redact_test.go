package wshub

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRedactorChoosesWhatEachPersonIsSent(t *testing.T) {
	hub, join := testRoom(t)
	hub.SetRedactor(func(_ string, userID string, data []byte) []byte {
		switch userID {
		case "hidden-from":
			return nil
		case "edited":
			return []byte("edited " + string(data))
		}

		return data
	})

	plain := join("plain")
	edited := join("edited")
	blind := join("hidden-from")

	require.NoError(t, plain.WriteMessage(1, []byte(`{"type":"ping","value":"1"}`)))

	assert.Equal(t, "pong1", read(t, plain))
	assert.Equal(t, "edited pong1", read(t, edited))

	// nothing was queued for the one it was left out for
	require.NoError(t, blind.SetReadDeadline(time.Now().Add(300*time.Millisecond)))
	_, _, err := blind.ReadMessage()
	assert.Error(t, err)
}

func TestEventGuardRefusesEvents(t *testing.T) {
	hub, join := testRoom(t)
	hub.SetEventGuard(func(_ context.Context, _ string, userID string, eventType string) error {
		if userID == "paused" && eventType == "ping" {
			return errors.New("paused")
		}

		return nil
	})

	allowed := join("allowed")
	paused := join("paused")

	require.NoError(t, paused.WriteMessage(1, []byte(`{"type":"ping","value":"no"}`)))
	require.NoError(t, allowed.WriteMessage(1, []byte(`{"type":"ping","value":"yes"}`)))

	// the refused event was never relayed, the next one anyone sees is the one that was allowed
	assert.Equal(t, "pongyes", read(t, allowed))
	assert.Equal(t, "pongyes", read(t, paused))
}

func TestEventGuardRefusesAPIEvents(t *testing.T) {
	hub, _ := testRoom(t)
	hub.SetEventGuard(func(context.Context, string, string, string) error { return errors.New("paused") })

	_, err := hub.ProcessAPIEventHandler(context.Background(), "user", "room", "ping", "")

	assert.EqualError(t, err, "paused")
}
