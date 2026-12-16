package wshub

import (
	"context"
	"sync/atomic"
)

// Cluster is what the hubs of one node share to run on several nodes: the bus that carries their rooms to the other
// nodes, and where their claims are kept. A hub without one keeps everything in its own process.
type Cluster struct {
	// Bus carries the envelopes of every hub, each in its own namespace
	Bus Bus
	// Claims makes the claim store of the game with the namespace, in process when nil
	Claims func(namespace string) ClaimStore
}

// Pinger is a Bus that can say whether it can be reached, for readiness checks
type Pinger interface {
	Ping(ctx context.Context) error
}

// Ping reports whether the cluster's bus can be reached. A bus that can't say is taken as reachable.
func (c *Cluster) Ping(ctx context.Context) error {
	if c == nil {
		return nil
	}
	if p, ok := c.Bus.(Pinger); ok {
		return p.Ping(ctx)
	}

	return nil
}

// Stats counts what goes wrong with the bus and with slow connections, since the process started
type Stats struct {
	// PublishErrors are envelopes that could not be sent to the other nodes
	PublishErrors uint64 `json:"publishErrors"`
	// Reconnects are times a bus connection was lost and made again
	Reconnects uint64 `json:"reconnects"`
	// DroppedConnections are connections closed for not keeping up with the events sent to them
	DroppedConnections uint64 `json:"droppedConnections"`
}

var publishErrors, reconnects, droppedConnections atomic.Uint64

// RecordReconnect counts a bus connection that was lost and made again, called by the bus drivers
func RecordReconnect() { reconnects.Add(1) }

// ReadStats returns the counts so far
func ReadStats() Stats {
	return Stats{
		PublishErrors:      publishErrors.Load(),
		Reconnects:         reconnects.Load(),
		DroppedConnections: droppedConnections.Load(),
	}
}

// Close stops the cluster's bus
func (c *Cluster) Close() error {
	if c == nil || c.Bus == nil {
		return nil
	}

	return c.Bus.Close()
}
