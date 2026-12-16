package wsbus

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

func TestNew(t *testing.T) {
	logger := otelzap.New(zap.NewNop())

	t.Run("the memory driver makes no cluster, and needs no claim store", func(t *testing.T) {
		for _, driver := range []string{"", "memory", " Memory "} {
			cluster, err := New(context.Background(), Config{Driver: driver}, nil, "", logger)
			require.NoError(t, err)
			assert.Nil(t, cluster)
		}
	})

	t.Run("a shared bus is refused without a claim store to share", func(t *testing.T) {
		for _, driver := range []string{DriverPostgres, DriverNATS, DriverRedis} {
			_, err := New(context.Background(), Config{Driver: driver}, nil, "", logger)
			assert.ErrorContains(t, err, "claim store", driver)
		}
	})
}
