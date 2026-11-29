package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("CONTROL_ROOM_ADDR", "")
	t.Setenv("SPIRE_SERVER_SOCKET", "")
	t.Setenv("CONTROL_ROOM_REQUEST_TIMEOUT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ListenAddr != ":8080" {
		t.Errorf("ListenAddr = %q, want %q", cfg.ListenAddr, ":8080")
	}
	if cfg.SpireServerSocket != "/run/spire/server/api.sock" {
		t.Errorf("SpireServerSocket = %q", cfg.SpireServerSocket)
	}
	if cfg.RequestTimeout != 5*time.Second {
		t.Errorf("RequestTimeout = %s, want 5s", cfg.RequestTimeout)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("CONTROL_ROOM_ADDR", "127.0.0.1:9000")
	t.Setenv("SPIRE_SERVER_SOCKET", "/tmp/api.sock")
	t.Setenv("CONTROL_ROOM_REQUEST_TIMEOUT", "2s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ListenAddr != "127.0.0.1:9000" || cfg.SpireServerSocket != "/tmp/api.sock" || cfg.RequestTimeout != 2*time.Second {
		t.Errorf("overrides not applied: %+v", cfg)
	}
}

func TestLoadRejectsBadTimeout(t *testing.T) {
	for _, v := range []string{"soon", "-1s", "0s"} {
		t.Run(v, func(t *testing.T) {
			t.Setenv("CONTROL_ROOM_REQUEST_TIMEOUT", v)
			if _, err := Load(); err == nil {
				t.Errorf("Load() with timeout %q: want error, got nil", v)
			}
		})
	}
}
