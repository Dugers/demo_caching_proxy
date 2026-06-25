package server

import (
	"caching_proxy/internal/domain"
	"log/slog"
	"net/http"
)

type CacheService interface {
	Get(URL string, method string) (*domain.ResponseSnapshot, error)
	Set(snap domain.ResponseSnapshot) error
}
type Client interface {
	Do(req *http.Request) (*http.Response, error)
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
