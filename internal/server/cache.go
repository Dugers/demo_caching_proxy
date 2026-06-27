package server

import (
	"caching_proxy/internal/domain"
	"log/slog"
)

func (s *Server) readCache(
	reqURL string,
	method string,
	logger *slog.Logger,
) (*domain.HTTPMessage, error) {
	logger.Debug("Start reading cache")

	msg, err := s.cacheService.Get(reqURL, method)
	if err != nil {
		logger.Error("Error while reading cache", "error", err)
		return nil, err
	}

	logger.Debug("Cache read successfully")
	return msg, nil
}

func (s *Server) writeCache(
	msg *domain.HTTPMessage,
	logger *slog.Logger,
) {
	logger.Debug("Start writing cache")

	if err := s.cacheService.Set(*msg); err != nil {
		logger.Error("Error setting cache", "error", err)
		return
	}

	logger.Debug("Cache set successfully")
}
