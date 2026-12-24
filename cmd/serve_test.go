package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/config"
)

func TestWarnIfCookiesUseDefaultKey(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		warnings int
	}{
		{"default key", "strongest-avenger", 1},
		{"own key", "their own key", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core, logs := observer.New(zap.WarnLevel)
			c := config.Config{Http: config.Http{CookieHashkey: tt.key}}

			warnIfCookiesUseDefaultKey(c, otelzap.New(zap.New(core)))

			assert.Equal(t, tt.warnings, logs.Len())
		})
	}
}
