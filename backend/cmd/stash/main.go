package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/mjmarrazzo/stash/backend/internal/app"
	"github.com/mjmarrazzo/stash/backend/internal/blob"
	"github.com/mjmarrazzo/stash/backend/internal/config"
	"github.com/mjmarrazzo/stash/backend/internal/domain"
	httpapi "github.com/mjmarrazzo/stash/backend/internal/http"
	"github.com/mjmarrazzo/stash/backend/internal/jobs"
	"github.com/mjmarrazzo/stash/backend/internal/sqlite"
	"github.com/mjmarrazzo/stash/backend/internal/thumb"
)

func main() {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "configuration error: %v\n", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(cfg.DataDir, "stash.db"))
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	repo := sqlite.NewRepository(db)
	service := app.NewService(app.ServiceConfig{
		Retention: domain.RetentionConfig{
			Default: cfg.DefaultRetention,
			Max:     cfg.MaxRetention,
			Presets: []time.Duration{
				10 * time.Minute,
				time.Hour,
				24 * time.Hour,
				7 * 24 * time.Hour,
			},
		},
		Upload:                domain.UploadConfig{MaxBytes: cfg.MaxUploadBytes},
		PublicURL:             cfg.PublicURL,
		ShareLinksEnabled:     cfg.ShareLinksEnabled,
		ThumbnailMaxDimension: cfg.ThumbnailMaxDimension,
	}, repo, blob.NewStore(filepath.Join(cfg.DataDir, "blobs")), thumb.Generator{}, app.SystemClock{}, app.CryptoTokenGenerator{})

	cleanupRunner := jobs.NewCleanupRunner(cfg.CleanupInterval, func(ctx context.Context) (app.CleanupResult, error) {
		result, err := service.RunCleanup(ctx, 100)
		if err != nil {
			logger.Warn("cleanup failed", "error", err)
			return result, err
		}
		logger.Info("cleanup finished", "deleted", result.Deleted)
		return result, nil
	})
	cleanupCtx, cleanupCancel := context.WithCancel(ctx)
	defer cleanupCancel()
	_ = cleanupRunner.Start(cleanupCtx)
	go service.WatchExpirations(cleanupCtx, repo.NextExpiry)

	server := httpapi.NewServer(service, httpapi.Config{
		AuthRequired:      cfg.AuthRequired,
		AuthSecret:        cfg.AuthSecret,
		APIToken:          cfg.APIToken,
		PublicURL:         cfg.PublicURL,
		MaxUploadBytes:    cfg.MaxUploadBytes,
		ShareLinksEnabled: cfg.ShareLinksEnabled,
		StaticDir:         filepath.Join("frontend", "build"),
	})

	logger.Info("starting stash", "addr", cfg.Addr, "dataDir", cfg.DataDir)
	if err := server.Start(cfg.Addr); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
