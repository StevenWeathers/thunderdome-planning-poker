// Package redisbus is a wshub.Bus over Redis Pub/Sub, for several nodes that share a Redis or Valkey server.
//
// Each room is a channel, <prefix>:<namespace>:<room>, which a node follows only while it has a connection to the room.
// Delivery is at most once, as in Pub/Sub: what is published while a node's connection is down is not delivered to it.
// The connection is made again by itself, and once it has resubscribed the node asks the others for their presence in
// the rooms it follows. Clients' own reloads cover anything else they missed.
//
// A single server, a Sentinel managed one and a Redis Cluster are supported. A cluster uses sharded Pub/Sub
// (SSUBSCRIBE and SPUBLISH), which needs Redis 7 or Valkey 7.2, and the bus says so when the server lacks it.
package redisbus

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
)

// DefaultPrefix is what channels start with when Config.Prefix is empty
const DefaultPrefix = "thunderdome:ws"

const (
	// followTimeout is how long following a room waits for the server to confirm it, so what is published right after
	// can't be missed
	followTimeout  = 2 * time.Second
	commandTimeout = 5 * time.Second
	minBackoff     = 100 * time.Millisecond
	maxBackoff     = 5 * time.Second
)

// Config is how the bus connects. Give a URL for a single server, Sentinel for one it manages, or Cluster.
type Config struct {
	// OnReconnect is called each time the connection to the server is lost and made again
	OnReconnect func()
	// URL is a single server, redis://[user:password@]host:port/db, or rediss:// for TLS. Valkey uses the same.
	URL string
	// Sentinel finds the master through Sentinel
	Sentinel Sentinel
	// ClusterAddrs are the nodes of a Redis Cluster, host:port. The bus uses sharded Pub/Sub there.
	ClusterAddrs []string
	// Prefix is what every channel starts with, DefaultPrefix when empty. It lets deployments share a server.
	Prefix string
	// Username, Password and DB are for Sentinel and Cluster, a URL carries its own. DB is not used by a cluster.
	Username string
	Password string
	DB       int
	// TLS is used when set, as it is for a rediss:// URL. CAFile verifies the server, CertFile and KeyFile identify the
	// client.
	TLS      bool
	CAFile   string
	CertFile string
	KeyFile  string
}

// Sentinel is how to reach a master that Sentinel keeps
type Sentinel struct {
	MasterName string
	// Addrs are the Sentinels, host:port
	Addrs    []string
	Password string
}

func (c Config) tlsConfig() (*tls.Config, error) {
	if !c.TLS && c.CAFile == "" && c.CertFile == "" {
		return nil, nil
	}
	config := &tls.Config{MinVersion: tls.VersionTLS12}
	if c.CAFile != "" {
		pem, err := os.ReadFile(c.CAFile)
		if err != nil {
			return nil, fmt.Errorf("read CA file: %w", err)
		}
		config.RootCAs = x509.NewCertPool()
		if !config.RootCAs.AppendCertsFromPEM(pem) {
			return nil, errors.New("no certificate in the CA file")
		}
	}
	if c.CertFile != "" || c.KeyFile != "" {
		cert, err := tls.LoadX509KeyPair(c.CertFile, c.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("read client certificate: %w", err)
		}
		config.Certificates = []tls.Certificate{cert}
	}

	return config, nil
}

// client makes the client for the configuration, and whether it is a cluster's
func (c Config) client() (client redis.UniversalClient, cluster bool, err error) {
	modes := 0
	for _, set := range []bool{c.URL != "", c.Sentinel.MasterName != "", len(c.ClusterAddrs) > 0} {
		if set {
			modes++
		}
	}
	if modes != 1 {
		return nil, false, errors.New("give exactly one of a Redis URL, Sentinel and cluster nodes")
	}
	tlsConfig, err := c.tlsConfig()
	if err != nil {
		return nil, false, err
	}

	switch {
	case c.URL != "":
		options, err := redis.ParseURL(c.URL)
		if err != nil {
			return nil, false, errors.New("the Redis URL is not valid")
		}
		if tlsConfig != nil {
			if options.TLSConfig != nil {
				tlsConfig.ServerName = options.TLSConfig.ServerName
			}
			options.TLSConfig = tlsConfig
		}

		return redis.NewClient(options), false, nil
	case c.Sentinel.MasterName != "":
		if len(c.Sentinel.Addrs) == 0 {
			return nil, false, errors.New("no Sentinel addresses given")
		}

		return redis.NewFailoverClient(&redis.FailoverOptions{
			MasterName: c.Sentinel.MasterName, SentinelAddrs: c.Sentinel.Addrs, SentinelPassword: c.Sentinel.Password,
			Username: c.Username, Password: c.Password, DB: c.DB, TLSConfig: tlsConfig,
		}), false, nil
	default:
		return redis.NewClusterClient(&redis.ClusterOptions{
			Addrs: c.ClusterAddrs, Username: c.Username, Password: c.Password, TLSConfig: tlsConfig,
		}), true, nil
	}
}

// stream is a connection receiving the channels it follows. A cluster needs one for each channel, as the channels of
// different rooms belong to different nodes.
type stream struct {
	ps     *redis.PubSub
	cancel context.CancelFunc
}

// close stops receiving. Closing the connection is what ends a read that is waiting, cancelling alone does not.
func (s *stream) close() {
	s.cancel()
	_ = s.ps.Close()
}

// followed is a room this node follows
type followed struct {
	key     [2]string
	channel string
	stream  *stream
	users   int
	// ready is closed once the server confirms the subscription, and later confirmations are of a connection made again
	ready chan struct{}
	acked bool
}

// Bus implements wshub.Bus
type Bus struct {
	client      redis.UniversalClient
	onReconnect func()
	cluster     bool
	logger      *otelzap.Logger
	prefix      string
	id          string
	// local holds the subscribers on this node and delivers to them
	local *wshub.MemoryBus
	ctx   context.Context
	stop  context.CancelFunc
	wg    sync.WaitGroup

	mu        sync.Mutex
	shared    *stream
	rooms     map[[2]string]*followed
	byChannel map[string]*followed
}

var _ wshub.Bus = (*Bus)(nil)

// message is what is published
type message struct {
	// Bus is the bus that sent it, so it ignores the echo of its own
	Bus    string `json:"b"`
	Kind   string `json:"k,omitempty"`
	Origin string `json:"o,omitempty"`
	Data   []byte `json:"d,omitempty"`
}

// New connects to Redis, failing if it can't be reached. Once connected, it keeps trying to reconnect.
func New(ctx context.Context, config Config, logger *otelzap.Logger) (*Bus, error) {
	client, cluster, err := config.client()
	if err != nil {
		return nil, err
	}
	pingCtx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	if err = client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("connect to Redis: %w", err)
	}

	b := &Bus{
		client: client, cluster: cluster, logger: logger, onReconnect: config.OnReconnect, prefix: strings.Trim(config.Prefix, ":"), id: uuid.NewString(),
		local: wshub.NewMemoryBus(), rooms: make(map[[2]string]*followed), byChannel: make(map[string]*followed),
	}
	if b.prefix == "" {
		b.prefix = DefaultPrefix
	}
	b.ctx, b.stop = context.WithCancel(ctx)
	if !cluster {
		b.shared = b.newStream(false, nil)
	}

	return b, nil
}

func (b *Bus) channel(namespace string, room string) string {
	return b.prefix + ":" + namespace + ":" + room
}

// newStream starts receiving. A cluster's stream is sharded and follows the channel it is made for.
func (b *Bus) newStream(sharded bool, channels []string) *stream {
	ctx, cancel := context.WithCancel(b.ctx)
	s := &stream{cancel: cancel}
	if sharded {
		s.ps = b.client.SSubscribe(ctx, channels...)
	} else {
		s.ps = b.client.Subscribe(ctx, channels...)
	}
	b.wg.Add(1)
	go b.receive(ctx, s)

	return s
}

// receive passes on what the stream gets, and carries on after the connection fails, which go-redis makes again and
// resubscribes on the next call
func (b *Bus) receive(ctx context.Context, s *stream) {
	defer b.wg.Done()
	defer func() { _ = s.ps.Close() }()

	backoff := minBackoff
	for ctx.Err() == nil {
		received, err := s.ps.Receive(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			if b.onReconnect != nil {
				b.onReconnect()
			}
			b.logger.Warn("websocket bus connection to Redis lost, trying again", zap.Error(err), zap.Duration("in", backoff))
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
			backoff = min(backoff*2, maxBackoff)
			continue
		}
		backoff = minBackoff

		switch v := received.(type) {
		case *redis.Message:
			b.deliver(v)
		case *redis.Subscription:
			if v.Kind == "subscribe" || v.Kind == "ssubscribe" {
				b.confirmed(v.Channel)
			}
		}
	}
}

// deliver hands a message from another node to the subscribers here
func (b *Bus) deliver(m *redis.Message) {
	b.mu.Lock()
	room := b.byChannel[m.Channel]
	b.mu.Unlock()
	if room == nil {
		return
	}

	var received message
	if err := json.Unmarshal([]byte(m.Payload), &received); err != nil {
		b.logger.Error("websocket bus message not understood", zap.Error(err), zap.String("room_id", room.key[1]))
		return
	}
	if received.Bus == b.id {
		return
	}
	_ = b.local.Publish(b.ctx, wshub.Envelope{
		Kind: received.Kind, Namespace: room.key[0], Room: room.key[1], Origin: received.Origin, Data: received.Data,
	})
}

// confirmed is the server saying a channel is followed. The first time it releases Subscribe, and after that it means the
// connection was made again, so what was missed is asked for.
func (b *Bus) confirmed(channel string) {
	b.mu.Lock()
	room := b.byChannel[channel]
	if room == nil {
		b.mu.Unlock()
		return
	}
	first := !room.acked
	room.acked = true
	b.mu.Unlock()

	if first {
		close(room.ready)
		return
	}
	// the other nodes announce who they have, which they would have done on their own in time
	if err := b.send(b.ctx, room.key[0], room.key[1], message{Bus: b.id, Kind: wshub.KindPresenceSync}); err != nil {
		b.logger.Error("websocket bus resync failed", zap.Error(err), zap.String("room_id", room.key[1]))
	}
}

func (b *Bus) send(ctx context.Context, namespace string, room string, m message) error {
	payload, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("encode websocket envelope: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()

	if b.cluster {
		err = b.client.SPublish(ctx, b.channel(namespace, room), payload).Err()
		if err != nil && strings.Contains(strings.ToLower(err.Error()), "unknown command") {
			return errors.New("a Redis Cluster needs sharded Pub/Sub, which is in Redis 7 and Valkey 7.2 and later")
		}
	} else {
		err = b.client.Publish(ctx, b.channel(namespace, room), payload).Err()
	}
	if err != nil {
		return fmt.Errorf("publish websocket envelope: %w", err)
	}

	return nil
}

// Publish delivers the envelope to this node's subscribers at once, and sends it to the other nodes
func (b *Bus) Publish(ctx context.Context, e wshub.Envelope) error {
	if err := b.local.Publish(ctx, e); err != nil {
		return err
	}

	return b.send(ctx, e.Namespace, e.Room, message{Bus: b.id, Kind: e.Kind, Origin: e.Origin, Data: e.Data})
}

// Subscribe follows the room, on the server too once the first subscriber on this node does
func (b *Bus) Subscribe(namespace string, room string, handle func(wshub.Envelope)) (func(), error) {
	key := [2]string{namespace, room}

	b.mu.Lock()
	held := b.rooms[key]
	first := held == nil
	if first {
		channel := b.channel(namespace, room)
		held = &followed{key: key, channel: channel, ready: make(chan struct{})}
		b.rooms[key] = held
		b.byChannel[channel] = held

		ctx, cancel := context.WithTimeout(b.ctx, commandTimeout)
		var err error
		if b.cluster {
			held.stream = b.newStream(true, []string{channel})
		} else {
			held.stream = b.shared
			err = b.shared.ps.Subscribe(ctx, channel)
		}
		cancel()
		if err != nil {
			delete(b.rooms, key)
			delete(b.byChannel, channel)
			b.mu.Unlock()
			return nil, fmt.Errorf("follow websocket room: %w", err)
		}
	}
	held.users++
	b.mu.Unlock()

	if first {
		// what another node publishes next must find this subscription on the server
		select {
		case <-held.ready:
		case <-time.After(followTimeout):
			b.logger.Warn("websocket bus could not confirm following a room", zap.String("room_id", room))
		case <-b.ctx.Done():
		}
	}
	unsubscribeLocal, err := b.local.Subscribe(namespace, room, handle)
	if err != nil {
		return nil, err
	}

	var once sync.Once
	return func() {
		once.Do(func() {
			unsubscribeLocal()
			b.mu.Lock()
			defer b.mu.Unlock()
			if held.users--; held.users > 0 {
				return
			}
			delete(b.rooms, key)
			delete(b.byChannel, held.channel)
			if b.cluster {
				held.stream.close()
				return
			}
			ctx, cancel := context.WithTimeout(b.ctx, commandTimeout)
			defer cancel()
			if err := held.stream.ps.Unsubscribe(ctx, held.channel); err != nil && b.ctx.Err() == nil {
				b.logger.Warn("websocket bus could not stop following a room", zap.Error(err), zap.String("room_id", room))
			}
		})
	}, nil
}

// Close disconnects from Redis and drops every subscription
func (b *Bus) Close() error {
	b.stop()
	b.mu.Lock()
	if b.shared != nil {
		b.shared.close()
	}
	for _, room := range b.rooms {
		if b.cluster {
			room.stream.close()
		}
	}
	b.mu.Unlock()
	b.wg.Wait()
	err := b.client.Close()
	if localErr := b.local.Close(); err == nil {
		err = localErr
	}

	return err
}

// Ping reports whether Redis answers
func (b *Bus) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	if err := b.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("the websocket bus can't reach Redis: %w", err)
	}

	return nil
}
