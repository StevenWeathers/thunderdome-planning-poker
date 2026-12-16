// Package wsbus makes the cluster of a node from its configuration, choosing the driver of the websocket bus.
package wsbus

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/natsbus"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/pgbus"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/redisbus"
)

// The drivers of the websocket bus
const (
	// DriverMemory keeps rooms in the process, so there can be only one instance
	DriverMemory = "memory"
	// DriverPostgres uses LISTEN/NOTIFY of the database the app already needs
	DriverPostgres = "postgres"
	DriverNATS     = "nats"
	DriverRedis    = "redis"
)

// Config chooses the driver and holds the settings of each
type Config struct {
	// Driver is one of the Driver constants, memory when empty
	Driver string
	// PostgresDSN is what the postgres driver's listening connection connects with, the app's own database when empty.
	// It must reach PostgreSQL directly and not through PgBouncer in transaction pooling mode.
	PostgresDSN string
	NATS        natsbus.Config
	Redis       redisbus.Config
	// Claims makes the claim store of a game. Required for every driver but memory, as claims have to be seen by every
	// node whichever the bus, and where they are kept is not the bus's to decide.
	Claims func(namespace string) wshub.ClaimStore
}

// New connects the bus the configuration names, and returns the cluster the hubs share. It returns none for the memory
// driver. db and dsn are how the postgres driver reaches the database.
func New(ctx context.Context, config Config, db *sql.DB, dsn string, logger *otelzap.Logger) (*wshub.Cluster, error) {
	driver := strings.ToLower(strings.TrimSpace(config.Driver))

	if driver != "" && driver != DriverMemory && config.Claims == nil {
		return nil, errors.New("websocket bus needs a claim store, which every node must share")
	}

	counters := &wshub.Counters{}
	var bus wshub.Bus
	var err error
	switch driver {
	case "", DriverMemory:
		return nil, nil
	case DriverPostgres:
		if config.PostgresDSN != "" {
			dsn = config.PostgresDSN
		}
		bus, err = pgbus.New(ctx, dsn, db, logger, pgbus.WithOnReconnect(counters.Reconnected))
	case DriverNATS:
		bus, err = natsbus.New(withReconnect(config.NATS, counters), logger)
	case DriverRedis:
		bus, err = redisbus.New(ctx, withReconnectRedis(config.Redis, counters), logger)
	default:
		return nil, fmt.Errorf("ws.bus.driver %q is not one of memory, postgres, nats and redis", config.Driver)
	}
	if err != nil {
		return nil, fmt.Errorf("websocket bus %s: %w", driver, err)
	}

	return &wshub.Cluster{Bus: bus, Claims: config.Claims, Counters: counters}, nil
}

func withReconnect(config natsbus.Config, counters *wshub.Counters) natsbus.Config {
	config.OnReconnect = counters.Reconnected

	return config
}

func withReconnectRedis(config redisbus.Config, counters *wshub.Counters) redisbus.Config {
	config.OnReconnect = counters.Reconnected

	return config
}
