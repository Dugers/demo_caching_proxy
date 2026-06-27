package app

import (
	"caching_proxy/internal/cache"
	"caching_proxy/internal/cache/repository/memory"
	"caching_proxy/internal/client"
	"caching_proxy/internal/server"
	"log/slog"
	"net/http"
	"os"
	"time"
)

type App struct{}

func New() *App {
	return &App{}
}

func (a *App) Run(origin string, port int, ttl, timeout time.Duration) error {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cacheService := cache.New(memory.New(ttl))
	httpClient := client.New(&http.Client{}, timeout)
	srv := server.New(cacheService, httpClient, logger)

	if err := srv.Run(origin, port, ttl); err != nil {
		logger.Error("Server stopped with error", "error", err)
		return err
	}
	return nil
}
