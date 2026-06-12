package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr                  string
	DataDir               string
	PublicURL             string
	AuthRequired          bool
	AuthSecret            string
	APIToken              string
	ShareLinksEnabled     bool
	DefaultRetention      time.Duration
	MaxRetention          time.Duration
	CleanupInterval       time.Duration
	MaxUploadBytes        int64
	LogLevel              string
	LogFormat             string
	ThumbnailMaxDimension int
}

func LoadFromEnv() (Config, error) {
	return Load(map[string]string{
		"STASH_ADDR":                    os.Getenv("STASH_ADDR"),
		"STASH_DATA_DIR":                os.Getenv("STASH_DATA_DIR"),
		"STASH_PUBLIC_URL":              os.Getenv("STASH_PUBLIC_URL"),
		"STASH_AUTH_REQUIRED":           os.Getenv("STASH_AUTH_REQUIRED"),
		"STASH_AUTH_SECRET":             os.Getenv("STASH_AUTH_SECRET"),
		"STASH_API_TOKEN":               os.Getenv("STASH_API_TOKEN"),
		"STASH_SHARE_LINKS_ENABLED":     os.Getenv("STASH_SHARE_LINKS_ENABLED"),
		"STASH_DEFAULT_RETENTION":       os.Getenv("STASH_DEFAULT_RETENTION"),
		"STASH_MAX_RETENTION":           os.Getenv("STASH_MAX_RETENTION"),
		"STASH_CLEANUP_INTERVAL":        os.Getenv("STASH_CLEANUP_INTERVAL"),
		"STASH_MAX_UPLOAD_BYTES":        os.Getenv("STASH_MAX_UPLOAD_BYTES"),
		"STASH_LOG_LEVEL":               os.Getenv("STASH_LOG_LEVEL"),
		"STASH_LOG_FORMAT":              os.Getenv("STASH_LOG_FORMAT"),
		"STASH_THUMBNAIL_MAX_DIMENSION": os.Getenv("STASH_THUMBNAIL_MAX_DIMENSION"),
	})
}

func Load(env map[string]string) (Config, error) {
	cfg := Config{
		Addr:                  get(env, "STASH_ADDR", ":8080"),
		DataDir:               get(env, "STASH_DATA_DIR", "/data"),
		PublicURL:             strings.TrimRight(get(env, "STASH_PUBLIC_URL", ""), "/"),
		AuthRequired:          getBool(env, "STASH_AUTH_REQUIRED", true),
		AuthSecret:            get(env, "STASH_AUTH_SECRET", ""),
		APIToken:              get(env, "STASH_API_TOKEN", ""),
		ShareLinksEnabled:     getBool(env, "STASH_SHARE_LINKS_ENABLED", true),
		DefaultRetention:      getDuration(env, "STASH_DEFAULT_RETENTION", 24*time.Hour),
		MaxRetention:          getDuration(env, "STASH_MAX_RETENTION", 30*24*time.Hour),
		CleanupInterval:       getDuration(env, "STASH_CLEANUP_INTERVAL", 5*time.Minute),
		MaxUploadBytes:        getInt64(env, "STASH_MAX_UPLOAD_BYTES", 25*1024*1024),
		LogLevel:              get(env, "STASH_LOG_LEVEL", "info"),
		LogFormat:             get(env, "STASH_LOG_FORMAT", "json"),
		ThumbnailMaxDimension: int(getInt64(env, "STASH_THUMBNAIL_MAX_DIMENSION", 512)),
	}

	if cfg.Addr == "" {
		return Config{}, fmt.Errorf("STASH_ADDR is required")
	}
	if cfg.DataDir == "" {
		return Config{}, fmt.Errorf("STASH_DATA_DIR is required")
	}
	if cfg.AuthRequired && cfg.AuthSecret == "" {
		return Config{}, fmt.Errorf("STASH_AUTH_SECRET is required when auth is required")
	}
	if cfg.DefaultRetention <= 0 {
		return Config{}, fmt.Errorf("STASH_DEFAULT_RETENTION must be positive")
	}
	if cfg.MaxRetention <= 0 {
		return Config{}, fmt.Errorf("STASH_MAX_RETENTION must be positive")
	}
	if cfg.DefaultRetention > cfg.MaxRetention {
		return Config{}, fmt.Errorf("STASH_DEFAULT_RETENTION must be <= STASH_MAX_RETENTION")
	}
	if cfg.MaxUploadBytes <= 0 {
		return Config{}, fmt.Errorf("STASH_MAX_UPLOAD_BYTES must be positive")
	}
	if cfg.CleanupInterval <= 0 {
		return Config{}, fmt.Errorf("STASH_CLEANUP_INTERVAL must be positive")
	}
	if cfg.ThumbnailMaxDimension <= 0 {
		return Config{}, fmt.Errorf("STASH_THUMBNAIL_MAX_DIMENSION must be positive")
	}

	return cfg, nil
}

func get(env map[string]string, key string, fallback string) string {
	if value, ok := env[key]; ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

func getBool(env map[string]string, key string, fallback bool) bool {
	value, ok := env[key]
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}
	return parsed
}

func getDuration(env map[string]string, key string, fallback time.Duration) time.Duration {
	value, ok := env[key]
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}
	return parsed
}

func getInt64(env map[string]string, key string, fallback int64) int64 {
	value, ok := env[key]
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}
