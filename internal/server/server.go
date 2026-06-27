package server

import (
	"caching_proxy/internal/domain"
	"context"
	"log/slog"
)

type CacheService interface {
	Get(URL string, method string) (*domain.HTTPMessage, error)
	Set(message domain.HTTPMessage) error
	Clear() error
}

type Client interface {
	Do(ctx context.Context, reqMessage *domain.HTTPMessage) (*domain.HTTPMessage, error)
}

type Server struct {
	cacheService CacheService
	client       Client
	logger       *slog.Logger
}

func New(cacheService CacheService, client Client, logger *slog.Logger) *Server {
	return &Server{
		cacheService: cacheService,
		client:       client,
		logger:       logger,
	}
}
