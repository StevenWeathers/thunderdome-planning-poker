package wshub

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewHubRefusesAnEventDeclaredTwice(t *testing.T) {
	handler := func(context.Context, string, string, string) (any, []byte, error, bool) { return nil, nil, nil, false }

	assert.PanicsWithValue(t, "wshub: event end is declared both as an event and as a facilitator event", func() {
		NewHub(nil, RoomType{
			Events:            map[string]Handler{"end": handler},
			FacilitatorEvents: map[string]Handler{"end": handler},
		})
	})
}

func TestNewHubKeepsFacilitatorEventsAmongItsHandlers(t *testing.T) {
	handler := func(context.Context, string, string, string) (any, []byte, error, bool) { return nil, nil, nil, false }

	hub := NewHub(nil, RoomType{
		Events:            map[string]Handler{"vote": handler},
		FacilitatorEvents: map[string]Handler{"end": handler},
	})

	assert.Contains(t, hub.eventHandlers, "vote")
	assert.Contains(t, hub.eventHandlers, "end")
	assert.Contains(t, hub.facilitatorOnlyOperations, "end")
	assert.NotContains(t, hub.facilitatorOnlyOperations, "vote")
}
