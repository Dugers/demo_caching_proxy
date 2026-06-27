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

func (a *App) Run(origin string, port, ttl int, timeout int) error {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	cacheRepository := memory.New(ttl)
	cacheService := cache.New(cacheRepository)
	httpClient := &http.Client{
		Timeout: 10 * time.Second,
	}
	client := client.New(httpClient, timeout)
	server := server.New(cacheService, client, logger)

	if err := server.Run(origin, port, ttl); err != nil {
		logger.Error("Server stopped with error", "error", err)
		return err
	}
	return nil
}

func New() *App {
	return &App{}
}
