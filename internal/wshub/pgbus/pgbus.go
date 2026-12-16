// Package pgbus is a wshub.Bus over PostgreSQL LISTEN/NOTIFY, for several nodes that share a database and nothing else.
//
// Every node listens on one channel and passes what it hears to the subscribers of the room it was sent to. Nodes
// that host no connection to a room still hear its envelopes, which they drop, so it suits a handful of nodes and not
// a large fleet. Delivery is at most once: what is published while a node's listening connection is down is not
// delivered to it, and the hub's presence refresh and clients' own reloads cover for that.
//
// The listening connection is held open by the bus for as long as it runs, so it must reach PostgreSQL directly and
// not through PgBouncer in transaction pooling mode, which can't carry LISTEN. Publishing and reading large payloads
// use the pool the bus is given, and may go through one.
package pgbus

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
)

const (
	// channel is what every node listens on
	channel = "thunderdome_ws"
	// maxInline is the most a notification carries itself. NOTIFY refuses 8000 bytes or more, and the notification
	// is made of more than the data.
	maxInline = 6000
	// payloadTTL is how long an oversize payload is kept, which is long past when every node has read it
	payloadTTL = time.Minute
	// purgeEvery is how often payloads past their time are deleted
	purgeEvery = 30 * time.Second
	// statementTimeout bounds a publish or read of a payload
	statementTimeout = 5 * time.Second
	minBackoff       = 100 * time.Millisecond
	maxBackoff       = 5 * time.Second
	// startTimeout is how long New waits for the listening connection
	startTimeout = 10 * time.Second
)

// notification is what is sent through NOTIFY. Either the envelope is inline, or Ref names the row holding it.
type notification struct {
	// Bus is the bus that sent it, so it ignores the echo of its own
	Bus       string `json:"b"`
	Kind      string `json:"k,omitempty"`
	Namespace string `json:"n"`
	Room      string `json:"r"`
	Origin    string `json:"o,omitempty"`
	Data      []byte `json:"d,omitempty"`
	Ref       string `json:"ref,omitempty"`
}

// Bus implements wshub.Bus
// Option changes how the bus is made
type Option func(*Bus)

// WithOnReconnect calls f each time the listening connection is lost and made again
func WithOnReconnect(f func()) Option {
	return func(b *Bus) { b.onReconnect = f }
}

type Bus struct {
	db          *sql.DB
	onReconnect func()
	config      *pgx.ConnConfig
	logger      *otelzap.Logger
	id          string
	// local holds the subscribers on this node and delivers to them
	local *wshub.MemoryBus

	cancel context.CancelFunc
	wg     sync.WaitGroup
	// listening is whether the listening connection is up
	listening atomic.Bool
}

var _ wshub.Bus = (*Bus)(nil)

// New starts a bus that listens through a connection of its own made from dsn, and publishes through db. It returns
// once it listens, and fails if it can't within a few seconds.
func New(ctx context.Context, dsn string, db *sql.DB, logger *otelzap.Logger, options ...Option) (*Bus, error) {
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse websocket bus dsn: %w", err)
	}
	if config.RuntimeParams == nil {
		config.RuntimeParams = make(map[string]string)
	}
	if config.RuntimeParams["application_name"] == "" {
		config.RuntimeParams["application_name"] = "thunderdome_ws_bus"
	}

	ctx, cancel := context.WithCancel(ctx)
	b := &Bus{
		db: db, config: config, logger: logger, id: uuid.NewString(), local: wshub.NewMemoryBus(), cancel: cancel,
	}
	for _, option := range options {
		option(b)
	}
	b.wg.Add(2)
	go b.listen(ctx)
	go b.purge(ctx)

	// a bus that can't listen is a bad configuration, which is better known at startup than found out by the first room
	started := time.NewTimer(startTimeout)
	defer started.Stop()
	for !b.listening.Load() {
		select {
		case <-started.C:
			_ = b.Close()
			return nil, errors.New("could not listen to PostgreSQL, check the DSN and that the connection is not through PgBouncer in transaction pooling mode")
		case <-ctx.Done():
			_ = b.Close()
			return nil, ctx.Err()
		case <-time.After(20 * time.Millisecond):
		}
	}

	return b, nil
}

// Publish delivers the envelope to this node's subscribers at once, and sends it to the other nodes
func (b *Bus) Publish(ctx context.Context, e wshub.Envelope) error {
	if err := b.local.Publish(ctx, e); err != nil {
		return err
	}

	n := notification{Bus: b.id, Kind: e.Kind, Namespace: e.Namespace, Room: e.Room, Origin: e.Origin, Data: e.Data}
	payload, err := json.Marshal(n)
	if err != nil {
		return fmt.Errorf("encode websocket envelope: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, statementTimeout)
	defer cancel()

	if len(payload) > maxInline {
		// the full envelope is kept for the others to read, and they are told where
		ref := uuid.NewString()
		if _, err = b.db.ExecContext(ctx,
			`INSERT INTO thunderdome.ws_bus_payload (id, data) VALUES ($1, $2)`, ref, payload); err != nil {
			return fmt.Errorf("store websocket payload: %w", err)
		}
		if payload, err = json.Marshal(notification{
			Bus: b.id, Namespace: e.Namespace, Room: e.Room, Ref: ref,
		}); err != nil {
			return fmt.Errorf("encode websocket envelope: %w", err)
		}
	}
	if _, err = b.db.ExecContext(ctx, `SELECT pg_notify($1, $2)`, channel, string(payload)); err != nil {
		return fmt.Errorf("notify websocket envelope: %w", err)
	}

	return nil
}

// Subscribe follows the room on this node. It never waits on the network, as everything is heard on one channel.
func (b *Bus) Subscribe(namespace string, room string, handle func(wshub.Envelope)) (func(), error) {
	return b.local.Subscribe(namespace, room, handle)
}

// Close stops listening and drops every subscription
func (b *Bus) Close() error {
	b.cancel()
	b.wg.Wait()

	return b.local.Close()
}

// listen holds the connection, getting it again after it is lost
func (b *Bus) listen(ctx context.Context) {
	defer b.wg.Done()

	backoff := minBackoff
	lost := false
	for ctx.Err() == nil {
		connected, err := b.listenOnce(ctx, &lost)
		if ctx.Err() != nil {
			return
		}
		if connected {
			backoff = minBackoff
		}
		b.logger.Warn("websocket bus connection lost, trying again", zap.Error(err), zap.Duration("in", backoff))

		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, maxBackoff)
	}
}

// listenOnce connects and passes on notifications until the connection fails. connected is whether it got to listen.
func (b *Bus) listenOnce(ctx context.Context, lost *bool) (connected bool, err error) {
	conn, err := pgx.ConnectConfig(ctx, b.config)
	if err != nil {
		return false, err
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()

	if _, err = conn.Exec(ctx, "LISTEN "+channel); err != nil {
		return false, err
	}
	if *lost {
		if b.onReconnect != nil {
			b.onReconnect()
		}
		*lost = false
	}
	b.listening.Store(true)
	defer b.listening.Store(false)

	for {
		n, err := conn.WaitForNotification(ctx)
		if err != nil {
			*lost = true
			return true, err
		}
		b.receive(ctx, n.Payload)
	}
}

// receive hands a notification from another node to the subscribers here
func (b *Bus) receive(ctx context.Context, payload string) {
	var n notification
	if err := json.Unmarshal([]byte(payload), &n); err != nil {
		b.logger.Error("websocket bus notification not understood", zap.Error(err))
		return
	}
	if n.Bus == b.id || !b.local.Has(n.Namespace, n.Room) {
		return
	}

	if n.Ref != "" {
		var stored []byte
		readCtx, cancel := context.WithTimeout(ctx, statementTimeout)
		err := b.db.QueryRowContext(readCtx,
			`SELECT data FROM thunderdome.ws_bus_payload WHERE id = $1`, n.Ref).Scan(&stored)
		cancel()
		if err == nil {
			err = json.Unmarshal(stored, &n)
		}
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				b.logger.Error("websocket bus payload not read", zap.Error(err), zap.String("room_id", n.Room))
			}
			return
		}
	}

	_ = b.local.Publish(ctx, wshub.Envelope{
		Kind: n.Kind, Namespace: n.Namespace, Room: n.Room, Origin: n.Origin, Data: n.Data,
	})
}

// purge deletes payloads nobody needs any more
func (b *Bus) purge(ctx context.Context) {
	defer b.wg.Done()

	ticker := time.NewTicker(purgeEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			purgeCtx, cancel := context.WithTimeout(ctx, statementTimeout)
			_, err := b.db.ExecContext(purgeCtx,
				`DELETE FROM thunderdome.ws_bus_payload WHERE created_at < now() - $1 * interval '1 second'`,
				int(payloadTTL.Seconds()))
			cancel()
			if err != nil && ctx.Err() == nil {
				b.logger.Error("websocket bus purge failed", zap.Error(err))
			}
		}
	}
}

// Ping reports whether the database and the listening connection are up
func (b *Bus) Ping(ctx context.Context) error {
	if !b.listening.Load() {
		return errors.New("the websocket bus is not listening to PostgreSQL")
	}

	return b.db.PingContext(ctx)
}
