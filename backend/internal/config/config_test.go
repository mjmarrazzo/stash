package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(map[string]string{
		"STASH_AUTH_SECRET": "secret",
	})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Addr != ":8080" {
		t.Fatalf("Addr = %q", cfg.Addr)
	}
	if cfg.DataDir != "/data" {
		t.Fatalf("DataDir = %q", cfg.DataDir)
	}
	if cfg.DefaultRetention != 24*time.Hour {
		t.Fatalf("DefaultRetention = %v", cfg.DefaultRetention)
	}
	if cfg.MaxRetention != 30*24*time.Hour {
		t.Fatalf("MaxRetention = %v", cfg.MaxRetention)
	}
	if cfg.MaxUploadBytes != 25*1024*1024 {
		t.Fatalf("MaxUploadBytes = %d", cfg.MaxUploadBytes)
	}
	if !cfg.AuthRequired {
		t.Fatal("AuthRequired default = false")
	}
}

func TestLoadRequiresSecretWhenAuthRequired(t *testing.T) {
	if _, err := Load(map[string]string{}); err == nil {
		t.Fatal("Load accepted auth-required config without secret")
	}
}

func TestLoadAllowsExplicitAnonymousMode(t *testing.T) {
	cfg, err := Load(map[string]string{
		"STASH_AUTH_REQUIRED": "false",
	})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.AuthRequired {
		t.Fatal("AuthRequired = true")
	}
}

func TestLoadRejectsInvalidRetention(t *testing.T) {
	_, err := Load(map[string]string{
		"STASH_AUTH_SECRET":       "secret",
		"STASH_DEFAULT_RETENTION": "48h",
		"STASH_MAX_RETENTION":     "24h",
	})
	if err == nil {
		t.Fatal("Load accepted default retention above max")
	}
}

func TestLoadRejectsInvalidUploadLimit(t *testing.T) {
	_, err := Load(map[string]string{
		"STASH_AUTH_SECRET":      "secret",
		"STASH_MAX_UPLOAD_BYTES": "0",
	})
	if err == nil {
		t.Fatal("Load accepted zero upload limit")
	}
}
