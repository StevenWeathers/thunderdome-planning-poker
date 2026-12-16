package wsbus

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/natsbus"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/redisbus"
)

func TestNew(t *testing.T) {
	ctx := context.Background()
	logger := otelzap.New(zap.NewNop())

	t.Run("memory and nothing keep rooms in the process", func(t *testing.T) {
		for _, driver := range []string{"", "memory", " Memory "} {
			cluster, err := New(ctx, Config{Driver: driver}, nil, "", logger)
			require.NoError(t, err)
			assert.Nil(t, cluster)
		}
	})

	t.Run("a driver that doesn't exist is refused", func(t *testing.T) {
		_, err := New(ctx, Config{Driver: "kafka"}, nil, "", logger)
		assert.ErrorContains(t, err, "kafka")
	})

	t.Run("a bus that can't be reached stops startup, naming the driver", func(t *testing.T) {
		_, err := New(ctx, Config{Driver: "nats", NATS: natsbus.Config{URLs: "nats://127.0.0.1:1"}}, nil, "", logger)
		assert.ErrorContains(t, err, "nats")

		_, err = New(ctx, Config{Driver: "redis", Redis: redisbus.Config{URL: "redis://127.0.0.1:1"}}, nil, "", logger)
		assert.ErrorContains(t, err, "redis")
	})

	t.Run("a postgres DSN that doesn't parse is refused", func(t *testing.T) {
		_, err := New(ctx, Config{Driver: "postgres", PostgresDSN: "port=notanumber"}, nil, "", logger)
		assert.ErrorContains(t, err, "postgres")
	})
}
