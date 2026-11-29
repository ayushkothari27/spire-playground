// Package config loads Control Room settings from environment variables.
//
// Every setting has a default that matches deploy/docker-compose.yml, so the
// app runs with no configuration inside the provided stack.
package config

import (
	"fmt"
	"os"
	"time"
)

// Config holds all runtime settings for the Control Room server.
type Config struct {
	// ListenAddr is the address the HTTP server binds to, e.g. ":8080".
	ListenAddr string

	// SpireServerSocket is the path to the SPIRE server's admin API socket.
	SpireServerSocket string

	// RequestTimeout caps how long a single call to SPIRE may take.
	RequestTimeout time.Duration
}

// Load reads the configuration from the environment and validates it.
func Load() (Config, error) {
	cfg := Config{
		ListenAddr:        getenv("CONTROL_ROOM_ADDR", ":8080"),
		SpireServerSocket: getenv("SPIRE_SERVER_SOCKET", "/run/spire/server/api.sock"),
		RequestTimeout:    5 * time.Second,
	}

	if v := os.Getenv("CONTROL_ROOM_REQUEST_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("CONTROL_ROOM_REQUEST_TIMEOUT: %w", err)
		}
		cfg.RequestTimeout = d
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// validate rejects settings that would make the server fail later in confusing ways.
func (c Config) validate() error {
	if c.ListenAddr == "" {
		return fmt.Errorf("CONTROL_ROOM_ADDR must not be empty")
	}
	if c.SpireServerSocket == "" {
		return fmt.Errorf("SPIRE_SERVER_SOCKET must not be empty")
	}
	if c.RequestTimeout <= 0 {
		return fmt.Errorf("CONTROL_ROOM_REQUEST_TIMEOUT must be positive, got %s", c.RequestTimeout)
	}
	return nil
}

// getenv returns the value of key, or def when it is unset or empty.
func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
