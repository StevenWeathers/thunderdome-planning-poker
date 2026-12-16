package wshub

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// TestNewHub tests the creation of a new Hub
func TestNewHub(t *testing.T) {
	config := Config{
		WriteWaitSec:       10,
		PongWaitSec:        60,
		PingPeriodSec:      54,
		AppDomain:          "example.com",
		WebsocketSubdomain: "ws",
	}
	eventHandlers := make(map[string]func(context.Context, string, string, string) (any, []byte, error, bool))
	facilitatorOnlyOperations := make(map[string]struct{})
	confirmFacilitator := func(roomId string, userId string) error { return nil }
	retreatUser := func(roomId string, userId string) string { return "" }

	hub := NewHub(otelzap.New(zap.NewNop()), RoomType{
		Config: config, Events: eventHandlers, FacilitatorOnly: facilitatorOnlyOperations,
		ConfirmFacilitator: confirmFacilitator, RetreatUser: retreatUser,
	})

	assert.NotNil(t, hub)
	assert.Equal(t, &config, hub.config)
	//assert.Equal(t, logger, hub.logger)
	assert.NotNil(t, hub.rooms)
	assert.NotNil(t, hub.broadcast)
	assert.NotNil(t, hub.register)
	assert.NotNil(t, hub.unregister)
}

// TestCreateWebsocketUpgrader tests the creation of a websocket upgrader
func TestCreateWebsocketUpgrader(t *testing.T) {
	hub := NewHub(otelzap.New(zap.NewNop()), RoomType{Config: Config{AppDomain: "example.com", WebsocketSubdomain: "ws"}})
	upgrader := hub.CreateWebsocketUpgrader()

	assert.NotNil(t, upgrader)
	assert.Equal(t, 1024, upgrader.ReadBufferSize)
	assert.Equal(t, 1024, upgrader.WriteBufferSize)
	assert.NotNil(t, upgrader.CheckOrigin)
}

func TestNewHubTakesTheWholeDeclaration(t *testing.T) {
	var invalidated string
	hub := NewHub(nil, RoomType{
		Events:             map[string]Handler{"vote": func(context.Context, string, string, string) (any, []byte, error, bool) { return nil, nil, nil, false }},
		FacilitatorOnly:    map[string]struct{}{"end": {}},
		RequireParticipant: func(context.Context, string, string) error { return errors.New("WATCHING") },
		Redact:             func(string, string, []byte) []byte { return []byte("redacted") },
		Guard:              func(context.Context, string, string, string) error { return errors.New("GUARDED") },
		Membership:         func(context.Context, string, string) bool { return false },
		Invalidated:        func(roomID string, _ string) { invalidated = roomID },
	})

	assert.Error(t, hub.ConfirmParticipant(context.Background(), "room", "user"))
	_, err := hub.ProcessAPIEventHandler(context.Background(), "user", "room", "vote", "")
	assert.ErrorContains(t, err, "WATCHING")
	assert.Equal(t, []byte("redacted"), hub.redactor("room", "user", nil))
	assert.False(t, hub.membershipCheck(context.Background(), "room", "user"))
	hub.invalidated("room", "key")
	assert.Equal(t, "room", invalidated)
	assert.Contains(t, hub.facilitatorOnlyOperations, "end")
	assert.Error(t, hub.eventGuard(context.Background(), "room", "user", "vote"))
}
