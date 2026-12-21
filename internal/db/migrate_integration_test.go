package db_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
)

// emptyDatabase creates a database with nothing in it, dropped afterwards, and returns how to reach it
func emptyDatabase(t *testing.T) *db.Config {
	t.Helper()

	host := os.Getenv("TEST_DB_HOST")
	if host == "" {
		t.Skip("TEST_DB_HOST is not set")
	}
	port := 5432
	if p := os.Getenv("TEST_DB_PORT"); p != "" {
		var err error
		port, err = strconv.Atoi(p)
		require.NoError(t, err)
	}
	admin, err := sql.Open("pgx", fmt.Sprintf(
		"host=%s port=%d user=thor password=odinson dbname=thunderdome sslmode=disable", host, port))
	require.NoError(t, err)
	t.Cleanup(func() { _ = admin.Close() })

	name := fmt.Sprintf("thunderdome_test_%d", time.Now().UnixNano())
	_, err = admin.Exec(`CREATE DATABASE ` + name)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := admin.Exec(`DROP DATABASE ` + name + ` WITH (FORCE)`)
		assert.NoError(t, err)
	})

	return &db.Config{
		Host: host, Port: port, User: "thor", Password: "odinson", Name: name, SSLMode: "disable",
		MaxOpenConns: 20, MaxIdleConns: 20, ConnMaxLifetime: 5,
	}
}

func TestInstancesStartingTogetherMigrateOnce(t *testing.T) {
	config := emptyDatabase(t)
	core, logs := observer.New(zapcore.InfoLevel)
	logger := otelzap.New(zap.New(core))

	// as instances do when an orchestrator starts several together
	var wg sync.WaitGroup
	services := make([]*db.Service, 4)
	for i := range services {
		wg.Add(1)
		go func() {
			defer wg.Done()
			services[i] = db.New("", config, logger, true)
		}()
	}
	wg.Wait()
	t.Cleanup(func() {
		for _, s := range services {
			_ = s.DB.Close()
		}
	})

	for _, entry := range logs.All() {
		assert.NotEqual(t, "migrations error", entry.Message, "%v", entry.ContextMap())
	}
	version, err := services[0].MigrateVersion(context.Background())
	require.NoError(t, err)
	assert.Positive(t, version)
	var users int
	require.NoError(t, services[0].DB.QueryRow(`SELECT count(*) FROM thunderdome.users`).Scan(&users))
}

func TestMigratingWaitsForAnotherInstance(t *testing.T) {
	config := emptyDatabase(t)
	// a first instance migrates and is then left alone, so the next has nothing to apply
	first := db.New("", config, otelzap.New(zap.NewNop()), true)
	t.Cleanup(func() { _ = first.DB.Close() })
	second := db.New("", config, otelzap.New(zap.NewNop()), false)
	t.Cleanup(func() { _ = second.DB.Close() })

	// another instance is in the middle of migrating, which is a session holding the lock
	other, err := first.DB.Conn(context.Background())
	require.NoError(t, err)
	defer func() { _ = other.Close() }()
	lockKey := int64(0x74646f6d65)
	_, err = other.ExecContext(context.Background(), `SELECT pg_advisory_lock($1)`, lockKey)
	require.NoError(t, err)

	done := make(chan error, 1)
	go func() { done <- second.MigrateUp() }()

	select {
	case err := <-done:
		t.Fatalf("migrated while another instance held the lock: %v", err)
	case <-time.After(500 * time.Millisecond):
	}

	_, err = other.ExecContext(context.Background(), `SELECT pg_advisory_unlock($1)`, lockKey)
	require.NoError(t, err)
	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-time.After(10 * time.Second):
		t.Fatal("still waiting after the lock was released")
	}
}
