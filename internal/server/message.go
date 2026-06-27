package server

import (
	"caching_proxy/internal/client"
	"caching_proxy/internal/domain"
	"log/slog"
	"net/http"
)

type cacheStatus string

const (
	cacheHit    cacheStatus = "HIT"
	cacheMiss   cacheStatus = "MISS"
	cacheBypass cacheStatus = "BYPASS"
)

func methodIsCacheable(method string) bool {
	return method == http.MethodGet || method == http.MethodHead
}

func (s *Server) getMessage(
	r *http.Request,
	reqURL string,
	logger *slog.Logger,
) (*domain.HTTPMessage, string, error) {
	if !methodIsCacheable(r.Method) {
		msg, err := s.fetchFromOrigin(r, reqURL, logger)
		if err != nil {
			return nil, "", err
		}
		return msg, string(cacheBypass), nil
	}

	msg, err := s.readCache(reqURL, r.Method, logger)
	if err == nil && msg != nil {
		return msg, string(cacheHit), nil
	}

	msg, err = s.fetchFromOrigin(r, reqURL, logger)
	if err != nil {
		return nil, "", err
	}

	s.writeCache(msg, logger)

	return msg, string(cacheMiss), nil
}

func (s *Server) fetchFromOrigin(
	r *http.Request,
	reqURL string,
	logger *slog.Logger,
) (*domain.HTTPMessage, error) {
	reqMessage, err := domain.NewMessageFromRequest(r, reqURL)
	if err != nil {
		logger.Error("Error while creating request object", "error", err)
		return nil, err
	}

	reqMessage.Headers["Accept-Encoding"] = []string{"identity"}

	logger.Debug("Start doing request")

	respMessage, err := s.client.Do(reqMessage, r.Context())
	if err != nil {
		logger.Error("Error doing request", "error", err)
		return nil, err
	}

	if respMessage == nil {
		logger.Error("Origin server doesn't response")
		return nil, client.ErrBadGateway
	}

	logger.Debug("Request done successfully")

	return respMessage, nil
}
