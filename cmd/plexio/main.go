package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Airsane/plexio-go/internal/cache"
	"github.com/Airsane/plexio-go/internal/config"
	"github.com/Airsane/plexio-go/internal/httpapi"
	"github.com/Airsane/plexio-go/internal/plex"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	settings, err := config.LoadSettings()
	if err != nil {
		logger.Error("invalid settings", "error", err)
		os.Exit(1)
	}
	var c cache.Cache = cache.NewMemory(24 * time.Hour)
	if settings.CacheType == "redis" {
		if redisErr := buildRedis(settings); redisErr == nil {
			c = cache.Fallback{Primary: redisCache, Secondary: c}
		} else {
			logger.Warn("redis unavailable; using memory cache")
		}
	}
	defer c.Close(context.Background())
	p := plex.NewClient(settings.PlexTimeout, settings.MatchingToken)
	api := httpapi.New(p, c, settings, logger)
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":80"
	}
	server := &http.Server{Addr: addr, Handler: api.Handler(settings.StaticDir), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 120 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		logger.Info("server started", "address", addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped", "error", err)
			os.Exit(1)
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdown)
}

var redisCache cache.Cache

func buildRedis(s config.Settings) error {
	r, err := cache.NewRedis(s.RedisURL, 24*time.Hour)
	if err != nil {
		return err
	}
	redisCache = r
	return nil
}
