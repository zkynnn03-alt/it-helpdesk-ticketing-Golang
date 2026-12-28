package config

import (
	"testing"
	"time"
)

func TestLoadUsesDatabaseEnvironment(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("HTTP_READ_HEADER_TIMEOUT", "")
	t.Setenv("HTTP_READ_TIMEOUT", "")
	t.Setenv("HTTP_WRITE_TIMEOUT", "")
	t.Setenv("HTTP_IDLE_TIMEOUT", "")
	t.Setenv("HTTP_SHUTDOWN_TIMEOUT", "")
	t.Setenv("AUTH_SESSION_DIR", "")
	t.Setenv("AUTH_SESSION_LIFETIME", "")
	t.Setenv("AUTH_REMEMBER_SESSION_LIFETIME", "")
	t.Setenv("AUTH_COOKIE_SECURE", "")
	t.Setenv("TICKET_LOCK_MINUTES", "")
	t.Setenv("APP_ENV", "local")
	t.Setenv("DB_HOST", "db.example")
	t.Setenv("DB_PORT", "3307")
	t.Setenv("DB_DATABASE", "helpdesk")
	t.Setenv("DB_USERNAME", "app")
	t.Setenv("DB_PASSWORD", "test-password")
	t.Setenv("DB_CONNECT_TIMEOUT", "2s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Address != "127.0.0.1:6060" {
		t.Errorf("Address = %q, want 127.0.0.1:6060", cfg.Address)
	}
	if cfg.SessionDirectory != "./storage/sessions" ||
		cfg.SessionLifetime != 2*time.Hour ||
		cfg.RememberSessionLifetime != 30*24*time.Hour ||
		cfg.SessionCookieSecure ||
		cfg.TicketLockMinutes != 30 {
		t.Error("session configuration does not match the development defaults")
	}
	if cfg.Database.Host != "db.example" ||
		cfg.Database.Port != "3307" ||
		cfg.Database.Name != "helpdesk" ||
		cfg.Database.User != "app" ||
		cfg.Database.ConnectTimeout != 2*time.Second {
		t.Errorf("database config does not match the configured host, port, name, user, and timeout")
	}
	if cfg.Database.Password != "test-password" {
		t.Error("database password was not loaded from the environment")
	}
}

func TestLoadParsesAuthenticationSessionSettings(t *testing.T) {
	t.Setenv("AUTH_SESSION_DIR", "private/sessions")
	t.Setenv("AUTH_SESSION_LIFETIME", "45m")
	t.Setenv("AUTH_REMEMBER_SESSION_LIFETIME", "72h")
	t.Setenv("AUTH_COOKIE_SECURE", "true")
	t.Setenv("TICKET_LOCK_MINUTES", "45")
	t.Setenv("APP_ENV", "local")
	t.Setenv("HTTP_READ_HEADER_TIMEOUT", "")
	t.Setenv("HTTP_READ_TIMEOUT", "")
	t.Setenv("HTTP_WRITE_TIMEOUT", "")
	t.Setenv("HTTP_IDLE_TIMEOUT", "")
	t.Setenv("HTTP_SHUTDOWN_TIMEOUT", "")
	t.Setenv("DB_CONNECT_TIMEOUT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.SessionDirectory != "private/sessions" ||
		cfg.SessionLifetime != 45*time.Minute ||
		cfg.RememberSessionLifetime != 72*time.Hour ||
		!cfg.SessionCookieSecure ||
		cfg.TicketLockMinutes != 45 {
		t.Fatalf("authentication session settings were not parsed: %#v", cfg)
	}
}

func TestLoadUsesProductionPasswordPolicy(t *testing.T) {
	t.Setenv("APP_ENV", "production")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.PasswordMinimumLength != 12 || !cfg.RequireComplexPassword || !cfg.CheckUncompromisedPassword {
		t.Fatalf("production password policy = %#v", cfg)
	}
}

func TestLoadMapsLaravelBroadcastEnvironment(t *testing.T) {
	t.Setenv("BROADCAST_CONNECTION", "reverb")
	t.Setenv("BROADCAST_DRIVER", "")
	t.Setenv("REVERB_HOST", "socket.example")
	t.Setenv("REVERB_PORT", "8081")
	t.Setenv("REVERB_SCHEME", "https")
	t.Setenv("REVERB_APP_ID", "reverb-app")
	t.Setenv("REVERB_APP_KEY", "reverb-key")
	t.Setenv("REVERB_APP_SECRET", "reverb-secret")
	t.Setenv("REDIS_CONNECTION", "cache")
	t.Setenv("REDIS_CACHE_DB", "5")
	t.Setenv("REDIS_PREFIX", "tickets:")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Broadcast.Driver != "reverb" ||
		cfg.Broadcast.PusherHost != "socket.example" ||
		cfg.Broadcast.PusherPort != "8081" ||
		cfg.Broadcast.PusherScheme != "https" ||
		cfg.Broadcast.PusherAppID != "reverb-app" ||
		cfg.Broadcast.PusherKey != "reverb-key" ||
		cfg.Broadcast.PusherSecret != "reverb-secret" ||
		cfg.Broadcast.RedisDatabase != "5" ||
		cfg.Broadcast.RedisPrefix != "tickets:" {
		t.Fatalf("broadcast config = %#v", cfg.Broadcast)
	}
}

func TestLoadRejectsInvalidTicketLockMinutes(t *testing.T) {
	t.Setenv("TICKET_LOCK_MINUTES", "0")
	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted a ticket lock duration below the supported range")
	}
}

func TestLoadRejectsInvalidSessionSettings(t *testing.T) {
	t.Setenv("AUTH_SESSION_LIFETIME", "not-a-duration")
	t.Setenv("AUTH_COOKIE_SECURE", "not-a-boolean")
	t.Setenv("HTTP_READ_HEADER_TIMEOUT", "")
	t.Setenv("HTTP_READ_TIMEOUT", "")
	t.Setenv("HTTP_WRITE_TIMEOUT", "")
	t.Setenv("HTTP_IDLE_TIMEOUT", "")
	t.Setenv("HTTP_SHUTDOWN_TIMEOUT", "")
	t.Setenv("DB_CONNECT_TIMEOUT", "")

	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted an invalid session lifetime")
	}

	t.Setenv("AUTH_SESSION_LIFETIME", "")
	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted an invalid cookie security setting")
	}
}
