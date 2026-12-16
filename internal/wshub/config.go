package wshub

import "time"

// Config is the configuration for the websocket hub.
type Config struct {
	// Time allowed to write a message to the peer.
	WriteWaitSec int
	// Time allowed to read the next pong message from the peer.
	PongWaitSec int
	// Send pings to peer with this period. Must be less than pongWait.
	PingPeriodSec int
	// App Domain (for Websocket origin check)
	AppDomain string
	// Websocket Subdomain (for Websocket origin check)
	WebsocketSubdomain string
	// IgnoreClientEvents drops every client frame, for rooms whose events only come through the API
	IgnoreClientEvents bool
	// ReportEventErrors sends an event_error event to a client whose event a handler refused, for clients that
	// handle it. Other rooms keep dropping refused events silently.
	ReportEventErrors bool
	// MaxMessageBytes is the largest message a client may send, the hub's own limit when zero
	MaxMessageBytes int64
	// Namespace names the hub's game on a shared bus, so rooms of different games never meet. Set it when hubs share a bus.
	Namespace string
	// Claims keeps the claims of the hub's rooms. Nodes sharing a bus need a store they share, as in-process claims let
	// two people change one thing; it is in process when nil.
	Claims ClaimStore
	// Cluster shares the bus and the claims with other nodes, the hub keeps its own in process when nil
	Cluster *Cluster
}

// WriteWait returns the write wait duration.
func (c *Config) WriteWait() time.Duration {
	waitSec := c.WriteWaitSec
	if waitSec <= 0 {
		waitSec = 10 // prevents panic: non-positive interval for NewTicker
	}
	return time.Duration(waitSec) * time.Second
}

// PingPeriod returns the ping period duration.
func (c *Config) PingPeriod() time.Duration {
	periodSec := c.PingPeriodSec
	if periodSec <= 0 {
		periodSec = 54 // prevents panic: non-positive interval for NewTicker
	}
	return time.Duration(periodSec) * time.Second
}

// PongWait returns the pong wait duration.
func (c *Config) PongWait() time.Duration {
	waitSec := c.PongWaitSec
	if waitSec <= 0 {
		waitSec = 60 // prevents panic: non-positive interval for NewTicker
	}
	return time.Duration(waitSec) * time.Second
}

// Transport is what every game's hub is told of how its connections are made, the same for all of them
type Transport struct {
	// Cluster shares rooms and claims with other nodes, none keeps them in this process
	Cluster *Cluster
	// Time allowed to write a message to the peer.
	WriteWaitSec int
	// Time allowed to read the next pong message from the peer.
	PongWaitSec int
	// Send pings to peer with this period. Must be less than pongWait.
	PingPeriodSec int
	// App Domain (for Websocket origin check)
	AppDomain string
	// Websocket Subdomain (for Websocket origin check)
	WebsocketSubdomain string
}

// Room is the hub configuration of the game with the namespace, which the game adds its own settings to
func (t Transport) Room(namespace string) Config {
	return Config{
		Cluster:            t.Cluster,
		WriteWaitSec:       t.WriteWaitSec,
		PongWaitSec:        t.PongWaitSec,
		PingPeriodSec:      t.PingPeriodSec,
		AppDomain:          t.AppDomain,
		WebsocketSubdomain: t.WebsocketSubdomain,
		Namespace:          namespace,
	}
}

// ReportingEventErrors tells a client of an event a handler refused, see ReportEventErrors
func (c Config) ReportingEventErrors() Config {
	c.ReportEventErrors = true

	return c
}

// IgnoringClientEvents drops every client frame, see IgnoreClientEvents
func (c Config) IgnoringClientEvents() Config {
	c.IgnoreClientEvents = true

	return c
}
