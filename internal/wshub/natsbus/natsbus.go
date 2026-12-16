// Package natsbus is a wshub.Bus over core NATS, for several nodes that share a NATS server or cluster.
//
// Each room is a subject, <prefix>.<namespace>.<room>, which a node follows only while it has a connection to the room,
// so nodes hear nothing of rooms they don't host. Delivery is at most once, as in core NATS: what is published while a
// node is disconnected is not delivered to it. When the node reconnects it asks the other nodes for their presence in
// every room it follows, and clients' own reloads cover anything else they missed.
//
// An envelope larger than the server's max_payload (1 MB unless the server is set otherwise) is refused with
// ErrTooLarge, which the hub logs. Raise max_payload on the server if clients may send frames near the 1 MB limit, as
// the envelope adds a little to what they send.
package natsbus

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
)

// ErrTooLarge is returned when an envelope is bigger than the server accepts
var ErrTooLarge = errors.New("WEBSOCKET_BUS_PAYLOAD_TOO_LARGE")

// DefaultPrefix is what subjects start with when Config.Prefix is empty
const DefaultPrefix = "thunderdome.ws"

// flushTimeout is how long following a room waits for the server to know of it, so what is published right after
// can't be missed
const flushTimeout = 2 * time.Second

// Config is how the bus connects. Only URLs is required.
type Config struct {
	// OnReconnect is called each time the connection to the server is lost and made again
	OnReconnect func()
	// URLs are the servers to connect to, separated by commas
	URLs string
	// Prefix is what every subject starts with, DefaultPrefix when empty. It lets deployments share a server.
	Prefix string
	// Name identifies the connection in the server's monitoring
	Name string
	// Token, or User and Password, or CredsFile, or NKeySeedFile authenticate the connection. Use at most one.
	Token    string
	User     string
	Password string
	// CredsFile is a NATS credentials file, holding a JWT and an NKey seed
	CredsFile string
	// NKeySeedFile is a file holding an NKey seed
	NKeySeedFile string
	// TLS is used when set. CAFile verifies the server, CertFile and KeyFile identify the client.
	TLS      bool
	CAFile   string
	CertFile string
	KeyFile  string
}

// options turns the configuration into connection options
func (c Config) options(extra ...nats.Option) ([]nats.Option, error) {
	auths := 0
	for _, set := range []bool{c.Token != "", c.User != "", c.CredsFile != "", c.NKeySeedFile != ""} {
		if set {
			auths++
		}
	}
	if auths > 1 {
		return nil, errors.New("use only one of token, user and password, credentials file and nkey seed file")
	}

	opts := []nats.Option{
		nats.Name(c.Name),
		// the bus has its own copy of what it publishes, so this node's own subscriptions needn't hear it again
		nats.NoEcho(),
		nats.MaxReconnects(-1),
		nats.ReconnectWait(time.Second),
	}
	switch {
	case c.Token != "":
		opts = append(opts, nats.Token(c.Token))
	case c.User != "":
		opts = append(opts, nats.UserInfo(c.User, c.Password))
	case c.CredsFile != "":
		opts = append(opts, nats.UserCredentials(c.CredsFile))
	case c.NKeySeedFile != "":
		opt, err := nats.NkeyOptionFromSeed(c.NKeySeedFile)
		if err != nil {
			return nil, fmt.Errorf("read nkey seed: %w", err)
		}
		opts = append(opts, opt)
	}
	if c.TLS || c.CAFile != "" || c.CertFile != "" {
		opts = append(opts, nats.Secure(&tls.Config{MinVersion: tls.VersionTLS12}))
		if c.CAFile != "" {
			opts = append(opts, nats.RootCAs(c.CAFile))
		}
		if c.CertFile != "" || c.KeyFile != "" {
			opts = append(opts, nats.ClientCert(c.CertFile, c.KeyFile))
		}
	}

	return append(opts, extra...), nil
}

// subscription is the NATS subscription of a room, shared by everything on this node that follows it
type subscription struct {
	sub   *nats.Subscription
	users int
}

// Bus implements wshub.Bus
type Bus struct {
	nc          *nats.Conn
	onReconnect func()
	logger      *otelzap.Logger
	prefix      string
	// local holds the subscribers on this node and delivers to them
	local *wshub.MemoryBus

	mu    sync.Mutex
	rooms map[[2]string]*subscription
}

var _ wshub.Bus = (*Bus)(nil)

// message is what is sent in a NATS message
type message struct {
	Kind   string `json:"k,omitempty"`
	Origin string `json:"o,omitempty"`
	Data   []byte `json:"d,omitempty"`
}

// New connects to NATS, failing if no server can be reached. Once connected, it keeps trying to reconnect.
func New(config Config, logger *otelzap.Logger) (*Bus, error) {
	if strings.TrimSpace(config.URLs) == "" {
		return nil, errors.New("no NATS server given")
	}
	if config.Name == "" {
		config.Name = "thunderdome"
	}
	b := &Bus{
		logger: logger, onReconnect: config.OnReconnect, prefix: strings.Trim(config.Prefix, "."), local: wshub.NewMemoryBus(),
		rooms: make(map[[2]string]*subscription),
	}
	if b.prefix == "" {
		b.prefix = DefaultPrefix
	}

	opts, err := config.options(
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			logger.Warn("websocket bus disconnected from NATS", zap.Error(err))
		}),
		nats.ReconnectHandler(func(c *nats.Conn) {
			logger.Info("websocket bus reconnected to NATS", zap.String("server", redact(c.ConnectedUrl())))
			if b.onReconnect != nil {
				b.onReconnect()
			}
			b.resync()
		}),
	)
	if err != nil {
		return nil, err
	}
	if b.nc, err = nats.Connect(config.URLs, opts...); err != nil {
		return nil, fmt.Errorf("connect to NATS: %w", err)
	}

	return b, nil
}

// redact is the server address without the credentials it may carry
func redact(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}

	return u.Redacted()
}

// token makes text safe to be one token of a subject, which can't hold dots, wildcards or whitespace
func token(text string) string {
	var out strings.Builder
	for _, r := range text {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			out.WriteRune(r)
		default:
			fmt.Fprintf(&out, "~%x~", r)
		}
	}
	if out.Len() == 0 {
		return "~~"
	}

	return out.String()
}

func (b *Bus) subject(namespace string, room string) string {
	return b.prefix + "." + token(namespace) + "." + token(room)
}

func (b *Bus) encode(e wshub.Envelope) ([]byte, error) {
	return json.Marshal(message{Kind: e.Kind, Origin: e.Origin, Data: e.Data})
}

// Publish delivers the envelope to this node's subscribers at once, and sends it to the other nodes
func (b *Bus) Publish(ctx context.Context, e wshub.Envelope) error {
	if err := b.local.Publish(ctx, e); err != nil {
		return err
	}

	payload, err := b.encode(e)
	if err != nil {
		return fmt.Errorf("encode websocket envelope: %w", err)
	}
	if int64(len(payload)) > b.nc.MaxPayload() {
		return fmt.Errorf("%w: %d bytes, the server takes %d", ErrTooLarge, len(payload), b.nc.MaxPayload())
	}
	if err := b.nc.Publish(b.subject(e.Namespace, e.Room), payload); err != nil {
		return fmt.Errorf("publish websocket envelope: %w", err)
	}

	return nil
}

// Subscribe follows the room, on the server too once the first subscriber on this node does
func (b *Bus) Subscribe(namespace string, room string, handle func(wshub.Envelope)) (func(), error) {
	key := [2]string{namespace, room}

	b.mu.Lock()
	held := b.rooms[key]
	if held == nil {
		sub, err := b.nc.Subscribe(b.subject(namespace, room), func(m *nats.Msg) {
			var received message
			if err := json.Unmarshal(m.Data, &received); err != nil {
				b.logger.Error("websocket bus message not understood", zap.Error(err), zap.String("room_id", room))
				return
			}
			_ = b.local.Publish(context.Background(), wshub.Envelope{
				Kind: received.Kind, Namespace: namespace, Room: room, Origin: received.Origin, Data: received.Data,
			})
		})
		if err != nil {
			b.mu.Unlock()
			return nil, fmt.Errorf("follow websocket room: %w", err)
		}
		held = &subscription{sub: sub}
		b.rooms[key] = held
	}
	held.users++
	first := held.users == 1
	b.mu.Unlock()

	if first {
		// what another node publishes next must find this subscription on the server
		if err := b.nc.FlushTimeout(flushTimeout); err != nil {
			b.logger.Warn("websocket bus could not confirm following a room", zap.Error(err), zap.String("room_id", room))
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
			if held.users--; held.users == 0 {
				_ = held.sub.Unsubscribe()
				delete(b.rooms, key)
			}
		})
	}, nil
}

// resync asks the other nodes for who they have in every room this one follows, after a gap in what it heard
func (b *Bus) resync() {
	b.mu.Lock()
	keys := make([][2]string, 0, len(b.rooms))
	for key := range b.rooms {
		keys = append(keys, key)
	}
	b.mu.Unlock()

	for _, key := range keys {
		payload, err := b.encode(wshub.Envelope{Kind: wshub.KindPresenceSync})
		if err == nil {
			err = b.nc.Publish(b.subject(key[0], key[1]), payload)
		}
		if err != nil {
			b.logger.Error("websocket bus resync failed", zap.Error(err), zap.String("room_id", key[1]))
		}
	}
}

// Close disconnects from NATS and drops every subscription
func (b *Bus) Close() error {
	err := b.nc.Drain()
	b.mu.Lock()
	b.rooms = make(map[[2]string]*subscription)
	b.mu.Unlock()
	if localErr := b.local.Close(); err == nil {
		err = localErr
	}

	return err
}

// Ping reports whether the connection to NATS is up
func (b *Bus) Ping(_ context.Context) error {
	if status := b.nc.Status(); status != nats.CONNECTED {
		return fmt.Errorf("the websocket bus is %s to NATS", strings.ToLower(status.String()))
	}

	return nil
}
