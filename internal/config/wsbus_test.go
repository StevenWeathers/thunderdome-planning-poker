package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWsBusSettingsAreCheckedAtStartup(t *testing.T) {
	tests := []struct {
		name    string
		bus     WsBus
		wantKey string
	}{
		{name: "nothing set keeps rooms in the process"},
		{name: "memory", bus: WsBus{Driver: "memory"}},
		{name: "postgres needs nothing more", bus: WsBus{Driver: "postgres"}},
		{name: "the driver is not case sensitive", bus: WsBus{Driver: " NATS ", Nats: WsBusNats{Urls: "nats://x"}}},
		{name: "nats", bus: WsBus{Driver: "nats", Nats: WsBusNats{Urls: "nats://x", Token: "t"}}},
		{name: "nats without servers", bus: WsBus{Driver: "nats"}, wantKey: "ws.bus.nats.urls"},
		{name: "nats with two ways to sign in", bus: WsBus{Driver: "nats", Nats: WsBusNats{Urls: "x", Token: "t", User: "u"}},
			wantKey: "ws.bus.nats"},
		{name: "redis by url", bus: WsBus{Driver: "redis", Redis: WsBusRedis{Url: "redis://x"}}},
		{name: "redis by sentinel", bus: WsBus{Driver: "redis", Redis: WsBusRedis{
			SentinelMasterName: "m", SentinelAddrs: []string{"a:1"}}}},
		{name: "redis by cluster", bus: WsBus{Driver: "redis", Redis: WsBusRedis{ClusterAddrs: []string{"a:1"}}}},
		{name: "redis with nothing to reach", bus: WsBus{Driver: "redis"}, wantKey: "ws.bus.redis"},
		{name: "redis with two ways to reach", bus: WsBus{Driver: "redis", Redis: WsBusRedis{
			Url: "redis://x", ClusterAddrs: []string{"a:1"}}}, wantKey: "ws.bus.redis"},
		{name: "sentinel without sentinels", bus: WsBus{Driver: "redis", Redis: WsBusRedis{SentinelMasterName: "m"}},
			wantKey: "ws.bus.redis.sentinel_addrs"},
		{name: "somewhere else", bus: WsBus{Driver: "kafka"}, wantKey: "ws.bus.driver"},
		// settings of a driver that isn't chosen are for switching to it later
		{name: "redis settings with the memory driver", bus: WsBus{Driver: "memory", Redis: WsBusRedis{SentinelMasterName: "m"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Config{Ws: Ws{Bus: tt.bus}}.CheckStartup()

			if tt.wantKey == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, tt.wantKey)
			}
		})
	}
}
