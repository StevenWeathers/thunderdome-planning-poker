package wshub_test

import (
	"sync"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/bustest"
)

func TestMemoryBusMeetsTheContract(t *testing.T) {
	// the nodes of one process share the bus, as they do when hubs share one
	shared := wshub.NewMemoryBus()

	bustest.Run(t, bustest.Harness{New: func(*testing.T) wshub.Bus { return &sharedBus{MemoryBus: shared} }})
}

// sharedBus is a node of the shared MemoryBus, whose Close ends only the subscriptions of that node
type sharedBus struct {
	*wshub.MemoryBus
	mu   sync.Mutex
	subs []func()
}

func (s *sharedBus) Subscribe(namespace string, room string, handle func(wshub.Envelope)) (func(), error) {
	unsubscribe, err := s.MemoryBus.Subscribe(namespace, room, handle)
	if err == nil {
		s.mu.Lock()
		s.subs = append(s.subs, unsubscribe)
		s.mu.Unlock()
	}

	return unsubscribe, err
}

func (s *sharedBus) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, unsubscribe := range s.subs {
		unsubscribe()
	}
	s.subs = nil

	return nil
}
