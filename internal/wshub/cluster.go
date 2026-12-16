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
	// Counters count what goes wrong with the bus and the connections, for the cluster's readiness report
	Counters *Counters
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

// Counters counts what goes wrong, for one cluster. Its methods are safe on none, which counts nothing.
type Counters struct {
	publishErrors, reconnects, droppedConnections atomic.Uint64
}

// Reconnected counts a bus connection that was lost and made again, called by the bus drivers
func (c *Counters) Reconnected() {
	if c != nil {
		c.reconnects.Add(1)
	}
}

func (c *Counters) publishFailed() {
	if c != nil {
		c.publishErrors.Add(1)
	}
}

func (c *Counters) connectionDropped() {
	if c != nil {
		c.droppedConnections.Add(1)
	}
}

// Stats returns the counts so far, none for a cluster without counters
func (c *Cluster) Stats() Stats {
	if c == nil || c.Counters == nil {
		return Stats{}
	}

	return Stats{
		PublishErrors:      c.Counters.publishErrors.Load(),
		Reconnects:         c.Counters.reconnects.Load(),
		DroppedConnections: c.Counters.droppedConnections.Load(),
	}
}

// Close stops the cluster's bus
func (c *Cluster) Close() error {
	if c == nil || c.Bus == nil {
		return nil
	}

	return c.Bus.Close()
}

// counters are the cluster's, none for a hub that has no cluster
func (h *Hub) counters() *Counters {
	if h.config.Cluster == nil {
		return nil
	}

	return h.config.Cluster.Counters
}
