package config

import "strings"

// checkWsBus returns an error for a websocket bus that is missing what its driver needs, so it is found at startup and
// not when the first room opens. Settings of drivers that aren't chosen are not looked at.
func (c Config) checkWsBus() error {
	bus := c.Ws.Bus

	switch strings.ToLower(strings.TrimSpace(bus.Driver)) {
	case "", "memory", "postgres":
		return nil
	case "nats":
		if strings.TrimSpace(bus.Nats.Urls) == "" {
			return ValidationIssue{Key: "ws.bus.nats.urls", Message: "is required when ws.bus.driver=nats"}
		}
		auths := 0
		for _, set := range []bool{bus.Nats.Token != "", bus.Nats.User != "", bus.Nats.CredsFile != "", bus.Nats.NkeySeedFile != ""} {
			if set {
				auths++
			}
		}
		if auths > 1 {
			return ValidationIssue{
				Key:     "ws.bus.nats",
				Message: "use only one of token, user and password, creds_file and nkey_seed_file",
			}
		}

		return nil
	case "redis":
		r := bus.Redis
		modes := 0
		for _, set := range []bool{r.Url != "", r.SentinelMasterName != "", len(r.ClusterAddrs) > 0} {
			if set {
				modes++
			}
		}
		if modes != 1 {
			return ValidationIssue{
				Key:     "ws.bus.redis",
				Message: "give exactly one of url, sentinel_master_name with sentinel_addrs, and cluster_addrs when ws.bus.driver=redis",
			}
		}
		if r.SentinelMasterName != "" && len(r.SentinelAddrs) == 0 {
			return ValidationIssue{Key: "ws.bus.redis.sentinel_addrs", Message: "is required with sentinel_master_name"}
		}

		return nil
	default:
		return ValidationIssue{Key: "ws.bus.driver", Message: "must be memory, postgres, nats or redis"}
	}
}

// WsBusShared is whether the websocket bus connects this instance to others, which then share the database
func (c Config) WsBusShared() bool {
	switch strings.ToLower(strings.TrimSpace(c.Ws.Bus.Driver)) {
	case "", "memory":
		return false
	default:
		return true
	}
}
