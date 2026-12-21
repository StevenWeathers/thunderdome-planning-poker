package cmd

import (
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/config"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// newLogger returns a JSON logger at info level, which loadConfig changes to the configured level.
func newLogger(version string, options ...zap.Option) (*zap.Logger, zap.AtomicLevel) {
	cfg := zap.NewProductionConfig()
	options = append([]zap.Option{zap.Fields(zap.String("version", version))}, options...)
	zlog, _ := cfg.Build(options...)

	return zlog, cfg.Level
}

// loadConfig reads the configuration and applies its log level to the logger.
func loadConfig(logger *otelzap.Logger, level zap.AtomicLevel) config.Config {
	c := config.InitConfig(logger)

	configured, err := zapcore.ParseLevel(c.Log.Level)
	if err != nil {
		logger.Fatal("invalid configuration: log.level must be debug, info, warn or error", zap.Error(err))
	}
	level.SetLevel(configured)

	return c
}
